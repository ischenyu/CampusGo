<script setup>
import { ReloadOutlined } from '@ant-design/icons-vue'
import { getSystemInfoApi } from '~@/api/tools'

const loading = ref(false)
const info = ref(null)
const rawText = computed(() => info.value ? JSON.stringify(info.value, null, 2) : '')

async function init() {
  loading.value = true
  try {
    info.value = await getSystemInfoApi()
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function formatBytes(value) {
  if (!value)
    return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = Number(value)
  let index = 0
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024
    index++
  }
  return `${size.toFixed(2)} ${units[index]}`
}

onMounted(init)
</script>

<template>
  <page-container>
    <a-card title="系统信息" :loading="loading">
      <template #extra>
        <a-button type="text" :loading="loading" @click="init">
          <template #icon><ReloadOutlined /></template>
          刷新
        </a-button>
      </template>

      <template v-if="info">
        <a-descriptions bordered :column="{ xs: 1, md: 2 }" size="small" mb-4>
          <a-descriptions-item label="主机名">{{ info.host_info?.hostname }}</a-descriptions-item>
          <a-descriptions-item label="操作系统">{{ info.host_info?.os }} / {{ info.host_info?.platform }} {{ info.host_info?.platform_version }}</a-descriptions-item>
          <a-descriptions-item label="内核">{{ info.host_info?.kernel_version }}（{{ info.host_info?.kernel_arch }}）</a-descriptions-item>
          <a-descriptions-item label="运行时长">{{ Math.floor((info.host_info?.uptime || 0) / 3600) }} 小时</a-descriptions-item>
          <a-descriptions-item label="CPU 型号">{{ info.cpu_info?.cpu_model }}</a-descriptions-item>
          <a-descriptions-item label="CPU 核心">{{ info.cpu_info?.physical_cores }} 物理 / {{ info.cpu_info?.logical_cores }} 逻辑</a-descriptions-item>
          <a-descriptions-item label="Go 版本">{{ info.go_runtime?.go_version }}</a-descriptions-item>
          <a-descriptions-item label="协程数">{{ info.go_runtime?.num_goroutine }}</a-descriptions-item>
        </a-descriptions>

        <a-row :gutter="[16, 16]" mb-4>
          <a-col :xs="24" :md="8">
            <a-card size="small" title="内存">
              <a-statistic title="使用率" :value="info.memory_info?.used_percent" suffix="%" :precision="1" />
              <div mt-2 text-xs text-gray-500>
                已用 {{ formatBytes(info.memory_info?.used) }} / 总计 {{ formatBytes(info.memory_info?.total) }}
              </div>
            </a-card>
          </a-col>
          <a-col :xs="24" :md="16">
            <a-card size="small" title="CPU 使用率">
              <div flex gap-2 flex-wrap>
                <a-tag v-for="(value, index) in info.cpu_info?.usage_percent" :key="index" :color="value > 80 ? 'red' : value > 50 ? 'orange' : 'green'">
                  #{{ index }} {{ value.toFixed(1) }}%
                </a-tag>
              </div>
            </a-card>
          </a-col>
        </a-row>

        <a-card size="small" title="磁盘" mb-4>
          <a-table row-key="mountpoint" size="small" :data-source="info.disk_info || []" :pagination="false">
            <a-table-column title="挂载点" data-index="mountpoint" />
            <a-table-column title="设备" data-index="device" />
            <a-table-column title="文件系统" data-index="fstype" />
            <a-table-column title="总量" :width="110">
              <template #default="{ record }">{{ formatBytes(record.total) }}</template>
            </a-table-column>
            <a-table-column title="已用" :width="110">
              <template #default="{ record }">{{ formatBytes(record.used) }}</template>
            </a-table-column>
            <a-table-column title="使用率" :width="100">
              <template #default="{ record }">
                <a-progress :percent="Number(record.used_percent?.toFixed(1))" size="small" />
              </template>
            </a-table-column>
          </a-table>
        </a-card>

        <a-card size="small" title="进程（前 10 个）" mb-4>
          <a-table row-key="pid" size="small" :data-source="info.process_info || []" :pagination="false">
            <a-table-column title="PID" data-index="pid" :width="90" />
            <a-table-column title="名称" data-index="name" />
            <a-table-column title="CPU" data-index="cpu_percent" :width="90" />
            <a-table-column title="内存" data-index="memory_percent" :width="90" />
            <a-table-column title="状态" data-index="status" />
          </a-table>
        </a-card>

        <a-collapse>
          <a-collapse-panel key="raw" header="查看原始 JSON">
            <pre max-h-100 overflow-auto text-xs>{{ rawText }}</pre>
          </a-collapse-panel>
        </a-collapse>
      </template>
      <a-empty v-else description="暂无系统信息" />
    </a-card>
  </page-container>
</template>
