Component({
  properties: {
    score: {
      type: Number,
      value: 0,
      observer: 'updateStars'
    },
    max: {
      type: Number,
      value: 10
    },
    size: {
      type: String,
      value: 'medium' // small, medium, large
    },
    readonly: {
      type: Boolean,
      value: false
    }
  },

  data: {
    stars: [],
    internalScore: 0
  },

  lifetimes: {
    attached() {
      this.updateStars()
    }
  },

  methods: {
    updateStars() {
      const { score, max } = this.data
      const normalizedScore = (score / max) * 5
      const stars = []

      for (let i = 1; i <= 5; i++) {
        if (normalizedScore >= i) {
          stars.push('full')
        } else if (normalizedScore >= i - 0.5) {
          stars.push('half')
        } else {
          stars.push('empty')
        }
      }

      this.setData({
        stars,
        internalScore: score
      })
    },

    onStarTap(e) {
      if (this.data.readonly) return

      const { index } = e.currentTarget.dataset
      const { max } = this.data
      const newScore = ((index + 1) / 5) * max

      this.setData({ internalScore: newScore })
      this.updateStars()

      this.triggerEvent('change', { score: newScore })
    }
  }
})
