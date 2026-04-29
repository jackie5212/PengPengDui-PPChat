import { defineStore } from 'pinia'

export const useChatStore = defineStore('chat', {
  state: () => ({
    conversationList: [],
    currentConversation: null,
    messageList: {},
    unreadCount: 0
  }),

  getters: {
    list: (state) => state.conversationList,
    currentMessages: (state) => {
      const id = state.currentConversation?.id
      return id ? (state.messageList[id] || []) : []
    }
  },

  actions: {
    setConversationList(list) {
      this.conversationList = list || []
      this.unreadCount = (list || []).reduce((sum, item) => sum + (item.unread || 0), 0)
    },

    setCurrentConversation(conv) {
      this.currentConversation = conv
    },

    setMessages(conversationId, messages) {
      if (!this.messageList[conversationId]) {
        this.messageList[conversationId] = []
      }
      this.messageList[conversationId] = messages || []
    },

    appendMessage(conversationId, message) {
      if (!this.messageList[conversationId]) {
        this.messageList[conversationId] = []
      }
      this.messageList[conversationId].push(message)
    },

    clearUnread(conversationId) {
      const item = this.conversationList.find((c) => c.id === conversationId)
      if (item && item.unread) {
        const prev = item.unread
        item.unread = 0
        this.unreadCount = Math.max(0, this.unreadCount - prev)
      }
    }
  }
})
