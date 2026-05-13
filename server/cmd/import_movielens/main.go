package main

import (
	"archive/zip"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
)

const (
	downloadURL = "https://files.grouplens.org/datasets/movielens/ml-latest-small.zip"
	zipFileName = "ml-latest-small.zip"
	dataDirName = "ml-latest-small"
	batchSize   = 100
)

// genreMapping maps MovieLens English genre names to Chinese names
var genreMapping = map[string]string{
	"Action":           "动作",
	"Adventure":        "冒险",
	"Animation":        "动画",
	"Children":         "儿童",
	"Comedy":           "喜剧",
	"Crime":            "犯罪",
	"Documentary":      "纪录片",
	"Drama":            "剧情",
	"Fantasy":          "奇幻",
	"Film-Noir":        "黑色电影",
	"Horror":           "恐怖",
	"Musical":          "音乐",
	"Mystery":          "悬疑",
	"Romance":          "爱情",
	"Sci-Fi":           "科幻",
	"Thriller":         "惊悚",
	"War":              "战争",
	"Western":          "西部",
	"(no genres listed)": "无",
}

// genreOrder defines the sort order for genres
var genreOrder = []string{
	"Action", "Adventure", "Animation", "Children", "Comedy",
	"Crime", "Documentary", "Drama", "Fantasy", "Film-Noir",
	"Horror", "Musical", "Mystery", "Romance", "Sci-Fi",
	"Thriller", "War", "Western", "(no genres listed)",
}

// yearRegex extracts the year from a movie title like "Toy Story (1995)"
var yearRegex = regexp.MustCompile(`\((\d{4})\)\s*$`)

// linkRecord holds data parsed from links.csv
type linkRecord struct {
	MovieID uint64
	IMDBID  string
	TMDBID  *int
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  MovieLens Small Dataset Import Tool")
	fmt.Println("============================================")
	fmt.Println()

	// 1. Load config
	fmt.Println("[1/8] Loading configuration...")
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	fmt.Printf("  Database: %s@%s:%d/%s\n",
		config.Cfg.MySQL.Username,
		config.Cfg.MySQL.Host,
		config.Cfg.MySQL.Port,
		config.Cfg.MySQL.Database,
	)

	// 2. Connect to database
	fmt.Println("\n[2/8] Connecting to database...")
	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	sqlDB, _ := database.DB.DB()
	sqlDB.SetMaxOpenConns(config.Cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.Cfg.MySQL.MaxIdleConns)
	fmt.Println("  Connected successfully.")

	// 3. Download dataset
	fmt.Println("\n[3/8] Downloading MovieLens dataset...")
	zipPath, err := downloadDataset()
	if err != nil {
		log.Fatalf("Failed to download dataset: %v", err)
	}
	fmt.Printf("  Dataset saved to: %s\n", zipPath)

	// 4. Extract dataset
	fmt.Println("\n[4/8] Extracting dataset...")
	dataDir, err := extractDataset(zipPath)
	if err != nil {
		log.Fatalf("Failed to extract dataset: %v", err)
	}
	fmt.Printf("  Extracted to: %s\n", dataDir)

	// 5. Import genres
	fmt.Println("\n[5/8] Importing genres...")
	genreMap, err := importGenres()
	if err != nil {
		log.Fatalf("Failed to import genres: %v", err)
	}
	fmt.Printf("  Imported/verified %d genres.\n", len(genreMap))

	// 6. Parse links.csv for IMDB/TMDB IDs
	fmt.Println("\n[6a/8] Parsing links.csv...")
	links, err := parseLinksCSV(filepath.Join(dataDir, "ml-latest-small", "links.csv"))
	if err != nil {
		log.Fatalf("Failed to parse links.csv: %v", err)
	}
	fmt.Printf("  Parsed %d link records.\n", len(links))

	// 7. Import movies
	fmt.Println("\n[6b/8] Importing movies...")
	movieIDMap, err := importMovies(filepath.Join(dataDir, "ml-latest-small", "movies.csv"), links, genreMap)
	if err != nil {
		log.Fatalf("Failed to import movies: %v", err)
	}
	fmt.Printf("  Imported/verified %d movies.\n", len(movieIDMap))

	// 8. Import users and ratings
	fmt.Println("\n[7/8] Importing users and ratings...")
	ratingCount, err := importUsersAndRatings(filepath.Join(dataDir, "ml-latest-small", "ratings.csv"), movieIDMap)
	if err != nil {
		log.Fatalf("Failed to import ratings: %v", err)
	}
	fmt.Printf("  Imported %d ratings.\n", ratingCount)

	// 9. Update movie local ratings
	fmt.Println("\n[8/8] Updating movie local ratings...")
	err = updateMovieRatings(movieIDMap)
	if err != nil {
		log.Fatalf("Failed to update movie ratings: %v", err)
	}

	fmt.Println("\n============================================")
	fmt.Println("  Import completed successfully!")
	fmt.Println("============================================")
	fmt.Printf("  Genres:   %d\n", len(genreMap))
	fmt.Printf("  Movies:   %d\n", len(movieIDMap))
	fmt.Printf("  Ratings:  %d\n", ratingCount)
	fmt.Println("============================================")
}

