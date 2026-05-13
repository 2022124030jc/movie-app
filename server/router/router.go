package router

import (
	"github.com/gin-gonic/gin"

	"movie-app/controller"
	"movie-app/middleware"
)

func SetupRouter(r *gin.Engine) {
	api := r.Group("/api/v1")

	// ---- 用户模块 ----
	userCtrl := controller.NewUserController()
	userGroup := api.Group("/user")
	{
		userGroup.POST("/login", userCtrl.Login)
		userGroup.POST("/register", userCtrl.Register)
		userGroup.GET("/profile", middleware.Auth(), userCtrl.GetProfile)
		userGroup.PUT("/profile", middleware.Auth(), userCtrl.UpdateProfile)
		userGroup.POST("/preferences", middleware.Auth(), userCtrl.SetPreferences)
		userGroup.GET("/preferences", middleware.Auth(), userCtrl.GetPreferences)
	}

	// ---- 电影模块（公共） ----
	movieCtrl := controller.NewMovieController()
	movieGroup := api.Group("/movie")
	{
		movieGroup.GET("/list", movieCtrl.GetMovieList)
		movieGroup.GET("/detail/:id", movieCtrl.GetMovieDetail)
		movieGroup.GET("/genres", movieCtrl.GetGenres)
		movieGroup.GET("/hot", movieCtrl.GetHotMovies)
	}

	// ---- 互动模块 ----
	interactionCtrl := controller.NewInteractionController()
	interactionGroup := api.Group("/interaction")
	interactionGroup.Use(middleware.Auth())
	{
		// 评分
		interactionGroup.POST("/rating", interactionCtrl.RateMovie)
		interactionGroup.GET("/rating/:movie_id", interactionCtrl.GetUserRating)
		interactionGroup.GET("/ratings", interactionCtrl.GetUserRatings)

		// 收藏
		interactionGroup.POST("/favorite", interactionCtrl.ToggleFavorite)
		interactionGroup.GET("/favorite/:movie_id", interactionCtrl.IsFavorited)
		interactionGroup.GET("/favorites", interactionCtrl.GetUserFavorites)

		// 评论
		interactionGroup.POST("/comment", interactionCtrl.CreateComment)
		interactionGroup.GET("/comments/:movie_id", interactionCtrl.GetMovieComments)
		interactionGroup.GET("/comment/:comment_id/replies", interactionCtrl.GetCommentReplies)
		interactionGroup.DELETE("/comment/:comment_id", interactionCtrl.DeleteComment)
	}

	// ---- 推荐模块 ----
	recCtrl := controller.NewRecommendationController()
	recGroup := api.Group("/recommendation")
	recGroup.Use(middleware.Auth())
	{
		recGroup.GET("/list", recCtrl.GetRecommendations)
	}

	// ---- 管理员模块 ----
	adminGroup := api.Group("/admin")
	adminGroup.Use(middleware.Auth(), middleware.AdminAuth())
	{
		// 电影管理
		adminGroup.GET("/movies", movieCtrl.AdminGetMovieList)
		adminGroup.POST("/movies", movieCtrl.AdminCreateMovie)
		adminGroup.PUT("/movies/:id", movieCtrl.AdminUpdateMovie)
		adminGroup.DELETE("/movies/:id", movieCtrl.AdminDeleteMovie)

		// TMDB 同步
		adminGroup.GET("/tmdb/search", movieCtrl.AdminSearchTMDB)
		adminGroup.POST("/tmdb/import", movieCtrl.AdminImportTMDB)
		adminGroup.POST("/tmdb/sync-popular", movieCtrl.AdminSyncPopular)
		adminGroup.POST("/tmdb/sync-genres", movieCtrl.AdminSyncGenres)

		// 评论管理
		adminGroup.GET("/comments", interactionCtrl.AdminGetComments)
		adminGroup.PUT("/comment/:comment_id/status", interactionCtrl.AdminUpdateCommentStatus)
		adminGroup.DELETE("/comment/:comment_id", interactionCtrl.AdminDeleteComment)

		// 推荐管理
		adminGroup.POST("/recommendation/refresh", recCtrl.RefreshRecommendations)
	}
}
