const { userApi } = require('../../utils/api')

Page({
  data: {
    username: '',
    password: '',
    confirmPassword: '',
    isRegistering: false
  },

  onUsernameInput(e) {
    this.setData({ username: e.detail.value })
  },

  onPasswordInput(e) {
    this.setData({ password: e.detail.value })
  },

  onConfirmPasswordInput(e) {
    this.setData({ confirmPassword: e.detail.value })
  },

  onRegister() {
    if (this.data.isRegistering) return

    const { username, password, confirmPassword } = this.data

    if (!username) {
      wx.showToast({ title: '请输入用户名', icon: 'none' })
      return
    }
    if (username.length < 3 || username.length > 32) {
      wx.showToast({ title: '用户名长度为3-32位', icon: 'none' })
      return
    }
    if (!password) {
      wx.showToast({ title: '请输入密码', icon: 'none' })
      return
    }
    if (password.length < 6) {
      wx.showToast({ title: '密码至少6位', icon: 'none' })
      return
    }
    if (password !== confirmPassword) {
      wx.showToast({ title: '两次密码不一致', icon: 'none' })
      return
    }

    this.setData({ isRegistering: true })

    userApi.register(username, password)
      .then(res => {
        const app = getApp()
        const { token, is_new, user_info } = res.data
        app.setLoginInfo(token, user_info)

        wx.showToast({ title: '注册成功', icon: 'success' })
        setTimeout(() => {
          wx.redirectTo({ url: '/pages/preference/preference' })
        }, 1500)
      })
      .catch(err => {
        console.error('Register error:', err)
        wx.showToast({ title: err.message || err.msg || '注册失败', icon: 'none' })
      })
      .finally(() => {
        this.setData({ isRegistering: false })
      })
  },

  onLogin() {
    wx.navigateBack()
  }
})
