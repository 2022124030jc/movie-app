# Movie-App推荐系统架构文档

## 1. 推荐系统概述

Movie-App采用基于用户协同过滤的推荐系统，结合内容推荐和热门推荐策略，为用户提供个性化的电影推荐服务。系统支持多层次的推荐策略，根据用户行为数据量自动选择合适的推荐方法。

## 2. 推荐算法逻辑

### 2.1 核心算法：用户协同过滤

#### 2.1.1 相似度计算

使用余弦相似度算法计算用户间的相似度：

```go
func cosineSimilarity(ratingsA, ratingsB map[uint64]float64) (float64, int) {
    var dotProduct, normA, normB float64
    commonCount := 0
    
    for movieID, scoreA := range ratingsA {
        if scoreB, ok := ratingsB[movieID]; ok {
            dotProduct += scoreA * scoreB
            commonCount++
        }
    }
    
    return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)), commonCount
}
```

#### 2.1.2 相似度矩阵计算

```go
func (s *RecommendationService) ComputeAllSimilarities() error {
    // 获取评分矩阵
    matrix, err := s.ratingRepo.GetRatingMatrix()
    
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
            
            // 双向存储相似度
            similarities = append(similarities, models.UserSimilarity{
                UserID:        userA,
                SimilarUserID: userB,
                Similarity:    sim,
                CommonCount:   commonCount,
            })
        }
    }
}
```

### 2.2 推荐策略分层

#### 2.2.1 冷启动阶段（评分<5）

基于用户偏好类型推荐：

```go
func (s *RecommendationService) coldStartRecommend(userID uint64, ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
    // 获取用户偏好类型
    genres, err := s.userPrefRepo.GetGenresByUserID(userID)
    
    // 根据偏好类型推荐电影
    for _, genre := range genres {
        movies, _, err := s.movieRepo.List(repository.ListParams{
            GenreID: uint(genre.ID),
            OrderBy: "rating",
        })
    }
}
```

#### 2.2.2 混合推荐阶段（评分5-15）

协同过滤(40%) + 热门(40%) + 冷启动(20%)：

```go
if len(userRatings) < cfg.HybridThreshold {
    cfCandidates, _ := s.cfRecommend(userID, ratedMovieIDs)
    hotCandidates, _ := s.hotRecommend(ratedMovieIDs)
    coldCandidates, _ := s.coldStartRecommend(userID, ratedMovieIDs)
    
    allCandidates = append(allCandidates, cfCandidates...)
    allCandidates = append(allCandidates, hotCandidates...)
    allCandidates = append(allCandidates, coldCandidates...)
}
```

#### 2.2.3 完整推荐阶段（评分>15）

协同过滤(40%) + 热门(40%) + 冷门发现(20%)：

```go
cfCandidates, _ := s.cfRecommend(userID, ratedMovieIDs)
hotCandidates, _ := s.hotRecommend(ratedMovieIDs)
nicheCandidates, _ := s.nicheDiscover(ratedMovieIDs)

allCandidates = append(allCandidates, cfCandidates...)
allCandidates = append(allCandidates, hotCandidates...)
allCandidates = append(allCandidates, nicheCandidates...)
```

### 2.3 协同过滤推荐实现

```go
func (s *RecommendationService) cfRecommend(userID uint64, ratedMovieIDs map[uint64]bool) ([]scoredMovie, error) {
    // 获取相似用户
    similarUsers, err := s.recRepo.GetTopSimilarUsers(userID, cfg.TopKNeighbors)
    
    // 加权评分汇总
    for _, su := range similarUsers {
        for movieID, score := range neighborRatings {
            if ratedMovieIDs[movieID] {
                continue // 跳过已评分的
            }
            movieScores[movieID] += su.Similarity * score
            movieWeights[movieID] += su.Similarity
        }
    }
    
    // 预测评分
    predictedScore := totalScore / movieWeights[movieID]
}
```

### 2.4 推荐生成流程

1. **获取用户已评分电影**：构建已看电影的ID集合
2. **策略选择**：根据评分数量选择推荐策略
3. **多源候选**：从不同推荐源获取候选电影
4. **合并去重**：同一电影取最高分
5. **排序截断**：按分数排序并限制数量
6. **保存推荐**：存储到数据库并缓存

## 3. 用户画像向量化

### 3.1 向量构建逻辑

#### 3.1.1 特征维度

- 长期偏好向量（基于所有历史评分）
- 近期偏好向量（最近30天评分）
- 用户行为特征（平均评分、评分数量、活跃天数等）

