package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/middleware"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/logger"
	"movie-app/router"
	"movie-app/tasks"
)

func main() {
	// 1. Load config
	if err := config.Init("config.yaml"); err != nil {
		log.Fatalf("config init failed: %v", err)
	}

	// 2. Init logger
	if err := logger.Init(&config.Cfg.Log); err != nil {
		log.Fatalf("logger init failed: %v", err)
	}
	defer logger.Sync()

	// 3. Init MySQL
	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("mysql connect failed: %v", err)
	}
	sqlDB, _ := database.DB.DB()
	sqlDB.SetMaxOpenConns(config.Cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.Cfg.MySQL.MaxIdleConns)

	// 4. AutoMigrate all models
	if err := database.DB.AutoMigrate(
		&models.User{},
		&models.UserPreference{},
		&models.Genre{},
		&models.Movie{},
		&models.MovieGenre{},
		&models.Rating{},
		&models.Favorite{},
		&models.Comment{},
		&models.UserSimilarity{},
		&models.Recommendation{},
		&models.UserEmbedding{},
		&models.UserEmbeddingSimilarity{},
	); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 5. Init Redis
	database.RDB = redis.NewClient(&redis.Options{
		Addr:     config.Cfg.Redis.Addr(),
		Password: config.Cfg.Redis.Password,
		DB:       config.Cfg.Redis.DB,
		PoolSize: config.Cfg.Redis.PoolSize,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.RDB.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis connect failed: %v", err)
	}

	// 6. Setup Gin engine
	gin.SetMode(config.Cfg.Server.Mode)
	r := gin.New()
	r.Use(middleware.Cors())
	r.Use(middleware.RequestLogger())
	r.Use(gin.Recovery())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Register routes
	router.SetupRouter(r)

	// 8. Start scheduler
	tasks.InitScheduler()

	// 7. Start server with graceful shutdown
	addr := fmt.Sprintf(":%d", config.Cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  time.Duration(config.Cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(config.Cfg.Server.WriteTimeout) * time.Second,
	}

	go func() {
		logger.Sugar.Infof("server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server start failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Sugar.Info("shutting down server...")
	tasks.StopScheduler()
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Sugar.Errorf("server shutdown error: %v", err)
	}

	// Close DB connection
	if sqlDB, err := database.DB.DB(); err == nil {
		sqlDB.Close()
	}
	// Close Redis
	database.RDB.Close()

	logger.Sugar.Info("server exited")
}
