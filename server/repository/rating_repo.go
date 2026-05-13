package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"

	"gorm.io/gorm"
)

type RatingRepository struct{}

func NewRatingRepository() *RatingRepository {
	return &RatingRepository{}
}

// FindByID 按 ID 查找评分
func (r *RatingRepository) FindByID(id uint64) (*models.Rating, error) {
	var rating models.Rating
	err := database.DB.First(&rating, id).Error
	return &rating, err
}

// FindByUserAndMovie 查找用户对某电影的评分
func (r *RatingRepository) FindByUserAndMovie(userID, movieID uint64) (*models.Rating, error) {
	var rating models.Rating
	err := database.DB.Where("user_id = ? AND movie_id = ?", userID, movieID).First(&rating).Error
	return &rating, err
}

// Create 创建评分
func (r *RatingRepository) Create(rating *models.Rating) error {
	return database.DB.Create(rating).Error
}

// Update 更新评分
func (r *RatingRepository) Update(rating *models.Rating) error {
	return database.DB.Save(rating).Error
}

// Delete 删除评分
func (r *RatingRepository) Delete(id uint64) error {
	return database.DB.Delete(&models.Rating{}, id).Error
}

// ListByMovie 获取电影的评分列表（分页）
func (r *RatingRepository) ListByMovie(movieID uint64, page, pageSize int) ([]models.Rating, int64, error) {
	var ratings []models.Rating
	var total int64

	query := database.DB.Model(&models.Rating{}).Where("movie_id = ?", movieID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&ratings).Error
	return ratings, total, err
}

// ListByUser 获取用户的评分列表（分页）
func (r *RatingRepository) ListByUser(userID uint64, page, pageSize int) ([]models.Rating, int64, error) {
	var ratings []models.Rating
	var total int64

	query := database.DB.Model(&models.Rating{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&ratings).Error
	return ratings, total, err
}

// GetUserRatingForMovies 批量获取用户对多部电影的评分
func (r *RatingRepository) GetUserRatingForMovies(userID uint64, movieIDs []uint64) ([]models.Rating, error) {
	var ratings []models.Rating
	err := database.DB.Where("user_id = ? AND movie_id IN ?", userID, movieIDs).Find(&ratings).Error
	return ratings, err
}

// GetMovieAvgScore 获取电影的平均评分和评分人数
func (r *RatingRepository) GetMovieAvgScore(movieID uint64) (float64, int64, error) {
	var result struct {
		AvgScore float64
		Count    int64
	}
	err := database.DB.Model(&models.Rating{}).
		Select("COALESCE(AVG(score),0) as avg_score, COUNT(*) as count").
		Where("movie_id = ?", movieID).
		Scan(&result).Error
	return result.AvgScore, result.Count, err
}

// GetRatingMatrix 获取评分矩阵（用于推荐算法）
// 返回 map[userID]map[movieID]score
func (r *RatingRepository) GetRatingMatrix() (map[uint64]map[uint64]float64, error) {
	var ratings []models.Rating
	err := database.DB.Find(&ratings).Error
	if err != nil {
		return nil, err
	}

	matrix := make(map[uint64]map[uint64]float64)
	for _, r := range ratings {
		if matrix[r.UserID] == nil {
			matrix[r.UserID] = make(map[uint64]float64)
		}
		matrix[r.UserID][r.MovieID] = r.Score
	}
	return matrix, nil
}

// CountByMovie 统计电影的评分数
func (r *RatingRepository) CountByMovie(movieID uint64) (int64, error) {
	var count int64
	err := database.DB.Model(&models.Rating{}).Where("movie_id = ?", movieID).Count(&count).Error
	return count, err
}

// Upsert 创建或更新评分（事务）
func (r *RatingRepository) Upsert(userID, movieID uint64, score float64) (*models.Rating, error) {
	var rating models.Rating
	err := database.DB.Where("user_id = ? AND movie_id = ?", userID, movieID).First(&rating).Error

	if err == nil {
		// 已存在，更新评分
		rating.Score = score
		if err := database.DB.Save(&rating).Error; err != nil {
			return nil, err
		}
		return &rating, nil
	}

	if err == gorm.ErrRecordNotFound {
		// 不存在，创建新评分
		rating = models.Rating{
			UserID:  userID,
			MovieID: movieID,
			Score:   score,
		}
		if err := database.DB.Create(&rating).Error; err != nil {
			return nil, err
		}
		return &rating, nil
	}

	return nil, err
}
