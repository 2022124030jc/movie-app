const { movieApi, recommendApi } = require('../../utils/api')
const { checkLogin } = require('../../utils/auth')

Page({
  data: {
    recommendations: [],
    popularMovies: [],
    latestMovies: [],
    page: 1,
    pageSize: 10,
    hasMore: true,
    isLoading: false,
    isLoadingPopular: true,
    isLoadingLatest: true,
    isLoggedIn: false
  },

  onLoad() {
    this.setData({ isLoggedIn: checkLogin() })
    this.loadRecommendations()
    this.loadPopularMovies()
    this.loadLatestMovies()
  },

  onShow() {
    const loggedIn = checkLogin()
    if (loggedIn !== this.data.isLoggedIn) {
      this.setData({ isLoggedIn: loggedIn })
      if (loggedIn) {
        this.setData({ page: 1, recommendations: [], hasMore: true })
        this.loadRecommendations()
      }
    }
  },

  onPullDownRefresh() {
    this.setData({
      page: 1,
      recommendations: [],
      hasMore: true
    })

    Promise.all([
      this.loadRecommendations(),
      this.loadPopularMovies(),
      this.loadLatestMovies()
    ]).finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.isLoading) {
      this.loadRecommendations()
    }
  },

  loadRecommendations() {
    if (this.data.isLoading) return Promise.resolve()
    this.setData({ isLoading: true })

    const { page, pageSize } = this.data
    const api = this.data.isLoggedIn
      ? recommendApi.getRecommendations(pageSize)
      : movieApi.getPopularMovies(page, pageSize)

    return api.then(res => {
      let newList = []
      if (res.data && Array.isArray(res.data)) {
        newList = res.data
      } else if (res.data && Array.isArray(res.data.list)) {
        newList = res.data.list
      }
      
      // 标准化数据：推荐返回的是 {movie, score, source} 结构
      newList = newList.map(item => {
        if (item.movie) {
          return {
            id: item.movie.id,
            title: item.movie.title,
            poster_url: item.movie.poster_path || item.movie.posterUrl,
            vote_average: item.movie.vote_average || item.movie.VoteAverage,
            popularity: item.movie.popularity,
          }
        }
        return item
      })

      this.setData({
        recommendations: page === 1 ? newList : [...this.data.recommendations, ...newList],
        page: page + 1,
        hasMore: newList.length >= pageSize
      })
    }).catch(err => {
      console.error('Load recommendations error:', err)
    }).finally(() => {
      this.setData({ isLoading: false })
    })
  },

  loadPopularMovies() {
    this.setData({ isLoadingPopular: true })
    return movieApi.getPopularMovies(1, 6).then(res => {
      this.setData({
        popularMovies: res.data.list || res.data || []
      })
    }).catch(err => {
      console.error('Load popular movies error:', err)
    }).finally(() => {
      this.setData({ isLoadingPopular: false })
    })
  },

  loadLatestMovies() {
    this.setData({ isLoadingLatest: true })
    return movieApi.getLatestMovies(1, 6).then(res => {
      this.setData({
        latestMovies: res.data.list || res.data || []
      })
    }).catch(err => {
      console.error('Load latest movies error:', err)
    }).finally(() => {
      this.setData({ isLoadingLatest: false })
    })
  },

  goToDetail(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({ url: `/pages/movie-detail/movie-detail?id=${id}` })
  },

  goToMore(e) {
    const { type } = e.currentTarget.dataset
    wx.switchTab({ url: '/pages/movie-list/movie-list' })
  },

  goToSearch() {
    wx.navigateTo({ url: '/pages/movie-list/movie-list?focus=search' })
  }
})
