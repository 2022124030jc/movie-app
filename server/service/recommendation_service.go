package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/logger"
	"movie-app/repository"
)

type RecommendationService struct {
	recRepo      *repository.RecommendationRepository
	ratingRepo   *repository.RatingRepository
	movieRepo    *repository.MovieRepository
	userPrefRepo *repository.UserPreferenceRepository
}

func NewRecommendationService() *RecommendationService {
	return &RecommendationService{
		recRepo:      repository.NewRecommendationRepository(),
		ratingRepo:   repository.NewRatingRepository(),
		movieRepo:    repository.NewMovieRepository(),
		userPrefRepo: repository.NewUserPreferenceRepository(),
	}
}

// ==================== 余弦相似度计算 ====================

// cosineSimilarity 计算两个用户之间的余弦相似度
func cosineSimilarity(ratingsA, ratingsB map[uint64]float64) (float64, int) {
	var dotProduct, normA, normB float64
	commonCount := 0

	for movieID, scoreA := range ratingsA {
		if scoreB, ok := ratingsB[movieID]; ok {
			dotProduct += scoreA * scoreB
			commonCount++
		}
	}

	if commonCount == 0 {
		return 0, 0
	}

	// 只计算共同电影上的范数
	for movieID, scoreA := range ratingsA {
		if _, ok := ratingsB[movieID]; ok {
			normA += scoreA * scoreA
		}
	}
	for movieID, scoreB := range ratingsB {
		if _, ok := ratingsA[movieID]; ok {
			normB += scoreB * scoreB
		}
	}

	if normA == 0 || normB == 0 {
		return 0, commonCount
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)), commonCount
}

// ==================== 相似度矩阵计算 ====================

// ComputeAllSimilarities 计算所有用户间的相似度
func (s *RecommendationService) ComputeAllSimilarities() error {
	logger.Sugar.Info("开始计算用户相似度矩阵...")
	start := time.Now()

	// 获取评分矩阵
	matrix, err := s.ratingRepo.GetRatingMatrix()
	if err != nil {
		return fmt.Errorf("获取评分矩阵失败: %w", err)
	}

	if len(matrix) < 2 {
		logger.Sugar.Info("评分用户不足2人，跳过相似度计算")
		return nil
	}

	cfg := config.Cfg.Recommendation
	userIDs := make([]uint64, 0, len(matrix))
	for uid := range matrix {
		userIDs = append(userIDs, uid)
	}

	var similarities []models.UserSimilarity
	now := time.Now()

	// 计算每对用户之间的相似度
	for i := 0; i < len(userIDs); i++ {
		for j := i + 1; j < len(userIDs); j++ {
			userA := userIDs[i]
			userB := userIDs[j]

			sim, commonCount := cosineSimilarity(matrix[userA], matrix[userB])

			// 过滤：共同评分数不足 或 相似度低于阈值
			if commonCount < cfg.MinCommonRatings || sim < cfg.SimilarityThreshold {
				continue
			}

			// 双向存储
			similarities = append(similarities,
				models.UserSimilarity{
					UserID:        userA,
					SimilarUserID: userB,
					Similarity:    sim,
					CommonCount:   commonCount,
					ComputedAt:    now,
				},
				models.UserSimilarity{
					UserID:        userB,
					SimilarUserID: userA,
					Similarity:    sim,
					CommonCount:   commonCount,
					ComputedAt:    now,
				},
			)
		}
	}

	// 保存相似度结果
	if err := s.recRepo.SaveUserSimilarities(similarities); err != nil {
		return fmt.Errorf("保存相似度矩阵失败: %w", err)
	}

	logger.Sugar.Infof("相似度计算完成，共 %d 条记录，耗时 %v", len(similarities), time.Since(start))
	return nil
}

// ==================== 推荐生成 ====================

type scoredMovie struct {
	MovieID uint64
	Score   float64
	Source  string
	Reason  string
}