// downloadDataset downloads the MovieLens zip file if not already present
func downloadDataset() (string, error) {
	// Use temp directory
	tmpDir := os.TempDir()
	zipPath := filepath.Join(tmpDir, zipFileName)

	// Check if already downloaded
	if _, err := os.Stat(zipPath); err == nil {
		fmt.Println("  Using cached dataset...")
		return zipPath, nil
	}

	fmt.Printf("  Downloading from %s ...\n", downloadURL)
	resp, err := http.Get(downloadURL)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	out, err := os.Create(zipPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	// Progress counter
	counter := &writeCounter{}
	_, err = io.Copy(out, io.TeeReader(resp.Body, counter))
	fmt.Println() // newline after progress
	if err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return zipPath, nil
}

type writeCounter struct {
	total uint64
}

func (wc *writeCounter) Write(p []byte) (int, error) {
	n := len(p)
	wc.total += uint64(n)
	wc.printProgress()
	return n, nil
}

func (wc *writeCounter) printProgress() {
	fmt.Printf("\r  Downloaded: %.2f MB", float64(wc.total)/1024/1024)
}

// extractDataset extracts the zip file
func extractDataset(zipPath string) (string, error) {
	tmpDir := os.TempDir()
	dataDir := filepath.Join(tmpDir, dataDirName)

	// Check if already extracted
	if _, err := os.Stat(dataDir); err == nil {
		fmt.Println("  Using cached extraction...")
		return dataDir, nil
	}

	fmt.Printf("  Extracting to: %s\n", dataDir)

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("failed to open zip: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		// Skip MACOSX metadata
		if strings.Contains(f.Name, "__MACOSX") {
			continue
		}

		// Remove the ml-latest-small prefix from the path
		fpath := filepath.Join(tmpDir, strings.TrimPrefix(f.Name, "ml-latest-small/"))

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return "", err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return "", err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return "", err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()
		if err != nil {
			return "", err
		}
	}

	return dataDir, nil
}

// importGenres imports genre definitions and returns a map of genre name -> genre DB record
func importGenres() (map[string]*models.Genre, error) {
	genreMap := make(map[string]*models.Genre)

	for i, genreName := range genreOrder {
		chineseName, ok := genreMapping[genreName]
		if !ok {
			continue
		}

		genre := models.Genre{
			Name:      chineseName,
			NameEn:    genreName,
			SortOrder: i,
		}

		// Check if genre already exists by name
		result := database.DB.Where("name = ?", chineseName).First(&genre)
		if result.Error != nil {
			if result.Error == gorm.ErrRecordNotFound {
				// Create new genre
				genre = models.Genre{
					Name:      chineseName,
					NameEn:    genreName,
					SortOrder: i,
				}
				if err := database.DB.Create(&genre).Error; err != nil {
					return nil, fmt.Errorf("failed to create genre %s: %w", genreName, err)
				}
				fmt.Printf("  Created genre: %s (%s)\n", chineseName, genreName)
			} else {
				return nil, fmt.Errorf("failed to query genre %s: %w", genreName, result.Error)
			}
		}

		genreMap[genreName] = &genre
	}

	return genreMap, nil
}

// parseLinksCSV reads links.csv and returns a map of movieId -> linkRecord
func parseLinksCSV(filePath string) (map[uint64]*linkRecord, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	links := make(map[uint64]*linkRecord, len(records)-1)
	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 3 {
			continue
		}

		movieID, err := strconv.ParseUint(record[0], 10, 64)
		if err != nil {
			continue
		}

		lr := &linkRecord{
			MovieID: movieID,
			IMDBID:  record[1],
		}

		if record[2] != "" {
			tmdbID, err := strconv.Atoi(record[2])
			if err == nil {
				lr.TMDBID = &tmdbID
			}
		}

		links[movieID] = lr
	}

	return links, nil
}

