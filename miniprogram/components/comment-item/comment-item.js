const app = getApp()

Component({
  properties: {
    comment: {
      type: Object,
      value: {}
    },
    showActions: {
      type: Boolean,
      value: true
    }
  },

  data: {
    isLiked: false,
    likeCount: 0,
    canDelete: false
  },

  lifetimes: {
    attached() {
      const { comment } = this.data
      const userInfo = app.globalData.userInfo

      this.setData({
        isLiked: comment.isLiked || false,
        likeCount: comment.likeCount || 0,
        canDelete: userInfo && (userInfo.id === comment.userId || userInfo.role === 'admin')
      })
    }
  },

  methods: {
    onLike() {
      if (!this.data.showActions) return

      const { isLiked, likeCount } = this.data
      const newIsLiked = !isLiked
      const newLikeCount = newIsLiked ? likeCount + 1 : likeCount - 1

      this.setData({
        isLiked: newIsLiked,
        likeCount: newLikeCount
      })

      this.triggerEvent('like', {
        commentId: this.data.comment.id,
        isLiked: newIsLiked
      })
    },

    onDelete() {
      wx.showModal({
        title: '确认删除',
        content: '确定要删除这条评论吗？',
        success: (res) => {
          if (res.confirm) {
            this.triggerEvent('delete', {
              commentId: this.data.comment.id
            })
          }
        }
      })
    },

    formatTime(timestamp) {
      if (!timestamp) return ''

      const now = Date.now()
      const diff = now - timestamp
      const minute = 60 * 1000
      const hour = 60 * minute
      const day = 24 * hour

      if (diff < minute) {
        return '刚刚'
      } else if (diff < hour) {
        return `${Math.floor(diff / minute)}分钟前`
      } else if (diff < day) {
        return `${Math.floor(diff / hour)}小时前`
      } else if (diff < 7 * day) {
        return `${Math.floor(diff / day)}天前`
      } else {
        const date = new Date(timestamp)
        return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
      }
    }
  }
})
