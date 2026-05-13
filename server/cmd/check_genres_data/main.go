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

	// 检查所有标签
	var genres []models.Genre
	database.DB.Find(&genres)

	fmt.Println("============================================")
	fmt.Printf("Total genres in database: %d\n", len(genres))
	fmt.Println("Checking genre data...")

	// 检查标签名称是否唯一
	nameMap := make(map[string]bool)
	duplicateNames := make(map[string]bool)

	for _, genre := range genres {
		if nameMap[genre.Name] {
			duplicateNames[genre.Name] = true
		}
		nameMap[genre.Name] = true
	}

	if len(duplicateNames) > 0 {
		fmt.Printf("Duplicate genre names found: %v\n", duplicateNames)
	}

	// 检查标签的tmdb_id
	tmdbIDMap := make(map[int]bool)
	duplicateTmdbIDs := make(map[int]bool)

	for _, genre := range genres {
		if genre.TmdbID > 0 {
			if tmdbIDMap[genre.TmdbID] {
				duplicateTmdbIDs[genre.TmdbID] = true
			}
			tmdbIDMap[genre.TmdbID] = true
		}
	}

	if len(duplicateTmdbIDs) > 0 {
		fmt.Printf("Duplicate TMDB IDs found: %v\n", duplicateTmdbIDs)
	}

	// 检查一些特定标签
	targetNames := []string{"爱情", "剧情", "科幻", "冒险", "奇幻", "动作", "犯罪", "惊悚", "喜剧", "音乐", "恐怖"}
	for _, name := range targetNames {
		var genre models.Genre
		database.DB.Where("name = ?", name).First(&genre)
		fmt.Printf("Genre '%s': ID=%d, TMDB_ID=%d\n", name, genre.ID, genre.TmdbID)
	}

	fmt.Println("============================================")
}