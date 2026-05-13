const { userApi } = require('../../utils/api')

Page({
  data: {
    username: '',
    password: '',
    isLoggingIn: false
  },

  onLoad() {},

  onUsernameInput(e) {
    this.setData({ username: e.detail.value })
  },

  onPasswordInput(e) {
    this.setData({ password: e.detail.value })
  },

  onLogin() {
    if (this.data.isLoggingIn) return

    const { username, password } = this.data
    if (!username) {
      wx.showToast({ title: '请输入用户名', icon: 'none' })
      return
    }
    if (!password) {
      wx.showToast({ title: '请输入密码', icon: 'none' })
      return
    }

    this.setData({ isLoggingIn: true })

    userApi.login(username, password)
      .then(res => {
        const app = getApp()
        const { token, is_new, user_info } = res.data
        app.setLoginInfo(token, user_info)

        if (is_new) {
          wx.redirectTo({ url: '/pages/preference/preference' })
        } else {
          wx.navigateBack({
            fail() {
              wx.switchTab({ url: '/pages/index/index' })
            }
          })
        }
      })
      .catch(err => {
        console.error('Login error:', err)
        wx.showToast({ title: '用户名或密码错误', icon: 'none' })
      })
      .finally(() => {
        this.setData({ isLoggingIn: false })
      })
  },

  onRegister() {
    wx.navigateTo({ url: '/pages/register/register' })
  },

  onSkip() {
    wx.navigateBack({
      fail() {
        wx.switchTab({ url: '/pages/index/index' })
      }
    })
  }
})
