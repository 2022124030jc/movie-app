package main

import (
	"fmt"
	"log"

	"movie-app/config"
	"movie-app/pkg/tmdb"
)

func main() {
	// Load config
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize TMDB client
	tmdbClient := tmdb.NewClient()

	// TMDB IDs of movies without genres
	tmdbIDs := []int{1523145, 83533, 1290821, 1171145, 1115544, 840464, 1268127, 1084187, 687163, 1265609}

	fmt.Println("============================================")
	fmt.Println("Checking TMDB genre data for movies without genres...")

	for _, tmdbID := range tmdbIDs {
		detail, err := tmdbClient.GetMovieDetail(tmdbID)
		if err != nil {
			fmt.Printf("Failed to fetch TMDB data for ID %d: %v\n", tmdbID, err)
			continue
		}

		fmt.Printf("Movie: %s (TMDB ID: %d)\n", detail.Title, tmdbID)
		fmt.Printf("  Genres from TMDB: %v\n", detail.Genres)
		fmt.Printf("  Has genres: %v\n", len(detail.Genres) > 0)
		fmt.Println()
	}

	fmt.Println("============================================")
}