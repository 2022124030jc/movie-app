package main

import (
	"fmt"
	"math/rand"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"movie-app/config"
	"movie-app/models"
	"movie-app/pkg/database"
)

type testUser struct {
	Nickname string
	OpenID  string
	Genres []string
	Ratings map[string]float64
}

var testUsers = []testUser{
	{Nickname: "动作片爱好者", OpenID: "test_action_fan", Genres: []string{"动作", "冒险"}, Ratings: map[string]float64{
		"速度与激情": 5.0, "碟中谍": 5.0, "星际穿越": 4.5, "蝙蝠侠": 4.5, "阿凡达": 4.5,
	}},
	{Nickname: "喜剧片爱好者", OpenID: "test_comedy_fan", Genres: []string{"喜剧", "动画"}, Ratings: map[string]float64{
		"功夫熊猫": 5.0, "疯狂动物城": 5.0, "夏洛特烦恼": 4.5, "周星驰电影": 4.5, "摩登时代": 5.0,
	}},
	{Nickname: "科幻片爱好者", OpenID: "test_scifi_fan", Genres: []string{"科幻", "冒险"}, Ratings: map[string]float64{
		"黑客帝国": 5.0, "星球大战": 5.0, "终结者": 4.5, "异形": 4.5, "银翼杀手": 4.5,
	}},
	{Nickname: "爱情片爱好者", OpenID: "test_romance_fan", Genres: []string{"爱情", "剧情"}, Ratings: map[string]float64{
		"泰坦尼克号": 5.0, "罗马假日": 5.0, "情书": 5.0, "傲慢与偏见": 4.5, "爱乐之城": 4.5,
	}},
	{Nickname: "恐怖片爱好者", OpenID: "test_horror_fan", Genres: []string{"恐怖", "惊悚"}, Ratings: map[string]float64{
		"电锯惊魂": 5.0, "招魂": 5.0, "沉默的羔羊": 5.0, "闪灵": 4.5, "生化危机": 4.0,
	}},
	{Nickname: "悬疑片爱好者", OpenID: "test_mystery_fan", Genres: []string{"悬疑", "惊悚"}, Ratings: map[string]float64{
		"盗梦空间": 5.0, "看不见的客人": 5.0, "七宗罪": 5.0, "东方快车": 4.5, "致命ID": 4.5,
	}},
	{Nickname: "剧情片爱好者", OpenID: "test_drama_fan", Genres: []string{"剧情", "传记"}, Ratings: map[string]float64{
		"肖申克的救赎": 5.0, "阿甘正传": 5.0, "美丽人生": 5.0, "辛德勒的名单": 5.0, "霸王别姬": 5.0,
	}},
	{Nickname: "动画片爱好者", OpenID: "test_anime_fan", Genres: []string{"动画", "冒险"}, Ratings: map[string]float64{
		"千与千寻": 5.0, "龙猫": 5.0, "你的名字": 5.0, "冰雪奇缘": 4.5, "玩具总动员": 4.5,
	}},
	{Nickname: "战争片爱好者", OpenID: "test_war_fan", Genres: []string{"战争", "动作"}, Ratings: map[string]float64{
		"拯救大兵瑞恩": 5.0, "硫磺岛来信": 5.0, "血战钢锯岭": 5.0, "集结号": 4.5, "红海行动": 4.5,
	}},
	{Nickname: "犯罪片爱好者", OpenID: "test_crime_fan", Genres: []string{"犯罪", "动作"}, Ratings: map[string]float64{
		"教父": 5.0, "美国往事": 5.0, "无间道": 5.0, "杀手不太冷": 4.5, "上帝之城": 4.5,
	}},
}

