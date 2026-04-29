<template>
  <view class="page">
    <view class="header">
      <view class="user" @click="goProfile">
        <image class="avatar" :src="userStore.avatar" mode="aspectFill" />
        <view class="info">
          <text class="nickname">{{ userStore.nickname || t('user.notSet') }}</text>
          <text class="tip">{{ t('mine.editProfile') }}</text>
        </view>
        <text class="arrow">›</text>
      </view>
    </view>
    <view class="menu">
      <view class="item" @click="goProfile">
        <text class="label">{{ t('mine.profile') }}</text>
        <text class="arrow">›</text>
      </view>
      <view class="item" @click="goChat">
        <text class="label">{{ t('mine.myMessage') }}</text>
        <text class="badge" v-if="chatStore.unreadCount">{{ chatStore.unreadCount }}</text>
        <text class="arrow">›</text>
      </view>
      <view class="item">
        <text class="label">{{ t('mine.settings') }}</text>
        <text class="arrow">›</text>
      </view>
      <view class="item">
        <text class="label">{{ t('red.quota') }}</text>
        <text class="value">{{ quotaStore.used }}/{{ quotaStore.limit }}</text>
        <text class="arrow">›</text>
      </view>
      <view class="item" v-if="quotaStore.remaining <= 0" @click="onActivateQuota">
        <text class="label">{{ t('red.activate') }}</text>
        <text class="arrow">›</text>
      </view>
      <view class="item" @click="showLangPicker = true">
        <text class="label">{{ t('mine.language') }}</text>
        <text class="value">{{ localeStore.locale === 'zh' ? '中文' : 'English' }}</text>
        <text class="arrow">›</text>
      </view>
    </view>
    <view v-if="showLangPicker" class="mask" @click="showLangPicker = false">
      <view class="popup" @click.stop>
        <view class="pop-title">{{ t('mine.language') }}</view>
        <view class="lang-opt" :class="{ active: localeStore.locale === 'zh' }" @click="setLang('zh')">中文</view>
        <view class="lang-opt" :class="{ active: localeStore.locale === 'en' }" @click="setLang('en')">English</view>
        <view class="pop-cancel" @click="showLangPicker = false">{{ t('common.cancel') }}</view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useUserStore } from '@/store/user.js'
import { useChatStore } from '@/store/chat.js'
import { useLocaleStore } from '@/store/locale.js'
import { useQuotaStore } from '@/store/quota.js'

const { t } = useI18n()
const userStore = useUserStore()
const chatStore = useChatStore()
const localeStore = useLocaleStore()
const quotaStore = useQuotaStore()
const showLangPicker = ref(false)

function goProfile() {
  uni.navigateTo({ url: '/pages/profile/profile' })
}

function goChat() {
  uni.switchTab({ url: '/pages/chat/chat' })
}

function setLang(loc) {
  localeStore.setLocale(loc)
  showLangPicker.value = false
  // 重启到「我的」页，使整应用以新语言重新加载
  uni.reLaunch({ url: '/pages/mine/mine' })
}

async function onActivateQuota() {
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
    uni.showLoading({ title: t('red.activateInProgress') })
    const { added } = await quotaStore.activate()
    uni.hideLoading()
    uni.showToast({ title: t('red.activated', { n: added }), icon: 'none' })
  } catch (e) {
    uni.hideLoading()
  }
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.mine') })
})
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f5f5f5;
}
.header {
  background: linear-gradient(135deg, #ff6b9d 0%, #ffa07a 100%);
  padding: 60rpx 32rpx 48rpx;
  .user {
    display: flex;
    align-items: center;
    .avatar {
      width: 120rpx;
      height: 120rpx;
      border-radius: 60rpx;
      border: 4rpx solid rgba(255, 255, 255, 0.6);
    }
    .info {
      flex: 1;
      margin-left: 24rpx;
      .nickname {
        font-size: 36rpx;
        font-weight: bold;
        color: #fff;
        display: block;
      }
      .tip {
        font-size: 24rpx;
        color: rgba(255, 255, 255, 0.8);
        margin-top: 8rpx;
        display: block;
      }
    }
    .arrow {
      font-size: 40rpx;
      color: rgba(255, 255, 255, 0.9);
    }
  }
}
.menu {
  margin: 24rpx;
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  .item {
    display: flex;
    align-items: center;
    padding: 32rpx;
    border-bottom: 1rpx solid #f0f0f0;
    &:last-child {
      border-bottom: none;
    }
    .label {
      flex: 1;
      font-size: 30rpx;
    }
    .value {
      font-size: 28rpx;
      color: #999;
      margin-right: 8rpx;
    }
    .badge {
      background: #ff6b9d;
      color: #fff;
      font-size: 22rpx;
      padding: 4rpx 12rpx;
      border-radius: 20rpx;
      margin-right: 16rpx;
    }
    .arrow {
      color: #999;
      font-size: 32rpx;
    }
  }
}
.mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 100;
  display: flex;
  align-items: flex-end;
  .popup {
    width: 100%;
    background: #fff;
    border-radius: 24rpx 24rpx 0 0;
    padding: 32rpx;
    padding-bottom: calc(32rpx + env(safe-area-inset-bottom));
  }
  .pop-title {
    font-size: 32rpx;
    font-weight: bold;
    margin-bottom: 24rpx;
    text-align: center;
  }
  .lang-opt {
    padding: 28rpx;
    text-align: center;
    font-size: 30rpx;
    border-radius: 12rpx;
    margin-bottom: 16rpx;
    &.active {
      background: #fff0f5;
      color: #ff6b9d;
      font-weight: 500;
    }
  }
  .pop-cancel {
    text-align: center;
    padding: 24rpx;
    color: #999;
    font-size: 28rpx;
  }
}
</style>