// GenerateRecommendations 为指定用户生成推荐
func (s *RecommendationService) GenerateRecommendations(userID uint64) error {
	cfg := config.Cfg.Recommendation

	// 获取用户已评分的电影
	userRatings, err := s.getUserRatings(userID)
	if err != nil {
		return err
	}

	ratedMovieIDs := make(map[uint64]bool)
	for mid := range userRatings {
		ratedMovieIDs[mid] = true
	}

	var allCandidates []scoredMovie

	// 判断冷启动
	if len(userRatings) < cfg.ColdStartThreshold {
		// 冷启动：基于用户偏好类型推荐
		candidates, err := s.coldStartRecommend(userID, ratedMovieIDs)
		if err != nil {
			logger.Sugar.Warnf("冷启动推荐失败: %v", err)
		} else {
			allCandidates = append(allCandidates, candidates...)
		}
	} else if len(userRatings) < cfg.HybridThreshold {
		// 混合推荐（偏好 + 热门）
		cfCandidates, _ := s.cfRecommend(userID, ratedMovieIDs)
		hotCandidates, _ := s.hotRecommend(ratedMovieIDs)
		coldCandidates, _ := s.coldStartRecommend(userID, ratedMovieIDs)

		allCandidates = append(allCandidates, cfCandidates...)
		allCandidates = append(allCandidates, hotCandidates...)
		allCandidates = append(allCandidates, coldCandidates...)
	} else {
		// 完整混合推荐：协同过滤(40%) + 热门(40%) + 冷门发现(20%)
		cfCandidates, _ := s.cfRecommend(userID, ratedMovieIDs)
		hotCandidates, _ := s.hotRecommend(ratedMovieIDs)
		nicheCandidates, _ := s.nicheDiscover(ratedMovieIDs)

		allCandidates = append(allCandidates, cfCandidates...)
		allCandidates = append(allCandidates, hotCandidates...)
		allCandidates = append(allCandidates, nicheCandidates...)
	}

	// 去重并合并分数
	merged := s.mergeAndDeduplicate(allCandidates)

	// 排序并截断
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Score > merged[j].Score
	})
	if len(merged) > cfg.MaxRecommendations {
		merged = merged[:cfg.MaxRecommendations]
	}

	// 转换为模型并保存
	now := time.Now()
	var recommendations []models.Recommendation
	for _, m := range merged {
		recommendations = append(recommendations, models.Recommendation{
			UserID:     userID,
			MovieID:    m.MovieID,
			Score:      m.Score,
			Source:     m.Source,
			Reason:     m.Reason,
			ComputedAt: now,
		})
	}

	if err := s.recRepo.SaveRecommendations(recommendations); err != nil {
		return fmt.Errorf("保存推荐结果失败: %w", err)
	}

	// 清除 Redis 缓存
	cacheKey := fmt.Sprintf("rec:user:%d", userID)
	database.RDB.Del(context.Background(), cacheKey)

	return nil
}

// cfRecommend 协同过滤推荐
func (s *RecommendationService) cfRecommend(userID uint64, ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
	cfg := config.Cfg.Recommendation

	// 获取相似用户
	similarUsers, err := s.recRepo.GetTopSimilarUsers(userID, cfg.TopKNeighbors)
	if err != nil {
		return nil, err
	}

	if len(similarUsers) == 0 {
		return nil, nil
	}

	// 获取评分矩阵
	matrix, err := s.ratingRepo.GetRatingMatrix()
	if err != nil {
		return nil, err
	}

	// 加权评分汇总
	movieScores := make(map[uint64]float64)
	movieWeights := make(map[uint64]float64)

	for _, su := range similarUsers {
		neighborRatings, ok := matrix[su.SimilarUserID]
		if !ok {
			continue
		}
		for movieID, score := range neighborRatings {
			if ratedMovieIDs[movieID] {
				continue // 跳过已评分的
			}
			movieScores[movieID] += su.Similarity * score
			movieWeights[movieID] += su.Similarity
		}
	}

	var candidates []scoredMovie
	for movieID, totalScore := range movieScores {
		if movieWeights[movieID] == 0 {
			continue
		}
		predictedScore := totalScore / movieWeights[movieID]
		candidates = append(candidates, scoredMovie{
			MovieID: movieID,
			Score:   predictedScore * cfg.CFRatio,
			Source:  "cf",
			Reason:  "基于相似用户的推荐",
		})
	}

	return candidates, nil
}

// hotRecommend 热门推荐
func (s *RecommendationService) hotRecommend(ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
	cfg := config.Cfg.Recommendation
	hotMovies, err := s.movieRepo.GetHotMovies(50)
	if err != nil {
		return nil, err
	}

	var candidates []scoredMovie
	for i, m := range hotMovies {
		if ratedMovieIDs[m.ID] {
			continue
		}
		// 热门分按排名衰减
		score := (1.0 - float64(i)*0.015) * cfg.HotRatio
		if score < 0.1 {
			score = 0.1
		}
		candidates = append(candidates, scoredMovie{
			MovieID: m.ID,
			Score:   score * (m.LocalRating / 5.0), // 结合评分
			Source:  "hot",
			Reason:  "热门推荐",
		})
	}
	return candidates, nil
}

