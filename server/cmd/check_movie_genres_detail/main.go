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

	// 查找没有标签的电影
	var moviesWithoutGenres []models.Movie
	database.DB.Where("status = 1").
		Where("id NOT IN (SELECT movie_id FROM movie_genres)").
		Limit(10).
		Find(&moviesWithoutGenres)

	fmt.Println("============================================")
	fmt.Printf("Movies without genres: %d\n", len(moviesWithoutGenres))
	fmt.Println("Checking TMDB genre data for these movies...")

	for _, movie := range moviesWithoutGenres {
		fmt.Printf("Movie: %s (ID: %d, TMDB ID: %d)\n", movie.Title, movie.ID, movie.TmdbID)
		fmt.Printf("  Poster: %s\n", movie.PosterPath)
		fmt.Println()
	}

	// 检查是否有标签的电影
	var moviesWithGenres []models.Movie
	database.DB.Where("status = 1").
		Where("id IN (SELECT movie_id FROM movie_genres)").
		Limit(5).
		Find(&moviesWithGenres)

	fmt.Println("\nMovies with genres:")
	for _, movie := range moviesWithGenres {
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

	fmt.Println("============================================")
}