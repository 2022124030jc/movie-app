const { userApi } = require('./api')

/**
 * 登录与 Token 管理
 */

function checkLogin() {
  const token = wx.getStorageSync('token')
  return !!token
}

function getToken() {
  return wx.getStorageSync('token') || ''
}

function logout() {
  const app = getApp()
  app.logout()
}

function requireLogin() {
  if (!checkLogin()) {
    wx.navigateTo({ url: '/pages/login/login' })
    return false
  }
  return true
}

module.exports = {
  checkLogin,
  getToken,
  logout,
  requireLogin
}
