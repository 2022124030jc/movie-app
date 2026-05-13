# API 接口文档

## 基本信息

- **Base URL**：`http://localhost:8080/api/v1`
- **通信协议**：HTTP/HTTPS
- **数据格式**：JSON
- **鉴权方式**：JWT Bearer Token

## 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 错误码定义

| code | 说明 |
|------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 未授权（未登录） |
| 1003 | 权限不足（非管理员） |
| 1004 | 资源不存在 |
| 1005 | 重复操作 |
| 2001 | 服务器内部错误 |
| 2002 | 数据库错误 |
| 2003 | Redis 错误 |
| 3001 | 微信接口调用失败 |
| 3002 | TMDB 接口调用失败 |

---

## 1. 用户模块

### 1.1 微信登录

**POST** `/user/login`

> 小程序调用 wx.login 获取 code，发送到后端换取 token。

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| code | string | 是 | 微信登录凭证 |

**请求示例**：
```json
{
  "code": "0a3rXs000xxxxx"
}
```

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "is_new": true,
    "user_info": {
      "id": 1,
      "nickname": "",
      "avatar": "",
      "role": 0
    }
  }
}
```

**后端流程**：
1. 调用微信 `code2Session` 接口获取 `openid`
2. 查询/创建用户记录
3. 生成 JWT Token（有效期 7 天）
4. 返回 token 和用户信息，`is_new=true` 时前端跳转偏好选择页

---

### 1.2 获取用户信息

**GET** `/user/profile`

**请求头**：`Authorization: Bearer {token}`

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "nickname": "电影爱好者",
    "avatar": "https://example.com/avatar.jpg",
    "gender": 1,
    "role": 0,
    "is_new": false,
    "preferences": [
      {"genre_id": 1, "name": "动作"},
      {"genre_id": 3, "name": "喜剧"}
    ],
    "stats": {
      "rating_count": 15,
      "favorite_count": 8,
      "comment_count": 5
    }
  }
}
```

---

### 1.3 更新用户信息

**PUT** `/user/profile`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| nickname | string | 否 | 昵称 |
| avatar | string | 否 | 头像URL |
| gender | int | 否 | 性别 0-未知 1-男 2-女 |

---

### 1.4 设置用户偏好

**POST** `/user/preferences`

> 新用户首次登录后选择偏好类型，至少 2 个。

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| genre_ids | []int | 是 | 类型ID数组，至少2个 |

**请求示例**：
```json
{
  "genre_ids": [1, 3, 5]
}
```

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": null
}
```

**后端逻辑**：
1. 校验 genre_ids 长度 ≥ 2
2. 清除旧偏好，写入新偏好
3. 更新 `users.is_new = 0`
4. 触发冷启动推荐计算

---

### 1.5 获取用户偏好

**GET** `/user/preferences`

**请求头**：`Authorization: Bearer {token}`

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "genres": [
      {"id": 1, "name": "动作", "name_en": "Action", "icon": "action"},
      {"id": 3, "name": "喜剧", "name_en": "Comedy", "icon": "comedy"}
    ]
  }
}
```

---

## 2. 电影模块

### 2.1 获取电影列表

**GET** `/movies`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20，最大50 |
| genre_id | int | 否 | 按类型筛选 |
| sort | string | 否 | 排序：popularity(默认)/rating/release_date/local_rating |
| keyword | string | 否 | 搜索关键词（模糊匹配标题） |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "tmdb_id": 550,
        "title": "搏击俱乐部",
        "poster_path": "https://image.tmdb.org/t/p/w500/xxx.jpg",
        "release_date": "1999-10-15",
        "vote_average": 8.4,
        "local_rating": 4.5,
        "local_rate_count": 120,
        "favorite_count": 89,
        "genres": ["动作", "剧情"],
        "is_hot": true
      }
    ],
    "total": 200,
    "page": 1,
    "page_size": 20
  }
}
```

---

### 2.2 获取电影详情

**GET** `/movies/:id`

**请求头**：`Authorization: Bearer {token}`（可选，登录后返回用户评分/收藏状态）

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "tmdb_id": 550,
    "title": "搏击俱乐部",
    "original_title": "Fight Club",
    "overview": "一个普通的白领...",
    "poster_path": "https://image.tmdb.org/t/p/w500/xxx.jpg",
    "backdrop_path": "https://image.tmdb.org/t/p/w780/xxx.jpg",
    "release_date": "1999-10-15",
    "runtime": 139,
    "vote_average": 8.4,
    "vote_count": 26000,
    "popularity": 61.42,
    "local_rating": 4.5,
    "local_rate_count": 120,
    "favorite_count": 89,
    "comment_count": 45,
    "genres": [
      {"id": 1, "name": "动作"},
      {"id": 7, "name": "剧情"}
    ],
    "user_rating": 4.0,
    "is_favorited": true
  }
}
```