#### 3.1.2 向量构建过程

```go
func (s *UserEmbeddingService) buildUserEmbedding(userID uint64, genres []models.Genre, recentThreshold time.Time, now time.Time) (*models.UserEmbedding, error) {
    // 1. 获取用户所有评分和近期评分
    allRatings, _ := s.embRepo.GetUserRatings(userID)
    recentRatings, _ := s.embRepo.GetUserRatingsInRange(userID, recentThreshold)
    
    // 2. 计算类型偏好权重
    for _, r := range allRatings {
        genreIDs, _ := s.embRepo.GetMovieGenres(r.MovieID)
        weight := r.Score - 3.0 // 偏好权重
        for _, gid := range genreIDs {
            longTermPrefs[gid-1] += weight
        }
    }
    
    // 3. 时间融合（长期70% + 近期30%）
    timeFused[i] = cfg.LongTermWeight*longTermPrefs[i] + cfg.RecentWeight*recentPrefs[i]
    
    // 4. 添加用户行为特征
    vector = append(vector, avgScore/5.0)    // 平均评分
    vector = append(vector, len(allRatings)/50.0) // 评分数量
    vector = append(vector, activeDays/30.0) // 活跃天数
}
```

### 3.2 向量维度结构

**44维向量组成**：

- 类型偏好（前20维）：时间融合后的类型偏好
- 近期偏好（中间20维）：最近30天的类型偏好
- 用户行为特征（最后4维）：
  - 平均评分
  - 评分数量
  - 评分标准差
  - 活跃天数

### 3.3 相似度计算

使用余弦相似度计算用户向量间的相似度：

```go
func cosineSimilarityVector(vecA, vecB []float64) float64 {
    var dot, normA, normB float64
    for i := range vecA {
        dot += vecA[i] * vecB[i]
        normA += vecA[i] * vecA[i]
        normB += vecB[i] * vecB[i]
    }
    return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
```

### 3.4 嵌入推荐流程

1. **向量构建**：每天为所有用户构建画像向量
2. **相似度计算**：计算用户向量间的相似度
3. **TopK邻居**：获取最相似的K个用户
4. **加权推荐**：基于相似用户的评分预测推荐

### 3.5 混合推荐权重

```yaml
hybrid:
  embedding_ratio: 0.5  # 向量推荐权重
  rating_ratio: 0.3    # 原始评分权重  
  hot_ratio: 0.2       # 热门权重
```

## 4. 系统特点

### 4.1 多层次推荐策略

- **冷启动处理**：为新用户提供基于偏好的推荐
- **混合推荐**：结合协同过滤、内容推荐和热门推荐
- **动态适应**：根据用户行为数据量自动选择策略

### 4.2 实时性能优化

- **缓存机制**：使用Redis缓存推荐结果
- **定时更新**：每天凌晨自动计算相似度
- **降级策略**：无推荐时回退到热门推荐

### 4.3 可配置性

通过配置文件灵活调整算法参数：

```yaml
recommendation:
  min_common_ratings: 3          # 最小共同评分数
  top_k_neighbors: 20           # 相似用户数量
  similarity_threshold: 0.1     # 相似度阈值
  max_recommendations: 50       # 最大推荐数量
  cold_start_threshold: 5       # 冷启动阈值
  hybrid_threshold: 15          # 混合推荐阈值
  hot_ratio: 0.4                # 热门推荐权重
  cf_ratio: 0.4                 # 协同过滤权重
  discover_ratio: 0.2           # 冷门发现权重
  cron_similarity: "0 2 * * *"  # 相似度计算定时任务
```

## 5. 数据模型

### 5.1 用户相似度模型

```go
type UserSimilarity struct {
    ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
    UserID        uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair" json:"user_id"`
    SimilarUserID uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_pair" json:"similar_user_id"`
    Similarity    float64   `gorm:"type:decimal(6,5);not null" json:"similarity"`
    CommonCount   int       `gorm:"type:int;default:0" json:"common_count"`
    ComputedAt    time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"computed_at"`
}
```

### 5.2 用户画像向量模型

