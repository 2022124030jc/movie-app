const { get, post, put, del } = require('./request')

// ========== 用户相关 ==========
const userApi = {
  // 用户登录
  login: (username, password) => post('/user/login', { username, password }),
  // 用户注册
  register: (username, password) => post('/user/register', { username, password }),
  // 获取用户信息
  getUserInfo: () => get('/user/profile'),
  // 更新用户偏好
  updatePreference: (genreIds) => post('/user/preferences', { genre_ids: genreIds }),
  // 获取用户偏好
  getPreference: () => get('/user/preferences')
}

// ========== 电影相关 ==========
const movieApi = {
  // 获取电影列表（带筛选）
  getMovieList: (params) => get('/movie/list', params),
  // 获取电影详情
  getMovieDetail: (id) => get(`/movie/detail/${id}`),
  // 获取电影类型列表
  getGenres: () => get('/movie/genres'),
  // 获取热门电影
  getPopularMovies: (page = 1, pageSize = 10) => get('/movie/hot', { page, pageSize }),
  // 获取最新电影
  getLatestMovies: (page = 1, pageSize = 10) => get('/movie/list', { page, pageSize, orderBy: 'latest' }),
  // 搜索电影
  searchMovies: (keyword, page = 1, pageSize = 10) => get('/movie/list', { keyword, page, pageSize })
}

// ========== 推荐相关 ==========
const recommendApi = {
  // 获取个性化推荐列表
  getRecommendations: (limit = 20) => get('/recommendation/list', { limit })
}

// ========== 评分相关 ==========
const ratingApi = {
  // 提交评分
  submitRating: (movieId, score) => post('/interaction/rating', { movie_id: movieId, score }),
  // 获取我的评分列表
  getMyRatings: (page = 1, pageSize = 10) => get('/interaction/ratings', { page, pageSize }),
  // 获取电影的评分信息（用户自己的评分）
  getMovieRating: (movieId) => get(`/interaction/rating/${movieId}`)
}

// ========== 收藏相关 ==========
const favoriteApi = {
  // 切换收藏状态
  toggleFavorite: (movieId) => post('/interaction/favorite', { movie_id: movieId }),
  // 获取我的收藏列表
  getMyFavorites: (page = 1, pageSize = 10) => get('/interaction/favorites', { page, pageSize }),
  // 检查是否已收藏
  checkFavorite: (movieId) => get(`/interaction/favorite/${movieId}`)
}

// ========== 评论相关 ==========
const commentApi = {
  // 获取电影评论列表
  getMovieComments: (movieId, page = 1, pageSize = 10) => get(`/interaction/comments/${movieId}`, { page, pageSize }),
  // 提交评论
  submitComment: (movieId, content, rating) => post('/interaction/comment', { movie_id: movieId, content, rating }),
  // 删除评论
  deleteComment: (commentId) => del(`/interaction/comment/${commentId}`),
  // 点赞评论
  likeComment: (commentId) => post(`/interaction/comment/${commentId}/like`),
  // 取消点赞
  unlikeComment: (commentId) => del(`/interaction/comment/${commentId}/like`)
}

// ========== 管理员相关 ==========
const adminApi = {
  // 电影管理
  getAllMovies: (page = 1, pageSize = 20) => get('/admin/movies', { page, pageSize }),
  createMovie: (data) => post('/admin/movies', data),
  updateMovie: (id, data) => put(`/admin/movies/${id}`, data),
  deleteMovie: (id) => del(`/admin/movies/${id}`),
  // 评论管理
  getAllComments: (page = 1, pageSize = 20) => get('/admin/comments', { page, pageSize }),
  deleteCommentAdmin: (commentId) => del(`/admin/comments/${commentId}`),
  // TMDB 同步
  syncFromTMDB: (tmdbId) => post('/admin/tmdb/sync', { tmdbId }),
  searchTMDB: (keyword) => get('/admin/tmdb/search', { keyword }),
  batchSyncTMDB: (tmdbIds) => post('/admin/tmdb/batch-sync', { tmdbIds }),
  // 推荐刷新
  refreshRecommendations: () => post('/admin/recommendation/refresh')
}

module.exports = {
  userApi,
  movieApi,
  recommendApi,
  ratingApi,
  favoriteApi,
  commentApi,
  adminApi
}
