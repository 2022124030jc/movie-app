package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/repository"
)

func main() {
	fmt.Println("============================================")
	fmt.Println("  Delete MovieLens Movies Tool")
	fmt.Println("============================================")
	fmt.Println()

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
	dsn := config.Cfg.MySQL.DSN()
	var err error
	database.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	sqlDB, _ := database.DB.DB()
	sqlDB.SetMaxOpenConns(config.Cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.Cfg.MySQL.MaxIdleConns)
	fmt.Println("  Connected successfully.")

	// 3. Delete movies without poster (MovieLens imported movies)
	fmt.Println("\n[3/3] Deleting movies without poster...")
	movieRepo := repository.NewMovieRepository()
	
	// Find all movies without poster_path
	var movies []models.Movie
	err = database.DB.Where("poster_path = '' OR poster_path IS NULL").Find(&movies).Error
	if err != nil {
		log.Fatalf("Failed to query movies: %v", err)
	}

	if len(movies) == 0 {
		fmt.Println("  No movies without poster found to delete.")
		return
	}

	fmt.Printf("  Found %d movies without poster to delete:\n", len(movies))
	
	// Soft delete these movies
	deletedCount := 0
	for _, movie := range movies {
		err = movieRepo.Delete(movie.ID)
		if err != nil {
			fmt.Printf("  Warning: failed to delete movie %d (%s): %v\n", movie.ID, movie.Title, err)
			continue
		}
		deletedCount++
		fmt.Printf("  Deleted: %d - %s\n", movie.ID, movie.Title)
	}

	fmt.Println("\n============================================")
	fmt.Printf("  Deleted %d movies without poster.\n", deletedCount)
	fmt.Println("============================================")
}