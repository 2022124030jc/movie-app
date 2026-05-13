package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"
)

type FavoriteRepository struct{}

func NewFavoriteRepository() *FavoriteRepository {
	return &FavoriteRepository{}
}

// FindByID 按 ID 查找收藏
func (r *FavoriteRepository) FindByID(id uint64) (*models.Favorite, error) {
	var fav models.Favorite
	err := database.DB.First(&fav, id).Error
	return &fav, err
}

// FindByUserAndMovie 查找用户对某电影的收藏
func (r *FavoriteRepository) FindByUserAndMovie(userID, movieID uint64) (*models.Favorite, error) {
	var fav models.Favorite
	err := database.DB.Where("user_id = ? AND movie_id = ?", userID, movieID).First(&fav).Error
	return &fav, err
}

// Create 创建收藏
func (r *FavoriteRepository) Create(fav *models.Favorite) error {
	return database.DB.Create(fav).Error
}

// Delete 删除收藏
func (r *FavoriteRepository) Delete(id uint64) error {
	return database.DB.Delete(&models.Favorite{}, id).Error
}

// DeleteByUserAndMovie 按用户和电影删除收藏
func (r *FavoriteRepository) DeleteByUserAndMovie(userID, movieID uint64) error {
	return database.DB.Where("user_id = ? AND movie_id = ?", userID, movieID).Delete(&models.Favorite{}).Error
}

// ListByUser 获取用户的收藏列表（分页）
func (r *FavoriteRepository) ListByUser(userID uint64, page, pageSize int) ([]models.Favorite, int64, error) {
	var favorites []models.Favorite
	var total int64

	query := database.DB.Model(&models.Favorite{}).Where("user_id = ?", userID)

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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&favorites).Error
	return favorites, total, err
}

// IsFavorited 检查用户是否收藏了某电影
func (r *FavoriteRepository) IsFavorited(userID, movieID uint64) (bool, error) {
	var count int64
	err := database.DB.Model(&models.Favorite{}).
		Where("user_id = ? AND movie_id = ?", userID, movieID).
		Count(&count).Error
	return count > 0, err
}

// GetUserFavoriteMovieIDs 获取用户收藏的所有电影 ID
func (r *FavoriteRepository) GetUserFavoriteMovieIDs(userID uint64) ([]uint64, error) {
	var ids []uint64
	err := database.DB.Model(&models.Favorite{}).
		Where("user_id = ?", userID).
		Pluck("movie_id", &ids).Error
	return ids, err
}

// CountByMovie 统计电影的收藏数
func (r *FavoriteRepository) CountByMovie(movieID uint64) (int64, error) {
	var count int64
	err := database.DB.Model(&models.Favorite{}).Where("movie_id = ?", movieID).Count(&count).Error
	return count, err
}

// BatchCheckFavorited 批量检查用户是否收藏了多部电影
func (r *FavoriteRepository) BatchCheckFavorited(userID uint64, movieIDs []uint64) (map[uint64]bool, error) {
	var favorites []models.Favorite
	err := database.DB.Where("user_id = ? AND movie_id IN ?", userID, movieIDs).Find(&favorites).Error
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]bool)
	for _, fav := range favorites {
		result[fav.MovieID] = true
	}
	return result, nil
}
