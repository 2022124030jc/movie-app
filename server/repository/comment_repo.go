package repository

import (
	"movie-app/models"
	"movie-app/pkg/database"
)

type CommentRepository struct{}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{}
}

// FindByID 按 ID 查找评论
func (r *CommentRepository) FindByID(id uint64) (*models.Comment, error) {
	var comment models.Comment
	err := database.DB.First(&comment, id).Error
	return &comment, err
}

// Create 创建评论
func (r *CommentRepository) Create(comment *models.Comment) error {
	return database.DB.Create(comment).Error
}

// Update 更新评论
func (r *CommentRepository) Update(comment *models.Comment) error {
	return database.DB.Save(comment).Error
}

// Delete 删除评论（硬删除）
func (r *CommentRepository) Delete(id uint64) error {
	return database.DB.Delete(&models.Comment{}, id).Error
}

// ListByMovie 获取电影的评论列表（只返回已审核的，分页）
func (r *CommentRepository) ListByMovie(movieID uint64, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := database.DB.Model(&models.Comment{}).
		Where("movie_id = ? AND status = 1 AND parent_id = 0", movieID)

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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&comments).Error
	return comments, total, err
}

// ListReplies 获取评论的回复列表
func (r *CommentRepository) ListReplies(parentID uint64, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := database.DB.Model(&models.Comment{}).
		Where("parent_id = ? AND status = 1", parentID)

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

	err := query.Order("created_at ASC").Offset(offset).Limit(pageSize).Find(&comments).Error
	return comments, total, err
}

// ListByUser 获取用户的评论列表（分页）
func (r *CommentRepository) ListByUser(userID uint64, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := database.DB.Model(&models.Comment{}).Where("user_id = ? AND status = 1", userID)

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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&comments).Error
	return comments, total, err
}

// AdminCommentListParams 管理员评论列表查询参数
type AdminCommentListParams struct {
	Page     int
	PageSize int
	MovieID  uint64
	UserID   uint64
	Status   int8
	Keyword  string
}

// AdminList 管理员获取评论列表（含所有状态，分页）
func (r *CommentRepository) AdminList(params AdminCommentListParams) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	query := database.DB.Model(&models.Comment{})

	if params.MovieID > 0 {
		query = query.Where("movie_id = ?", params.MovieID)
	}
	if params.UserID > 0 {
		query = query.Where("user_id = ?", params.UserID)
	}
	if params.Status > 0 {
		query = query.Where("status = ?", params.Status)
	}
	if params.Keyword != "" {
		query = query.Where("content LIKE ?", "%"+params.Keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := params.Page
	pageSize := params.PageSize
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

	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&comments).Error
	return comments, total, err
}

// UpdateStatus 更新评论状态（审核）
func (r *CommentRepository) UpdateStatus(id uint64, status int8) error {
	return database.DB.Model(&models.Comment{}).Where("id = ?", id).Update("status", status).Error
}

// IncrLikeCount 点赞数 +1
func (r *CommentRepository) IncrLikeCount(id uint64) error {
	return database.DB.Model(&models.Comment{}).Where("id = ?", id).
		UpdateColumn("like_count", database.DB.Raw("like_count + 1")).Error
}

// DecrLikeCount 点赞数 -1
func (r *CommentRepository) DecrLikeCount(id uint64) error {
	return database.DB.Model(&models.Comment{}).Where("id = ?", id).
		UpdateColumn("like_count", database.DB.Raw("GREATEST(like_count - 1, 0)")).Error
}

// CountByMovie 统计电影的有效评论数
func (r *CommentRepository) CountByMovie(movieID uint64) (int64, error) {
	var count int64
	err := database.DB.Model(&models.Comment{}).
		Where("movie_id = ? AND status = 1", movieID).Count(&count).Error
	return count, err
}
