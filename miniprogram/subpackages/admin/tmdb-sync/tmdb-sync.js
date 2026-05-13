const { adminApi } = require('../../../utils/api')

Page({
  data: {
    keyword: '',
    results: [],
    selectedIds: [],
    loading: false,
    syncing: false,
    searched: false
  },

  onInput(e) {
    this.setData({ keyword: e.detail.value })
  },

  async onSearch() {
    const keyword = this.data.keyword.trim()
    if (!keyword) {
      wx.showToast({ title: '请输入关键词', icon: 'none' })
      return
    }
    this.setData({ loading: true, searched: true })
    try {
      const res = await adminApi.searchTMDB(keyword)
      const list = res.data?.list || res.list || []
      this.setData({ results: list, selectedIds: [] })
    } catch (e) {
      console.error('搜索失败', e)
      wx.showToast({ title: '搜索失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  toggleSelect(e) {
    const id = e.currentTarget.dataset.id
    let selected = [...this.data.selectedIds]
    const idx = selected.indexOf(id)
    if (idx > -1) {
      selected.splice(idx, 1)
    } else {
      selected.push(id)
    }
    this.setData({ selectedIds: selected })
  },

  async syncSingle(e) {
    const tmdbId = e.currentTarget.dataset.id
    wx.showLoading({ title: '同步中...' })
    try {
      await adminApi.syncFromTMDB(tmdbId)
      wx.showToast({ title: '同步成功', icon: 'success' })
    } catch (e) {
      wx.showToast({ title: '同步失败', icon: 'none' })
    } finally {
      wx.hideLoading()
    }
  },

  async batchSync() {
    const ids = this.data.selectedIds
    if (ids.length === 0) {
      wx.showToast({ title: '请先选择电影', icon: 'none' })
      return
    }
    this.setData({ syncing: true })
    wx.showLoading({ title: `同步 ${ids.length} 部电影...` })
    try {
      await adminApi.batchSyncTMDB(ids)
      wx.showToast({ title: '批量同步成功', icon: 'success' })
      this.setData({ selectedIds: [] })
    } catch (e) {
      wx.showToast({ title: '批量同步失败', icon: 'none' })
    } finally {
      this.setData({ syncing: false })
      wx.hideLoading()
    }
  },

  selectAll() {
    if (this.data.selectedIds.length === this.data.results.length) {
      this.setData({ selectedIds: [] })
    } else {
      this.setData({ selectedIds: this.data.results.map(r => r.id) })
    }
  }
})
