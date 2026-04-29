<template>
  <view class="panel">
    <view class="row">
      <picker
        mode="selector"
        :range="genderLabels"
        :value="genderIndex"
        @change="onGenderChange"
      >
        <view class="item">
          <text>{{ t('filter.gender') }}</text>
          <text class="value">{{ genderDisplay }}</text>
          <text class="arrow">▼</text>
        </view>
      </picker>
      <view class="item" @click="showAge = true">
        <text>{{ t('filter.age') }}</text>
        <text class="value">{{ ageRangeText }}</text>
        <text class="arrow">▼</text>
      </view>
    </view>
    <view class="row">
      <view class="item">
        <input
          v-model="local.city"
          :placeholder="t('filter.city')"
          placeholder-class="ph"
          @blur="emitConfirm"
        />
      </view>
      <picker
        mode="selector"
        :range="eduLabels"
        :value="eduIndex"
        @change="onEduChange"
      >
        <view class="item">
          <text>{{ t('filter.education') }}</text>
          <text class="value">{{ eduDisplay }}</text>
          <text class="arrow">▼</text>
        </view>
      </picker>
    </view>
    <view class="actions">
      <text class="reset" @click="onReset">{{ t('common.reset') }}</text>
      <text class="confirm" @click="onConfirm">{{ t('common.confirm') }}</text>
    </view>
    <view v-if="showAge" class="mask" @click="showAge = false">
      <view class="popup" @click.stop>
        <view class="pop-title">{{ t('filter.ageRange') }}</view>
        <view class="range">
          <input v-model.number="local.ageMin" type="number" class="input" /> -
          <input v-model.number="local.ageMax" type="number" class="input" />
        </view>
        <view class="pop-actions">
          <text @click="showAge = false">{{ t('common.cancel') }}</text>
          <text class="ok" @click="applyAge">{{ t('common.confirm') }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  filter: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['confirm', 'reset'])
const { t } = useI18n()

const genderValues = ['', '男', '女']
const eduValues = ['不限', '高中', '大专', '本科', '硕士', '博士']

const genderLabels = computed(() => [
  t('filter.all'),
  t('profile.genderMale'),
  t('profile.genderFemale')
])

const eduLabels = computed(() => [
  t('filter.none'),
  t('filter.highSchool'),
  t('filter.college'),
  t('filter.bachelor'),
  t('filter.master'),
  t('filter.doctor')
])

const genderDisplay = computed(() => {
  const g = props.filter.gender
  if (!g) return t('filter.all')
  return g === '男' ? t('profile.genderMale') : t('profile.genderFemale')
})

const eduDisplay = computed(() => {
  const e = props.filter.education
  const i = eduValues.indexOf(e)
  return i >= 0 ? eduLabels.value[i] : t('filter.none')
})

const showAge = ref(false)
const local = reactive({
  gender: '',
  ageMin: 18,
  ageMax: 60,
  city: '',
  education: ''
})

watch(
  () => props.filter,
  (v) => {
    if (v) {
      local.gender = v.gender ?? ''
      local.ageMin = v.ageMin ?? 18
      local.ageMax = v.ageMax ?? 60
      local.city = v.city ?? ''
      local.education = v.education ?? ''
    }
  },
  { immediate: true }
)

const genderIndex = computed(() => {
  const g = props.filter.gender
  if (!g) return 0
  return g === '男' ? 1 : 2
})

const eduIndex = computed(() => {
  const e = props.filter.education
  const i = eduValues.indexOf(e)
  return i >= 0 ? i : 0
})

const ageRangeText = computed(() => {
  const f = props.filter
  const min = f.ageMin ?? 18
  const max = f.ageMax ?? 60
  const suffix = t('detail.ageSuffix')
  return suffix ? `${min}-${max}${suffix}` : `${min}-${max}`
})

function onGenderChange(e) {
  const idx = Number(e.detail.value)
  update('gender', genderValues[idx])
}

function onEduChange(e) {
  const idx = Number(e.detail.value)
  update('education', eduValues[idx])
}

function update(key, value) {
  local[key] = value
  emit('confirm', { ...local })
}

function applyAge() {
  const min = Math.max(18, Math.min(60, local.ageMin || 18))
  const max = Math.max(18, Math.min(60, local.ageMax || 60))
  local.ageMin = min
  local.ageMax = max >= min ? max : min
  showAge.value = false
  emit('confirm', { ...local })
}

function onReset() {
  local.gender = ''
  local.ageMin = 18
  local.ageMax = 60
  local.city = ''
  local.education = ''
  emit('reset')
}

function onConfirm() {
  emit('confirm', { ...local })
}

function emitConfirm() {
  emit('confirm', { ...local })
}
</script>

<style lang="scss" scoped>
.panel {
  .row {
    display: flex;
    gap: 24rpx;
    margin-bottom: 16rpx;
  }
  .item {
    flex: 1;
    display: flex;
    align-items: center;
    padding: 16rpx 20rpx;
    background: #f5f5f5;
    border-radius: 12rpx;
    font-size: 26rpx;
    .value {
      flex: 1;
      margin-left: 8rpx;
      color: #333;
    }
    .arrow {
      font-size: 20rpx;
      color: #999;
    }
    input {
      flex: 1;
      font-size: 26rpx;
    }
    .ph {
      color: #999;
    }
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 24rpx;
    margin-top: 16rpx;
    .reset {
      color: #666;
      font-size: 28rpx;
    }
    .confirm {
      color: #ff6b9d;
      font-size: 28rpx;
      font-weight: 500;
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
  }
  .range {
    display: flex;
    align-items: center;
    gap: 16rpx;
    margin-bottom: 32rpx;
    .input {
      width: 120rpx;
      height: 72rpx;
      text-align: center;
      border: 1rpx solid #eee;
      border-radius: 8rpx;
    }
  }
  .pop-actions {
    display: flex;
    justify-content: flex-end;
    gap: 32rpx;
    font-size: 30rpx;
    .ok {
      color: #ff6b9d;
      font-weight: 500;
    }
  }
}
</style>
