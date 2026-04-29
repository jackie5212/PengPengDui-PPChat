<template>
  <view class="page" v-if="user">
    <image class="cover" :src="user.avatar || '/static/logo.png'" mode="aspectFill" />
    <view class="card">
      <view class="head">
        <text class="nickname">{{ user.nickname || t('common.user') }}</text>
        <text class="meta">{{ user.gender }} · {{ ageText }}</text>
        <text class="city" v-if="user.city">{{ user.city }}</text>
      </view>
      <view class="intro" v-if="user.intro">
        <text>{{ user.intro }}</text>
      </view>
      <view class="tags" v-if="tags.length">
        <text v-for="(t, i) in tags" :key="i" class="tag">{{ t }}</text>
      </view>
      <view class="actions">
        <xq-contact-btn :user="user" @contact="onContact" />
      </view>
    </view>
  </view>
  <view v-else-if="loading" class="loading">{{ t('common.loading') }}</view>
  <view v-else class="empty">{{ t('detail.userNotExist') }}</view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useQuotaStore } from '@/store/quota.js'
import request from '@/utils/request.js'
import XqContactBtn from '@/components/xq-contact-btn/xq-contact-btn.vue'

const { t } = useI18n()
const user = ref(null)
const loading = ref(true)
const quotaStore = useQuotaStore()

const ageText = computed(() => {
  if (!user.value?.birthday) return ''
  const birth = new Date(user.value.birthday)
  const now = new Date()
  let age = now.getFullYear() - birth.getFullYear()
  const m = now.getMonth() - birth.getMonth()
  if (m < 0 || (m === 0 && now.getDate() < birth.getDate())) age--
  const suffix = t('detail.ageSuffix')
  return suffix ? age + suffix : String(age)
})

const tags = computed(() => {
  const u = user.value
  if (!u) return []
  const arr = []
  if (u.education) arr.push(u.education)
  if (u.salary) arr.push(u.salary)
  if (u.marriage) arr.push(u.marriage)
  return arr
})

async function onContact() {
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
    } catch (e) {}
  }

  request
    .post('/api/chat/create', { targetUserId: user.value.id })
    .then((res) => {
      uni.navigateTo({
        url: `/pages/chat/room?id=${res.conversationId}&nickname=${encodeURIComponent(user.value.nickname || '')}&avatar=${encodeURIComponent(user.value.avatar || '')}`
      })
    })
    .catch((e) => uni.showToast({ title: e.message || t('detail.contactFail'), icon: 'none' }))
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.detail') })
})
onLoad((q) => {
  const id = q.id
  if (!id) {
    loading.value = false
    return
  }
  request
    .get('/api/user/detail', { id })
    .then((res) => {
      user.value = res?.data ?? res ?? null
    })
    .catch(() => {})
    .finally(() => (loading.value = false))
})
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f5f5f5;
}
.cover {
  width: 100%;
  height: 520rpx;
  background: #ddd;
}
.card {
  margin: -60rpx 24rpx 0;
  padding: 32rpx;
  background: #fff;
  border-radius: 24rpx;
  box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.06);
  .head {
    .nickname {
      font-size: 40rpx;
      font-weight: bold;
      display: block;
    }
    .meta {
      font-size: 28rpx;
      color: #666;
      margin-top: 8rpx;
      display: block;
    }
    .city {
      font-size: 26rpx;
      color: #999;
      margin-top: 4rpx;
      display: block;
    }
  }
  .intro {
    margin-top: 24rpx;
    padding-top: 24rpx;
    border-top: 1rpx solid #f0f0f0;
    font-size: 28rpx;
    color: #666;
    line-height: 1.6;
  }
  .tags {
    margin-top: 24rpx;
    display: flex;
    flex-wrap: wrap;
    gap: 16rpx;
    .tag {
      padding: 8rpx 20rpx;
      background: #fff0f5;
      color: #ff6b9d;
      font-size: 24rpx;
      border-radius: 24rpx;
    }
  }
  .actions {
    margin-top: 40rpx;
  }
}
.loading,
.empty {
  text-align: center;
  padding: 80rpx;
  color: #999;
  font-size: 28rpx;
}
</style>
