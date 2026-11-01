<script setup>
import { ReloadOutlined, SafetyCertificateOutlined } from '@ant-design/icons-vue'
import { getCaptchaApi } from '~@/api/common/login'

defineOptions({ name: 'CaptchaWidget' })

const emit = defineEmits(['verified'])
const message = useMessage()

const loading = ref(false)
const data = ref(null)
const points = ref([])

const ready = computed(() => !!data.value && points.value.length >= (data.value.total || 0))
const progressText = computed(() => `${points.value.length}/${data.value?.total ?? 0}`)

async function load() {
  loading.value = true
  points.value = []
  try {
    const res = await getCaptchaApi()
    if (res?.code === 0 && res.data) {
      data.value = res.data
      if (data.value.enabled === false) {
        // 服务端关闭验证码时直接放行
        loading.value = false
        emit('verified', {})
      }
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function onImageClick(event) {
  if (!data.value || loading.value)
    return
  if (points.value.length >= data.value.total)
    return
  const rect = event.currentTarget.getBoundingClientRect()
  if (!rect.width || !rect.height)
    return
  const x = Math.round((event.clientX - rect.left) * data.value.width / rect.width)
  const y = Math.round((event.clientY - rect.top) * data.value.height / rect.height)
  if (x < 0 || y < 0 || x > data.value.width || y > data.value.height)
    return
  points.value = [...points.value, { x, y }]
}

function markerStyle(point) {
  const width = data.value?.width || 1
  const height = data.value?.height || 1
  return {
    left: `${(point.x / width) * 100}%`,
    top: `${(point.y / height) * 100}%`,
  }
}

function undo() {
  points.value = points.value.slice(0, -1)
}

function confirm() {
  if (!ready.value) {
    message.warning('请先点击图中全部目标字符')
    return
  }
  emit('verified', {
    captchaKey: data.value.key,
    captchaPoints: points.value,
  })
}

defineExpose({ reset: load, ready })

onMounted(load)
</script>

<template>
  <div class="captcha-widget">
    <div class="captcha-header">
      <SafetyCertificateOutlined />
      <span>请点击大图中与目标字符一致的位置</span>
      <a-tag color="blue">
        {{ progressText }}
      </a-tag>
    </div>

    <div class="captcha-target-row">
      <span class="captcha-label">目标字符</span>
      <img v-if="data?.thumb" class="captcha-target-img" :src="data.thumb" alt="目标字符">
      <a-spin v-else-if="loading" size="small" />
    </div>

    <div class="captcha-stage" @click="onImageClick">
      <img
        v-if="data?.image"
        class="captcha-main-img"
        :src="data.image"
        alt="行为验证码"
        draggable="false"
      >
      <span
        v-for="(point, index) in points"
        :key="index"
        class="captcha-marker"
        :style="markerStyle(point)"
      >
        {{ index + 1 }}
      </span>
      <div v-if="loading" class="captcha-loading">
        <a-spin />
      </div>
      <a-empty v-if="!loading && !data" class="captcha-empty" description="验证码加载失败">
        <a-button size="small" @click="load">
          重新加载
        </a-button>
      </a-empty>
    </div>

    <div class="captcha-footer">
      <span class="captcha-hint">点击顺序不影响校验，点错可撤销</span>
      <a-space>
        <a-button size="small" :disabled="!points.length" @click="undo">
          撤销
        </a-button>
        <a-button size="small" @click="load">
          <template #icon>
            <ReloadOutlined />
          </template>
          换一张
        </a-button>
      </a-space>
    </div>

    <a-button type="primary" block :disabled="!ready" :loading="loading" @click="confirm">
      完成验证
    </a-button>
  </div>
</template>

<style scoped lang="less">
.captcha-widget {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.captcha-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-color-1);
  flex-wrap: wrap;
}
.captcha-target-row {
  display: flex;
  align-items: center;
  gap: 10px;
}
.captcha-label {
  font-size: 12px;
  color: var(--text-color-1);
  flex-shrink: 0;
}
.captcha-target-img {
  height: 40px;
  border-radius: 6px;
  border: 1px solid var(--ant-color-border-secondary, #f0f0f0);
}
.captcha-stage {
  position: relative;
  width: 100%;
  border-radius: 10px;
  overflow: hidden;
  background: #f5f5f5;
  cursor: crosshair;
  user-select: none;
  min-height: 160px;
}
.captcha-main-img {
  display: block;
  width: 100%;
  height: auto;
  user-select: none;
}
.captcha-marker {
  position: absolute;
  width: 24px;
  height: 24px;
  margin-left: -12px;
  margin-top: -12px;
  border-radius: 50%;
  background: rgba(22, 119, 255, 0.9);
  border: 2px solid #fff;
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  line-height: 20px;
  text-align: center;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
  pointer-events: none;
}
.captcha-loading {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.6);
}
.captcha-empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
}
.captcha-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.captcha-hint {
  font-size: 12px;
  color: var(--text-color-1);
}
@media (max-width: 575px) {
  .captcha-marker {
    width: 22px;
    height: 22px;
    margin-left: -11px;
    margin-top: -11px;
    line-height: 18px;
  }
}
</style>
