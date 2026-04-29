<template>
  <view class="user-item" @click="$emit('click')">
    <image class="avatar" :src="user.avatar || '/static/logo.png'" mode="aspectFill" />
    <view class="info">
      <view class="row">
        <text class="nickname">{{ user.nickname || t('common.user') }}</text>
        <text class="meta">{{ user.gender }} · {{ ageText }}</text>
      </view>
      <text class="intro" v-if="user.intro">{{ user.intro }}</text>
      <view class="city" v-if="user.city">
        <text class="icon">📍</text>
        <text>{{ user.city }}</text>
      </view>
      <view v-if="showContact" class="btn-wrap">
        <xq-contact-btn :user="user" size="small" @contact="$emit('contact', $event)" />
      </view>
    </view>
  </view>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import XqContactBtn from '@/components/xq-contact-btn/xq-contact-btn.vue'

const { t } = useI18n()

const props = defineProps({
  user: {
    type: Object,
    default: () => ({})
  },
  showContact: {
    type: Boolean,
    default: false
  }
})

defineEmits(['click', 'contact'])

const ageText = computed(() => {
  const u = props.user
  if (!u?.birthday) return ''
  const birth = new Date(u.birthday)
  const now = new Date()
  let age = now.getFullYear() - birth.getFullYear()
  const m = now.getMonth() - birth.getMonth()
  if (m < 0 || (m === 0 && now.getDate() < birth.getDate())) age--
  const suffix = t('detail.ageSuffix')
  return suffix ? age + suffix : String(age)
})
</script>

<style lang="scss" scoped>
.user-item {
  display: flex;
  padding: 24rpx;
  background: #fff;
  border-radius: 16rpx;
  box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.04);
  .avatar {
    width: 160rpx;
    height: 160rpx;
    border-radius: 16rpx;
    flex-shrink: 0;
    margin-right: 24rpx;
  }
  .info {
    flex: 1;
    min-width: 0;
    .row {
      display: flex;
      align-items: baseline;
      gap: 16rpx;
    }
    .nickname {
      font-size: 32rpx;
      font-weight: bold;
    }
    .meta {
      font-size: 24rpx;
      color: #999;
    }
    .intro {
      font-size: 26rpx;
      color: #666;
      margin-top: 12rpx;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    .city {
      font-size: 24rpx;
      color: #999;
      margin-top: 12rpx;
      .icon {
        margin-right: 4rpx;
      }
    }
    .btn-wrap {
      margin-top: 16rpx;
    }
  }
}
</style>