// importMovies imports movies from movies.csv and creates movie_genre associations
func importMovies(filePath string, links map[uint64]*linkRecord, genreMap map[string]*models.Genre) (map[uint64]uint64, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	// Allow variable number of fields per record
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	// movieIDMap: movielens movieId -> our DB movie ID
	movieIDMap := make(map[uint64]uint64)
	var movieGenres []models.MovieGenre
	movieCount := 0

	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 3 {
			continue
		}

		movieLensID, err := strconv.ParseUint(record[0], 10, 64)
		if err != nil {
			continue
		}

		title := record[1]
		genreStr := record[2]

		// Extract year from title
		var releaseDate *time.Time
		matches := yearRegex.FindStringSubmatch(title)
		if len(matches) >= 2 {
			year, err := strconv.Atoi(matches[1])
			if err == nil {
				t := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
				releaseDate = &t
			}
		}

		// Get IMDB/TMDB IDs from links
		var tmdbID int
		if link, ok := links[movieLensID]; ok {
			// Note: IMDBID is available via link.IMDBID if needed in future
			if link.TMDBID != nil {
				tmdbID = *link.TMDBID
			}
		}

		// Check if movie already exists (by TMDB ID if available, otherwise by title)
		movie := models.Movie{
			Title:         title,
			OriginalTitle: title,
			TmdbID:        tmdbID,
			ReleaseDate:   releaseDate,
			Status:        1,
		}

		var existingMovie models.Movie
		queryResult := database.DB.Where("title = ?", title).First(&existingMovie)
		if queryResult.Error == nil {
			// Movie already exists, use it
			movieIDMap[movieLensID] = existingMovie.ID
		} else if queryResult.Error == gorm.ErrRecordNotFound {
			// Create new movie
			if err := database.DB.Create(&movie).Error; err != nil {
				fmt.Printf("  Warning: failed to create movie %q: %v\n", title, err)
				continue
			}
			movieIDMap[movieLensID] = movie.ID
			movieCount++
			if movieCount%500 == 0 {
				fmt.Printf("  Imported %d movies...\n", movieCount)
			}
		} else {
			fmt.Printf("  Warning: error querying movie %q: %v\n", title, queryResult.Error)
			continue
		}

		// Get the actual DB ID for genre associations
		dbMovieID := movieIDMap[movieLensID]

		// Parse genres
		genreNames := strings.Split(genreStr, "|")
		for _, gn := range genreNames {
			gn = strings.TrimSpace(gn)
			if gn == "" {
				continue
			}
			if genre, ok := genreMap[gn]; ok {
				// 使用已存在的标签
				movieGenres = append(movieGenres, models.MovieGenre{
					MovieID: dbMovieID,
					GenreID: genre.ID,
				})
			} else {
				// 标签不存在，创建新标签
				fmt.Printf("  创建新标签: %s (用于电影: %s)\n", gn, title)
				newGenre := models.Genre{
					NameEn:    gn,
					Name:      gn, // 暂时使用英文名，可以后续手动修改为中文
					SortOrder: len(genreMap),
				}
				
				// 创建新标签
				if err := database.DB.Create(&newGenre).Error; err != nil {
					fmt.Printf("  警告: 创建标签 %s 失败: %v\n", gn, err)
					continue
				}
				
				// 更新genreMap和movieMap
				genreMap[gn] = &newGenre
				movieGenres = append(movieGenres, models.MovieGenre{
					MovieID: dbMovieID,
					GenreID: newGenre.ID,
				})
			}
		}
	}

	// Bulk insert movie_genre associations (skip duplicates)
	if len(movieGenres) > 0 {
		fmt.Printf("  Inserting %d movie-genre associations...\n", len(movieGenres))
		inserted := 0
		for i := 0; i < len(movieGenres); i += batchSize {
			end := i + batchSize
			if end > len(movieGenres) {
				end = len(movieGenres)
			}
			batch := movieGenres[i:end]

			// Use ON CONFLICT DO NOTHING equivalent via GORM clause
			err := database.DB.Clauses(clause.OnConflict{
				DoNothing: true,
			}).CreateInBatches(batch, batchSize).Error
			if err != nil {
				// Try one by one for this batch as fallback
				for _, mg := range batch {
					var existing models.MovieGenre
					result := database.DB.Where("movie_id = ? AND genre_id = ?", mg.MovieID, mg.GenreID).First(&existing)
					if result.Error == gorm.ErrRecordNotFound {
						if err := database.DB.Create(&mg).Error; err != nil {
							// Silently skip individual failures
							continue
						}
						inserted++
					}
				}
			} else {
				inserted += end - i
			}
		}
		fmt.Printf("  Inserted %d movie-genre associations.\n", inserted)
	}

	return movieIDMap, nil
}

