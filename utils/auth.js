const TOKEN_KEY = 'xq_token'

export function getToken() {
  try {
    return uni.getStorageSync(TOKEN_KEY) || ''
  } catch (e) {
    return ''
  }
}

export function setToken(token) {
  try {
    uni.setStorageSync(TOKEN_KEY, token || '')
  } catch (e) {}
}

export function removeToken() {
  try {
    uni.removeStorageSync(TOKEN_KEY)
  } catch (e) {}
}

export function isLoggedIn() {
  return !!getToken()
}
