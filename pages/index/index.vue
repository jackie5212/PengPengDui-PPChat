<template>
  <view class="page">
    <view class="header">
      <text class="title">{{ t('index.title') }}</text>
      <text class="subtitle">{{ t('index.subtitle') }}</text>
    </view>
    <scroll-view
      v-if="list.length"
      scroll-y
      class="scroll"
      @scrolltolower="loadMore"
    >
      <view class="list">
        <xq-user-item
          v-for="item in list"
          :key="item.id"
          :user="item"
          @click="goDetail(item.id)"
        />
      </view>
      <view v-if="!hasMore && list.length" class="no-more">{{ t('common.noMore') }}</view>
    </scroll-view>
    <view v-else-if="loading" class="loading">{{ t('common.loading') }}</view>
    <view v-else class="empty">
      <text>{{ t('index.empty') }}</text>
      <button class="btn" @click="goDiscover">{{ t('index.goDiscover') }}</button>
    </view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import request from '@/utils/request.js'
import XqUserItem from '@/components/xq-user-item/xq-user-item.vue'

const { t } = useI18n()
const list = ref([])
const loading = ref(false)
const hasMore = ref(true)
const page = ref(1)

function fetchList() {
  if (loading.value || !hasMore.value) return
  loading.value = true
  request
    .get('/api/recommend/list', { page: page.value, pageSize: 10 })
    .then((res) => {
      const rows = res?.list ?? res?.data ?? []
      list.value = page.value === 1 ? rows : [...list.value, ...rows]
      hasMore.value = (rows.length || 0) >= 10
      if (rows.length) page.value++
    })
    .catch(() => {})
    .finally(() => (loading.value = false))
}

function loadMore() {
  fetchList()
}

function goDetail(id) {
  uni.navigateTo({ url: `/pages/detail/detail?id=${id}` })
}

function goDiscover() {
  uni.switchTab({ url: '/pages/discover/discover' })
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.recommend') })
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
.header {
  padding: 32rpx 32rpx 24rpx;
  background: linear-gradient(135deg, #ff6b9d 0%, #ffa07a 100%);
  color: #fff;
  .title {
    font-size: 40rpx;
    font-weight: bold;
    display: block;
  }
  .subtitle {
    font-size: 26rpx;
    opacity: 0.9;
    margin-top: 8rpx;
    display: block;
  }
}
.scroll {
  height: calc(100vh - 200rpx);
}
.list {
  padding: 24rpx;
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}
.loading,
.no-more {
  text-align: center;
  padding: 32rpx;
  color: #999;
  font-size: 28rpx;
}
.empty {
  padding: 80rpx 32rpx;
  text-align: center;
  color: #999;
  .btn {
    margin-top: 32rpx;
    background: #ff6b9d;
    color: #fff;
    border: none;
  }
}
</style>
