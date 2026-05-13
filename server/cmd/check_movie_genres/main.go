package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
)

func main() {
	// Load config
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	database.DB, _ = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})

	// Count movies
	var totalMovies int64
	database.DB.Model(&models.Movie{}).Where("status = 1").Count(&totalMovies)

	// Check a few movies with their genres
	fmt.Println("============================================")
	fmt.Printf("Total movies: %d\n", totalMovies)
	fmt.Println("Checking movie genres...")

	// Get a sample of movies
	var movies []models.Movie
	database.DB.Where("status = 1").Limit(5).Find(&movies)

	for _, movie := range movies {
		// Get genres for this movie
		var movieGenres []models.MovieGenre
		database.DB.Where("movie_id = ?", movie.ID).Find(&movieGenres)

		var genreNames []string
		for _, mg := range movieGenres {
			var genre models.Genre
			database.DB.First(&genre, mg.GenreID)
			genreNames = append(genreNames, genre.Name)
		}

		fmt.Printf("Movie: %s (ID: %d)\n", movie.Title, movie.ID)
		fmt.Printf("  Genres: %v\n", genreNames)
		fmt.Printf("  Poster: %s\n", movie.PosterPath)
		fmt.Println()
	}

	// Check genre count
	var genreCount int64
	database.DB.Model(&models.Genre{}).Count(&genreCount)
	fmt.Printf("Total genres: %d\n", genreCount)
	fmt.Println("============================================")
}