func main() {
	fmt.Println("============================================")
	fmt.Println("  Test Users Generator")
	fmt.Println("============================================")
	fmt.Println()

	if err := config.Init("config.yaml"); err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		return
	}

	var err error
	database.DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN()), &gorm.Config{})
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		return
	}

	fmt.Printf("Database: %s@%s:%d/%s\n",
		config.Cfg.MySQL.Username,
		config.Cfg.MySQL.Host,
		config.Cfg.MySQL.Port,
		config.Cfg.MySQL.Database,
	)
	fmt.Println("Connected successfully.")
	fmt.Println()

	rand.Seed(time.Now().UnixNano())

	fmt.Println("[1/4] Getting genre map...")
	genres := getGenreMap()
	fmt.Printf("  Found %d genres\n", len(genres))

	fmt.Println("[2/4] Creating test users...")
	created := 0
	for _, tu := range testUsers {
		if createTestUser(tu) {
			created++
		}
	}
	fmt.Printf("  Created %d new users\n", created)

	fmt.Println("[3/4] Getting available movies...")
	movies := getMovieMap()
	fmt.Printf("  Found %d movies\n", len(movies))

	fmt.Println("[4/4] Generating ratings...")
	genRatings(testUsers, movies, genres)

	fmt.Println()
	fmt.Println("============================================")
	fmt.Println("  Test users created successfully!")
	fmt.Println("============================================")
	fmt.Printf("  Users:  %d\n", len(testUsers))
	fmt.Println("============================================")
}

func getGenreMap() map[string]uint {
	var genreList []models.Genre
	database.DB.Find(&genreList)

	genreMap := make(map[string]uint)
	for _, g := range genreList {
		genreMap[g.Name] = g.ID
	}
	return genreMap
}

func getMovieMap() map[string]models.Movie {
	var movieList []models.Movie
	database.DB.Where("status = 1").Find(&movieList)

	movieMap := make(map[string]models.Movie)
	for _, m := range movieList {
		movieMap[m.Title] = m
	}
	return movieMap
}

func createTestUser(tu testUser) bool {
	var existing models.User
	result := database.DB.Where("open_id = ?", tu.OpenID).First(&existing)
	if result.Error == nil {
		fmt.Printf("  User %s already exists\n", tu.Nickname)
		return false
	}

	// Generate unique username
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	username := fmt.Sprintf("u%d", r.Int63n(900000)+100000)

	user := models.User{
		Username: username,
		OpenID:   tu.OpenID,
		Nickname: tu.Nickname,
		Role:    0,
		Status:  1,
	}
	if err := database.DB.Create(&user).Error; err != nil {
		fmt.Printf("  Failed to create user %s: %v\n", tu.Nickname, err)
		return false
	}

	for _, genreName := range tu.Genres {
		var genre models.Genre
		if err := database.DB.Where("name = ?", genreName).First(&genre).Error; err == nil {
			database.DB.Create(&models.UserPreference{
				UserID:  user.ID,
				GenreID: genre.ID,
				Weight:  1.0,
			})
		}
	}

	fmt.Printf("  Created user: %s\n", tu.Nickname)
	return true
}

func genRatings(users []testUser, movies map[string]models.Movie, genres map[string]uint) {
	inserted := 0
	skipped := 0

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for _, tu := range users {
		var user models.User
		if err := database.DB.Where("open_id = ?", tu.OpenID).First(&user).Error; err != nil {
			continue
		}

		for title, score := range tu.Ratings {
			movie, ok := movies[title]
			if !ok {
				skipped++
				continue
			}

			var existing models.Rating
			result := database.DB.Where("user_id = ? AND movie_id = ?", user.ID, movie.ID).First(&existing)
			if result.Error == nil {
				continue
			}

			randomHours := r.Int63n(365*24*30) + 1
			createdAt := time.Now().Add(-time.Duration(randomHours) * time.Hour)

			rating := models.Rating{
				UserID:    user.ID,
				MovieID:   movie.ID,
				Score:    score,
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}
			if err := database.DB.Create(&rating).Error; err == nil {
				inserted++
			}
		}
	}

	fmt.Printf("  Inserted %d ratings, skipped %d movies not found\n", inserted, skipped)
}