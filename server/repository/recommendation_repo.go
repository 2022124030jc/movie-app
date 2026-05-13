package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"

	"gorm.io/gorm"
)

type RecommendationRepository struct{}

func NewRecommendationRepository() *RecommendationRepository {
	return &RecommendationRepository{}
}

// SaveUserSimilarities 批量保存用户相似度
func (r *RecommendationRepository) SaveUserSimilarities(similarities []models.UserSimilarity) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		// 清空旧数据
		if err := tx.Where("1=1").Delete(&models.UserSimilarity{}).Error; err != nil {
			return err
		}
		// 批量插入新数据
		if len(similarities) > 0 {
			if err := tx.CreateInBatches(similarities, 500).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetTopSimilarUsers 获取与指定用户最相似的N个用户
func (r *RecommendationRepository) GetTopSimilarUsers(userID uint64, limit int) ([]models.UserSimilarity, error) {
	var similarities []models.UserSimilarity
	err := database.DB.Where("user_id = ?", userID).
		Order("similarity DESC").
		Limit(limit).
		Find(&similarities).Error
	return similarities, err
}

// SaveRecommendations 批量保存推荐结果
func (r *RecommendationRepository) SaveRecommendations(recommendations []models.Recommendation) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if len(recommendations) == 0 {
			return nil
		}
		// 删除该用户的旧推荐
		userID := recommendations[0].UserID
		if err := tx.Where("user_id = ?", userID).Delete(&models.Recommendation{}).Error; err != nil {
			return err
		}
		// 批量插入新推荐
		if err := tx.CreateInBatches(recommendations, 100).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetUserRecommendations 获取用户的推荐列表
func (r *RecommendationRepository) GetUserRecommendations(userID uint64, limit int) ([]models.Recommendation, error) {
	var recommendations []models.Recommendation
	err := database.DB.Where("user_id = ?", userID).
		Order("score DESC").
		Limit(limit).
		Find(&recommendations).Error
	return recommendations, err
}

// DeleteUserRecommendations 删除用户的推荐记录
func (r *RecommendationRepository) DeleteUserRecommendations(userID uint64) error {
	return database.DB.Where("user_id = ?", userID).Delete(&models.Recommendation{}).Error
}