---

### 2.3 获取电影类型列表

**GET** `/genres`

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {"id": 1, "tmdb_id": 28, "name": "动作", "name_en": "Action", "icon": "action"},
    {"id": 2, "tmdb_id": 12, "name": "冒险", "name_en": "Adventure", "icon": "adventure"}
  ]
}
```

---

### 2.4 获取热门电影

**GET** `/movies/hot`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| limit | int | 否 | 数量，默认10，最大30 |

---

## 3. 评分模块

### 3.1 提交/修改评分

**POST** `/ratings`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| movie_id | int | 是 | 电影ID |
| score | float | 是 | 评分 1.0-5.0，支持0.5步进 |

**请求示例**：
```json
{
  "movie_id": 1,
  "score": 4.5
}
```

**后端逻辑**：
1. 校验评分范围 [1.0, 5.0]
2. UPSERT 评分记录
3. 重新计算电影的 `local_rating` 和 `local_rate_count`
4. 清除相关 Redis 缓存
5. 异步触发推荐结果更新

---

### 3.2 获取用户评分列表

**GET** `/ratings/my`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20 |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "movie_id": 1,
        "title": "搏击俱乐部",
        "poster_path": "https://...",
        "score": 4.5,
        "rated_at": "2024-01-15 10:30:00"
      }
    ],
    "total": 15,
    "page": 1,
    "page_size": 20
  }
}
```

---

### 3.3 删除评分

**DELETE** `/ratings/:movie_id`

**请求头**：`Authorization: Bearer {token}`

---

## 4. 收藏模块

### 4.1 添加/取消收藏

**POST** `/favorites/toggle`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| movie_id | int | 是 | 电影ID |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "is_favorited": true
  }
}
```

**后端逻辑**：
1. 查询当前收藏状态
2. 已收藏 → 删除收藏；未收藏 → 添加收藏
3. 更新电影的 `favorite_count`

---

### 4.2 获取收藏列表

**GET** `/favorites/my`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20 |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "movie_id": 1,
        "title": "搏击俱乐部",
        "poster_path": "https://...",
        "local_rating": 4.5,
        "favorited_at": "2024-01-15 10:30:00"
      }
    ],
    "total": 8,
    "page": 1,
    "page_size": 20
  }
}
```

---

## 5. 评论模块

### 5.1 发布评论

**POST** `/comments`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| movie_id | int | 是 | 电影ID |
| content | string | 是 | 评论内容，1-500字 |
| parent_id | int | 否 | 父评论ID，回复时传入 |

**请求示例**：
```json
{
  "movie_id": 1,
  "content": "这部电影太棒了！布拉德·皮特演技炸裂！",
  "parent_id": 0
}
```

---

### 5.2 获取电影评论列表

**GET** `/comments/movie/:movie_id`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20 |
| sort | string | 否 | 排序：latest(默认)/hot |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user": {
          "id": 1,
          "nickname": "电影爱好者",
          "avatar": "https://..."
        },
        "content": "这部电影太棒了！",
        "like_count": 12,
        "replies": [
          {
            "id": 2,
            "user": {
              "id": 2,
              "nickname": "影迷小王",
              "avatar": "https://..."
            },
            "content": "确实，经典之作！",
            "like_count": 3,
            "created_at": "2024-01-15 11:00:00"
          }
        ],
        "created_at": "2024-01-15 10:30:00"
      }
    ],
    "total": 45,
    "page": 1,
    "page_size": 20
  }
}
```

---

### 5.3 删除评论

**DELETE** `/comments/:id`

**请求头**：`Authorization: Bearer {token}`

> 用户只能删除自己的评论，管理员可删除任意评论。

---

### 5.4 点赞评论

**POST** `/comments/:id/like`

**请求头**：`Authorization: Bearer {token}`

---

## 6. 推荐模块

### 6.1 获取首页推荐

**GET** `/recommendations`

**请求头**：`Authorization: Bearer {token}`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20 |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "sections": [
      {
        "type": "hot",
        "title": "热门推荐",
        "movies": [
          {
            "id": 1,
            "title": "搏击俱乐部",
            "poster_path": "https://...",
            "local_rating": 4.5,
            "reason": ""
          }
        ]
      },
      {
        "type": "cf",
        "title": "猜你喜欢",
        "movies": [
          {
            "id": 5,
            "title": "肖申克的救赎",
            "poster_path": "https://...",
            "local_rating": 4.8,
            "reason": "因为和你口味相似的用户都喜欢这部电影"
          }
        ]
      },
      {
        "type": "discover",
        "title": "冷门佳片",
        "movies": [
          {
            "id": 20,
            "title": "海蒂和爷爷",
            "poster_path": "https://...",
            "local_rating": 4.6,
            "reason": "评分很高但知道的人不多"
          }
        ]
      }
    ]
  }
}
```

