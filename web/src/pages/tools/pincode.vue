<script setup>
import { CheckCircleOutlined, CopyOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { activatePinCodeApi, createPinCodesApi, getPinCodesApi } from '~@/api/tools'

const message = useMessage()
const loading = ref(false)
const generating = ref(false)
const dataSource = ref([])
const genModel = reactive({ num: 10, duration: 86400 })
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: total => `共 ${total} 条`,
  onChange: (current, pageSize) => {
    pagination.current = current
    pagination.pageSize = pageSize
    init()
  },
})

async function init() {
  loading.value = true
  try {
    const res = await getPinCodesApi({
      page: pagination.current,
      pageSize: pagination.pageSize,
    })
    dataSource.value = res.data?.list ?? []
    pagination.total = res.data?.total ?? 0
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function generate() {
  if (!genModel.num || !genModel.duration) {
    message.warning('请输入生成数量和有效期')
    return
  }
  generating.value = true
  try {
    const res = await createPinCodesApi({
      num: genModel.num,
      duration: genModel.duration,
    })
    if (res.code === 0) {
      message.success(`成功生成 ${res.data?.count ?? 0} 个卡密`)
      init()
    }
  } catch (e) {
    console.error(e)
  } finally {
    generating.value = false
  }
}

async function activate(record) {
  const close = message.loading('激活中...')
  try {
    const res = await activatePinCodeApi({ id: record.id })
    if (res.code === 0)
      message.success('激活成功')
    init()
  } catch (e) {
    console.error(e)
  } finally {
    close()
  }
}

async function copyId(id) {
  try {
    await navigator.clipboard.writeText(id)
    message.success('已复制卡密')
  } catch {
    message.info(id)
  }
}

function durationText(seconds) {
  if (!seconds)
    return '-'
  if (seconds >= 86400)
    return `${(seconds / 86400).toFixed(1)} 天`
  if (seconds >= 3600)
    return `${(seconds / 3600).toFixed(1)} 小时`
  return `${seconds} 秒`
}

onMounted(init)
</script>

<template>
  <page-container>
    <a-card title="生成卡密" mb-4>
      <a-form layout="inline" :model="genModel">
        <a-form-item label="数量">
          <a-input-number v-model:value="genModel.num" :min="1" :max="1000" />
        </a-form-item>
        <a-form-item label="有效期（秒）">
          <a-input-number v-model:value="genModel.duration" :min="1" />
        </a-form-item>
        <a-form-item>
          <a-button type="primary" :loading="generating" @click="generate">
            <template #icon><PlusOutlined /></template>
            生成
          </a-button>
        </a-form-item>
      </a-form>
      <div text-xs text-gray-500 mt-2>
        生成后可复制卡密 ID 分发给用户，用户通过 <code>POST /v1/pinCode/active</code> 激活。
      </div>
    </a-card>

    <a-card title="卡密列表">
      <template #extra>
        <a-button type="text" :loading="loading" @click="init">
          <template #icon><ReloadOutlined /></template>
        </a-button>
      </template>
      <a-table row-key="id" :loading="loading" :data-source="dataSource" :pagination="pagination" :scroll="{ x: 900 }">
        <a-table-column title="卡密 ID" data-index="id" :width="330">
          <template #default="{ text }">
            <a-space>
              <span>{{ text }}</span>
              <a-tooltip title="复制">
                <CopyOutlined @click="copyId(text)" />
              </a-tooltip>
            </a-space>
          </template>
        </a-table-column>
        <a-table-column title="状态" :width="100">
          <template #default="{ record }">
            <a-tag :color="record.isActive ? 'green' : 'blue'">{{ record.isActive ? '已激活' : '未激活' }}</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="有效期" :width="120">
          <template #default="{ record }">{{ durationText(record.duration) }}</template>
        </a-table-column>
        <a-table-column title="过期时间" data-index="expiresAt" :width="180" />
        <a-table-column title="激活时间" data-index="activatedAt" :width="180" />
        <a-table-column title="创建时间" data-index="createdAt" :width="180" />
        <a-table-column title="操作" :width="90" fixed="right">
          <template #default="{ record }">
            <a v-if="!record.isActive" @click="activate(record)">
              <CheckCircleOutlined /> 激活
            </a>
            <span v-else text-gray-400>-</span>
          </template>
        </a-table-column>
      </a-table>
    </a-card>
  </page-container>
</template>
