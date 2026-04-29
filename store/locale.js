import { defineStore } from 'pinia'
import i18n from '@/locale/index.js'
import { LOCALE_KEY } from '@/locale/index.js'

function getSaved() {
  try {
    return uni.getStorageSync(LOCALE_KEY) || 'zh'
  } catch (e) {
    return 'zh'
  }
}

export const useLocaleStore = defineStore('locale', {
  state: () => ({
    locale: getSaved(),
  }),

  getters: {
    isZh: (state) => state.locale === 'zh',
    isEn: (state) => state.locale === 'en',
  },

  actions: {
    setLocale(loc) {
      if (loc !== 'zh' && loc !== 'en') return
      this.locale = loc
      try {
        uni.setStorageSync(LOCALE_KEY, loc)
      } catch (e) {}
      i18n.global.locale = loc
    },
  },
})
