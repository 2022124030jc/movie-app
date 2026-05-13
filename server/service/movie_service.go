package service

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
	"movie-app/pkg/logger"
	"movie-app/pkg/tmdb"
	"movie-app/repository"
)

type MovieService struct {
	movieRepo *repository.MovieRepository
	genreRepo *repository.GenreRepository
	tmdbCli   *tmdb.Client
}

func NewMovieService() *MovieService {
	return &MovieService{
		movieRepo: repository.NewMovieRepository(),
		genreRepo: repository.NewGenreRepository(),
		tmdbCli:   tmdb.NewClient(),
	}
}

// ---- Genre 相关 ----

// GetAllGenres 获取所有类型
func (s *MovieService) GetAllGenres() ([]models.Genre, error) {
	return s.genreRepo.FindAll()
}

// SyncGenresFromTMDB 从 TMDB 同步类型数据
func (s *MovieService) SyncGenresFromTMDB() error {
	result, err := s.tmdbCli.GetGenreList()
	if err != nil {
		return fmt.Errorf("fetch tmdb genres failed: %w", err)
	}

	for _, tg := range result.Genres {
		existing, err := s.genreRepo.FindByTmdbID(tg.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Sugar.Errorf("find genre by tmdb_id=%d failed: %v", tg.ID, err)
			continue
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			genre := &models.Genre{
				TmdbID: tg.ID,
				Name:   tg.Name,
				NameEn: tg.Name,
			}
			if err := s.genreRepo.Create(genre); err != nil {
				logger.Sugar.Errorf("create genre %s failed: %v", tg.Name, err)
			}
		} else {
			existing.Name = tg.Name
			existing.NameEn = tg.Name
			if err := s.genreRepo.Update(existing); err != nil {
				logger.Sugar.Errorf("update genre %s failed: %v", tg.Name, err)
			}
		}
	}

	logger.Sugar.Infof("synced %d genres from TMDB", len(result.Genres))
	return nil
}

// ---- Movie CRUD ----

