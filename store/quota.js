import { defineStore } from 'pinia'

/**
 * 红娘聊天额度：
 * - limit：总可激活人数额度（默认 10）
 * - used：已“有来有回”计入的会话人数（根据 conversationId 去重）
 * - activation：红娘激活后增加 limit
 *
 * 说明：
 * 1) 这里的 used 通过“进入聊天页拉取历史消息后，判断消息是否来自双方”来记录。
 * 2) 若你有后端字段（例如 conversation.hasReciprocated / mutualCount），建议用后端结果替代本地推断。
 */

const QUOTA_KEY = 'xq_red_quota'
const DEFAULT_LIMIT = 10
const DEFAULT_EXTRA_STEP = 5

function safeParseQuota(raw) {
  try {
    if (!raw || typeof raw !== 'object') return null
    const limit = Number(raw.limit)
    const usedList = Array.isArray(raw.countedConversationIds) ? raw.countedConversationIds : []
    return {
      limit: Number.isFinite(limit) && limit > 0 ? limit : DEFAULT_LIMIT,
      countedConversationIds: usedList.map((x) => String(x)).filter(Boolean)
    }
  } catch (e) {
    return null
  }
}

function loadQuota() {
  try {
    const raw = uni.getStorageSync(QUOTA_KEY)
    const parsed = safeParseQuota(raw)
    return parsed || { limit: DEFAULT_LIMIT, countedConversationIds: [] }
  } catch (e) {
    return { limit: DEFAULT_LIMIT, countedConversationIds: [] }
  }
}

function saveQuota(state) {
  try {
    uni.setStorageSync(QUOTA_KEY, {
      limit: state.limit,
      countedConversationIds: state.countedConversationIds,
    })
  } catch (e) {}
}

export const useQuotaStore = defineStore('quota', {
  state: () => loadQuota(),

  getters: {
    used: (state) => state.countedConversationIds.length,
    remaining: (state) => Math.max(0, state.limit - state.countedConversationIds.length),
    canStartNewChat: (state) => state.countedConversationIds.length < state.limit,
  },

  actions: {
    /**
     * 记录一次“有来有回”的会话。
     * @param {string|number} conversationId
     */
    recordReciprocal(conversationId) {
      if (!conversationId && conversationId !== 0) return
      const id = String(conversationId)
      if (this.countedConversationIds.includes(id)) return
      // 即使超过 limit，也只在本地计入一次（超出通常来自重复推断/数据回滚）
      this.countedConversationIds.push(id)
      saveQuota(this)
    },

    /**
     * 红娘激活额度：默认 +5，可改成你们的规则。
     * 真实项目建议：调用后端接口，把激活结果写回本地。
     */
    activate(extra = DEFAULT_EXTRA_STEP) {
      const add = Number(extra)
      const step = Number.isFinite(add) && add > 0 ? add : DEFAULT_EXTRA_STEP
      this.limit = this.limit + step
      saveQuota(this)
      return Promise.resolve({ added: step, limit: this.limit })
    },

    resetForDev() {
      this.limit = DEFAULT_LIMIT
      this.countedConversationIds = []
      saveQuota(this)
    },
  },
})

