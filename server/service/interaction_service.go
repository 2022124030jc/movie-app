package service

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"movie-app/models"
	"movie-app/pkg/logger"
	"movie-app/repository"
)

type InteractionService struct {
	ratingRepo   *repository.RatingRepository
	favoriteRepo *repository.FavoriteRepository
	commentRepo  *repository.CommentRepository
	movieRepo    *repository.MovieRepository
}

func NewInteractionService() *InteractionService {
	return &InteractionService{
		ratingRepo:   repository.NewRatingRepository(),
		favoriteRepo: repository.NewFavoriteRepository(),
		commentRepo:  repository.NewCommentRepository(),
		movieRepo:    repository.NewMovieRepository(),
	}
}

// ---- Rating ----

// RateMovie 用户评分电影
func (s *InteractionService) RateMovie(userID, movieID uint64, score float64) error {
	if score < 0 || score > 10 {
		return errors.New("score must be between 0 and 10")
	}

	_, err := s.ratingRepo.Upsert(userID, movieID, score)
	if err != nil {
		return err
	}

	// 更新电影的本地评分
	if err := s.movieRepo.UpdateLocalRating(movieID); err != nil {
		logger.Sugar.Errorf("update movie local rating failed: movie_id=%d, err=%v", movieID, err)
	}

	return nil
}

