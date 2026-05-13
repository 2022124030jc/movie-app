package tasks

import (
	"movie-app/config"
	"movie-app/pkg/logger"
	"movie-app/service"

	"github.com/robfig/cron/v3"
)

var scheduler *cron.Cron

// InitScheduler 初始化定时任务
func InitScheduler() {
	scheduler = cron.New()
	recService := service.NewRecommendationService()
	embService := service.NewUserEmbeddingService()
	cfg := config.Cfg.Recommendation

	// 定时计算用户相似度矩阵（默认每天凌晨2点）
	if _, err := scheduler.AddFunc(cfg.CronSimilarity, func() {
		logger.Sugar.Info("[定时任务] 开始计算用户相似度矩阵")
		if err := recService.ComputeAllSimilarities(); err != nil {
			logger.Sugar.Errorf("[定时任务] 相似度计算失败: %v", err)
			return
		}
		// 计算完相似度后，为所有用户生成推荐
		if err := recService.GenerateAllRecommendations(); err != nil {
			logger.Sugar.Errorf("[定时任务] 推荐生成失败: %v", err)
		}
		logger.Sugar.Info("[定时任务] 相似度计算和推荐生成完成")
	}); err != nil {
		logger.Sugar.Errorf("注册相似度计算定时任务失败: %v", err)
	}

	// 定时构建用户画像向量（每天凌晨3点）
	if _, err := scheduler.AddFunc("0 3 * * *", func() {
		logger.Sugar.Info("[定时任务] 开始构建用户画像向量")
		if err := embService.BuildAllEmbeddings(); err != nil {
			logger.Sugar.Errorf("[定时任务] 向量构建失败: %v", err)
			return
		}
		// 向量构建完后计算相似度
		if err := embService.ComputeAllSimilarities(); err != nil {
			logger.Sugar.Errorf("[定时任务] 向量相似度计算失败: %v", err)
			return
		}
		logger.Sugar.Info("[定时任务] 用户向量和相似度计算完成")
	}); err != nil {
		logger.Sugar.Errorf("注册向量构建定时任务失败: %v", err)
	}

	// 定时刷新热门电影标记（默认每6小时）
	if _, err := scheduler.AddFunc(cfg.CronHotRefresh, func() {
		logger.Sugar.Info("[定时任务] 开始刷新热门电影标记")
		movieService := service.NewMovieService()
		if err := movieService.RefreshHotMovies(); err != nil {
			logger.Sugar.Errorf("[定时任务] 热门电影刷新失败: %v", err)
		}
		logger.Sugar.Info("[定时任务] 热门电影刷新完成")
	}); err != nil {
		logger.Sugar.Errorf("注册热门刷新定时任务失败: %v", err)
	}

	scheduler.Start()
	logger.Sugar.Info("定时任务调度器已启动")
}

// StopScheduler 停止定时任务
func StopScheduler() {
	if scheduler != nil {
		scheduler.Stop()
		logger.Sugar.Info("定时任务调度器已停止")
	}
}
