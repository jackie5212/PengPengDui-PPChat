<template>
  <view class="page">
    <view class="form">
      <view class="item" @click="chooseAvatar">
        <text class="label">{{ t('profile.avatar') }}</text>
        <image class="avatar" :src="form.avatar || userStore.avatar" mode="aspectFill" />
        <text class="arrow">›</text>
      </view>
      <view class="item">
        <text class="label">{{ t('profile.nickname') }}</text>
        <input
          v-model="form.nickname"
          :placeholder="t('profile.nicknamePlaceholder')"
          placeholder-class="placeholder"
        />
      </view>
      <view class="item">
        <text class="label">{{ t('profile.gender') }}</text>
        <picker
          mode="selector"
          :range="genderOptions"
          :value="genderIndex"
          @change="onGenderChange"
        >
          <view class="picker">{{ form.gender ? (form.gender === '女' ? t('profile.genderFemale') : t('profile.genderMale')) : t('common.select') }}</view>
        </picker>
        <text class="arrow">›</text>
      </view>
      <view class="item">
        <text class="label">{{ t('profile.birthday') }}</text>
        <picker
          mode="date"
          :value="form.birthday"
          @change="(e) => (form.birthday = e.detail.value)"
        >
          <view class="picker">{{ form.birthday || t('common.select') }}</view>
        </picker>
        <text class="arrow">›</text>
      </view>
      <view class="item">
        <text class="label">{{ t('profile.city') }}</text>
        <input
          v-model="form.city"
          :placeholder="t('profile.cityPlaceholder')"
          placeholder-class="placeholder"
        />
      </view>
      <view class="item">
        <text class="label">{{ t('profile.intro') }}</text>
        <textarea
          v-model="form.intro"
          :placeholder="t('profile.introPlaceholder')"
          placeholder-class="placeholder"
          maxlength="200"
        />
      </view>
    </view>
    <view class="footer">
      <button class="save" :disabled="saving" @click="save">{{ t('common.save') }}</button>
    </view>
  </view>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'
import { useUserStore } from '@/store/user.js'
import request from '@/utils/request.js'

const { t } = useI18n()
const userStore = useUserStore()
const saving = ref(false)
const form = reactive({
  avatar: '',
  nickname: '',
  gender: '',
  birthday: '',
  city: '',
  intro: ''
})

const genderOptions = computed(() => [t('profile.genderMale'), t('profile.genderFemale')])
const genderIndex = computed(() => (form.gender === '女' ? 1 : 0))

function onGenderChange(e) {
  form.gender = Number(e.detail.value) === 1 ? '女' : '男'
}

function chooseAvatar() {
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    success: (res) => {
      const path = res.tempFilePaths[0]
      form.avatar = path
    }
  })
}

function save() {
  if (!form.nickname?.trim()) {
    uni.showToast({ title: t('profile.nicknameRequired'), icon: 'none' })
    return
  }
  saving.value = true
  request
    .put('/api/user/profile', form)
    .then((res) => {
      userStore.setUserInfo({ ...userStore.userInfo, ...form, ...res })
      uni.showToast({ title: t('profile.saveSuccess') })
      setTimeout(() => uni.navigateBack(), 500)
    })
    .catch((e) => uni.showToast({ title: e.message || t('profile.saveFail'), icon: 'none' }))
    .finally(() => (saving.value = false))
}

onShow(() => {
  uni.setNavigationBarTitle({ title: t('nav.profile') })
})
onMounted(() => {
  if (userStore.userInfo) {
    Object.assign(form, {
      avatar: userStore.userInfo.avatar || '',
      nickname: userStore.userInfo.nickname || '',
      gender: userStore.userInfo.gender || '',
      birthday: userStore.userInfo.birthday || '',
      city: userStore.userInfo.city || '',
      intro: userStore.userInfo.intro || ''
    })
  }
})
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 140rpx;
}
.form {
  margin: 24rpx;
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  .item {
    display: flex;
    align-items: center;
    padding: 28rpx 32rpx;
    border-bottom: 1rpx solid #f0f0f0;
    &:last-child {
      border-bottom: none;
    }
    .label {
      width: 140rpx;
      font-size: 30rpx;
    }
    input,
    .picker {
      flex: 1;
      font-size: 30rpx;
    }
    textarea {
      flex: 1;
      min-height: 120rpx;
      font-size: 30rpx;
    }
    .placeholder {
      color: #bbb;
    }
    .avatar {
      width: 80rpx;
      height: 80rpx;
      border-radius: 40rpx;
    }
    .arrow {
      margin-left: 16rpx;
      color: #999;
      font-size: 32rpx;
    }
  }
}
.footer {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 24rpx 32rpx;
  padding-bottom: calc(24rpx + env(safe-area-inset-bottom));
  background: #fff;
  .save {
    height: 88rpx;
    line-height: 88rpx;
    background: #ff6b9d;
    color: #fff;
    border: none;
    border-radius: 44rpx;
    font-size: 32rpx;
  }
}
</style>