// GetUserRating 获取用户对电影的评分
func (s *InteractionService) GetUserRating(userID, movieID uint64) (float64, error) {
	rating, err := s.ratingRepo.FindByUserAndMovie(userID, movieID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return rating.Score, nil
}

// GetUserRatings 获取用户的评分列表
func (s *InteractionService) GetUserRatings(userID uint64, page, pageSize int) (interface{}, error) {
	ratings, total, err := s.ratingRepo.ListByUser(userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	// 获取电影信息
	var movieIDs []uint64
	for _, r := range ratings {
		movieIDs = append(movieIDs, r.MovieID)
	}

	movies := make(map[uint64]*models.Movie)
	if len(movieIDs) > 0 {
		movieList, err := s.movieRepo.FindByIDs(movieIDs)
		if err == nil {
			for i := range movieList {
				movies[movieList[i].ID] = &movieList[i]
			}
		}
	}

	type RatingItem struct {
		models.Rating
		Movie *models.Movie `json:"movie,omitempty"`
	}

	var items []RatingItem
	for _, r := range ratings {
		items = append(items, RatingItem{
			Rating: r,
			Movie:  movies[r.MovieID],
		})
	}

	return map[string]interface{}{
		"list":      items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// ---- Favorite ----

// ToggleFavorite 切换收藏状态
func (s *InteractionService) ToggleFavorite(userID, movieID uint64) (bool, error) {
	existing, err := s.favoriteRepo.FindByUserAndMovie(userID, movieID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}

	isFavorited := false
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 不存在，创建收藏
		fav := &models.Favorite{
			UserID:  userID,
			MovieID: movieID,
		}
		if err := s.favoriteRepo.Create(fav); err != nil {
			return false, err
		}
		isFavorited = true
	} else {
		// 已存在，删除收藏
		if err := s.favoriteRepo.Delete(existing.ID); err != nil {
			return false, err
		}
		isFavorited = false
	}

	// 更新电影的收藏数
	if err := s.movieRepo.UpdateFavoriteCount(movieID); err != nil {
		logger.Sugar.Errorf("update movie favorite count failed: movie_id=%d, err=%v", movieID, err)
	}

	return isFavorited, nil
}

// IsFavorited 检查是否已收藏
func (s *InteractionService) IsFavorited(userID, movieID uint64) (bool, error) {
	return s.favoriteRepo.IsFavorited(userID, movieID)
}

// GetUserFavorites 获取用户的收藏列表
func (s *InteractionService) GetUserFavorites(userID uint64, page, pageSize int) (interface{}, error) {
	favorites, total, err := s.favoriteRepo.ListByUser(userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	// 获取电影信息
	var movieIDs []uint64
	for _, f := range favorites {
		movieIDs = append(movieIDs, f.MovieID)
	}

	movies := make(map[uint64]*models.Movie)
	if len(movieIDs) > 0 {
		movieList, err := s.movieRepo.FindByIDs(movieIDs)
		if err == nil {
			for i := range movieList {
				movies[movieList[i].ID] = &movieList[i]
			}
		}
	}

	type FavoriteItem struct {
		models.Favorite
		Movie *models.Movie `json:"movie,omitempty"`
	}

	var items []FavoriteItem
	for _, f := range favorites {
		items = append(items, FavoriteItem{
			Favorite: f,
			Movie:    movies[f.MovieID],
		})
	}

	return map[string]interface{}{
		"list":      items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// ---- Comment ----

// CreateComment 创建评论
func (s *InteractionService) CreateComment(userID, movieID, parentID uint64, content string) (*models.Comment, error) {
	if content == "" {
		return nil, errors.New("content cannot be empty")
	}

	comment := &models.Comment{
		UserID:   userID,
		MovieID:  movieID,
		ParentID: parentID,
		Content:  content,
		Status:   1, // 默认审核通过
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	// 更新电影的评论数
	if err := s.movieRepo.UpdateCommentCount(movieID); err != nil {
		logger.Sugar.Errorf("update movie comment count failed: movie_id=%d, err=%v", movieID, err)
	}

	return comment, nil
}

// GetMovieComments 获取电影的评论列表
func (s *InteractionService) GetMovieComments(movieID uint64, page, pageSize int) (interface{}, error) {
	comments, total, err := s.commentRepo.ListByMovie(movieID, page, pageSize)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"list":      comments,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// GetCommentReplies 获取评论的回复列表
func (s *InteractionService) GetCommentReplies(parentID uint64, page, pageSize int) (interface{}, error) {
	replies, total, err := s.commentRepo.ListReplies(parentID, page, pageSize)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"list":      replies,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// DeleteComment 删除评论（用户只能删除自己的）
func (s *InteractionService) DeleteComment(userID, commentID uint64) error {
	comment, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		return fmt.Errorf("comment not found")
	}

	if comment.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	if err := s.commentRepo.Delete(commentID); err != nil {
		return err
	}

	// 更新电影的评论数
	if err := s.movieRepo.UpdateCommentCount(comment.MovieID); err != nil {
		logger.Sugar.Errorf("update movie comment count failed: movie_id=%d, err=%v", comment.MovieID, err)
	}

	return nil
}

// ---- Admin ----

// AdminGetComments 管理员获取评论列表
func (s *InteractionService) AdminGetComments(params repository.AdminCommentListParams) (interface{}, error) {
	comments, total, err := s.commentRepo.AdminList(params)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"list":      comments,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	}, nil
}

// AdminUpdateCommentStatus 管理员审核评论
func (s *InteractionService) AdminUpdateCommentStatus(commentID uint64, status int8) error {
	comment, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		return fmt.Errorf("comment not found")
	}

	if err := s.commentRepo.UpdateStatus(commentID, status); err != nil {
		return err
	}

	// 更新电影的评论数
	if err := s.movieRepo.UpdateCommentCount(comment.MovieID); err != nil {
		logger.Sugar.Errorf("update movie comment count failed: movie_id=%d, err=%v", comment.MovieID, err)
	}

	return nil
}

// AdminDeleteComment 管理员删除评论
func (s *InteractionService) AdminDeleteComment(commentID uint64) error {
	comment, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		return fmt.Errorf("comment not found")
	}

	if err := s.commentRepo.Delete(commentID); err != nil {
		return err
	}

	// 更新电影的评论数
	if err := s.movieRepo.UpdateCommentCount(comment.MovieID); err != nil {
		logger.Sugar.Errorf("update movie comment count failed: movie_id=%d, err=%v", comment.MovieID, err)
	}

	return nil
}
