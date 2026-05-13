package main

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/logger"
	"movie-app/service"
)

func main() {
	fmt.Println("============================================")
	fmt.Println("  User Embedding Vector Builder")
	fmt.Println("============================================")
	fmt.Println()

	if err := config.Init("config.yaml"); err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		return
	}

	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		return
	}

	sqlDB, _ := database.DB.DB()
	sqlDB.SetMaxOpenConns(config.Cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.Cfg.MySQL.MaxIdleConns)

	logger.Init()
	database.RDB = nil

	fmt.Printf("Database: %s@%s:%d/%s\n",
		config.Cfg.MySQL.Username,
		config.Cfg.MySQL.Host,
		config.Cfg.MySQL.Port,
		config.Cfg.MySQL.Database,
	)
	fmt.Println("Connected successfully.")
	fmt.Println()

	embService := service.NewUserEmbeddingService()

	fmt.Println("[1/2] Building user embeddings...")
	start := time.Now()
	if err := embService.BuildAllEmbeddings(); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("  Done in %v\n", time.Since(start))

	fmt.Println("[2/2] Computing similarities...")
	start = time.Now()
	if err := embService.ComputeAllSimilarities(); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("  Done in %v\n", time.Since(start))

	fmt.Println()
	fmt.Println("============================================")
	fmt.Println("  Completed successfully!")
	fmt.Println("============================================")
}