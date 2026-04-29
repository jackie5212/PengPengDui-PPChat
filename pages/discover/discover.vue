<template>
  <view class="page">
    <view class="toolbar">
      <xq-filter-panel
        :filter="discoverStore.filter"
        @confirm="onFilterConfirm"
        @reset="onFilterReset"
      />
    </view>
    <scroll-view
      scroll-y
      class="scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <view class="list">
        <xq-user-item
          v-for="item in discoverStore.userList"
          :key="item.id"
          :user="item"
          show-contact
          @click="goDetail(item.id)"
          @contact="onContact(item)"
        />
      </view>
      <view v-if="!discoverStore.hasMore && discoverStore.userList.length" class="no-more">
        {{ t('common.noMore') }}
      </view>
      <view v-else-if="loading" class="loading">{{ t('common.loading') }}</view>
      <view v-else-if="!discoverStore.userList.length && !loading" class="empty">
        {{ t('discover.empty') }}
      </view>
    </scroll-view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useDiscoverStore } from '@/store/discover.js'
import { useQuotaStore } from '@/store/quota.js'
import request from '@/utils/request.js'
import XqFilterPanel from '@/components/xq-filter-panel/xq-filter-panel.vue'
import XqUserItem from '@/components/xq-user-item/xq-user-item.vue'

const { t } = useI18n()
const discoverStore = useDiscoverStore()
const quotaStore = useQuotaStore()
const loading = ref(false)
const refreshing = ref(false)

function fetchList(append = false) {
  if (loading.value) return
  if (append && !discoverStore.hasMore) return
  loading.value = true
  const { filter, page, pageSize } = discoverStore
  request
    .get('/api/discover/list', { ...filter, page, pageSize })
    .then((res) => {
      const rows = res?.list ?? res?.data ?? []
      discoverStore.setUserList(rows, append)
      discoverStore.setHasMore(rows.length >= pageSize)
      if (rows.length >= pageSize) discoverStore.nextPage()
    })
    .catch(() => {})
    .finally(() => {
      loading.value = false
      refreshing.value = false
    })
}

function loadMore() {
  fetchList(true)
}

function onRefresh() {
  refreshing.value = true
  discoverStore.resetFilter()
  discoverStore.nextPage()
  fetchList(false)
}

function onFilterConfirm(partial) {
  discoverStore.setFilter(partial)
  fetchList(false)
}

function onFilterReset() {
  discoverStore.resetFilter()
  fetchList(false)
}

function goDetail(id) {
  uni.navigateTo({ url: `/pages/detail/detail?id=${id}` })
}

async function onContact(user) {
  // 红娘额度限制：当“有来有回”计入的人数达到 limit 时，拦截继续联系新朋友
  if (!quotaStore.canStartNewChat) {
    const ok = await new Promise((resolve) => {
      uni.showModal({
        title: t('red.title'),
        content: t('red.prompt'),
        confirmText: t('red.activate'),
        cancelText: t('common.cancel'),
        success: (res) => resolve(!!res.confirm),
      })
    })
    if (!ok) return
    try {
      const { added } = await quotaStore.activate()
      uni.showToast({ title: t('red.activated', { n: added }), icon: 'none' })
    } catch (e) {
      // activate 内部也会做本地兜底，这里仅提示
    }
  }

  request
    .post('/api/chat/create', { targetUserId: user.id })
    .then((res) => {
      uni.navigateTo({
        url: `/pages/chat/room?id=${res.conversationId}&nickname=${encodeURIComponent(user.nickname || '')}&avatar=${encodeURIComponent(user.avatar || '')}`
      })
    })
    .catch((e) => uni.showToast({ title: e.message || t('discover.contactFail'), icon: 'none' }))
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.discover') })
})
onMounted(() => {
  if (!discoverStore.userList.length) fetchList(false)
})
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f5f5f5;
  display: flex;
  flex-direction: column;
}
.toolbar {
  background: #fff;
  padding: 16rpx 24rpx;
  border-bottom: 1rpx solid #eee;
}
.scroll {
  flex: 1;
  height: calc(100vh - 120rpx);
}
.list {
  padding: 24rpx;
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}
.no-more,
.loading,
.empty {
  text-align: center;
  padding: 32rpx;
  color: #999;
  font-size: 28rpx;
}
</style>
