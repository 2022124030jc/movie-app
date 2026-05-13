package service

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/logger"
	"movie-app/repository"
)

type UserEmbeddingService struct {
	embRepo      *repository.UserEmbeddingRepository
	embSimRepo   *repository.UserEmbeddingSimilarityRepository
	ratingRepo  *repository.RatingRepository
	movieRepo   *repository.MovieRepository
	raterRepo   *repository.RatingRepository
	genreRepo  *repository.GenreRepository
}

func NewUserEmbeddingService() *UserEmbeddingService {
	return &UserEmbeddingService{
		embRepo:    repository.NewUserEmbeddingRepository(),
		embSimRepo: repository.NewUserEmbeddingSimilarityRepository(),
		ratingRepo: repository.NewRatingRepository(),
		movieRepo: repository.NewMovieRepository(),
		raterRepo: repository.NewRatingRepository(),
		genreRepo: repository.NewGenreRepository(),
	}
}

// BuildAllEmbeddings 为所有有评分的用户构建画像向量
func (s *UserEmbeddingService) BuildAllEmbeddings() error {
	logger.Sugar.Info("开始为所有用户构建画像向量...")
	start := time.Now()

	userIDs, err := s.embRepo.GetUsersWithRatings()
	if err != nil {
		return fmt.Errorf("获取评分用户列表失败: %w", err)
	}

	if len(userIDs) == 0 {
		logger.Sugar.Info("没有评分用户，跳过向量构建")
		return nil
	}

	genres, err := s.embRepo.GetAllGenres()
	if err != nil {
		return fmt.Errorf("获取类型列表失败: %w", err)
	}

	cfg := config.Cfg.Recommendation.Embedding
	recentThreshold := time.Now().AddDate(0, 0, -cfg.RecentDays)

	var embeddings []models.UserEmbedding
	now := time.Now()

	for _, userID := range userIDs {
		emb, err := s.buildUserEmbedding(userID, genres, recentThreshold, now)
		if err != nil {
			logger.Sugar.Warnf("构建用户 %d 向量失败: %v", userID, err)
			continue
		}
		embeddings = append(embeddings, *emb)
	}

	if err := s.embRepo.Save(embeddings); err != nil {
		return fmt.Errorf("保存用户向量失败: %w", err)
	}

	logger.Sugar.Infof("用户向量构建完成, 共 %d 个, 耗时 %v", len(embeddings), time.Since(start))
	return nil
}

func (s *UserEmbeddingService) buildUserEmbedding(userID uint64, genres []models.Genre, recentThreshold time.Time, now time.Time) (*models.UserEmbedding, error) {
	allRatings, err := s.embRepo.GetUserRatings(userID)
	if err != nil {
		return nil, err
	}

	recentRatings, err := s.embRepo.GetUserRatingsInRange(userID, recentThreshold)
	if err != nil {
		return nil, err
	}

	if len(allRatings) == 0 {
		return nil, fmt.Errorf("用户无评分")
	}

	genreCount := len(genres)
	longTermPrefs := make([]float64, genreCount)
	recentPrefs := make([]float64, genreCount)

	for _, r := range allRatings {
		genreIDs, err := s.embRepo.GetMovieGenres(r.MovieID)
		if err != nil {
			continue
		}
		weight := r.Score - 3.0
		if weight < 0 {
			weight = 0
		}
		for _, gid := range genreIDs {
			if gid <= uint(len(longTermPrefs)) {
				longTermPrefs[gid-1] += weight
			}
		}
	}

	for _, r := range recentRatings {
		genreIDs, err := s.embRepo.GetMovieGenres(r.MovieID)
		if err != nil {
			continue
		}
		weight := r.Score - 3.0
		if weight < 0 {
			weight = 0
		}
		for _, gid := range genreIDs {
			if gid <= uint(len(recentPrefs)) {
				recentPrefs[gid-1] += weight
			}
		}
	}

	cfg := config.Cfg.Recommendation.Embedding
	longTermPrefs = normalizeVector(longTermPrefs)
	recentPrefs = normalizeVector(recentPrefs)

	timeFused := make([]float64, len(longTermPrefs))
	for i := range longTermPrefs {
		timeFused[i] = cfg.LongTermWeight*longTermPrefs[i] + cfg.RecentWeight*recentPrefs[i]
	}

	vector := make([]float64, 0, cfg.Dimension)

	padding := genreCount
	if padding > 20 {
		padding = 20
	}
	timeFused = truncateVector(timeFused, padding)
	vector = append(vector, timeFused...)

	recentPrefs = truncateVector(recentPrefs, 20)
	vector = append(vector, recentPrefs...)

	var sumScore float64
	var sumSq float64
	var activeDays int
	ratedDates := make(map[string]bool)
	for _, r := range allRatings {
		sumScore += r.Score
		sumSq += r.Score * r.Score
		ratedDates[r.CreatedAt.Format("2006-01-02")] = true
	}
	activeDays = len(ratedDates)
	avgScore := sumScore / float64(len(allRatings))
	if len(allRatings) > 1 {
		variance := sumSq/float64(len(allRatings)) - avgScore*avgScore
		if variance > 0 {
			sumSq = math.Sqrt(variance)
		} else {
			sumSq = 0
		}
	} else {
		sumSq = 0
	}

	vector = append(vector, avgScore/5.0)
	vector = append(vector, math.Min(float64(len(allRatings))/50.0, 1.0))
	vector = append(vector, sumSq)
	vector = append(vector, math.Min(float64(activeDays)/30.0, 1.0))

	vector = normalizeVector(vector)

	genrePrefs := make(map[string]float64)
	for i, g := range genres {
		if i < len(timeFused) {
			genrePrefs[g.Name] = timeFused[i]
		}
	}

	vectorJSON, _ := json.Marshal(vector)
	longTermJSON, _ := json.Marshal(longTermPrefs)
	recentJSON, _ := json.Marshal(recentPrefs)
	genrePrefsJSON, _ := json.Marshal(genrePrefs)

	return &models.UserEmbedding{
		UserID:        userID,
		Vector:        string(vectorJSON),
		GenrePrefs:    string(genrePrefsJSON),
		LongTermPrefs: string(longTermJSON),
		RecentPrefs:   string(recentJSON),
		AvgRating:     avgScore,
		RatingCount:   len(allRatings),
		RatingStd:     sumSq,
		ActiveDays:    activeDays,
		ComputedAt:    now,
	}, nil
}

