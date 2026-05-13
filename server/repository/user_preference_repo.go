package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"
)

type UserPreferenceRepository struct{}

func NewUserPreferenceRepository() *UserPreferenceRepository {
	return &UserPreferenceRepository{}
}

func (r *UserPreferenceRepository) FindByUserID(userID uint64) ([]models.UserPreference, error) {
	var prefs []models.UserPreference
	err := database.DB.Where("user_id = ?", userID).Find(&prefs).Error
	return prefs, err
}

func (r *UserPreferenceRepository) DeleteByUserID(userID uint64) error {
	return database.DB.Where("user_id = ?", userID).Delete(&models.UserPreference{}).Error
}

func (r *UserPreferenceRepository) BatchCreate(prefs []models.UserPreference) error {
	return database.DB.Create(&prefs).Error
}

func (r *UserPreferenceRepository) GetGenresByUserID(userID uint64) ([]models.Genre, error) {
	var genres []models.Genre
	err := database.DB.Table("genres").
		Joins("INNER JOIN user_preferences ON genres.id = user_preferences.genre_id").
		Where("user_preferences.user_id = ?", userID).
		Order("genres.sort_order ASC").
		Find(&genres).Error
	return genres, err
}
