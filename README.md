# Movie App - 基于协同过滤算法的电影个性化推荐社区小程序

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | 微信小程序原生开发 |
| 后端 | Go 1.21 + Gin + GORM |
| 数据库 | MySQL 8.0 (UTF8MB4) |
| 缓存 | Redis 7.0 |
| 认证 | JWT |
| 外部数据 | [TMDB API](https://www.themoviedb.org/) |

## 项目结构

```
movie-app/
├── server/                    # Go 后端
│   ├── config/                # 配置管理 (config.yaml)
│   ├── controller/            # HTTP 控制器
│   ├── service/               # 业务逻辑层
│   ├── repository/            # 数据访问层
│   ├── models/                # 数据模型
│   ├── pkg/                   # 公共包
│   │   ├── tmdb/              # TMDB API 客户端
│   │   ├── database/          # 数据库连接
│   │   └── logger/            # 日志
│   ├── middleware/            # 中间件 (CORS/JWT/日志)
│   ├── router/                # 路由
│   ├── tasks/                 # 定时任务
│   └── cmd/                   # CLI 工具
│       ├── import_tmdb/       # TMDB 电影导入工具
│       └── import_movielens/  # MovieLens 数据导入工具 (旧)
├── miniprogram/               # 微信小程序前端
│   ├── pages/                 # 页面
│   ├── components/            # 组件 (movie-card/rating-stars)
│   ├── subpackages/admin/     # 管理员子包
│   └── utils/                 # 工具函数
└── docs/                      # 文档
```

## 快速开始

### 1. 环境准备

- Go 1.21+
- MySQL 8.0+
- Redis 7.0+
- 微信开发者工具

### 2. 数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE movie_community DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;
```

### 3. 获取 TMDB API Key

1. 注册 [TMDB](https://www.themoviedb.org/) 账号（免费）
2. 进入 [API 设置页](https://www.themoviedb.org/settings/api)
3. 申请 API Key (Developer)，即时通过

### 4. 配置后端

编辑 `server/config.yaml`：

```yaml
mysql:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your_password      # 也可用环境变量 MYSQL_PASSWORD
  database: movie_community

redis:
  host: 127.0.0.1
  port: 6379
  password: your_password      # 也可用环境变量 REDIS_PASSWORD

jwt:
  secret: your_jwt_secret      # 也可用环境变量 JWT_SECRET

wechat:
  app_id: wx_your_app_id       # 也可用环境变量 WECHAT_APP_ID
  app_secret: your_app_secret  # 也可用环境变量 WECHAT_APP_SECRET

tmdb:
  api_key: your_tmdb_api_key   # 也可用环境变量 TMDB_API_KEY
```

> 所有敏感字段均支持环境变量覆盖，见配置文件中的 `BindEnv` 注释。

### 5. 导入电影数据

后端启动后会自动建表，然后运行导入工具：

```bash
cd server

# 按分类拉取（popular/top_rated/now_playing/upcoming），默认每个分类 5 页 (~400部)
go run ./cmd/import_tmdb/

# 自定义参数
go run ./cmd/import_tmdb/ -pages 10 -c 8    # 每个分类 10 页，8 并发
go run ./cmd/import_tmdb/ -ids-only -ids movies.txt  # 仅从文件导入指定 ID
```

**参数说明：**

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-pages` | 5 | 每个分类拉取页数 (每页 20 部) |
| `-c` | 5 | 并发请求数 |
| `-ids` | "" | TMDB ID 文件路径 (每行一个 ID) |
| `-ids-only` | false | 仅导入文件中的 ID |

> 导入工具内置限速 (~4 req/s)，无需担心触发 TMDB API 限制。
> 重复运行安全，已存在的电影会自动跳过。

### 6. 启动后端

```bash
cd server
go run .
# 或编译后运行
go build -o movie-app.exe . && ./movie-app.exe
```

后端默认监听 `http://localhost:8092`。

### 7. 启动小程序

1. 用微信开发者工具打开 `miniprogram/` 目录
2. 填入你的 AppID（或使用测试号）
3. 编译运行

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/movie/list` | 电影列表 (分页/搜索/类型筛选) |
| GET | `/api/v1/movie/detail/:id` | 电影详情 |
| GET | `/api/v1/movie/genres` | 类型列表 |
| GET | `/api/v1/movie/hot` | 热门电影 |
| POST | `/api/v1/user/login` | 微信登录 |
| GET | `/api/v1/user/info` | 用户信息 |

## 电影数据管理

项目使用 TMDB 作为电影数据源，架构为 **TMDB → 本地 MySQL → 用户查询**：

- 管理员通过后台接口或 CLI 工具从 TMDB 同步电影
- 电影数据（封面、简介、评分等）存储在本地 MySQL
- 用户浏览时直接查库，不依赖 TMDB API
- 数据库中存储的是 TMDB 相对路径，API 返回时自动拼接完整图片 URL

## 环境变量

| 变量 | 对应配置 |
|------|----------|
| `MYSQL_PASSWORD` | mysql.password |
| `REDIS_PASSWORD` | redis.password |
| `JWT_SECRET` | jwt.secret |
| `WECHAT_APP_ID` | wechat.app_id |
| `WECHAT_APP_SECRET` | wechat.app_secret |
| `TMDB_API_KEY` | tmdb.api_key |