func normalizeVector(vec []float64) []float64 {
	var sumSq float64
	for _, v := range vec {
		sumSq += v * v
	}
	if sumSq == 0 {
		return vec
	}
	norm := math.Sqrt(sumSq)
	for i := range vec {
		vec[i] /= norm
	}
	return vec
}

func truncateVector(vec []float64, maxLen int) []float64 {
	if len(vec) <= maxLen {
		result := make([]float64, maxLen)
		copy(result, vec)
		return result
	}
	result := make([]float64, maxLen)
	for i := 0; i < maxLen && i < len(vec); i++ {
		result[i] = vec[i]
	}
	return result
}

// ComputeAllSimilarities 计算所有用户向量间的相似度
func (s *UserEmbeddingService) ComputeAllSimilarities() error {
	logger.Sugar.Info("开始计算用户向量相似度...")
	start := time.Now()

	embeddings, err := s.embRepo.GetAll()
	if err != nil {
		return fmt.Errorf("获取用户向量失败: %w", err)
	}

	if len(embeddings) < 2 {
		logger.Sugar.Info("向量用户不足2人，跳过相似度计算")
		return nil
	}

	embMap := make(map[uint64][]float64)
	for _, e := range embeddings {
		vec, err := repository.ParseVector(e.Vector)
		if err != nil || vec == nil {
			continue
		}
		embMap[e.UserID] = vec
	}

	cfg := config.Cfg.Recommendation.Embedding
	var allSims []models.UserEmbeddingSimilarity
	now := time.Now()

	userIDs := make([]uint64, 0, len(embMap))
	for uid := range embMap {
		userIDs = append(userIDs, uid)
	}

	perm := rand.Perm(len(userIDs))
	batchSize := 100
	for i := 0; i < len(perm); i += batchSize {
		end := i + batchSize
		if end > len(perm) {
			end = len(perm)
		}
		for _, idx := range perm[i:end] {
			userID := userIDs[idx]
			vecA := embMap[userID]

			for j := idx + 1; j < len(userIDs); j++ {
				userIDB := userIDs[j]
				vecB := embMap[userIDB]

				sim := cosineSimilarityVector(vecA, vecB)
				if sim < cfg.SimilarityThreshold {
					continue
				}

				commonGenres := countCommonGenres(embMap[userID], embMap[userIDB], 0.1)
				allSims = append(allSims, models.UserEmbeddingSimilarity{
					UserID:         userID,
					SimilarUserID:  userIDB,
					Similarity:    sim,
					CommonGenres:  commonGenres,
					ComputedAt:    now,
				})
			}
		}
	}

	if err := s.embSimRepo.Save(allSims); err != nil {
		return fmt.Errorf("保存相似度失败: %w", err)
	}

	logger.Sugar.Infof("用户向量相似度计算完成, 共 %d 对, 耗时 %v", len(allSims), time.Since(start))
	return nil
}

func cosineSimilarityVector(vecA, vecB []float64) float64 {
	if len(vecA) != len(vecB) || len(vecA) == 0 {
		return 0
	}

	var dot, normA, normB float64
	for i := range vecA {
		dot += vecA[i] * vecB[i]
		normA += vecA[i] * vecA[i]
		normB += vecB[i] * vecB[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func countCommonGenres(vecA, vecB []float64, threshold float64) int {
	count := 0
	for i := range vecA {
		if vecA[i] > threshold && vecB[i] > threshold {
			count++
		}
	}
	return count
}

// GetTopSimilarUsers 获取TopK相似用户
func (s *UserEmbeddingService) GetTopSimilarUsers(userID uint64, k int) ([]models.UserEmbeddingSimilarity, error) {
	return s.embSimRepo.GetTopK(userID, k)
}

// InitEmbeddingForNewUser 为新用户初始化画像向量
func (s *UserEmbeddingService) InitEmbeddingForNewUser(userID uint64, genreWeights map[string]float64) error {
	cfg := config.Cfg.Recommendation.Embedding

	genres, err := s.genreRepo.FindAll()
	if err != nil {
		return err
	}

	genreIdx := make(map[string]int)
	for i, g := range genres {
		genreIdx[g.Name] = i
	}

	vec := make([]float64, cfg.Dimension)
	for genre, weight := range genreWeights {
		if idx, ok := genreIdx[genre]; ok && idx < 20 {
			vec[idx] = weight
		}
	}

	vec = normalizeVector(vec)

	vectorJSON, _ := json.Marshal(vec)
	genrePrefsJSON, _ := json.Marshal(genreWeights)

	emb := &models.UserEmbedding{
		UserID:        userID,
		Vector:        string(vectorJSON),
		GenrePrefs:    string(genrePrefsJSON),
		LongTermPrefs: string(vectorJSON),
		RecentPrefs:   "[]",
		AvgRating:     0,
		RatingCount:  0,
		RatingStd:     0,
		ActiveDays:    0,
		ComputedAt:   time.Now(),
	}

	return s.embRepo.Save([]models.UserEmbedding{*emb})
}