**推荐策略**：
- **热门推荐**（40%）：按 `is_hot + popularity + local_rating` 排序
- **猜你喜欢**（40%）：协同过滤推荐结果，来源于 `recommendations` 表
- **冷门佳片**（20%）：高评分 + 低评分人数 + 用户未看过

**冷启动处理**（新用户/评分不足）：
- 根据用户偏好类型推荐该类型下的高分电影
- 来源于 `recommend:cold:{uid}` Redis 缓存

---

### 6.2 获取相似用户

**GET** `/recommendations/similar-users`

**请求头**：`Authorization: Bearer {token}`

> 展示与当前用户口味最相似的用户列表（算法可视化功能）。

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "user_id": 5,
      "nickname": "影迷小王",
      "avatar": "https://...",
      "similarity": 0.85,
      "common_count": 12
    }
  ]
}
```

---

## 7. 管理员模块

> 所有管理员接口需要 `role=1` 权限，通过管理员中间件校验。

### 7.1 电影管理

#### 7.1.1 添加电影

**POST** `/admin/movies`

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tmdb_id | int | 否 | TMDB电影ID |
| title | string | 是 | 电影名称 |
| original_title | string | 否 | 原始名称 |
| overview | string | 否 | 电影简介 |
| poster_path | string | 否 | 海报地址 |
| backdrop_path | string | 否 | 背景图地址 |
| release_date | string | 否 | 上映日期 YYYY-MM-DD |
| runtime | int | 否 | 时长(分钟) |
| genre_ids | []int | 否 | 类型ID数组 |

---

#### 7.1.2 编辑电影

**PUT** `/admin/movies/:id`

（参数同添加电影）

---

#### 7.1.3 删除电影（下架）

**DELETE** `/admin/movies/:id`

> 软删除，将 `status` 设为 0。

---

#### 7.1.4 TMDB 搜索

**GET** `/admin/tmdb/search`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| keyword | string | 是 | 搜索关键词 |
| page | int | 否 | 页码，默认1 |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "tmdb_id": 550,
        "title": "搏击俱乐部",
        "original_title": "Fight Club",
        "overview": "...",
        "poster_path": "/pB8BM7pdSp6B6Ih7QZ4DrQ3PmJK.jpg",
        "release_date": "1999-10-15",
        "vote_average": 8.4,
        "genre_ids": [28, 18],
        "already_exists": false
      }
    ],
    "total": 5,
    "page": 1
  }
}
```

---

#### 7.1.5 从 TMDB 导入电影

**POST** `/admin/tmdb/import`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tmdb_ids | []int | 是 | TMDB电影ID数组，最多20个 |

**后端逻辑**：
1. 逐个调用 TMDB API 获取电影详情
2. 映射 TMDB 类型 → 本地 genres
3. 写入 movies + movie_genres
4. 已存在的 tmdb_id 跳过

---

#### 7.1.6 TMDB 批量同步

**POST** `/admin/tmdb/sync`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| type | string | 是 | popular/top_rated/now_playing |
| pages | int | 否 | 同步页数，默认1，每页20部 |

---

### 7.2 评论管理

#### 7.2.1 获取评论列表（管理视角）

**GET** `/admin/comments`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页数量 |
| status | int | 否 | 状态筛选 0-已删除 1-正常 2-审核中 |

