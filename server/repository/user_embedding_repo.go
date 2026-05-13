package repository

import (
	"encoding/json"
	"movie-app/models"
	"movie-app/pkg/database"

	"gorm.io/gorm"
)

type UserEmbeddingRepository struct{}

func NewUserEmbeddingRepository() *UserEmbeddingRepository {
	return &UserEmbeddingRepository{}
}

func (r *UserEmbeddingRepository) Save(embeddings []models.UserEmbedding) error {
	if len(embeddings) == 0 {
		return nil
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1=1").Delete(&models.UserEmbedding{}).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(embeddings, 500).Error
	})
}

func (r *UserEmbeddingRepository) GetByUserID(userID uint64) (*models.UserEmbedding, error) {
	var emb models.UserEmbedding
	if err := database.DB.Where("user_id = ?", userID).First(&emb).Error; err != nil {
		return nil, err
	}
	return &emb, nil
}

func (r *UserEmbeddingRepository) GetAll() ([]models.UserEmbedding, error) {
	var embeddings []models.UserEmbedding
	if err := database.DB.Find(&embeddings).Error; err != nil {
		return nil, err
	}
	return embeddings, nil
}

func (r *UserEmbeddingRepository) GetUsersWithRatings() ([]uint64, error) {
	var userIDs []uint64
	if err := database.DB.Model(&models.Rating{}).Distinct("user_id").Pluck("user_id", &userIDs).Error; err != nil {
		return nil, err
	}
	return userIDs, nil
}

func (r *UserEmbeddingRepository) GetUserRatings(userID uint64) (map[uint64]models.Rating, error) {
	var ratings []models.Rating
	if err := database.DB.Where("user_id = ?", userID).Find(&ratings).Error; err != nil {
		return nil, err
	}
	result := make(map[uint64]models.Rating)
	for _, r := range ratings {
		result[r.MovieID] = r
	}
	return result, nil
}

func (r *UserEmbeddingRepository) GetUserRatingsInRange(userID uint64, since interface{}) ([]models.Rating, error) {
	var ratings []models.Rating
	if err := database.DB.Where("user_id = ? AND created_at >= ?", userID, since).Find(&ratings).Error; err != nil {
		return nil, err
	}
	return ratings, nil
}

func (r *UserEmbeddingRepository) GetMovieGenres(movieID uint64) ([]uint, error) {
	var genreIDs []uint
	if err := database.DB.Model(&models.MovieGenre{}).Where("movie_id = ?", movieID).Pluck("genre_id", &genreIDs).Error; err != nil {
		return nil, err
	}
	return genreIDs, nil
}

func (r *UserEmbeddingRepository) GetAllGenres() ([]models.Genre, error) {
	var genres []models.Genre
	if err := database.DB.Find(&genres).Error; err != nil {
		return nil, err
	}
	return genres, nil
}

type UserEmbeddingSimilarityRepository struct{}

func NewUserEmbeddingSimilarityRepository() *UserEmbeddingSimilarityRepository {
	return &UserEmbeddingSimilarityRepository{}
}

func (r *UserEmbeddingSimilarityRepository) Save(similarities []models.UserEmbeddingSimilarity) error {
	if len(similarities) == 0 {
		return nil
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1=1").Delete(&models.UserEmbeddingSimilarity{}).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(similarities, 500).Error
	})
}

func (r *UserEmbeddingSimilarityRepository) GetTopK(userID uint64, k int) ([]models.UserEmbeddingSimilarity, error) {
	var similarities []models.UserEmbeddingSimilarity
	if err := database.DB.Where("user_id = ?", userID).
		Order("similarity DESC").
		Limit(k).
		Find(&similarities).Error; err != nil {
		return nil, err
	}
	return similarities, nil
}

func (r *UserEmbeddingSimilarityRepository) GetUserIDsWithEmbeddings() ([]uint64, error) {
	var userIDs []uint64
	if err := database.DB.Model(&models.UserEmbedding{}).Distinct("user_id").Pluck("user_id", &userIDs).Error; err != nil {
		return nil, err
	}
	return userIDs, nil
}

func ParseVector(jsonStr string) ([]float64, error) {
	if jsonStr == "" {
		return nil, nil
	}
	var vec []float64
	if err := json.Unmarshal([]byte(jsonStr), &vec); err != nil {
		return nil, err
	}
	return vec, nil
}

func ParseGenrePrefs(jsonStr string) (map[string]float64, error) {
	if jsonStr == "" {
		return nil, nil
	}
	var prefs map[string]float64
	if err := json.Unmarshal([]byte(jsonStr), &prefs); err != nil {
		return nil, err
	}
	return prefs, nil
}