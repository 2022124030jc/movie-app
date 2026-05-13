package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"movie-app/pkg/response"
	"movie-app/service"
)

type RecommendationController struct {
	recService *service.RecommendationService
}

func NewRecommendationController() *RecommendationController {
	return &RecommendationController{
		recService: service.NewRecommendationService(),
	}
}

// GetRecommendations 获取个性化推荐列表
func (ctrl *RecommendationController) GetRecommendations(c *gin.Context) {
	userID := c.GetUint64("user_id")

	limit := 20
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = l
	}
	if limit > 50 {
		limit = 50
	}

	items, err := ctrl.recService.GetRecommendations(userID, limit)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, items)
}

// RefreshRecommendations 手动刷新推荐（管理员接口）
func (ctrl *RecommendationController) RefreshRecommendations(c *gin.Context) {
	// 重新计算相似度
	if err := ctrl.recService.ComputeAllSimilarities(); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "计算相似度失败: "+err.Error())
		return
	}

	// 为所有用户重新生成推荐
	if err := ctrl.recService.GenerateAllRecommendations(); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "生成推荐失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "推荐已刷新"})
}
