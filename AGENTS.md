# AGENTS.md

## Project Overview

WeChat miniprogram for movie recommendations using **User-based Collaborative Filtering**. Backend is Go 1.21 + Gin + GORM with MySQL/Redis.

```
movie-app/
├── server/           # Go backend (Gin + GORM)
│   ├── cmd/          # CLI tools (import_movielens)
│   ├── config/       # Viper config loading
│   ├── controller/   # HTTP handlers
│   ├── service/      # Business logic
│   ├── repository/   # Data access
│   ├── models/       # GORM models (AutoMigrate on startup)
│   ├── pkg/          # Shared packages (tmdb/, database/, logger/)
│   ├── middleware/   # Auth, CORS, Logger
│   ├── router/       # Gin router setup
│   └── tasks/        # Cron jobs (similarity calc, hot refresh)
├── miniprogram/      # WeChat miniprogram (native)
│   ├── pages/        # Main pages (index, movie-list, my, login, preference)
│   └── subpackages/admin/  # Admin subpackage
└── docs/            # Chinese documentation
```

## Running the Backend

```bash
cd server
go run .                    # Starts on :8092 (config.yaml)
go build -o movie-app.exe . # Build binary

# CLI tools
go run ./cmd/import_movielens/  # Import MovieLens dataset + sample users/ratings
```

## Configuration

Edit `server/config.yaml`. All sensitive fields support env var overrides:
- `MYSQL_PASSWORD`, `REDIS_PASSWORD`, `JWT_SECRET`
- `WECHAT_APP_ID`, `WECHAT_APP_SECRET`
- `TMDB_API_KEY`

Server port is in `config.yaml` (default 8092), NOT 8080.

## Database

- **MySQL 8.0**: `movie_community` database (UTF8MB4). GORM AutoMigrate runs on startup.
- **Redis 7.0**: Caches recommendations, hot movies, user similarities.

## TMDB Data Sync

TMDB API key required. Data sync via:
1. Admin panel in miniprogram (sync by category or search)
2. CLI tool at `cmd/import_tmdb/` (see README for params)

Image URLs use TMDB relative paths - client wraps with `https://image.tmdb.org/t/p/`.

## Miniprogram

- Open `miniprogram/` directory in WeChat DevTools
- `project.private.config.json` for local overrides
- Admin features in `subpackages/admin/` (requires `role=1` user)

## Key Architecture Notes

1. **Layered Architecture**: Controller → Service → Repository (3-tier)
2. **Recommendation**: User-based CF with cosine similarity. Cron jobs compute `user_similarities` table daily at 2 AM
3. **Cold Start**: New users get genre-preference-based recommendations until they rate 5+ movies
4. **JWT Auth**: Token-based, 7-day expiry. Admin endpoints require `role=1`
5. **TMDB Images**: Stored as relative paths, full URL constructed via `pkg/tmdb/client.go:GetImageURL()`

## API Base

`http://localhost:8092/api/v1` (per config.yaml)

## Docs

Chinese docs in `docs/` cover API, database schema, recommendation algorithm, and deployment.
