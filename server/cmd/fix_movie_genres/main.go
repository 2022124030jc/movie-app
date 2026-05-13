package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/tmdb"
	"movie-app/repository"
)

func main() {
	// Load config
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	database.DB, _ = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})

	// TMDB IDs of movies without genres
	tmdbIDs := []int{1523145, 83533, 1290821, 1171145, 1115544, 840464, 1268127, 1084187, 687163, 1265609}

	movieRepo := repository.NewMovieRepository()
	genreRepo := repository.NewGenreRepository()

	fmt.Println("============================================")
	fmt.Println("Fixing genres for movies without genres...")

	for _, tmdbID := range tmdbIDs {
		// Find movie by TMDB ID
		movie, err := movieRepo.FindByTmdbID(tmdbID)
		if err != nil {
			fmt.Printf("Movie not found for TMDB ID %d: %v\n", tmdbID, err)
			continue
		}

		// Get TMDB data for this movie
		tmdbClient := tmdb.NewClient()
		detail, err := tmdbClient.GetMovieDetail(tmdbID)
		if err != nil {
			fmt.Printf("Failed to fetch TMDB data for ID %d: %v\n", tmdbID, err)
			continue
		}

		// Ensure all genres exist and get their IDs
		var genreIDs []uint
		for _, g := range detail.Genres {
			genre, err := genreRepo.FindByTmdbID(g.ID)
			if err != nil {
				// Create new genre
				genre = &models.Genre{
					TmdbID: g.ID,
					Name:   g.Name,
					NameEn: g.Name,
				}
				if err := genreRepo.Create(genre); err != nil {
					fmt.Printf("Failed to create genre %s: %v\n", g.Name, err)
					continue
				}
			}
			genreIDs = append(genreIDs, genre.ID)
		}

		// Set movie genres
		if len(genreIDs) > 0 {
			if err := movieRepo.SetMovieGenres(movie.ID, genreIDs); err != nil {
				fmt.Printf("Failed to set genres for movie %d: %v\n", movie.ID, err)
				continue
			}
			fmt.Printf("✓ Fixed genres for: %s (ID: %d)\n", movie.Title, movie.ID)
			fmt.Printf("  Genres: %v\n", detail.Genres)
		}
	}

	fmt.Println("\n============================================")
	fmt.Println("Genre fixing completed!")
	fmt.Println("============================================")
}