App({
  globalData: {
    userInfo: null,
    token: null,
    isAdmin: false,
    isLoggedIn: false,
    baseUrl: 'http://localhost:8092/api/v1'
  },

  onLaunch() {
    this.checkLoginStatus()
  },

  checkLoginStatus() {
    const token = wx.getStorageSync('token')
    const userInfo = wx.getStorageSync('userInfo')
    if (token && userInfo) {
      this.globalData.token = token
      this.globalData.userInfo = userInfo
      this.globalData.isLoggedIn = true
      this.globalData.isAdmin = userInfo.role === 'admin'
    }
  },

  setLoginInfo(token, userInfo) {
    this.globalData.token = token
    this.globalData.userInfo = userInfo
    this.globalData.isLoggedIn = true
    this.globalData.isAdmin = userInfo.role === 'admin'
    wx.setStorageSync('token', token)
    wx.setStorageSync('userInfo', userInfo)
  },

  logout() {
    this.globalData.token = null
    this.globalData.userInfo = null
    this.globalData.isLoggedIn = false
    this.globalData.isAdmin = false
    wx.removeStorageSync('token')
    wx.removeStorageSync('userInfo')
  }
})
