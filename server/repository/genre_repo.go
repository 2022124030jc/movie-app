package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"
)

type GenreRepository struct{}

func NewGenreRepository() *GenreRepository {
	return &GenreRepository{}
}

// FindAll 获取所有类型（按 sort_order 排序）
func (r *GenreRepository) FindAll() ([]models.Genre, error) {
	var genres []models.Genre
	err := database.DB.Order("sort_order ASC, id ASC").Find(&genres).Error
	return genres, err
}

// FindByID 按 ID 查找
func (r *GenreRepository) FindByID(id uint) (*models.Genre, error) {
	var genre models.Genre
	err := database.DB.First(&genre, id).Error
	return &genre, err
}

// FindByTmdbID 按 TMDB ID 查找
func (r *GenreRepository) FindByTmdbID(tmdbID int) (*models.Genre, error) {
	var genre models.Genre
	err := database.DB.Where("tmdb_id = ?", tmdbID).First(&genre).Error
	return &genre, err
}

// FindByName 按名称查找
func (r *GenreRepository) FindByName(name string) (*models.Genre, error) {
	var genre models.Genre
	err := database.DB.Where("name = ?", name).First(&genre).Error
	return &genre, err
}

// Create 创建类型
func (r *GenreRepository) Create(genre *models.Genre) error {
	return database.DB.Create(genre).Error
}

// Update 更新类型
func (r *GenreRepository) Update(genre *models.Genre) error {
	return database.DB.Save(genre).Error
}

// BatchCreate 批量创建
func (r *GenreRepository) BatchCreate(genres []models.Genre) error {
	return database.DB.CreateInBatches(genres, 100).Error
}

// FindByIDs 按 ID 列表查找
func (r *GenreRepository) FindByIDs(ids []uint) ([]models.Genre, error) {
	var genres []models.Genre
	err := database.DB.Where("id IN ?", ids).Find(&genres).Error
	return genres, err
}

// Count 统计类型总数
func (r *GenreRepository) Count() (int64, error) {
	var count int64
	err := database.DB.Model(&models.Genre{}).Count(&count).Error
	return count, err
}
