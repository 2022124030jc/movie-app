package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"movie-app/models"
	"movie-app/pkg/response"
	"movie-app/service"
)

type MovieController struct {
	movieService *service.MovieService
}

func NewMovieController() *MovieController {
	return &MovieController{
		movieService: service.NewMovieService(),
	}
}

// ---- 公共接口 ----

// GetMovieList 获取电影列表
func (ctrl *MovieController) GetMovieList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	genreID, _ := strconv.Atoi(c.DefaultQuery("genre_id", "0"))
	orderBy := c.DefaultQuery("order_by", "")

	data, err := ctrl.movieService.GetMovieList(page, pageSize, keyword, uint(genreID), orderBy)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// GetMovieDetail 获取电影详情
func (ctrl *MovieController) GetMovieDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	data, err := ctrl.movieService.GetMovieDetail(id)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeNotFound, "电影不存在")
		return
	}

	response.Success(c, data)
}

// GetGenres 获取所有类型
func (ctrl *MovieController) GetGenres(c *gin.Context) {
	genres, err := ctrl.movieService.GetAllGenres()
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, genres)
}

// GetHotMovies 获取热门电影
func (ctrl *MovieController) GetHotMovies(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	movies, err := ctrl.movieService.GetHotMovies(limit)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, movies)
}

// ---- 管理员接口 ----

// AdminGetMovieList 管理员获取电影列表
func (ctrl *MovieController) AdminGetMovieList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	status, _ := strconv.Atoi(c.DefaultQuery("status", "0"))

	data, err := ctrl.movieService.AdminGetMovieList(page, pageSize, keyword, int8(status))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, data)
}

// CreateMovieReq 创建电影请求
type CreateMovieReq struct {
	Title         string `json:"title" binding:"required"`
	OriginalTitle string `json:"original_title"`
	Overview      string `json:"overview"`
	PosterPath    string `json:"poster_path"`
	BackdropPath  string `json:"backdrop_path"`
	Runtime       int    `json:"runtime"`
	GenreIDs      []uint `json:"genre_ids"`
}

// AdminCreateMovie 管理员创建电影
func (ctrl *MovieController) AdminCreateMovie(c *gin.Context) {
	var req CreateMovieReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	movie := &models.Movie{
		Title:         req.Title,
		OriginalTitle: req.OriginalTitle,
		Overview:      req.Overview,
		PosterPath:    req.PosterPath,
		BackdropPath:  req.BackdropPath,
		Runtime:       req.Runtime,
		Status:        1,
	}

	if err := ctrl.movieService.CreateMovie(movie, req.GenreIDs); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"id": movie.ID})
}

// AdminUpdateMovie 管理员更新电影
func (ctrl *MovieController) AdminUpdateMovie(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	// 提取 genre_ids
	var genreIDs []uint
	if gids, ok := body["genre_ids"]; ok {
		if arr, ok := gids.([]interface{}); ok {
			for _, v := range arr {
				if fv, ok := v.(float64); ok {
					genreIDs = append(genreIDs, uint(fv))
				}
			}
		}
		delete(body, "genre_ids")
	}

	if err := ctrl.movieService.UpdateMovie(id, body, genreIDs); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// AdminDeleteMovie 管理员删除电影
func (ctrl *MovieController) AdminDeleteMovie(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	if err := ctrl.movieService.DeleteMovie(id); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// ---- TMDB 相关 ----

// AdminSearchTMDB 管理员搜索 TMDB 电影
func (ctrl *MovieController) AdminSearchTMDB(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		response.Error(c, response.CodeParamError)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))

	data, err := ctrl.movieService.SearchFromTMDB(query, page)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeTMDBError, err.Error())
		return
	}

	response.Success(c, data)
}

// AdminImportTMDB 管理员导入 TMDB 电影
type ImportTMDBReq struct {
	TmdbID int `json:"tmdb_id" binding:"required"`
}

func (ctrl *MovieController) AdminImportTMDB(c *gin.Context) {
	var req ImportTMDBReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeParamError)
		return
	}

	movie, err := ctrl.movieService.ImportFromTMDB(req.TmdbID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeTMDBError, err.Error())
		return
	}

	response.Success(c, movie)
}

// AdminSyncPopular 管理员同步热门电影
func (ctrl *MovieController) AdminSyncPopular(c *gin.Context) {
	pages, _ := strconv.Atoi(c.DefaultQuery("pages", "3"))

	count, err := ctrl.movieService.SyncPopularMovies(pages)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeTMDBError, err.Error())
		return
	}

	response.Success(c, gin.H{"imported_count": count})
}

// AdminSyncGenres 管理员同步类型数据
func (ctrl *MovieController) AdminSyncGenres(c *gin.Context) {
	if err := ctrl.movieService.SyncGenresFromTMDB(); err != nil {
		response.ErrorWithMsg(c, response.CodeTMDBError, err.Error())
		return
	}

	response.Success(c, nil)
}