---

#### 7.2.2 审核评论

**PUT** `/admin/comments/:id/review`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| status | int | 是 | 1-通过 0-删除 |

---

#### 7.2.3 删除评论

**DELETE** `/admin/comments/:id`

---

### 7.3 数据统计

#### 7.3.1 获取统计概览

**GET** `/admin/stats/overview`

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_users": 1200,
    "total_movies": 850,
    "total_ratings": 15000,
    "total_comments": 3200,
    "today_new_users": 15,
    "today_new_ratings": 120,
    "today_new_comments": 45,
    "active_users_7d": 320
  }
}
```

---

#### 7.3.2 获取评分分布

**GET** `/admin/stats/rating-distribution`

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "distribution": [
      {"score": "1.0", "count": 120},
      {"score": "1.5", "count": 85},
      {"score": "2.0", "count": 230},
      {"score": "2.5", "count": 310},
      {"score": "3.0", "count": 1200},
      {"score": "3.5", "count": 2100},
      {"score": "4.0", "count": 4500},
      {"score": "4.5", "count": 3800},
      {"score": "5.0", "count": 2655}
    ]
  }
}
```

---

#### 7.3.3 获取用户活跃度

**GET** `/admin/stats/user-activity`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| days | int | 否 | 最近天数，默认7 |

**响应示例**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "dates": ["2024-01-09", "2024-01-10", "2024-01-11"],
    "new_users": [12, 15, 8],
    "active_users": [120, 135, 98],
    "new_ratings": [340, 280, 410]
  }
}
```

---

## 路由总览

```
/api/v1
├── /user
│   ├── POST   /login              # 微信登录
│   ├── GET    /profile            # 获取个人信息    [Auth]
│   ├── PUT    /profile            # 更新个人信息    [Auth]
│   ├── GET    /preferences        # 获取偏好        [Auth]
│   └── POST   /preferences        # 设置偏好        [Auth]
│
├── /movies
│   ├── GET    /                   # 电影列表
│   ├── GET    /hot                # 热门电影
│   ├── GET    /:id                # 电影详情
│   └── /genres
│       └── GET /                  # 类型列表
│
├── /ratings
│   ├── POST   /                   # 提交评分        [Auth]
│   ├── GET    /my                 # 我的评分        [Auth]
│   └── DELETE /:movie_id          # 删除评分        [Auth]
│
├── /favorites
│   ├── POST   /toggle             # 切换收藏        [Auth]
│   └── GET    /my                 # 我的收藏        [Auth]
│
├── /comments
│   ├── POST   /                   # 发布评论        [Auth]
│   ├── GET    /movie/:movie_id    # 电影评论列表
│   ├── DELETE /:id                # 删除评论        [Auth]
│   └── POST   /:id/like           # 点赞评论        [Auth]
│
├── /recommendations
│   ├── GET    /                   # 首页推荐        [Auth]
│   └── GET    /similar-users      # 相似用户        [Auth]
│
└── /admin                                          [Auth + Admin]
    ├── /movies
    │   ├── POST   /               # 添加电影
    │   ├── PUT    /:id            # 编辑电影
    │   └── DELETE /:id            # 删除电影
    ├── /tmdb
    │   ├── GET    /search         # TMDB搜索
    │   ├── POST   /import         # 导入电影
    │   └── POST   /sync           # 批量同步
    ├── /comments
    │   ├── GET    /               # 评论列表
    │   ├── PUT    /:id/review     # 审核评论
    │   └── DELETE /:id            # 删除评论
    └── /stats
        ├── GET    /overview       # 统计概览
        ├── GET    /rating-distribution  # 评分分布
        └── GET    /user-activity  # 用户活跃度
```

---

## 中间件说明

### Auth 中间件
- 从 `Authorization` Header 中提取 JWT Token
- 验证 Token 有效性和过期时间
- 将 `user_id` 和 `role` 注入到 Gin Context

### Admin 中间件
- 依赖 Auth 中间件
- 校验 `role == 1`
- 非管理员返回 `code: 1003`

### CORS 中间件
- 允许小程序域名跨域
- 配置允许的请求方法和头部

### Logger 中间件
- 记录请求方法、路径、状态码、耗时
- 错误请求记录请求体

### RateLimit 中间件
- 基于 IP 的限流
- 默认 100 req/min
