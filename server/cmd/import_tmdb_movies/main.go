package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/tmdb"
)

const (
	batchSize = 100
)

func main() {
	fmt.Println("============================================")
	fmt.Println("  TMDB Movie Import Tool")
	fmt.Println("============================================")
	fmt.Println()

	// Check command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <movie-ids> or 'popular' or 'genres'")
		fmt.Println("Example: go run main.go 550,552,553")
		fmt.Println("Example: go run main.go popular")
		fmt.Println("Example: go run main.go genres")
		os.Exit(1)
	}

	input := os.Args[1]

	// 1. Load config
	fmt.Println("[1/3] Loading configuration...")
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
	fmt.Println("\n[2/3] Connecting to database...")
	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	sqlDB, _ := database.DB.DB()
	defer sqlDB.Close()

	// 3. Initialize TMDB client
	fmt.Println("\n[3/3] Initializing TMDB client...")
	tmdbClient := tmdb.NewClient()

	// 4. Import movies
	if input == "popular" {
		importPopularMovies(tmdbClient)
	} else if input == "genres" {
		importGenreMovies(tmdbClient)
	} else {
		importSpecificMovies(tmdbClient, input)
	}
}

func importPopularMovies(tmdbClient *tmdb.Client) {
	fmt.Println("\nImporting popular movies from TMDB...")
	
	pages := 10 // 导入10页热门电影
	importedCount := 0
	skippedCount := 0
	errorCount := 0

	for p := 1; p <= pages; p++ {
		fmt.Printf("\nFetching page %d...\n", p)
		
		result, err := tmdbClient.GetPopularMovies(p)
		if err != nil {
			log.Printf("Failed to fetch popular movies page %d: %v", p, err)
			errorCount++
			continue
		}

		fmt.Printf("Found %d movies on page %d\n", len(result.Results), p)

		for _, movie := range result.Results {
			success, err := importSingleMovie(tmdbClient, movie.ID)
			if err != nil {
				log.Printf("Failed to import movie %d: %v", movie.ID, err)
				errorCount++
				continue
			}
			
			if success {
				importedCount++
				fmt.Printf("✓ Imported: %s (ID: %d)\n", movie.Title, movie.ID)
			} else {
				skippedCount++
				fmt.Printf("- Skipped: %s (ID: %d) - already exists\n", movie.Title, movie.ID)
			}
		}
		
		// 添加延迟，避免API限制
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n============================================")
	fmt.Printf("Import completed!\n")
	fmt.Printf("Imported: %d\n", importedCount)
	fmt.Printf("Skipped: %d\n", skippedCount)
	fmt.Printf("Errors: %d\n", errorCount)
	fmt.Println("============================================")
}

func importGenreMovies(tmdbClient *tmdb.Client) {
	fmt.Println("\nImporting movies by genres...")
	
	// 常见的电影类型ID
	genreIDs := []int{
		28, // 动作
		12, // 冒险
		16, // 动画
		35, // 喜剧
		18, // 剧情
		10751, // 家庭
		14, // 奇幻
		36, // 历史
		27, // 恐怖
		10402, // 音乐
		9648, // 悬疑
		10749, // 爱情
		878, // 科幻
		10770, // 电视电影
		53, // 惊悚
		10752, // 战争
		37, // 西部
	}
	
	importedCount := 0
	skippedCount := 0
	errorCount := 0
	
	for _, genreID := range genreIDs {
		fmt.Printf("\nFetching movies for genre ID %d...\n", genreID)
		
		// 每个类型取3页
		for p := 1; p <= 3; p++ {
			fmt.Printf("  Fetching page %d...\n", p)
			
			result, err := tmdbClient.GetMoviesByGenre(genreID, p)
			if err != nil {
				log.Printf("Failed to fetch genre %d page %d: %v", genreID, p, err)
				errorCount++
				continue
			}

			fmt.Printf("  Found %d movies\n", len(result.Results))

			for _, movie := range result.Results {
				success, err := importSingleMovie(tmdbClient, movie.ID)
				if err != nil {
					log.Printf("Failed to import movie %d: %v", movie.ID, err)
					errorCount++
					continue
				}
				
				if success {
					importedCount++
					fmt.Printf("  ✓ Imported: %s (ID: %d)\n", movie.Title, movie.ID)
				} else {
					skippedCount++
					fmt.Printf("  - Skipped: %s (ID: %d) - already exists\n", movie.Title, movie.ID)
				}
			}
			
			// 添加延迟，避免API限制
			time.Sleep(100 * time.Millisecond)
		}
	}

	fmt.Println("\n============================================")
	fmt.Printf("Genre import completed!\n")
	fmt.Printf("Imported: %d\n", importedCount)
	fmt.Printf("Skipped: %d\n", skippedCount)
	fmt.Printf("Errors: %d\n", errorCount)
	fmt.Println("============================================")
}

func importSpecificMovies(tmdbClient *tmdb.Client, input string) {
	// Parse comma-separated IDs
	idStrings := strings.Split(input, ",")
	
	importedCount := 0
	skippedCount := 0
	errorCount := 0

	for _, idStr := range idStrings {
		idStr = strings.TrimSpace(idStr)
		if idStr == "" {
			continue
		}

		tmdbID, err := strconv.Atoi(idStr)
		if err != nil {
			log.Printf("Invalid TMDB ID: %s", idStr)
			errorCount++
			continue
		}

		success, err := importSingleMovie(tmdbClient, tmdbID)
		if err != nil {
			log.Printf("Failed to import movie %d: %v", tmdbID, err)
			errorCount++
			continue
		}
		
		if success {
			importedCount++
			fmt.Printf("✓ Imported movie ID: %d\n", tmdbID)
		} else {
			skippedCount++
			fmt.Printf("- Skipped movie ID: %d (already exists)\n", tmdbID)
		}
	}

	fmt.Println("\n============================================")
	fmt.Printf("Import completed!\n")
	fmt.Printf("Imported: %d\n", importedCount)
	fmt.Printf("Skipped: %d\n", skippedCount)
	fmt.Printf("Errors: %d\n", errorCount)
	fmt.Println("============================================")
}

func importSingleMovie(tmdbClient *tmdb.Client, tmdbID int) (bool, error) {
	// Check if movie already exists
	var existingMovie models.Movie
	if err := database.DB.Where("tmdb_id = ?", tmdbID).First(&existingMovie).Error; err == nil {
		return false, nil // Already exists
	}

	// Fetch movie detail from TMDB
	detail, err := tmdbClient.GetMovieDetail(tmdbID)
	if err != nil {
		return false, fmt.Errorf("fetch tmdb detail failed: %w", err)
	}

	// Parse release date
	var releaseDate *time.Time
	if detail.ReleaseDate != "" {
		t, err := time.Parse("2006-01-02", detail.ReleaseDate)
		if err == nil {
			releaseDate = &t
		}
	}

	// Create movie record
	movie := &models.Movie{
		TmdbID:        detail.ID,
		Title:         detail.Title,
		OriginalTitle: detail.OriginalTitle,
		Overview:      detail.Overview,
		PosterPath:    tmdbClient.GetImageURL(detail.PosterPath, "w500"),
		BackdropPath:  tmdbClient.GetImageURL(detail.BackdropPath, "w780"),
		ReleaseDate:   releaseDate,
		Runtime:       detail.Runtime,
		VoteAverage:   detail.VoteAverage,
		VoteCount:     detail.VoteCount,
		Popularity:    detail.Popularity,
		Status:        1,
	}

	// Create movie in database
	if err := database.DB.Create(movie).Error; err != nil {
		return false, fmt.Errorf("create movie failed: %w", err)
	}

	// Handle genres
	if len(detail.Genres) > 0 {
		var genreIDs []uint
		for _, genre := range detail.Genres {
			// Find or create genre
			var dbGenre models.Genre
			err := database.DB.Where("tmdb_id = ?", genre.ID).First(&dbGenre).Error
			if err != nil {
				// Create new genre
				dbGenre = models.Genre{
					TmdbID:    genre.ID,
					Name:      genre.Name,
					NameEn:    genre.Name,
					SortOrder: 0,
				}
				if err := database.DB.Create(&dbGenre).Error; err != nil {
					log.Printf("Failed to create genre %s: %v", genre.Name, err)
					continue
				}
			}
			genreIDs = append(genreIDs, dbGenre.ID)
		}

		// Associate genres with movie
		if len(genreIDs) > 0 {
			for _, genreID := range genreIDs {
				if err := database.DB.Create(&models.MovieGenre{
					MovieID: movie.ID,
					GenreID: genreID,
				}).Error; err != nil {
					log.Printf("Failed to associate genre %d with movie %d: %v", genreID, movie.ID, err)
				}
			}
		}
	}

	return true, nil
}