// importUsersAndRatings creates mock users and imports ratings
func importUsersAndRatings(filePath string, movieIDMap map[uint64]uint64) (int, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, err
	}

	// First pass: collect unique user IDs
	userIDSet := make(map[uint64]bool)
	var ratings []struct {
		userID    uint64
		movieID   uint64
		score     float64
		timestamp int64
	}

	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 4 {
			continue
		}

		userID, err := strconv.ParseUint(record[0], 10, 64)
		if err != nil {
			continue
		}
		movieID, err := strconv.ParseUint(record[1], 10, 64)
		if err != nil {
			continue
		}
		score, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			continue
		}
		timestamp, err := strconv.ParseInt(record[3], 10, 64)
		if err != nil {
			continue
		}

		// Only import ratings for movies we have
		if _, ok := movieIDMap[movieID]; !ok {
			continue
		}

		userIDSet[userID] = true
		ratings = append(ratings, struct {
			userID    uint64
			movieID   uint64
			score     float64
			timestamp int64
		}{userID, movieID, score, timestamp})
	}

	// Create users
	fmt.Printf("  Creating %d users...\n", len(userIDSet))
	userIDMap := make(map[uint64]uint64) // movielens userId -> DB user ID

	for mlUserID := range userIDSet {
		openID := fmt.Sprintf("movielens_user_%d", mlUserID)
		nickname := fmt.Sprintf("用户%d", mlUserID)

		var existingUser models.User
		result := database.DB.Where("open_id = ?", openID).First(&existingUser)
		if result.Error == nil {
			// User already exists
			userIDMap[mlUserID] = existingUser.ID
		} else if result.Error == gorm.ErrRecordNotFound {
			user := models.User{
				OpenID:   openID,
				Nickname: nickname,
				Role:     0,
				Status:   1,
			}
			if err := database.DB.Create(&user).Error; err != nil {
				fmt.Printf("  Warning: failed to create user %s: %v\n", openID, err)
				continue
			}
			userIDMap[mlUserID] = user.ID
		}
	}
	fmt.Printf("  Created/verified %d users.\n", len(userIDMap))

	// Insert ratings in batches
	fmt.Printf("  Importing %d ratings...\n", len(ratings))
	insertedCount := 0
	var batch []models.Rating

	for i, r := range ratings {
		dbMovieID, ok := movieIDMap[r.movieID]
		if !ok {
			continue
		}
		dbUserID, ok := userIDMap[r.userID]
		if !ok {
			continue
		}

		createdAt := time.Unix(r.timestamp, 0)

		rating := models.Rating{
			UserID:    dbUserID,
			MovieID:   dbMovieID,
			Score:     r.score,
			CreatedAt: createdAt,
			UpdatedAt: createdAt,
		}

		batch = append(batch, rating)

		if len(batch) >= batchSize {
			count, err := insertRatingBatch(batch)
			if err != nil {
				fmt.Printf("  Warning: batch insert error: %v\n", err)
			}
			insertedCount += count
			batch = batch[:0] // clear batch
			if (i+1)%10000 == 0 {
				fmt.Printf("  Processed %d/%d ratings...\n", i+1, len(ratings))
			}
		}
	}

	// Flush remaining batch
	if len(batch) > 0 {
		count, err := insertRatingBatch(batch)
		if err != nil {
			fmt.Printf("  Warning: final batch insert error: %v\n", err)
		}
		insertedCount += count
	}

	return insertedCount, nil
}

// insertRatingBatch inserts a batch of ratings, skipping duplicates
func insertRatingBatch(ratings []models.Rating) (int, error) {
	inserted := 0
	err := database.DB.Clauses(clause.OnConflict{
		DoNothing: true,
	}).CreateInBatches(ratings, len(ratings)).Error
	if err != nil {
		// Fallback: insert one by one
		for _, r := range ratings {
			var existing models.Rating
			result := database.DB.Where("user_id = ? AND movie_id = ?", r.UserID, r.MovieID).First(&existing)
			if result.Error == gorm.ErrRecordNotFound {
				if err := database.DB.Create(&r).Error; err != nil {
					continue
				}
				inserted++
			}
		}
		return inserted, nil
	}
	return len(ratings), nil
}

// updateMovieRatings recalculates LocalRating and LocalRateCount for all imported movies
func updateMovieRatings(movieIDMap map[uint64]uint64) error {
	total := len(movieIDMap)
	count := 0

	for _, dbMovieID := range movieIDMap {
		var result struct {
			AvgRating sql.NullFloat64
			RateCount int
		}

		database.DB.Model(&models.Rating{}).
			Select("COALESCE(AVG(score), 0) as avg_rating, COUNT(*) as rate_count").
			Where("movie_id = ?", dbMovieID).
			Scan(&result)

		localRating := 0.0
		if result.AvgRating.Valid {
			localRating = result.AvgRating.Float64
		}

		database.DB.Model(&models.Movie{}).
			Where("id = ?", dbMovieID).
			Updates(map[string]interface{}{
				"local_rating":     localRating,
				"local_rate_count": result.RateCount,
			})

		count++
		if count%1000 == 0 {
			fmt.Printf("  Updated %d/%d movie ratings...\n", count, total)
		}
	}

	fmt.Printf("  Updated local ratings for %d movies.\n", count)
	return nil
}
