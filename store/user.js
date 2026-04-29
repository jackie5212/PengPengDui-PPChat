import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', {
  state: () => ({
    // 无登录模式下，默认给一个本地演示用户，方便直接体验聊天/资料页
    userInfo: {
      id: 1,
      nickname: '演示用户',
      avatar: 'https://randomuser.me/api/portraits/men/11.jpg',
      gender: '男',
      city: '上海',
      intro: '这是一个本地演示账号'
    },
    profileComplete: true
  }),

  getters: {
    userId: (state) => state.userInfo?.id ?? '',
    nickname: (state) => state.userInfo?.nickname ?? '',
    avatar: (state) => state.userInfo?.avatar ?? '/static/logo.png'
  },

  actions: {
    setUserInfo(info) {
      this.userInfo = info
      this.profileComplete = !!(info?.nickname && info?.avatar)
    }
  }
})
