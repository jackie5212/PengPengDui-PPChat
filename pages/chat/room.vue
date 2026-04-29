<template>
  <view class="page">
    <scroll-view
      scroll-y
      class="msg-list"
      :scroll-into-view="scrollToId"
      scroll-with-animation
    >
      <view
        v-for="msg in messageList"
        :id="'msg-' + msg.id"
        :key="msg.id"
        class="msg-row"
        :class="msg.isSelf ? 'self' : ''"
      >
        <image
          v-if="!msg.isSelf"
          class="avatar"
          :src="targetAvatar"
          mode="aspectFill"
        />
        <view class="bubble">
          <text class="text">{{ msg.content }}</text>
        </view>
        <image
          v-if="msg.isSelf"
          class="avatar"
          :src="userStore.avatar"
          mode="aspectFill"
        />
      </view>
    </scroll-view>
    <view class="input-bar">
      <input
        v-model="inputText"
        class="input"
        :placeholder="t('chat.inputPlaceholder')"
        confirm-type="send"
        @confirm="send"
      />
      <button class="send" @click="send">{{ t('common.send') }}</button>
    </view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useUserStore } from '@/store/user.js'
import { useChatStore } from '@/store/chat.js'
import { useQuotaStore } from '@/store/quota.js'
import request from '@/utils/request.js'

const { t } = useI18n()
const userStore = useUserStore()
const chatStore = useChatStore()
const quotaStore = useQuotaStore()
const conversationId = ref('')
const targetAvatar = ref('')
const inputText = ref('')
const messageList = ref([])
const scrollToId = ref('')

onLoad((q) => {
  conversationId.value = q.id || ''
  targetAvatar.value = decodeURIComponent(q.avatar || '') || '/static/logo.png'
  chatStore.setCurrentConversation({ id: conversationId.value })
})

const fetchMessages = () => {
  if (!conversationId.value) return
  request
    .get('/api/chat/messages', { conversationId: conversationId.value })
    .then((res) => {
      const list = res?.list ?? res?.data ?? []
      // “有来有回”：同一会话里至少出现双方发送者（至少 2 个 senderId）
      const senderIds = new Set(
        (list || []).map((m) => m?.senderId).filter((x) => x !== undefined && x !== null && String(x) !== '')
      )
      if (senderIds.size >= 2) {
        quotaStore.recordReciprocal(conversationId.value)
      }
      const myId = userStore.userId
      messageList.value = list.map((m) => ({
        ...m,
        isSelf: String(m.senderId) === String(myId)
      }))
      chatStore.setMessages(conversationId.value, messageList.value)
      chatStore.clearUnread(conversationId.value)
      if (list.length) scrollToId.value = 'msg-' + list[list.length - 1].id
    })
    .catch(() => {})
}

function send() {
  const text = inputText.value?.trim()
  if (!text) return
  request
    .post('/api/chat/send', {
      conversationId: conversationId.value,
      content: text
    })
    .then((res) => {
      const msg = {
        id: res.id || Date.now(),
        content: text,
        senderId: userStore.userId,
        isSelf: true
      }
      messageList.value.push(msg)
      inputText.value = ''
      scrollToId.value = 'msg-' + msg.id
    })
    .catch((e) => uni.showToast({ title: e.message || t('chat.sendFail'), icon: 'none' }))
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.room') })
})
onMounted(() => {
  fetchMessages()
})
</script>

<style lang="scss" scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #f5f5f5;
}
.msg-list {
  flex: 1;
  padding: 24rpx;
}
.msg-row {
  display: flex;
  align-items: flex-start;
  margin-bottom: 24rpx;
  &.self {
    flex-direction: row-reverse;
    .bubble {
      background: #ff6b9d;
      color: #fff;
    }
  }
  .avatar {
    width: 72rpx;
    height: 72rpx;
    border-radius: 36rpx;
    flex-shrink: 0;
    margin: 0 16rpx;
  }
  .bubble {
    max-width: 60%;
    padding: 20rpx 24rpx;
    background: #fff;
    border-radius: 16rpx;
    .text {
      font-size: 30rpx;
    }
  }
}
.input-bar {
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  background: #fff;
  border-top: 1rpx solid #eee;
  .input {
    flex: 1;
    height: 72rpx;
    padding: 0 24rpx;
    background: #f5f5f5;
    border-radius: 36rpx;
    font-size: 28rpx;
    margin-right: 16rpx;
  }
  .send {
    padding: 0 32rpx;
    height: 72rpx;
    line-height: 72rpx;
    background: #ff6b9d;
    color: #fff;
    border: none;
    border-radius: 36rpx;
    font-size: 28rpx;
  }
}
</style>
