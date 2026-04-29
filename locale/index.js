import { createI18n } from 'vue-i18n'
import zh from './zh.js'
import en from './en.js'

const LOCALE_KEY = 'xq_locale'

function getSavedLocale() {
  try {
    return uni.getStorageSync(LOCALE_KEY) || 'zh'
  } catch (e) {
    return 'zh'
  }
}

const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: getSavedLocale(),
  fallbackLocale: 'zh',
  messages: {
    zh,
    en,
  },
})

export { LOCALE_KEY }
export default i18n
