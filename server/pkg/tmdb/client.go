package tmdb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"movie-app/config"
)

// Client TMDB API 客户端
type Client struct {
	apiKey       string
	baseURL      string
	imageBaseURL string
	language     string
	httpClient   *http.Client
}

// NewClient 创建 TMDB 客户端
func NewClient() *Client {
	cfg := config.Cfg.TMDB
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10
	}
	httpClient := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}
	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err == nil {
			transport := &http.Transport{Proxy: http.ProxyURL(proxyURL)}
			httpClient.Transport = transport
		}
	}
	return &Client{
		apiKey:       cfg.APIKey,
		baseURL:      cfg.BaseURL,
		imageBaseURL: cfg.ImageBaseURL,
		language:     cfg.Language,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// ---- TMDB Response Structs ----

// TMDBMovie TMDB 电影数据
type TMDBMovie struct {
	ID            int         `json:"id"`
	Title         string      `json:"title"`
	OriginalTitle string      `json:"original_title"`
	Overview      string      `json:"overview"`
	PosterPath    string      `json:"poster_path"`
	BackdropPath  string      `json:"backdrop_path"`
	ReleaseDate   string      `json:"release_date"`
	Runtime       int         `json:"runtime"`
	VoteAverage   float64     `json:"vote_average"`
	VoteCount     int         `json:"vote_count"`
	Popularity    float64     `json:"popularity"`
	GenreIDs      []int       `json:"genre_ids"` // 搜索结果中用
	Genres        []TMDBGenre `json:"genres"`    // 详情中用
}

// TMDBGenre TMDB 类型数据
type TMDBGenre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// SearchResult 搜索结果
type SearchResult struct {
	Page         int         `json:"page"`
	TotalPages   int         `json:"total_pages"`
	TotalResults int         `json:"total_results"`
	Results      []TMDBMovie `json:"results"`
}

// GenreListResult 类型列表结果
type GenreListResult struct {
	Genres []TMDBGenre `json:"genres"`
}

// PopularResult 热门电影结果
type PopularResult struct {
	Page         int         `json:"page"`
	TotalPages   int         `json:"total_pages"`
	TotalResults int         `json:"total_results"`
	Results      []TMDBMovie `json:"results"`
}

// ---- API Methods ----

// doGet 发送 GET 请求
func (c *Client) doGet(path string, params url.Values) ([]byte, error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("api_key", c.apiKey)
	if c.language != "" {
		params.Set("language", c.language)
	}

	reqURL := fmt.Sprintf("%s%s?%s", c.baseURL, path, params.Encode())
	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("tmdb request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tmdb api error: status=%d body=%s", resp.StatusCode, string(body))
	}

	return body, nil
}

// SearchMovies 搜索电影
func (c *Client) SearchMovies(query string, page int) (*SearchResult, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", fmt.Sprintf("%d", page))

	body, err := c.doGet("/search/movie", params)
	if err != nil {
		return nil, err
	}

	var result SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal search result failed: %w", err)
	}
	return &result, nil
}

// GetMovieDetail 获取电影详情
func (c *Client) GetMovieDetail(tmdbID int) (*TMDBMovie, error) {
	path := fmt.Sprintf("/movie/%d", tmdbID)
	body, err := c.doGet(path, nil)
	if err != nil {
		return nil, err
	}

	var movie TMDBMovie
	if err := json.Unmarshal(body, &movie); err != nil {
		return nil, fmt.Errorf("unmarshal movie detail failed: %w", err)
	}
	return &movie, nil
}

// GetPopularMovies 获取热门电影
func (c *Client) GetPopularMovies(page int) (*PopularResult, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))

	body, err := c.doGet("/movie/popular", params)
	if err != nil {
		return nil, err
	}

	var result PopularResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal popular result failed: %w", err)
	}
	return &result, nil
}

// GetMoviesByGenre 按类型获取电影
func (c *Client) GetMoviesByGenre(genreID int, page int) (*PopularResult, error) {
	params := url.Values{}
	params.Set("with_genres", fmt.Sprintf("%d", genreID))
	params.Set("page", fmt.Sprintf("%d", page))

	body, err := c.doGet("/discover/movie", params)
	if err != nil {
		return nil, err
	}

	var result PopularResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal genre result failed: %w", err)
	}
	return &result, nil
}

// GetTopRatedMovies 获取高评分电影
func (c *Client) GetTopRatedMovies(page int) (*PopularResult, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))

	body, err := c.doGet("/movie/top_rated", params)
	if err != nil {
		return nil, err
	}

	var result PopularResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal top_rated result failed: %w", err)
	}
	return &result, nil
}

// GetNowPlayingMovies 获取正在上映电影
func (c *Client) GetNowPlayingMovies(page int) (*PopularResult, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))

	body, err := c.doGet("/movie/now_playing", params)
	if err != nil {
		return nil, err
	}

	var result PopularResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal now_playing result failed: %w", err)
	}
	return &result, nil
}

// GetGenreList 获取类型列表
func (c *Client) GetGenreList() (*GenreListResult, error) {
	body, err := c.doGet("/genre/movie/list", nil)
	if err != nil {
		return nil, err
	}

	var result GenreListResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal genre list failed: %w", err)
	}
	return &result, nil
}

// GetImageURL 拼接完整图片 URL
func (c *Client) GetImageURL(path string, size string) string {
	if path == "" {
		return ""
	}
	if size == "" {
		size = "w500"
	}
	return fmt.Sprintf("%s/%s%s", c.imageBaseURL, size, path)
}
