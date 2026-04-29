<template>
  <button
    class="contact-btn"
    :class="[size]"
    @click="$emit('contact', user)"
  >
    <text class="icon">💬</text>
    <text class="text">{{ t('contact.sayHi') }}</text>
  </button>
</template>

<script setup>
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

defineProps({
  user: {
    type: Object,
    default: () => ({})
  },
  size: {
    type: String,
    default: 'default' // default | small
  }
})

defineEmits(['contact'])
</script>

<style lang="scss" scoped>
.contact-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8rpx;
  background: linear-gradient(135deg, #ff6b9d 0%, #ff8fab 100%);
  color: #fff;
  border: none;
  border-radius: 40rpx;
  font-size: 28rpx;
  padding: 16rpx 40rpx;
  &.small {
    padding: 10rpx 28rpx;
    font-size: 24rpx;
    border-radius: 28rpx;
    .icon {
      font-size: 24rpx;
    }
  }
  .icon {
    font-size: 28rpx;
  }
}
</style>
