const { movieApi } = require('../../utils/api')

Page({
  data: {
    movieList: [],
    genres: [],
    selectedGenreId: 0,
    searchKeyword: '',
    page: 1,
    pageSize: 10,
    hasMore: true,
    isLoading: false,
    isSearching: false,
    sortBy: 'popular',
    sortOptions: [
      { value: 'popular', label: '最热' },
      { value: 'latest', label: '最新' },
      { value: 'rating', label: '评分' }
    ],
    // 主要类型（常用）
    mainGenres: [],
    // 其他类型
    otherGenres: []
  },

  onLoad(options) {
    this.loadGenres()
    this.loadMovieList()

    if (options && options.focus === 'search') {
      this.setData({ isSearching: true })
    }
  },

  onPullDownRefresh() {
    this.resetList()
    this.loadMovieList().finally(() => {
      wx.stopPullDownRefresh()
    })
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.isLoading) {
      this.loadMovieList()
    }
  },

  loadGenres() {
    movieApi.getGenres().then(res => {
      const genres = res.data || []
      
      // 分类标签：主要类型和其他类型
      const mainGenres = []
      const otherGenres = []
      
      genres.forEach(genre => {
        // 主要类型：电影数量较多的类型
        if ([1, 2, 3, 4, 5, 6, 7, 8, 13, 14, 15, 16].includes(genre.id)) {
          mainGenres.push(genre)
        } else {
          otherGenres.push(genre)
        }
      })
      
      this.setData({
        genres: genres,
        mainGenres: mainGenres,
        otherGenres: otherGenres
      })
    }).catch(err => {
      console.error('Load genres error:', err)
    })
  },

  loadMovieList() {
    if (this.data.isLoading) return Promise.resolve()
    this.setData({ isLoading: true })

    const { page, pageSize, selectedGenreId, searchKeyword, sortBy } = this.data

    let request
    if (searchKeyword) {
      request = movieApi.searchMovies(searchKeyword, page, pageSize)
    } else {
      request = movieApi.getMovieList({
        page,
        pageSize,
        genre_id: selectedGenreId || undefined,
        order_by: sortBy === 'latest' ? 'newest' : sortBy
      })
    }

    return request.then(res => {
      const newList = res.data.list || res.data || []
      this.setData({
        movieList: page === 1 ? newList : [...this.data.movieList, ...newList],
        page: page + 1,
        hasMore: newList.length >= pageSize
      })
    }).catch(err => {
      console.error('Load movies error:', err)
    }).finally(() => {
      this.setData({ isLoading: false })
    })
  },

  resetList() {
    this.setData({
      movieList: [],
      page: 1,
      hasMore: true
    })
  },

  onGenreSelect(e) {
    const { genreid } = e.currentTarget.dataset
    const currentId = this.data.selectedGenreId
    this.setData({
      selectedGenreId: genreid === currentId ? 0 : genreid
    })
    this.resetList()
    this.loadMovieList()
  },

  onSortChange(e) {
    const { sort } = e.currentTarget.dataset
    if (sort === this.data.sortBy) return
    this.setData({ sortBy: sort })
    this.resetList()
    this.loadMovieList()
  },

  onSearchInput(e) {
    this.setData({ searchKeyword: e.detail.value })
  },

  onSearch() {
    this.resetList()
    this.loadMovieList()
  },

  onSearchClear() {
    this.setData({
      searchKeyword: '',
      isSearching: false
    })
    this.resetList()
    this.loadMovieList()
  },

  onSearchFocus() {
    this.setData({ isSearching: true })
  },

  onSearchCancel() {
    this.setData({
      searchKeyword: '',
      isSearching: false
    })
    this.resetList()
    this.loadMovieList()
  },

  // 切换显示所有标签
  toggleAllGenres() {
    this.setData({
      showAllGenres: !this.data.showAllGenres
    })
  }
})
