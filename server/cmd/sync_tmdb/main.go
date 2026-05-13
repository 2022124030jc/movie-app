package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/tmdb"
	"movie-app/repository"
)

func main() {
	fmt.Println("============================================")
	fmt.Println("  TMDB Popular Movies Sync Tool")
	fmt.Println("============================================")
	fmt.Println()

	pages := 3
	if len(os.Args) > 1 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil && p > 0 {
			pages = p
		}
	}
	fmt.Printf("Will sync %d pages of popular movies...\n", pages)

	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	fmt.Println("Database connected.")

	tmdbCli := tmdb.NewClient()
	movieRepo := repository.NewMovieRepository()
	genreRepo := repository.NewGenreRepository()

	synced := 0
	for page := 1; page <= pages; page++ {
		fmt.Printf("\nFetching page %d...\n", page)

		var result *tmdb.PopularResult
		for retry := 0; retry < 3; retry++ {
			result, err = tmdbCli.GetPopularMovies(page)
			if err == nil {
				break
			}
			fmt.Printf("  Retry %d: %v\n", retry+1, err)
			time.Sleep(2 * time.Second)
		}
		if err != nil {
			log.Printf("Failed to fetch page %d after 3 retries: %v", page, err)
			continue
		}

		for _, m := range result.Results {
			var detail *tmdb.TMDBMovie
			for retry := 0; retry < 3; retry++ {
				detail, err = tmdbCli.GetMovieDetail(m.ID)
				if err == nil {
					break
				}
				time.Sleep(1 * time.Second)
			}
			if err != nil {
				log.Printf("Failed to get detail for %s (TMDB %d): %v", m.Title, m.ID, err)
				continue
			}

			_, err = movieRepo.FindByTmdbID(m.ID)
			if err == nil {
				continue
			}

			movie := &models.Movie{
				TmdbID:        detail.ID,
				Title:         detail.Title,
				OriginalTitle: detail.OriginalTitle,
				Overview:      detail.Overview,
				PosterPath:    tmdbCli.GetImageURL(detail.PosterPath, "w500"),
				BackdropPath:  tmdbCli.GetImageURL(detail.BackdropPath, "w780"),
				VoteAverage:   detail.VoteAverage,
				VoteCount:     detail.VoteCount,
				Popularity:    detail.Popularity,
				Status:        1,
			}

			if detail.ReleaseDate != "" {
				if t, err := time.Parse("2006-01-02", detail.ReleaseDate); err == nil {
					movie.ReleaseDate = &t
				}
			}

			if err := movieRepo.Create(movie); err != nil {
				log.Printf("Failed to create %s: %v", m.Title, err)
				continue
			}

			var genreIDs []uint
			for _, g := range detail.Genres {
				genre, err := genreRepo.FindByTmdbID(g.ID)
				if err != nil {
					continue
				}
				genreIDs = append(genreIDs, genre.ID)
			}
			if len(genreIDs) > 0 {
				movieRepo.SetMovieGenres(movie.ID, genreIDs)
			}

			synced++
			fmt.Printf("  [SYNCED] %s (TMDB %d)\n", movie.Title, movie.TmdbID)
		}
	}

	fmt.Printf("\n============================================\n")
	fmt.Printf("  Synced %d movies from TMDB\n", synced)
	fmt.Printf("============================================\n")
}
