const { movieApi, ratingApi, favoriteApi, commentApi } = require('../../utils/api')
const { requireLogin } = require('../../utils/auth')

Page({
  data: {
    movie: null,
    comments: [],
    isFavorited: false,
    myRating: 0,
    ratingStats: null,
    commentText: '',
    commentPage: 1,
    commentPageSize: 10,
    hasMoreComments: true,
    isLoadingComments: false,
    isSubmitting: false,
    showRatingModal: false
  },

  onLoad(options) {
    const { id } = options
    if (!id) {
      wx.showToast({ title: '参数错误', icon: 'none' })
      return
    }
    this.movieId = id
    this.loadMovieDetail()
    this.loadComments()
    this.checkLoginState()
  },

  onShow() {
    this.checkLoginState()
  },

  checkLoginState() {
    const app = getApp()
    if (app.globalData.isLoggedIn) {
      this.checkFavoriteStatus()
      this.loadMyRating()
    }
  },

  loadMovieDetail() {
    movieApi.getMovieDetail(this.movieId).then(res => {
      console.log('Movie detail response:', res)
      const movie = res.data.movie || res.data
      
      // 处理genres数据，将对象数组转换为字符串数组
      if (movie.genres && Array.isArray(movie.genres)) {
        movie.genres = movie.genres.map(genre => genre.name || genre.name_en || '')
      }
      
      this.setData({ movie: movie })
      wx.setNavigationBarTitle({ title: movie?.title || '电影详情' })
    }).catch(err => {
      console.error('Load movie detail error:', err)
      wx.showToast({ title: '加载失败', icon: 'none' })
    })
  },

  checkFavoriteStatus() {
    favoriteApi.checkFavorite(this.movieId).then(res => {
      this.setData({ isFavorited: res.data.is_favorited || false })
    }).catch(() => {})
  },

  loadMyRating() {
    ratingApi.getMovieRating(this.movieId).then(res => {
      this.setData({
        ratingStats: res.data,
        myRating: res.data.my_rating || 0
      })
    }).catch(() => {})
  },

  loadComments() {
    if (this.data.isLoadingComments) return
    this.setData({ isLoadingComments: true })

    const { commentPage, commentPageSize } = this.data
    commentApi.getMovieComments(this.movieId, commentPage, commentPageSize).then(res => {
      const newComments = res.data.list || res.data || []
      this.setData({
        comments: commentPage === 1 ? newComments : [...this.data.comments, ...newComments],
        commentPage: commentPage + 1,
        hasMoreComments: newComments.length >= commentPageSize
      })
    }).catch(err => {
      console.error('Load comments error:', err)
    }).finally(() => {
      this.setData({ isLoadingComments: false })
    })
  },

  onReachBottom() {
    if (this.data.hasMoreComments && !this.data.isLoadingComments) {
      this.loadComments()
    }
  },

  onToggleFavorite() {
    if (!requireLogin()) return

    const { isFavorited } = this.data

    favoriteApi.toggleFavorite(this.movieId).then(() => {
      this.setData({ isFavorited: !isFavorited })
      wx.showToast({
        title: isFavorited ? '已取消收藏' : '已收藏',
        icon: 'success'
      })
    }).catch(err => {
      console.error('Toggle favorite error:', err)
      wx.showToast({ title: '操作失败', icon: 'none' })
    })
  },

  onShowRatingModal() {
    if (!requireLogin()) return
    this.setData({ showRatingModal: true })
  },

  onCloseRatingModal() {
    this.setData({ showRatingModal: false })
  },

  onRatingChange(e) {
    this.setData({ myRating: e.detail.score })
  },

  onSubmitRating() {
    const { myRating } = this.data
    if (myRating <= 0) {
      wx.showToast({ title: '请选择评分', icon: 'none' })
      return
    }

    ratingApi.submitRating(this.movieId, myRating).then(() => {
      wx.showToast({ title: '评分成功', icon: 'success' })
      this.setData({ showRatingModal: false })
      this.loadMovieDetail()
      this.loadMyRating()
    }).catch(err => {
      console.error('Submit rating error:', err)
      wx.showToast({ title: '评分失败', icon: 'none' })
    })
  },

  onCommentInput(e) {
    this.setData({ commentText: e.detail.value })
  },

  onSubmitComment() {
    if (!requireLogin()) return

    const { commentText } = this.data
    if (!commentText.trim()) {
      wx.showToast({ title: '请输入评论内容', icon: 'none' })
      return
    }

    this.setData({ isSubmitting: true })
    commentApi.submitComment(this.movieId, commentText.trim()).then(() => {
      wx.showToast({ title: '评论成功', icon: 'success' })
      this.setData({
        commentText: '',
        comments: [],
        commentPage: 1,
        hasMoreComments: true
      })
      this.loadComments()
    }).catch(err => {
      console.error('Submit comment error:', err)
      wx.showToast({ title: '评论失败', icon: 'none' })
    }).finally(() => {
      this.setData({ isSubmitting: false })
    })
  },

  onLikeComment(e) {
    if (!requireLogin()) return
    const { id, liked } = e.detail
    const request = liked
      ? commentApi.unlikeComment(id)
      : commentApi.likeComment(id)

    request.then(() => {
      const comments = this.data.comments.map(c => {
        if (c.id === id) {
          return {
            ...c,
            liked: !liked,
            likeCount: liked ? c.likeCount - 1 : c.likeCount + 1
          }
        }
        return c
      })
      this.setData({ comments })
    }).catch(() => {})
  },

  onShareAppMessage() {
    const { movie } = this.data
    return {
      title: movie ? `推荐电影：${movie.title}` : '影视推荐',
      path: `/pages/movie-detail/movie-detail?id=${this.movieId}`
    }
  }
})
