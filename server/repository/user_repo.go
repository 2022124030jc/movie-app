package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) FindByOpenID(openID string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("open_id = ?", openID).First(&user).Error
	return &user, err
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *UserRepository) FindByID(id uint64) (*models.User, error) {
	var user models.User
	err := database.DB.First(&user, id).Error
	return &user, err
}

func (r *UserRepository) ExistsByUsername(username string) (bool, error) {
	var count int64
	err := database.DB.Model(&models.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

func (r *UserRepository) Create(user *models.User) error {
	return database.DB.Create(user).Error
}

func (r *UserRepository) Update(user *models.User) error {
	return database.DB.Save(user).Error
}

func (r *UserRepository) GetStats(userID uint64) (ratingCount, favoriteCount, commentCount int64, err error) {
	err = database.DB.Model(&models.Rating{}).Where("user_id = ?", userID).Count(&ratingCount).Error
	if err != nil {
		return
	}
	err = database.DB.Model(&models.Favorite{}).Where("user_id = ?", userID).Count(&favoriteCount).Error
	if err != nil {
		return
	}
	err = database.DB.Model(&models.Comment{}).Where("user_id = ? AND status = 1", userID).Count(&commentCount).Error
	return
}