// coldStartRecommend 冷启动推荐（基于偏好类型）
func (s *RecommendationService) coldStartRecommend(userID uint64, ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
	// 获取用户偏好类型
	genres, err := s.userPrefRepo.GetGenresByUserID(userID)
	if err != nil || len(genres) == 0 {
		// 无偏好时走热门推荐
		return s.hotRecommend(ratedMovieIDs)
	}

	var allCandidates []scoredMovie
	for _, genre := range genres {
		movies, _, err := s.movieRepo.List(repository.ListParams{
			Page:     1,
			PageSize: 20,
			GenreID:  uint(genre.ID),
			Status:   1,
			OrderBy:  "rating",
		})
		if err != nil {
			continue
		}
		for _, m := range movies {
			if ratedMovieIDs[m.ID] {
				continue
			}
			allCandidates = append(allCandidates, scoredMovie{
				MovieID: m.ID,
				Score:   m.LocalRating / 5.0 * 0.8,
				Source:  "content",
				Reason:  fmt.Sprintf("因为你喜欢%s类电影", genre.Name),
			})
		}
	}

	// 随机打散避免偏好类型靠前的电影始终排在前面
	rand.Shuffle(len(allCandidates), func(i, j int) {
		allCandidates[i], allCandidates[j] = allCandidates[j], allCandidates[i]
	})

	return allCandidates, nil
}

// nicheDiscover 冷门发现
func (s *RecommendationService) nicheDiscover(ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
	cfg := config.Cfg.Recommendation

	// 查找高评分但评分人数少的电影
	var movies []models.Movie
	err := database.DB.Where("status = 1 AND local_rating >= ? AND local_rate_count > 0 AND local_rate_count <= ?",
		cfg.NicheMinRating, cfg.NicheMaxRateCount).
		Order("local_rating DESC").
		Limit(30).
		Find(&movies).Error
	if err != nil {
		return nil, err
	}

	var candidates []scoredMovie
	for _, m := range movies {
		if ratedMovieIDs[m.ID] {
			continue
		}
		candidates = append(candidates, scoredMovie{
			MovieID: m.ID,
			Score:   (m.LocalRating / 5.0) * cfg.DiscoverRatio,
			Source:  "discover",
			Reason:  "小众佳片推荐",
		})
	}

	// 随机打散
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates, nil
}

// mergeAndDeduplicate 合并去重，同一电影取最高分
func (s *RecommendationService) mergeAndDeduplicate(candidates []scoredMovie) []scoredMovie {
	best := make(map[uint64]scoredMovie)
	for _, c := range candidates {
		if existing, ok := best[c.MovieID]; !ok || c.Score > existing.Score {
			best[c.MovieID] = c
		}
	}

	result := make([]scoredMovie, 0, len(best))
	for _, m := range best {
		result = append(result, m)
	}
	return result
}

// getUserRatings 获取用户的所有评分
func (s *RecommendationService) getUserRatings(userID uint64) (map[uint64]float64, error) {
	matrix, err := s.ratingRepo.GetRatingMatrix()
	if err != nil {
		return nil, err
	}
	if ratings, ok := matrix[userID]; ok {
		return ratings, nil
	}
	return make(map[uint64]float64), nil
}

// ==================== 获取推荐（带缓存） ====================

type RecommendationItem struct {
	Movie  models.Movie `json:"movie"`
	Score  float64      `json:"score"`
	Source string       `json:"source"`
	Reason string       `json:"reason"`
}

