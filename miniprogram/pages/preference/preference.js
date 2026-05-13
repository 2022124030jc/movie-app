const { userApi, movieApi } = require('../../utils/api')
const { BASE_URL } = require('../../utils/request')

Page({
  data: {
    genres: [],
    selectedIds: [],
    loading: true,
    submitting: false,
    minSelect: 2
  },

  onLoad() {
    console.log('偏好页面加载')
    console.log('Token:', wx.getStorageSync('token'))
    this.loadGenres()
  },

  async loadGenres() {
    try {
      const res = await movieApi.getGenres()
      console.log('加载类型成功:', res)
      if (res.code === 0) {
        const genres = (res.data || []).map(g => ({ ...g, selected: false }))
        console.log('类型列表:', genres)
        this.setData({
          genres: genres,
          loading: false
        })
      }
    } catch (e) {
      console.error('加载类型失败', e)
      this.setData({ loading: false })
    }
  },

  toggleGenre(e) {
    const id = Number(e.currentTarget.dataset.id)
    console.log('切换类型, id:', id, 'type:', typeof id)
    
    const { genres } = this.data
    const newGenres = genres.map(g => {
      if (g.id === id) {
        return { ...g, selected: !g.selected }
      }
      return g
    })
    
    const selectedIds = newGenres.filter(g => g.selected).map(g => g.id)
    console.log('选中列表:', selectedIds)
    this.setData({ genres: newGenres, selectedIds })
  },

  async submitPreference() {
    const { selectedIds, minSelect } = this.data
    if (selectedIds.length < minSelect) {
      wx.showToast({ title: `请至少选择${minSelect}个类型`, icon: 'none' })
      return
    }

    console.log('提交偏好, genre_ids:', selectedIds)

    this.setData({ submitting: true })
    
    const token = wx.getStorageSync('token')
    console.log('Token存在:', !!token)

    try {
      const res = await userApi.updatePreference(selectedIds)
      console.log('设置偏好响应:', res)
      
      wx.showToast({ title: '设置成功', icon: 'success' })
      setTimeout(() => {
        wx.switchTab({ url: '/pages/index/index' })
      }, 1500)
    } catch (e) {
      console.error('设置偏好失败', e)
      wx.showToast({ title: e.message || e.errMsg || '设置失败', icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  }
})
