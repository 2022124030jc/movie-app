package controller

import (
	"github.com/gin-gonic/gin"

	"movie-app/pkg/response"
	"movie-app/service"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (ctrl *UserController) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	token, isNew, user, err := ctrl.userService.Login(req.Username, req.Password)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"token":  token,
		"is_new": isNew,
		"user_info": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
			"role":     user.Role,
		},
	})
}

type RegisterReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (ctrl *UserController) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	token, user, err := ctrl.userService.Register(req.Username, req.Password)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"token":  token,
		"is_new": true,
		"user_info": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
			"role":     user.Role,
		},
	})
}

func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID := c.GetUint64("user_id")

	profile, err := ctrl.userService.GetProfile(userID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, profile)
}

type UpdateProfileReq struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   int8   `json:"gender"`
}

func (ctrl *UserController) UpdateProfile(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.userService.UpdateProfile(userID, req.Nickname, req.Avatar, req.Gender); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

type SetPreferencesReq struct {
	GenreIDs []uint `json:"genre_ids" binding:"required,min=2"`
}

func (ctrl *UserController) SetPreferences(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var req SetPreferencesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.userService.SetPreferences(userID, req.GenreIDs); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

func (ctrl *UserController) GetPreferences(c *gin.Context) {
	userID := c.GetUint64("user_id")

	genres, err := ctrl.userService.GetPreferences(userID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, genres)
}