// GetRecommendations 获取用户推荐（先查 Redis 缓存）
func (s *RecommendationService) GetRecommendations(userID uint64, limit int) ([]RecommendationItem, error) {
	if limit <= 0 {
		limit = 20
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("rec:user:%d", userID)

	// 1. 尝试从 Redis 读取
	cached, err := database.RDB.Get(ctx, cacheKey).Result()
	if err == nil && cached != "" {
		var items []RecommendationItem
		if json.Unmarshal([]byte(cached), &items) == nil && len(items) > 0 {
			if len(items) > limit {
				items = items[:limit]
			}
			return items, nil
		}
	}

	// 2. 从数据库读取推荐记录
	recs, err := s.recRepo.GetUserRecommendations(userID, limit)
	if err != nil {
		return nil, err
	}

	// 如果没有推荐记录，尝试即时生成
	if len(recs) == 0 {
		if genErr := s.GenerateRecommendations(userID); genErr != nil {
			logger.Sugar.Warnf("即时生成推荐失败: %v", genErr)
		}
		recs, err = s.recRepo.GetUserRecommendations(userID, limit)
		if err != nil {
			return nil, err
		}
	}

	// 如果协同过滤没有结果，尝试基于标签推荐
	if len(recs) == 0 {
		items, err := s.getGenreBasedRecommendations(userID, limit)
		if err == nil && len(items) > 0 {
			return items, nil
		}
		return s.getFallbackRecommendations(limit)
	}

	// 3. 查询电影详情
	movieIDs := make([]uint64, len(recs))
	for i, r := range recs {
		movieIDs[i] = r.MovieID
	}
	movies, err := s.movieRepo.FindByIDs(movieIDs)
	if err != nil {
		return nil, err
	}
	movieMap := make(map[uint64]models.Movie)
	for _, m := range movies {
		movieMap[m.ID] = m
	}

	// 4. 组装结果
	var items []RecommendationItem
	for _, r := range recs {
		movie, ok := movieMap[r.MovieID]
		if !ok {
			continue
		}
		items = append(items, RecommendationItem{
			Movie:  movie,
			Score:  r.Score,
			Source: r.Source,
			Reason: r.Reason,
		})
	}

	// 5. 写入 Redis 缓存（24小时过期）
	if data, err := json.Marshal(items); err == nil {
		database.RDB.Set(ctx, cacheKey, string(data), 24*time.Hour)
	}

	return items, nil
}

// getGenreBasedRecommendations 基于用户偏好的推荐
func (s *RecommendationService) getGenreBasedRecommendations(userID uint64, limit int) ([]RecommendationItem, error) {
	prefs, err := s.userPrefRepo.GetGenresByUserID(userID)
	if err != nil || len(prefs) == 0 {
		return nil, err
	}

	genreIDs := make([]uint, len(prefs))
	for i, p := range prefs {
		genreIDs[i] = p.ID
	}

	genreNames := make([]string, len(prefs))
	for i, p := range prefs {
		genreNames[i] = p.Name
	}

	movies, err := s.movieRepo.FindByGenreIDs(genreIDs, limit)
	if err != nil || len(movies) == 0 {
		return nil, err
	}

	var items []RecommendationItem
	for _, m := range movies {
		items = append(items, RecommendationItem{
			Movie:  m,
			Score:  m.Popularity / 100.0,
			Source: "genre",
			Reason: fmt.Sprintf("因为你喜欢【%s】", genreNames[0]),
		})
	}
	return items, nil
}

// getFallbackRecommendations 降级推荐（热门电影）
func (s *RecommendationService) getFallbackRecommendations(limit int) ([]RecommendationItem, error) {
	hotMovies, err := s.movieRepo.GetHotMovies(limit)
	if err != nil {
		return nil, err
	}
	var items []RecommendationItem
	for _, m := range hotMovies {
		items = append(items, RecommendationItem{
			Movie:  m,
			Score:  m.LocalRating / 5.0,
			Source: "hot",
			Reason: "热门推荐",
		})
	}
	return items, nil
}

// GenerateAllRecommendations 为所有有评分的用户生成推荐
func (s *RecommendationService) GenerateAllRecommendations() error {
	logger.Sugar.Info("开始为所有用户生成推荐...")
	start := time.Now()

	matrix, err := s.ratingRepo.GetRatingMatrix()
	if err != nil {
		return err
	}

	successCount := 0
	for userID := range matrix {
		if err := s.GenerateRecommendations(userID); err != nil {
			logger.Sugar.Warnf("用户 %d 推荐生成失败: %v", userID, err)
			continue
		}
		successCount++
	}

	logger.Sugar.Infof("推荐生成完成，成功 %d/%d 用户，耗时 %v", successCount, len(matrix), time.Since(start))
	return nil
}

// EmbeddingCFRecommend 基于用户画像向量的协同过滤推荐
func (s *RecommendationService) EmbeddingCFRecommend(userID uint64, ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
	cfg := config.Cfg.Recommendation
	if !cfg.Embedding.Enabled {
		return nil, nil
	}

	embService := NewUserEmbeddingService()
	simUsers, err := embService.GetTopSimilarUsers(userID, cfg.Embedding.TopKNeighbors)
	if err != nil || len(simUsers) == 0 {
		return nil, nil
	}

	matrix, err := s.ratingRepo.GetRatingMatrix()
	if err != nil {
		return nil, err
	}

	movieScores := make(map[uint64]float64)
	movieWeights := make(map[uint64]float64)

	for _, su := range simUsers {
		neighborRatings, ok := matrix[su.SimilarUserID]
		if !ok {
			continue
		}
		for movieID, score := range neighborRatings {
			if ratedMovieIDs[movieID] {
				continue
			}
			movieScores[movieID] += su.Similarity * score
			movieWeights[movieID] += su.Similarity
		}
	}

	var candidates []scoredMovie
	for movieID, totalScore := range movieScores {
		if movieWeights[movieID] == 0 {
			continue
		}
		predictedScore := totalScore / movieWeights[movieID]
		candidates = append(candidates, scoredMovie{
			MovieID: movieID,
			Score:  predictedScore * cfg.Hybrid.EmbeddingRatio,
			Source: "emb_cf",
			Reason: "基于兴趣向量的推荐",
		})
	}

	return candidates, nil
}
