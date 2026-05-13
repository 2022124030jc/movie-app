const { adminApi } = require('../../../utils/api')

Page({
  data: {
    comments: [],
    page: 1,
    pageSize: 20,
    total: 0,
    loading: false,
    hasMore: true
  },

  onLoad() {
    this.loadComments()
  },

  onPullDownRefresh() {
    this.setData({ page: 1, comments: [], hasMore: true })
    this.loadComments().then(() => wx.stopPullDownRefresh())
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadComments()
    }
  },

  async loadComments() {
    if (this.data.loading) return
    this.setData({ loading: true })
    try {
      const res = await adminApi.getAllComments(this.data.page, this.data.pageSize)
      const list = res.data?.list || res.list || []
      const total = res.data?.total || res.total || 0
      this.setData({
        comments: this.data.page === 1 ? list : [...this.data.comments, ...list],
        total,
        page: this.data.page + 1,
        hasMore: this.data.comments.length + list.length < total
      })
    } catch (e) {
      console.error('加载评论失败', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  deleteComment(e) {
    const { id, index } = e.currentTarget.dataset
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条评论吗？',
      confirmColor: '#e94560',
      success: async (res) => {
        if (res.confirm) {
          try {
            await adminApi.deleteCommentAdmin(id)
            const comments = [...this.data.comments]
            comments.splice(index, 1)
            this.setData({ comments, total: this.data.total - 1 })
            wx.showToast({ title: '已删除', icon: 'success' })
          } catch (e) {
            wx.showToast({ title: '删除失败', icon: 'none' })
          }
        }
      }
    })
  },

  formatTime(e) {
    const ts = e
    if (!ts) return ''
    const d = new Date(ts)
    return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`
  }
})
