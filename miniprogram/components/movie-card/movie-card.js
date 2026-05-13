Component({
  properties: {
    movie: {
      type: Object,
      value: {}
    },
    showRating: {
      type: Boolean,
      value: true
    }
  },

  methods: {
    onTap() {
      const { id } = this.data.movie
      if (id) {
        wx.navigateTo({
          url: `/pages/movie-detail/movie-detail?id=${id}`
        })
      }
    },

    onError(e) {
      console.error('Image load error:', e)
    }
  }
})