// GetMovieList 获取电影列表
func (s *MovieService) GetMovieList(page, pageSize int, keyword string, genreID uint, orderBy string) (interface{}, error) {
	params := repository.ListParams{
		Page:     page,
		PageSize: pageSize,
		Keyword:  keyword,
		GenreID:  genreID,
		OrderBy:  orderBy,
		Status:   1,
	}
	movies, total, err := s.movieRepo.List(params)
	if err != nil {
		return nil, err
	}

	// 构建返回数据（带类型信息）
	type MovieItem struct {
		ID          uint64         `json:"id"`
		TmdbID      int            `json:"tmdb_id"`
		Title       string         `json:"title"`
		PosterURL   string         `json:"poster_url"`
		PosterPath  string         `json:"poster_path"`
		VoteAverage float64        `json:"vote_average"`
		Popularity  float64        `json:"popularity"`
		ReleaseDate *time.Time     `json:"release_date"`
		Genres      []models.Genre `json:"genres"`
	}
	var items []MovieItem
	for _, m := range movies {
		genres, _ := s.movieRepo.GetGenresByMovieID(m.ID)
		items = append(items, MovieItem{
			ID:          m.ID,
			TmdbID:      m.TmdbID,
			Title:       m.Title,
			PosterURL:   m.PosterPath,
			PosterPath:  m.PosterPath,
			VoteAverage: m.VoteAverage,
			Popularity:  m.Popularity,
			ReleaseDate: m.ReleaseDate,
			Genres:      genres,
		})
	}

	return map[string]interface{}{
		"list":      items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// GetMovieDetail 获取电影详情
func (s *MovieService) GetMovieDetail(id uint64) (interface{}, error) {
	movie, err := s.movieRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	genres, _ := s.movieRepo.GetGenresByMovieID(id)

	movieMap := map[string]interface{}{
		"id":               movie.ID,
		"tmdb_id":          movie.TmdbID,
		"title":            movie.Title,
		"original_title":   movie.OriginalTitle,
		"overview":         movie.Overview,
		"poster_url":       movie.PosterPath,
		"backdrop_url":     movie.BackdropPath,
		"poster_path":      movie.PosterPath,
		"backdrop_path":    movie.BackdropPath,
		"release_date":     movie.ReleaseDate,
		"runtime":          movie.Runtime,
		"vote_average":     movie.VoteAverage,
		"vote_count":       movie.VoteCount,
		"popularity":       movie.Popularity,
		"local_rating":     movie.LocalRating,
		"local_rate_count": movie.LocalRateCount,
		"status":           movie.Status,
	}

	if movie.ReleaseDate != nil {
		movieMap["year"] = movie.ReleaseDate.Year()
	}

	return map[string]interface{}{
		"movie":  movieMap,
		"genres": genres,
	}, nil
}

// AdminGetMovieList 管理员获取电影列表（含所有状态）
func (s *MovieService) AdminGetMovieList(page, pageSize int, keyword string, status int8) (interface{}, error) {
	params := repository.ListParams{
		Page:     page,
		PageSize: pageSize,
		Keyword:  keyword,
		Status:   status,
	}
	movies, total, err := s.movieRepo.List(params)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"list":      movies,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

// CreateMovie 创建电影（管理员）
func (s *MovieService) CreateMovie(movie *models.Movie, genreIDs []uint) error {
	if err := s.movieRepo.Create(movie); err != nil {
		return err
	}
	if len(genreIDs) > 0 {
		return s.movieRepo.SetMovieGenres(movie.ID, genreIDs)
	}
	return nil
}

// UpdateMovie 更新电影（管理员）
func (s *MovieService) UpdateMovie(id uint64, updates map[string]interface{}, genreIDs []uint) error {
	movie, err := s.movieRepo.FindByID(id)
	if err != nil {
		return err
	}

	// 更新字段
	for k, v := range updates {
		switch k {
		case "title":
			movie.Title = v.(string)
		case "original_title":
			movie.OriginalTitle = v.(string)
		case "overview":
			movie.Overview = v.(string)
		case "poster_path":
			movie.PosterPath = v.(string)
		case "backdrop_path":
			movie.BackdropPath = v.(string)
		case "runtime":
			movie.Runtime = int(v.(float64))
		case "is_hot":
			movie.IsHot = int8(v.(float64))
		case "status":
			movie.Status = int8(v.(float64))
		}
	}

	if err := s.movieRepo.Update(movie); err != nil {
		return err
	}

	if genreIDs != nil {
		return s.movieRepo.SetMovieGenres(id, genreIDs)
	}
	return nil
}

// DeleteMovie 删除电影（管理员，软删除）
func (s *MovieService) DeleteMovie(id uint64) error {
	return s.movieRepo.Delete(id)
}

// ---- TMDB 同步 ----

// SearchFromTMDB 从 TMDB 搜索电影
func (s *MovieService) SearchFromTMDB(query string, page int) (interface{}, error) {
	result, err := s.tmdbCli.SearchMovies(query, page)
	if err != nil {
		return nil, err
	}

	// 标记已入库的电影
	type SearchItem struct {
		tmdb.TMDBMovie
		Imported bool   `json:"imported"`
		LocalID  uint64 `json:"local_id,omitempty"`
	}

	var items []SearchItem
	for _, m := range result.Results {
		item := SearchItem{TMDBMovie: m}
		existing, err := s.movieRepo.FindByTmdbID(m.ID)
		if err == nil {
			item.Imported = true
			item.LocalID = existing.ID
		}
		items = append(items, item)
	}

	return map[string]interface{}{
		"list":          items,
		"page":          result.Page,
		"total_pages":   result.TotalPages,
		"total_results": result.TotalResults,
	}, nil
}

// ImportFromTMDB 从 TMDB 导入电影
func (s *MovieService) ImportFromTMDB(tmdbID int) (*models.Movie, error) {
	// 检查是否已导入
	existing, err := s.movieRepo.FindByTmdbID(tmdbID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 从 TMDB 获取详情
	detail, err := s.tmdbCli.GetMovieDetail(tmdbID)
	if err != nil {
		return nil, fmt.Errorf("fetch tmdb detail failed: %w", err)
	}

	// 解析发布日期
	var releaseDate *time.Time
	if detail.ReleaseDate != "" {
		t, err := time.Parse("2006-01-02", detail.ReleaseDate)
		if err == nil {
			releaseDate = &t
		}
	}

	movie := &models.Movie{
		TmdbID:        detail.ID,
		Title:         detail.Title,
		OriginalTitle: detail.OriginalTitle,
		Overview:      detail.Overview,
		PosterPath:    s.tmdbCli.GetImageURL(detail.PosterPath, "w500"),
		BackdropPath:  s.tmdbCli.GetImageURL(detail.BackdropPath, "w780"),
		ReleaseDate:   releaseDate,
		Runtime:       detail.Runtime,
		VoteAverage:   detail.VoteAverage,
		VoteCount:     detail.VoteCount,
		Popularity:    detail.Popularity,
		Status:        1,
	}

	if err := s.movieRepo.Create(movie); err != nil {
		return nil, fmt.Errorf("create movie failed: %w", err)
	}

	// 确保所有类型都存在并关联
	var genreIDs []uint
	for _, g := range detail.Genres {
		genre, err := s.genreRepo.FindByTmdbID(g.ID)
		if err != nil {
			// 如果类型不存在，创建它
			genre = &models.Genre{
				TmdbID: g.ID,
				Name:   g.Name,
				NameEn: g.Name,
			}
			if err := s.genreRepo.Create(genre); err != nil {
				logger.Sugar.Errorf("create genre %s failed: %v", g.Name, err)
				continue
			}
		}
		genreIDs = append(genreIDs, genre.ID)
	}
	if len(genreIDs) > 0 {
		if err := s.movieRepo.SetMovieGenres(movie.ID, genreIDs); err != nil {
			logger.Sugar.Errorf("set movie genres failed: movie_id=%d, err=%v", movie.ID, err)
		}
	}

	return movie, nil
}

// SyncPopularMovies 同步热门电影（管理员手动或定时任务）
func (s *MovieService) SyncPopularMovies(pages int) (int, error) {
	if pages <= 0 {
		pages = 3
	}
	if pages > 10 {
		pages = 10
	}

	importedCount := 0
	for p := 1; p <= pages; p++ {
		result, err := s.tmdbCli.GetPopularMovies(p)
		if err != nil {
			logger.Sugar.Errorf("fetch popular page %d failed: %v", p, err)
			continue
		}

		for _, m := range result.Results {
			_, err := s.ImportFromTMDB(m.ID)
			if err != nil {
				logger.Sugar.Errorf("import tmdb movie %d failed: %v", m.ID, err)
				continue
			}
			importedCount++
		}
	}

	logger.Sugar.Infof("synced popular movies: %d imported", importedCount)
	return importedCount, nil
}

// GetHotMovies 获取热门电影
func (s *MovieService) GetHotMovies(limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 10
	}
	movies, err := s.movieRepo.GetHotMovies(limit)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(movies))
	for _, m := range movies {
		genres, _ := s.movieRepo.GetGenresByMovieID(m.ID)
		var genreNames []string
		for _, g := range genres {
			genreNames = append(genreNames, g.Name)
		}

		year := 0
		if m.ReleaseDate != nil {
			year = m.ReleaseDate.Year()
		}

		result = append(result, map[string]interface{}{
			"id":           m.ID,
			"title":        m.Title,
			"poster_url":   m.PosterPath,
			"poster_path":  m.PosterPath,
			"vote_average": m.VoteAverage,
			"popularity":   m.Popularity,
			"genres":       genreNames,
			"year":         year,
		})
	}
	return result, nil
}

// RefreshHotMovies 刷新热门电影标记（定时任务调用）
func (s *MovieService) RefreshHotMovies() error {
	// 1. 清除所有电影的热门标记
	if err := database.DB.Model(&models.Movie{}).Where("is_hot = ?", 1).Update("is_hot", 0).Error; err != nil {
		return fmt.Errorf("clear hot flag failed: %w", err)
	}

	// 2. 获取热门电影数量限制（默认50）
	hotLimit := 50
	_ = config.Cfg // 确保 config 已加载

	// 3. 查找评分人数最多的电影
	var topMovies []models.Movie
	if err := database.DB.Where("status = 1").
		Order("local_rate_count DESC").
		Limit(hotLimit).
		Find(&topMovies).Error; err != nil {
		return fmt.Errorf("find top movies failed: %w", err)
	}

	if len(topMovies) == 0 {
		logger.Sugar.Info("没有找到可标记为热门的电影")
		return nil
	}

	// 4. 收集 ID 并批量更新
	var ids []uint64
	for _, m := range topMovies {
		ids = append(ids, m.ID)
	}
	if err := database.DB.Model(&models.Movie{}).Where("id IN ?", ids).Update("is_hot", 1).Error; err != nil {
		return fmt.Errorf("set hot flag failed: %w", err)
	}

	logger.Sugar.Infof("已刷新热门电影标记，共 %d 部", len(ids))
	return nil
}
