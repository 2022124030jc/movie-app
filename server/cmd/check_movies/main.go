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

	// Count movies with posters
	var withPosters int64
	database.DB.Model(&models.Movie{}).
		Where("status = 1 AND (poster_path != '' AND poster_path IS NOT NULL)").
		Count(&withPosters)

	// Count movies without posters
	var withoutPosters int64
	database.DB.Model(&models.Movie{}).
		Where("status = 1 AND (poster_path = '' OR poster_path IS NULL)").
		Count(&withoutPosters)

	// Count total movies
	var total int64
	database.DB.Model(&models.Movie{}).
		Where("status = 1").
		Count(&total)

	fmt.Println("============================================")
	fmt.Printf("Movies with posters:    %d\n", withPosters)
	fmt.Printf("Movies without posters: %d\n", withoutPosters)
	fmt.Printf("Total movies:          %d\n", total)
	fmt.Println("============================================")
}