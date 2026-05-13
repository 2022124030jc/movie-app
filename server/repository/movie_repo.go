package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"

	"gorm.io/gorm"
)

type MovieRepository struct{}

func NewMovieRepository() *MovieRepository {
	return &MovieRepository{}
}

// FindByID 按 ID 查找电影
func (r *MovieRepository) FindByID(id uint64) (*models.Movie, error) {
	var movie models.Movie
	err := database.DB.First(&movie, id).Error
	return &movie, err
}

// FindByTmdbID 按 TMDB ID 查找
func (r *MovieRepository) FindByTmdbID(tmdbID int) (*models.Movie, error) {
	var movie models.Movie
	err := database.DB.Where("tmdb_id = ?", tmdbID).First(&movie).Error
	return &movie, err
}

// Create 创建电影
func (r *MovieRepository) Create(movie *models.Movie) error {
	return database.DB.Create(movie).Error
}

// Update 更新电影
func (r *MovieRepository) Update(movie *models.Movie) error {
	return database.DB.Save(movie).Error
}

// Delete 软删除（设置 status = 0）
func (r *MovieRepository) Delete(id uint64) error {
	return database.DB.Model(&models.Movie{}).Where("id = ?", id).Update("status", 0).Error
}

// ListParams 列表查询参数
type ListParams struct {
	Page     int
	PageSize int
	Keyword  string
	GenreID  uint
	Status   int8
	OrderBy  string
	IsHot    int8
}

// List 分页查询电影列表
func (r *MovieRepository) List(params ListParams) ([]models.Movie, int64, error) {
	var movies []models.Movie
	var total int64

	query := database.DB.Model(&models.Movie{})

	// 状态筛选（默认只查有效的）
	if params.Status > 0 {
		query = query.Where("status = ?", params.Status)
	} else {
		query = query.Where("status = 1")
	}

	// 关键词搜索
	if params.Keyword != "" {
		query = query.Where("title LIKE ? OR original_title LIKE ?",
			"%"+params.Keyword+"%", "%"+params.Keyword+"%")
	}

	// 类型筛选（通过子查询）
	if params.GenreID > 0 {
		query = query.Where("id IN (?)",
			database.DB.Model(&models.MovieGenre{}).
				Select("movie_id").
				Where("genre_id = ?", params.GenreID))
	}

	// 热门筛选
	if params.IsHot > 0 {
		query = query.Where("is_hot = ?", params.IsHot)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 排序 - 优先显示有封面的电影
	orderBy := "CASE WHEN poster_path != '' AND poster_path IS NOT NULL THEN 0 ELSE 1 END, id DESC"
	switch params.OrderBy {
	case "rating":
		orderBy = "local_rating DESC, local_rate_count DESC"
	case "popularity":
		orderBy = "popularity DESC"
	case "newest":
		orderBy = "release_date DESC"
	case "favorite":
		orderBy = "favorite_count DESC"
	}

	// 分页
	page := params.Page
	pageSize := params.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	err := query.Order(orderBy).Offset(offset).Limit(pageSize).Find(&movies).Error
	return movies, total, err
}

// GetGenresByMovieID 获取电影的类型列表
func (r *MovieRepository) GetGenresByMovieID(movieID uint64) ([]models.Genre, error) {
	var genres []models.Genre
	err := database.DB.Table("genres").
		Joins("JOIN movie_genres ON genres.id = movie_genres.genre_id").
		Where("movie_genres.movie_id = ?", movieID).
		Find(&genres).Error
	return genres, err
}

// SetMovieGenres 设置电影类型（先删后增）
func (r *MovieRepository) SetMovieGenres(movieID uint64, genreIDs []uint) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		// 删除旧的
		if err := tx.Where("movie_id = ?", movieID).Delete(&models.MovieGenre{}).Error; err != nil {
			return err
		}
		// 创建新的
		if len(genreIDs) > 0 {
			var movieGenres []models.MovieGenre
			for _, gid := range genreIDs {
				movieGenres = append(movieGenres, models.MovieGenre{
					MovieID: movieID,
					GenreID: gid,
				})
			}
			return tx.Create(&movieGenres).Error
		}
		return nil
	})
}

// GetHotMovies 获取热门电影
func (r *MovieRepository) GetHotMovies(limit int) ([]models.Movie, error) {
	var movies []models.Movie
	err := database.DB.Where("status = 1").
		Order("popularity DESC, vote_average DESC").
		Limit(limit).
		Find(&movies).Error
	return movies, err
}

// UpdateLocalRating 更新本地评分（聚合计算）
func (r *MovieRepository) UpdateLocalRating(movieID uint64) error {
	var result struct {
		AvgScore float64
		Count    int
	}
	err := database.DB.Model(&models.Rating{}).
		Select("COALESCE(AVG(score),0) as avg_score, COUNT(*) as count").
		Where("movie_id = ?", movieID).
		Scan(&result).Error
	if err != nil {
		return err
	}

	return database.DB.Model(&models.Movie{}).Where("id = ?", movieID).
		Updates(map[string]interface{}{
			"local_rating":     result.AvgScore,
			"local_rate_count": result.Count,
		}).Error
}

// UpdateFavoriteCount 更新收藏数
func (r *MovieRepository) UpdateFavoriteCount(movieID uint64) error {
	var count int64
	err := database.DB.Model(&models.Favorite{}).Where("movie_id = ?", movieID).Count(&count).Error
	if err != nil {
		return err
	}
	return database.DB.Model(&models.Movie{}).Where("id = ?", movieID).
		Update("favorite_count", count).Error
}

// UpdateCommentCount 更新评论数
func (r *MovieRepository) UpdateCommentCount(movieID uint64) error {
	var count int64
	err := database.DB.Model(&models.Comment{}).
		Where("movie_id = ? AND status = 1", movieID).Count(&count).Error
	if err != nil {
		return err
	}
	return database.DB.Model(&models.Movie{}).Where("id = ?", movieID).
		Update("comment_count", count).Error
}

// Count 统计电影总数
func (r *MovieRepository) Count() (int64, error) {
	var count int64
	err := database.DB.Model(&models.Movie{}).Where("status = 1").Count(&count).Error
	return count, err
}

// FindByIDs 按 ID 列表查找
func (r *MovieRepository) FindByIDs(ids []uint64) ([]models.Movie, error) {
	var movies []models.Movie
	err := database.DB.Where("id IN ? AND status = 1", ids).Find(&movies).Error
	return movies, err
}

// FindByGenreIDs 按类型 ID 列表查找电影（随机顺序）
func (r *MovieRepository) FindByGenreIDs(genreIDs []uint, limit int) ([]models.Movie, error) {
	var movies []models.Movie
	err := database.DB.Table("movies").
		Joins("INNER JOIN movie_genres ON movies.id = movie_genres.movie_id").
		Where("movie_genres.genre_id IN ? AND movies.status = 1", genreIDs).
		Group("movies.id").
		Order("RAND()").
		Limit(limit).
		Find(&movies).Error
	return movies, err
}
