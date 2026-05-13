package config

import (
	"fmt"

	"github.com/spf13/viper"
)

var Cfg *AppConfig

type AppConfig struct {
	Server         ServerConfig         `mapstructure:"server"`
	MySQL          MySQLConfig          `mapstructure:"mysql"`
	Redis          RedisConfig          `mapstructure:"redis"`
	JWT            JWTConfig            `mapstructure:"jwt"`
	WeChat         WeChatConfig         `mapstructure:"wechat"`
	TMDB           TMDBConfig           `mapstructure:"tmdb"`
	Recommendation RecommendationConfig `mapstructure:"recommendation"`
	Log            LogConfig            `mapstructure:"log"`
}

type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	Charset      string `mapstructure:"charset"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	LogLevel     string `mapstructure:"log_level"`
}

func (m *MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local&interpolateParams=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		m.Username, m.Password, m.Host, m.Port, m.Database, m.Charset)
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int    `mapstructure:"expire"`
	Issuer string `mapstructure:"issuer"`
}

type WeChatConfig struct {
	AppID     string `mapstructure:"app_id"`
	AppSecret string `mapstructure:"app_secret"`
}

type TMDBConfig struct {
	APIKey       string `mapstructure:"api_key"`
	BaseURL      string `mapstructure:"base_url"`
	ImageBaseURL string `mapstructure:"image_base_url"`
	Language     string `mapstructure:"language"`
	Timeout      int    `mapstructure:"timeout"`
	Proxy        string `mapstructure:"proxy"`
}

type RecommendationConfig struct {
	MinCommonRatings    int     `mapstructure:"min_common_ratings"`
	TopKNeighbors       int     `mapstructure:"top_k_neighbors"`
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	MaxRecommendations  int     `mapstructure:"max_recommendations"`
	ColdStartThreshold  int     `mapstructure:"cold_start_threshold"`
	HybridThreshold     int     `mapstructure:"hybrid_threshold"`
	HotRatio            float64 `mapstructure:"hot_ratio"`
	CFRatio             float64 `mapstructure:"cf_ratio"`
	DiscoverRatio       float64 `mapstructure:"discover_ratio"`
	NicheMinRating      float64 `mapstructure:"niche_min_rating"`
	NicheMaxRateCount   int     `mapstructure:"niche_max_rate_count"`
	CronSimilarity      string  `mapstructure:"cron_similarity"`
	CronHotRefresh      string  `mapstructure:"cron_hot_refresh"`
	Embedding           EmbeddingConfig `mapstructure:"embedding"`
	Hybrid              HybridConfig    `mapstructure:"hybrid"`
}

type EmbeddingConfig struct {
	Enabled             bool    `mapstructure:"enabled"`
	Dimension           int     `mapstructure:"dimension"`
	RecentDays         int     `mapstructure:"recent_days"`
	LongTermWeight     float64 `mapstructure:"long_term_weight"`
	RecentWeight        float64 `mapstructure:"recent_weight"`
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	TopKNeighbors      int     `mapstructure:"top_k_neighbors"`
}

type HybridConfig struct {
	EmbeddingRatio float64 `mapstructure:"embedding_ratio"`
	RatingRatio    float64 `mapstructure:"rating_ratio"`
	HotRatio        float64 `mapstructure:"hot_ratio"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

func Init(configPath string) error {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 环境变量覆盖
	viper.AutomaticEnv()
	viper.SetEnvPrefix("")
	_ = viper.BindEnv("mysql.password", "MYSQL_PASSWORD")
	_ = viper.BindEnv("redis.password", "REDIS_PASSWORD")
	_ = viper.BindEnv("jwt.secret", "JWT_SECRET")
	_ = viper.BindEnv("wechat.app_id", "WECHAT_APP_ID")
	_ = viper.BindEnv("wechat.app_secret", "WECHAT_APP_SECRET")
	_ = viper.BindEnv("tmdb.api_key", "TMDB_API_KEY")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("read config file failed: %w", err)
	}

	Cfg = &AppConfig{}
	if err := viper.Unmarshal(Cfg); err != nil {
		return fmt.Errorf("unmarshal config failed: %w", err)
	}

	return nil
}
