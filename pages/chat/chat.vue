<template>
  <view class="page">
    <scroll-view v-if="list.length" scroll-y class="scroll">
      <view
        v-for="item in list"
        :key="item.id"
        class="conv-item"
        @click="goRoom(item)"
      >
        <image class="avatar" :src="item.avatar || '/static/logo.png'" mode="aspectFill" />
        <view class="content">
          <view class="row">
            <text class="name">{{ item.nickname || t('common.user') }}</text>
            <text class="time">{{ item.updateTime || '' }}</text>
          </view>
          <text class="last-msg">{{ item.lastMessage || t('chat.lastMsg') }}</text>
        </view>
        <view v-if="item.unread" class="unread">{{ item.unread > 99 ? '99+' : item.unread }}</view>
      </view>
    </scroll-view>
    <view v-else-if="loading" class="loading">{{ t('common.loading') }}</view>
    <view v-else class="empty">
      <text>{{ t('chat.emptyTip') }}</text>
    </view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useChatStore } from '@/store/chat.js'
import request from '@/utils/request.js'

const { t } = useI18n()
const chatStore = useChatStore()
const list = ref([])
const loading = ref(false)

function fetchList() {
  loading.value = true
  request
    .get('/api/chat/conversations')
    .then((res) => {
      const rows = res?.list ?? res?.data ?? []
      list.value = rows
      chatStore.setConversationList(rows)
    })
    .catch(() => {})
    .finally(() => (loading.value = false))
}

function goRoom(item) {
  uni.navigateTo({
    url: `/pages/chat/room?id=${item.id}&nickname=${encodeURIComponent(item.nickname || '')}&avatar=${encodeURIComponent(item.avatar || '')}`
  })
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.chat') })
})
onMounted(() => {
  fetchList()
})
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f5f5f5;
}
.scroll {
  height: 100vh;
}
.conv-item {
  display: flex;
  align-items: center;
  padding: 24rpx 32rpx;
  background: #fff;
  border-bottom: 1rpx solid #f0f0f0;
  position: relative;
  .avatar {
    width: 96rpx;
    height: 96rpx;
    border-radius: 48rpx;
    margin-right: 24rpx;
  }
  .content {
    flex: 1;
    min-width: 0;
    .row {
      display: flex;
      justify-content: space-between;
      margin-bottom: 8rpx;
    }
    .name {
      font-size: 32rpx;
      font-weight: 500;
    }
    .time {
      font-size: 24rpx;
      color: #999;
    }
    .last-msg {
      font-size: 28rpx;
      color: #666;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
  .unread {
    position: absolute;
    top: 24rpx;
    right: 32rpx;
    background: #ff6b9d;
    color: #fff;
    font-size: 22rpx;
    min-width: 36rpx;
    height: 36rpx;
    line-height: 36rpx;
    text-align: center;
    border-radius: 18rpx;
  }
}
.loading,
.empty {
  text-align: center;
  padding: 80rpx 32rpx;
  color: #999;
  font-size: 28rpx;
}
</style>
