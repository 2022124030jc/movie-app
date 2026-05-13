const app = getApp()

const BASE_URL = 'http://localhost:8092/api/v1'

/**
 * 封装 wx.request
 * - 自动携带 token
 * - 统一错误处理
 * - 支持 loading 提示
 */
function request(options) {
  const { url, method = 'GET', data = {}, header = {}, showLoading = true, showError = true } = options

  return new Promise((resolve, reject) => {
    if (showLoading) {
      wx.showLoading({ title: '加载中...', mask: true })
    }

    const token = wx.getStorageSync('token')
    const requestHeader = {
      'Content-Type': 'application/json',
      ...header
    }
    if (token) {
      requestHeader['Authorization'] = `Bearer ${token}`
    }

    wx.request({
      url: `${BASE_URL}${url}`,
      method,
      data,
      header: requestHeader,
      success(res) {
        if (showLoading) wx.hideLoading()

        if (res.statusCode === 200) {
          if (res.data.code === 0 || res.data.code === 200) {
            resolve(res.data)
          } else {
            if (showError) {
              wx.showToast({ title: res.data.message || '请求失败', icon: 'none' })
            }
            reject(res.data)
          }
        } else if (res.statusCode === 401) {
          // Token 过期或未授权
          app.logout()
          wx.showToast({ title: '登录已过期，请重新登录', icon: 'none' })
          setTimeout(() => {
            wx.navigateTo({ url: '/pages/login/login' })
          }, 1500)
          reject(res.data)
        } else if (res.statusCode === 403) {
          wx.showToast({ title: '没有权限', icon: 'none' })
          reject(res.data)
        } else {
          if (showError) {
            wx.showToast({ title: `服务器错误(${res.statusCode})`, icon: 'none' })
          }
          reject(res.data)
        }
      },
      fail(err) {
        if (showLoading) wx.hideLoading()
        if (showError) {
          wx.showToast({ title: '网络异常，请检查网络', icon: 'none' })
        }
        reject(err)
      }
    })
  })
}

function get(url, data, options = {}) {
  return request({ url, method: 'GET', data, ...options })
}

function post(url, data, options = {}) {
  return request({ url, method: 'POST', data, ...options })
}

function put(url, data, options = {}) {
  return request({ url, method: 'PUT', data, ...options })
}

function del(url, data, options = {}) {
  return request({ url, method: 'DELETE', data, ...options })
}

module.exports = { request, get, post, put, del, BASE_URL }
