package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"movie-app/pkg/response"
	"movie-app/repository"
	"movie-app/service"
)

type InteractionController struct {
	interactionService *service.InteractionService
}

func NewInteractionController() *InteractionController {
	return &InteractionController{
		interactionService: service.NewInteractionService(),
	}
}

// ---- Rating ----

type RateMovieReq struct {
	MovieID uint64  `json:"movie_id" binding:"required"`
	Score   float64 `json:"score" binding:"required,min=0,max=10"`
}

// RateMovie 用户评分电影
func (ctrl *InteractionController) RateMovie(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req RateMovieReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.interactionService.RateMovie(userID, req.MovieID, req.Score); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetUserRating 获取用户对电影的评分
func (ctrl *InteractionController) GetUserRating(c *gin.Context) {
	userID := c.GetUint64("user_id")
	movieIDStr := c.Param("movie_id")
	movieID, err := strconv.ParseUint(movieIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	score, err := ctrl.interactionService.GetUserRating(userID, movieID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"score": score})
}

// GetUserRatings 获取用户的评分列表
func (ctrl *InteractionController) GetUserRatings(c *gin.Context) {
	userID := c.GetUint64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	data, err := ctrl.interactionService.GetUserRatings(userID, page, pageSize)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// ---- Favorite ----

type ToggleFavoriteReq struct {
	MovieID uint64 `json:"movie_id" binding:"required"`
}

// ToggleFavorite 切换收藏状态
func (ctrl *InteractionController) ToggleFavorite(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req ToggleFavoriteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	isFavorited, err := ctrl.interactionService.ToggleFavorite(userID, req.MovieID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"is_favorited": isFavorited})
}

// IsFavorited 检查是否已收藏
func (ctrl *InteractionController) IsFavorited(c *gin.Context) {
	userID := c.GetUint64("user_id")
	movieIDStr := c.Param("movie_id")
	movieID, err := strconv.ParseUint(movieIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	isFavorited, err := ctrl.interactionService.IsFavorited(userID, movieID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"is_favorited": isFavorited})
}

// GetUserFavorites 获取用户的收藏列表
func (ctrl *InteractionController) GetUserFavorites(c *gin.Context) {
	userID := c.GetUint64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	data, err := ctrl.interactionService.GetUserFavorites(userID, page, pageSize)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// ---- Comment ----

type CreateCommentReq struct {
	MovieID  uint64 `json:"movie_id" binding:"required"`
	ParentID uint64 `json:"parent_id"`
	Content  string `json:"content" binding:"required"`
}

// CreateComment 创建评论
func (ctrl *InteractionController) CreateComment(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req CreateCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	comment, err := ctrl.interactionService.CreateComment(userID, req.MovieID, req.ParentID, req.Content)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, comment)
}

// GetMovieComments 获取电影的评论列表
func (ctrl *InteractionController) GetMovieComments(c *gin.Context) {
	movieIDStr := c.Param("movie_id")
	movieID, err := strconv.ParseUint(movieIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	data, err := ctrl.interactionService.GetMovieComments(movieID, page, pageSize)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// GetCommentReplies 获取评论的回复列表
func (ctrl *InteractionController) GetCommentReplies(c *gin.Context) {
	parentIDStr := c.Param("comment_id")
	parentID, err := strconv.ParseUint(parentIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	data, err := ctrl.interactionService.GetCommentReplies(parentID, page, pageSize)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// DeleteComment 删除评论
func (ctrl *InteractionController) DeleteComment(c *gin.Context) {
	userID := c.GetUint64("user_id")
	commentIDStr := c.Param("comment_id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.interactionService.DeleteComment(userID, commentID); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// ---- Admin ----

// AdminGetComments 管理员获取评论列表
func (ctrl *InteractionController) AdminGetComments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	movieID, _ := strconv.ParseUint(c.DefaultQuery("movie_id", "0"), 10, 64)
	userID, _ := strconv.ParseUint(c.DefaultQuery("user_id", "0"), 10, 64)
	status, _ := strconv.Atoi(c.DefaultQuery("status", "0"))
	keyword := c.Query("keyword")

	params := repository.AdminCommentListParams{
		Page:     page,
		PageSize: pageSize,
		MovieID:  movieID,
		UserID:   userID,
		Status:   int8(status),
		Keyword:  keyword,
	}

	data, err := ctrl.interactionService.AdminGetComments(params)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

type AdminUpdateCommentStatusReq struct {
	Status int8 `json:"status" binding:"required"`
}

// AdminUpdateCommentStatus 管理员审核评论
func (ctrl *InteractionController) AdminUpdateCommentStatus(c *gin.Context) {
	commentIDStr := c.Param("comment_id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	var req AdminUpdateCommentStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.interactionService.AdminUpdateCommentStatus(commentID, req.Status); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// AdminDeleteComment 管理员删除评论
func (ctrl *InteractionController) AdminDeleteComment(c *gin.Context) {
	commentIDStr := c.Param("comment_id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.interactionService.AdminDeleteComment(commentID); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}
