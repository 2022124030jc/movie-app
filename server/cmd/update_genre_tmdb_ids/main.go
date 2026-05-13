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

	// TMDB genre mapping
	tmdbGenreMapping := map[string]int{
		"动作": 28,
		"冒险": 12,
		"动画": 16,
		"喜剧": 35,
		"犯罪": 80,
		"纪录片": 99,
		"剧情": 18,
		"奇幻": 14,
		"恐怖": 27,
		"音乐": 10402,
		"悬疑": 9648,
		"爱情": 10749,
		"科幻": 878,
		"电视电影": 10770,
		"惊悚": 53,
		"战争": 10752,
		"西部": 37,
	}

	fmt.Println("============================================")
	fmt.Println("Updating genre TMDB IDs...")

	// Update TMDB IDs for genres
	for name, tmdbID := range tmdbGenreMapping {
		var genre models.Genre
		database.DB.Where("name = ?", name).First(&genre)

		if genre.ID > 0 {
			genre.TmdbID = tmdbID
			if err := database.DB.Save(&genre).Error; err != nil {
				fmt.Printf("Failed to update genre '%s': %v\n", name, err)
				continue
			}
			fmt.Printf("✓ Updated '%s' (ID: %d) with TMDB ID: %d\n", name, genre.ID, tmdbID)
		}
	}

	fmt.Println("\n============================================")
	fmt.Println("Genre TMDB ID update completed!")
	fmt.Println("============================================")
}