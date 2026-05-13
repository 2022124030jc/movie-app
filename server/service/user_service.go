package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"movie-app/config"
	"movie-app/middleware"
	"movie-app/models"
	"movie-app/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
	prefRepo *repository.UserPreferenceRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
		prefRepo: repository.NewUserPreferenceRepository(),
	}
}

func (s *UserService) Login(username, password string) (token string, isNew bool, user *models.User, err error) {
	user, err = s.userRepo.FindByUsername(username)
	if err != nil {
		return "", false, nil, errors.New("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", false, nil, errors.New("用户名或密码错误")
	}

	now := time.Now()
	user.LastLoginAt = &now
	s.userRepo.Update(user)
	isNew = user.IsNew == 1

	claims := middleware.Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Cfg.JWT.Expire) * time.Hour)),
			Issuer:    config.Cfg.JWT.Issuer,
		},
	}
	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = tokenObj.SignedString([]byte(config.Cfg.JWT.Secret))

	return token, isNew, user, err
}

func (s *UserService) Register(username, password string) (token string, user *models.User, err error) {
	if len(username) < 3 || len(username) > 32 {
		return "", nil, errors.New("用户名长度为3-32个字符")
	}

	exists, err := s.userRepo.ExistsByUsername(username)
	if err != nil {
		return "", nil, err
	}
	if exists {
		return "", nil, errors.New("用户名已存在")
	}

	if len(password) < 6 {
		return "", nil, errors.New("密码长度至少6位")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, err
	}

	now := time.Now()
	user = &models.User{
		Username:    username,
		Password:    string(hashedPassword),
		OpenID:      "local_" + username,
		Role:        0,
		IsNew:       1,
		Status:      1,
		LastLoginAt: &now,
	}
	if err = s.userRepo.Create(user); err != nil {
		return "", nil, err
	}

	claims := middleware.Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Cfg.JWT.Expire) * time.Hour)),
			Issuer:    config.Cfg.JWT.Issuer,
		},
	}
	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = tokenObj.SignedString([]byte(config.Cfg.JWT.Secret))

	return token, user, err
}

func (s *UserService) GetProfile(userID uint64) (map[string]interface{}, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	prefs, _ := s.prefRepo.GetGenresByUserID(userID)
	ratingCount, favoriteCount, commentCount, _ := s.userRepo.GetStats(userID)

	return map[string]interface{}{
		"id":             user.ID,
		"nickname":       user.Nickname,
		"avatar":         user.Avatar,
		"gender":         user.Gender,
		"role":           user.Role,
		"is_new":         user.IsNew,
		"preferences":    prefs,
		"rating_count":   ratingCount,
		"favorite_count": favoriteCount,
		"comment_count":  commentCount,
	}, nil
}

func (s *UserService) UpdateProfile(userID uint64, nickname, avatar string, gender int8) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	if nickname != "" {
		user.Nickname = nickname
	}
	if avatar != "" {
		user.Avatar = avatar
	}
	if gender >= 0 && gender <= 2 {
		user.Gender = gender
	}

	return s.userRepo.Update(user)
}

func (s *UserService) SetPreferences(userID uint64, genreIDs []uint) error {
	if len(genreIDs) < 2 {
		return errors.New("至少选择2个类型")
	}

	// Delete old preferences
	if err := s.prefRepo.DeleteByUserID(userID); err != nil {
		return err
	}

	// Create new preferences
	prefs := make([]models.UserPreference, len(genreIDs))
	for i, gid := range genreIDs {
		prefs[i] = models.UserPreference{
			UserID:  userID,
			GenreID: gid,
			Weight:  1.0,
		}
	}
	if err := s.prefRepo.BatchCreate(prefs); err != nil {
		return err
	}

	// Mark user as not new
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	user.IsNew = 0
	return s.userRepo.Update(user)
}

func (s *UserService) GetPreferences(userID uint64) ([]models.Genre, error) {
	return s.prefRepo.GetGenresByUserID(userID)
}
