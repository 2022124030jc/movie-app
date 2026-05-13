const { userApi, ratingApi, favoriteApi } = require('../../utils/api')
const { requireLogin } = require('../../utils/auth')

Page({
  data: {
    userInfo: null,
    isLoggedIn: false,
    isAdmin: false,
    activeTab: 'favorites',
    favorites: [],
    ratings: [],
    favPage: 1,
    favHasMore: true,
    ratingPage: 1,
    ratingHasMore: true,
    isLoading: false,
    stats: {
      favoriteCount: 0,
      ratingCount: 0
    }
  },

  onLoad() {},

  onShow() {
    const app = getApp()
    this.setData({
      userInfo: app.globalData.userInfo,
      isLoggedIn: app.globalData.isLoggedIn,
      isAdmin: app.globalData.isAdmin
    })

    if (app.globalData.isLoggedIn) {
      this.loadUserInfo()
      this.loadCurrentTab()
    }
  },

  loadUserInfo() {
    userApi.getUserInfo().then(res => {
      const userInfo = res.data
      const app = getApp()
      app.globalData.userInfo = userInfo
      app.globalData.isAdmin = userInfo.role === 'admin'
      this.setData({
        userInfo,
        isAdmin: userInfo.role === 'admin',
        stats: {
          favoriteCount: userInfo.favorite_count || 0,
          ratingCount: userInfo.rating_count || 0
        }
      })
    }).catch(err => {
      console.error('Load user info error:', err)
    })
  },

  loadCurrentTab() {
    if (this.data.activeTab === 'favorites') {
      this.loadFavorites()
    } else {
      this.loadRatings()
    }
  },

  onTabChange(e) {
    const { tab } = e.currentTarget.dataset
    if (tab === this.data.activeTab) return
    this.setData({ activeTab: tab })
    this.loadCurrentTab()
  },

  loadFavorites() {
    if (this.data.isLoading) return
    this.setData({ isLoading: true })

    const { favPage } = this.data
    favoriteApi.getMyFavorites(favPage, 10).then(res => {
      console.log('Favorites response:', res)
      let newList = []
      if (res.data && Array.isArray(res.data.list)) {
        newList = res.data.list
      } else if (res.data && Array.isArray(res.data)) {
        newList = res.data
      }
      this.setData({
        favorites: favPage === 1 ? newList : [...this.data.favorites, ...newList],
        favPage: favPage + 1,
        favHasMore: newList.length >= 10
      })
    }).catch(err => {
      console.error('Load favorites error:', err)
    }).finally(() => {
      this.setData({ isLoading: false })
    })
  },

  loadRatings() {
    if (this.data.isLoading) return
    this.setData({ isLoading: true })

    const { ratingPage } = this.data
    ratingApi.getMyRatings(ratingPage, 10).then(res => {
      console.log('Ratings response:', res)
      let newList = []
      if (res.data && Array.isArray(res.data.list)) {
        newList = res.data.list
      } else if (res.data && Array.isArray(res.data)) {
        newList = res.data
      }
      this.setData({
        ratings: ratingPage === 1 ? newList : [...this.data.ratings, ...newList],
        ratingPage: ratingPage + 1,
        ratingHasMore: newList.length >= 10
      })
    }).catch(err => {
      console.error('Load ratings error:', err)
    }).finally(() => {
      this.setData({ isLoading: false })
    })
  },

  onReachBottom() {
    if (this.data.activeTab === 'favorites' && this.data.favHasMore) {
      this.loadFavorites()
    } else if (this.data.activeTab === 'ratings' && this.data.ratingHasMore) {
      this.loadRatings()
    }
  },

  onLogin() {
    wx.navigateTo({ url: '/pages/login/login' })
  },

  onLogout() {
    wx.showModal({
      title: '提示',
      content: '确定要退出登录吗？',
      success: (res) => {
        if (res.confirm) {
          const app = getApp()
          app.logout()
          this.setData({
            userInfo: null,
            isLoggedIn: false,
            isAdmin: false,
            favorites: [],
            ratings: [],
            favPage: 1,
            ratingPage: 1
          })
        }
      }
    })
  },

  goToAdmin(e) {
    const { page } = e.currentTarget.dataset
    wx.navigateTo({ url: `/subpackages/admin/${page}/${page}` })
  },

  goToPreference() {
    wx.navigateTo({ url: '/pages/preference/preference' })
  },

  onMovieTap(e) {
    const { id } = e.currentTarget.dataset
    wx.navigateTo({ url: `/pages/movie-detail/movie-detail?id=${id}` })
  }
})
