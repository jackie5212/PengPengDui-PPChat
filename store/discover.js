import { defineStore } from 'pinia'

const defaultFilters = {
  gender: '',
  ageMin: 18,
  ageMax: 60,
  city: '',
  education: '',
  salary: '',
  marriage: ''
}

export const useDiscoverStore = defineStore('discover', {
  state: () => ({
    filter: { ...defaultFilters },
    userList: [],
    hasMore: true,
    page: 1,
    pageSize: 10
  }),

  getters: {
    currentFilter: (state) => state.filter,
    list: (state) => state.userList
  },

  actions: {
    setFilter(partial) {
      this.filter = { ...this.filter, ...partial }
      this.page = 1
      this.userList = []
      this.hasMore = true
    },

    resetFilter() {
      this.filter = { ...defaultFilters }
      this.page = 1
      this.userList = []
      this.hasMore = true
    },

    setUserList(list, append = false) {
      if (append) {
        this.userList = [...this.userList, ...(list || [])]
      } else {
        this.userList = list || []
      }
    },

    setHasMore(hasMore) {
      this.hasMore = hasMore
    },

    nextPage() {
      this.page += 1
    }
  }
})