```go
type UserEmbedding struct {
    UserID        uint64    `gorm:"type:bigint unsigned;not null;uniqueIndex:uk_user_id" json:"user_id"`
    Vector       string    `gorm:"type:json;not null" json:"vector"`
    GenrePrefs   string    `gorm:"type:json" json:"genre_prefs"`
    LongTermPrefs string  `gorm:"type:json" json:"long_term_prefs"`
    RecentPrefs string    `gorm:"type:json" json:"recent_prefs"`
    AvgRating   float64   `gorm:"type:decimal(3,1);default:0" json:"avg_rating"`
    RatingCount int       `gorm:"type:int;default:0" json:"rating_count"`
    RatingStd   float64   `gorm:"type:decimal(4,2);default:0" json:"rating_std"`
    ActiveDays  int       `gorm:"type:int;default:0" json:"active_days"`
    ComputedAt time.Time `gorm:"type:datetime;not null" json:"computed_at"`
}
```

## 6. 系统架构

```
推荐系统架构图
┌─────────────────────────────────────────────────────────────┐
│                    推荐系统服务层                          │
├─────────────────────────────────────────────────────────────┤
│  推荐服务 (RecommendationService)                          │
│  • 协同过滤推荐                                          │
│  • 热门推荐                                              │
│  • 冷启动推荐                                            │
│  • 混合推荐策略                                          │
│                                                         │
│  用户嵌入服务 (UserEmbeddingService)                       │
│  • 向量构建                                              │
│  • 相似度计算                                            │
│  • 嵌入推荐                                              │
├─────────────────────────────────────────────────────────────┤
│                    数据访问层                            │
├─────────────────────────────────────────────────────────────┤
│  评分仓库 (RatingRepository)                              │
│  • 获取评分矩阵                                          │
│                                                         │
│  用户相似度仓库 (UserSimilarityRepository)                 │
│  • 存储用户相似度                                        │
│                                                         │
│  用户嵌入仓库 (UserEmbeddingRepository)                    │
│  • 存储用户向量                                          │
├─────────────────────────────────────────────────────────────┤
│                    数据模型层                            │
├─────────────────────────────────────────────────────────────┤
│  UserSimilarity - 用户相似度模型                          │
│  UserEmbedding - 用户画像向量模型                          │
└─────────────────────────────────────────────────────────────┘
```

## 7. 定时任务

### 7.1 相似度计算

每天凌晨2点计算用户相似度矩阵：

```go
scheduler.AddFunc(cfg.CronSimilarity, func() {
    logger.Sugar.Info("[定时任务] 开始计算用户相似度矩阵")
    if err := recService.ComputeAllSimilarities(); err != nil {
        logger.Sugar.Errorf("[定时任务] 相似度计算失败: %v", err)
        return
    }
    // 计算完相似度后，为所有用户生成推荐
    if err := recService.GenerateAllRecommendations(); err != nil {
        logger.Sugar.Errorf("[定时任务] 推荐生成失败: %v", err)
    }
})
```

### 7.2 向量构建

定期为所有用户构建画像向量：

```go
func (s *UserEmbeddingService) BuildAllEmbeddings() error {
    logger.Sugar.Info("开始为所有用户构建画像向量...")
    start := time.Now()
    
    userIDs, err := s.embRepo.GetUsersWithRatings()
    if err != nil {
        return fmt.Errorf("获取评分用户列表失败: %w", err)
    }
    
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
```

## 8. 性能优化

### 8.1 缓存策略

- **Redis缓存**：缓存推荐结果，24小时过期
- **批量处理**：批量计算相似度，提高效率
- **异步生成**：推荐生成在后台进行，不影响前端响应

### 8.2 算法优化

- **相似度过滤**：过滤共同评分数不足的用户对
- **向量归一化**：确保向量长度一致，提高计算效率
- **TopK选择**：只考虑最相似的K个用户，减少计算量

## 9. 扩展性

### 9.1 算法扩展

- 支持添加新的推荐算法（如基于内容的推荐）
- 可配置的混合推荐权重
- 可插拔的相似度计算方法

### 9.2 数据扩展

- 支持多维度特征向量
- 可扩展的用户行为特征
- 支持实时特征更新

## 10. 监控与维护

### 10.1 日志监控

- 相似度计算耗时监控
- 推荐生成成功率监控
- 系统错误日志记录

### 10.2 性能指标

- 推荐准确率
- 用户点击率
- 系统响应时间

## 11. 未来规划

### 11.1 算法升级

- 引入深度学习模型
- 实现实时推荐
- 支持多目标优化

### 11.2 功能扩展

- 个性化冷启动
- 实时反馈机制
- 推荐解释系统

这个推荐系统实现了从传统协同过滤到基于用户画像向量的现代推荐系统的演进，通过多维特征融合提升推荐质量，同时保持了系统的可扩展性和可维护性。