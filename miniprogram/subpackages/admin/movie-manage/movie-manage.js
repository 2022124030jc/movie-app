const { adminApi } = require('../../../utils/api')

Page({
  data: {
    movies: [],
    page: 1,
    pageSize: 20,
    total: 0,
    loading: false,
    hasMore: true
  },

  onLoad() {
    this.loadMovies()
  },

  onPullDownRefresh() {
    this.setData({ page: 1, movies: [], hasMore: true })
    this.loadMovies().then(() => wx.stopPullDownRefresh())
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadMovies()
    }
  },

  async loadMovies() {
    if (this.data.loading) return
    this.setData({ loading: true })
    try {
      const { page, pageSize } = this.data
      const res = await adminApi.getAllMovies(page, pageSize)
      if (res.code === 0) {
        const newMovies = res.data.list || res.data || []
        this.setData({
          movies: page === 1 ? newMovies : [...this.data.movies, ...newMovies],
          page: page + 1,
          hasMore: newMovies.length >= pageSize,
          total: res.data.total || 0
        })
      }
    } catch (e) {
      console.error('加载电影列表失败', e)
    } finally {
      this.setData({ loading: false })
    }
  },

  deleteMovie(e) {
    const { id, title } = e.currentTarget.dataset
    wx.showModal({
      title: '确认删除',
      content: `确定要删除电影「${title}」吗？`,
      confirmColor: '#e94560',
      success: async (res) => {
        if (res.confirm) {
          try {
            const result = await adminApi.deleteMovie(id)
            if (result.code === 0) {
              wx.showToast({ title: '删除成功', icon: 'success' })
              this.setData({ page: 1, movies: [], hasMore: true })
              this.loadMovies()
            } else {
              wx.showToast({ title: result.msg || '删除失败', icon: 'none' })
            }
          } catch (e) {
            wx.showToast({ title: '操作失败', icon: 'none' })
          }
        }
      }
    })
  },

  goToDetail(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({ url: `/pages/movie-detail/movie-detail?id=${id}` })
  }
})
