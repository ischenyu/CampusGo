<script setup>
import {
  ClusterOutlined,
  FileTextOutlined,
  MinusCircleOutlined,
  ReloadOutlined,
  TeamOutlined,
} from '@ant-design/icons-vue'
import TrendLine from './components/trend-line.vue'
import { getAllClassesApi } from '~@/api/student/class'
import { getStatisticsApi } from '~@/api/student/deduction'
import { getSystemInfoApi } from '~@/api/tools'

defineOptions({
  name: 'Analysis',
})

const message = useMessage()
const studentLoading = ref(false)
const serverLoading = ref(false)
const studentError = ref('')
const serverError = ref('')
const lastUpdated = ref('')
const dateRange = ref([])
const classCount = ref(0)
const server = ref(null)
const statistics = reactive({
  totalStudents: 0,
  totalRecords: 0,
  totalPoints: 0,
  topStudents: [],
  trend: [],
  classStats: [],
})
const allLoading = computed(() => studentLoading.value || serverLoading.value)
const trendData = computed(() => (statistics.trend ?? []).flatMap(item => [
  { date: item.date, type: '记录数', value: item.count },
  { date: item.date, type: '扣分', value: item.points },
]))
const cpuUsage = computed(() => {
  const list = server.value?.cpu_info?.usage_percent ?? []
  if (!list.length)
    return 0
  return list.reduce((sum, value) => sum + value, 0) / list.length
})
const cpuUsagePercent = computed(() => Number(cpuUsage.value.toFixed(1)))
const memoryPercent = computed(() => Number((server.value?.memory_info?.used_percent ?? 0).toFixed(1)))
const diskPercent = computed(() => Number((server.value?.disk_info?.[0]?.used_percent ?? 0).toFixed(1)))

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

function formatUptime(seconds) {
  if (!seconds)
    return '-'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (days > 0)
    return `${days} 天 ${hours} 小时`
  if (hours > 0)
    return `${hours} 小时 ${minutes} 分钟`
  return `${minutes} 分钟`
}

async function loadStudents() {
  studentLoading.value = true
  studentError.value = ''
  try {
    const [statsRes, classRes] = await Promise.all([
      getStatisticsApi({
        startDate: dateRange.value?.[0],
        endDate: dateRange.value?.[1],
      }),
      getAllClassesApi(),
    ])
    if (statsRes.code === 0)
      Object.assign(statistics, statsRes.data)
    classCount.value = classRes?.data?.total ?? classRes?.data?.list?.length ?? 0
  } catch (e) {
    studentError.value = e?.response?.data?.message || '学生数据加载失败，请确认当前账号拥有学生数据权限'
  } finally {
    studentLoading.value = false
    lastUpdated.value = new Date().toLocaleString()
  }
}

async function loadServer() {
  serverLoading.value = true
  serverError.value = ''
  try {
    server.value = await getSystemInfoApi()
  } catch (e) {
    serverError.value = e?.response?.data?.message || '服务器信息加载失败，请确认当前账号拥有系统信息权限'
  } finally {
    serverLoading.value = false
    lastUpdated.value = new Date().toLocaleString()
  }
}

function refreshAll() {
  loadStudents()
  loadServer()
}

function resetRange() {
  dateRange.value = []
  loadStudents()
}

async function copyJson() {
  if (!server.value)
    return
  try {
    await navigator.clipboard.writeText(JSON.stringify(server.value, null, 2))
    message.success('服务器信息已复制')
  } catch {
    message.info('当前环境不支持剪贴板')
  }
}

onMounted(refreshAll)
</script>

<template>
  <page-container>
    <a-card mb-4>
      <a-space wrap>
        <span text-gray-500>统计日期：</span>
        <a-range-picker v-model:value="dateRange" value-format="YYYY-MM-DD" @change="loadStudents" />
        <a-button type="primary" :loading="studentLoading" @click="loadStudents">统计</a-button>
        <a-button :loading="studentLoading" @click="resetRange">重置</a-button>
        <a-tooltip title="刷新学生数据与服务器信息">
          <a-button type="text" :loading="allLoading" @click="refreshAll">
            <template #icon><ReloadOutlined /></template>
          </a-button>
        </a-tooltip>
        <span v-if="lastUpdated" text-xs text-gray-400>最后刷新：{{ lastUpdated }}</span>
      </a-space>
    </a-card>

    <a-alert v-if="studentError" type="warning" show-icon mb-4 :message="studentError" />
    <a-alert v-if="serverError" type="warning" show-icon mb-4 :message="serverError" />

    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :xl="6">
        <a-card :loading="studentLoading" hoverable>
          <a-statistic title="学生总数" :value="statistics.totalStudents">
            <template #prefix>
              <TeamOutlined style="color: #1677ff" />
            </template>
            <template #suffix>
              <span text-sm text-gray-400>人</span>
            </template>
          </a-statistic>
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :xl="6">
        <a-card :loading="studentLoading" hoverable>
          <a-statistic title="班级总数" :value="classCount">
            <template #prefix>
              <ClusterOutlined style="color: #13c2c2" />
            </template>
            <template #suffix>
              <span text-sm text-gray-400>个</span>
            </template>
          </a-statistic>
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :xl="6">
        <a-card :loading="studentLoading" hoverable>
          <a-statistic title="扣分记录" :value="statistics.totalRecords">
            <template #prefix>
              <FileTextOutlined style="color: #faad14" />
            </template>
            <template #suffix>
              <span text-sm text-gray-400>条</span>
            </template>
          </a-statistic>
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :xl="6">
        <a-card :loading="studentLoading" hoverable>
          <a-statistic title="累计扣分" :value="statistics.totalPoints" :value-style="{ color: '#ff4d4f' }">
            <template #prefix>
              <MinusCircleOutlined style="color: #ff4d4f" />
            </template>
            <template #suffix>
              <span text-sm text-gray-400>分</span>
            </template>
          </a-statistic>
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="[16, 16]" mt-4>
      <a-col :xs="24" :xl="16">
        <a-card title="近期扣分趋势" :loading="studentLoading">
          <template #extra>
            <span text-xs text-gray-400>最近 30 天</span>
          </template>
          <trend-line v-if="trendData.length" :data="trendData" />
          <a-empty v-else description="所选日期范围内暂无扣分记录" />
        </a-card>
      </a-col>
      <a-col :xs="24" :xl="8">
        <a-card title="服务器状态" :loading="serverLoading">
          <template #extra>
            <a-tooltip title="重新获取服务器信息">
              <a-button type="text" size="small" :loading="serverLoading" @click="loadServer">
                <template #icon><ReloadOutlined /></template>
              </a-button>
            </a-tooltip>
          </template>
          <template v-if="server">
            <div flex items-center gap-2 mb-3>
              <a-badge status="processing" />
              <span font-medium>{{ server.host_info?.hostname || '当前服务器' }}</span>
              <a-tag color="green">运行中</a-tag>
            </div>
            <a-descriptions :column="1" size="small" mb-3>
              <a-descriptions-item label="操作系统">
                {{ server.host_info?.platform || server.host_info?.os || '-' }} {{ server.host_info?.platform_version || '' }}
              </a-descriptions-item>
              <a-descriptions-item label="运行时长">{{ formatUptime(server.host_info?.uptime) }}</a-descriptions-item>
              <a-descriptions-item label="CPU 核心">
                {{ server.cpu_info?.physical_cores ?? '-' }} 物理 / {{ server.cpu_info?.logical_cores ?? '-' }} 逻辑
              </a-descriptions-item>
              <a-descriptions-item label="Go 运行时">
                {{ server.go_runtime?.go_version || '-' }}（{{ server.go_runtime?.num_goroutine ?? '-' }} 协程）
              </a-descriptions-item>
            </a-descriptions>

            <div mb-3>
              <div flex justify-between text-sm mb-1>
                <span>CPU 使用率</span>
                <span font-medium>{{ cpuUsagePercent }}%</span>
              </div>
              <a-progress :percent="cpuUsagePercent" :status="cpuUsagePercent > 85 ? 'exception' : 'normal'" :show-info="false" size="small" />
            </div>
            <div mb-3>
              <div flex justify-between text-sm mb-1>
                <span>内存使用率</span>
                <span font-medium>{{ memoryPercent }}%</span>
              </div>
              <a-progress :percent="memoryPercent" :status="memoryPercent > 85 ? 'exception' : 'normal'" :show-info="false" size="small" />
              <div text-xs text-gray-400 mt-1>
                已用 {{ formatBytes(server.memory_info?.used) }} / 总计 {{ formatBytes(server.memory_info?.total) }}
              </div>
            </div>
            <div>
              <div flex justify-between text-sm mb-1>
                <span>磁盘使用率</span>
                <span font-medium>{{ diskPercent }}%</span>
              </div>
              <a-progress :percent="diskPercent" :status="diskPercent > 85 ? 'exception' : 'normal'" :show-info="false" size="small" />
              <div text-xs text-gray-400 mt-1>
                {{ server.disk_info?.[0]?.mountpoint || '-' }}：{{ formatBytes(server.disk_info?.[0]?.used) }} / {{ formatBytes(server.disk_info?.[0]?.total) }}
              </div>
            </div>
          </template>
          <a-empty v-else description="暂无服务器信息" />
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="[16, 16]" mt-4>
      <a-col :xs="24" :xl="12">
        <a-card title="扣分最多的学生" :loading="studentLoading">
          <a-table
            v-if="statistics.topStudents.length"
            :row-key="record => record.studentNo || record.name"
            size="small"
            :data-source="statistics.topStudents"
            :pagination="false"
            :scroll="{ y: 320 }"
          >
            <a-table-column title="排名" :width="70">
              <template #default="{ index }">
                <a-tag :color="index < 3 ? 'red' : 'default'">{{ index + 1 }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="学生" data-index="name" />
            <a-table-column title="班级" data-index="className" />
            <a-table-column title="学号" data-index="studentNo" />
            <a-table-column title="扣分" data-index="points" :width="80">
              <template #default="{ text }">
                <a-tag color="red">{{ text }}</a-tag>
              </template>
            </a-table-column>
          </a-table>
          <a-empty v-if="!statistics.topStudents.length" description="暂无扣分排行" />
        </a-card>
      </a-col>
      <a-col :xs="24" :xl="12">
        <a-card title="班级扣分统计" :loading="studentLoading">
          <a-table
            v-if="statistics.classStats.length"
            row-key="classId"
            size="small"
            :data-source="statistics.classStats"
            :pagination="false"
            :scroll="{ y: 320 }"
          >
            <a-table-column title="班级" data-index="className" />
            <a-table-column title="学生数" data-index="studentCount" :width="90" />
            <a-table-column title="记录数" data-index="recordCount" :width="90" />
            <a-table-column title="扣分" data-index="points" :width="80">
              <template #default="{ text }">
                <a-tag color="orange">{{ text }}</a-tag>
              </template>
            </a-table-column>
          </a-table>
          <a-empty v-if="!statistics.classStats.length" description="暂无班级统计" />
        </a-card>
      </a-col>
    </a-row>

    <a-card title="服务器详细信息" mt-4 :loading="serverLoading">
      <template #extra>
        <a-button type="text" size="small" :disabled="!server" @click="copyJson">
          复制 JSON
        </a-button>
      </template>
      <a-tabs v-if="server">
        <a-tab-pane key="overview" tab="系统概览">
          <a-descriptions bordered :column="{ xs: 1, md: 2 }" size="small">
            <a-descriptions-item label="主机名">{{ server.host_info?.hostname || '-' }}</a-descriptions-item>
            <a-descriptions-item label="操作系统">{{ server.host_info?.os || '-' }} / {{ server.host_info?.platform || '-' }}</a-descriptions-item>
            <a-descriptions-item label="平台版本">{{ server.host_info?.platform_version || '-' }}</a-descriptions-item>
            <a-descriptions-item label="内核版本">{{ server.host_info?.kernel_version || '-' }}（{{ server.host_info?.kernel_arch || '-' }}）</a-descriptions-item>
            <a-descriptions-item label="CPU 型号">{{ server.cpu_info?.cpu_model || '-' }}</a-descriptions-item>
            <a-descriptions-item label="CPU 核心">{{ server.cpu_info?.physical_cores ?? '-' }} 物理 / {{ server.cpu_info?.logical_cores ?? '-' }} 逻辑</a-descriptions-item>
            <a-descriptions-item label="Go 版本">{{ server.go_runtime?.go_version || '-' }}</a-descriptions-item>
            <a-descriptions-item label="协程数">{{ server.go_runtime?.num_goroutine ?? '-' }}</a-descriptions-item>
            <a-descriptions-item label="采样时间" :span="2">{{ server.timestamp || '-' }}</a-descriptions-item>
          </a-descriptions>
          <div mt-4>
            <div text-sm mb-2>CPU 核心使用率</div>
            <a-space wrap>
              <a-tag
                v-for="(value, index) in server.cpu_info?.usage_percent || []"
                :key="index"
                :color="value > 85 ? 'red' : value > 60 ? 'orange' : 'green'"
              >
                #{{ index }} {{ Number(value).toFixed(1) }}%
              </a-tag>
            </a-space>
          </div>
        </a-tab-pane>
        <a-tab-pane key="disk" tab="磁盘">
          <a-table row-key="mountpoint" size="small" :data-source="server.disk_info || []" :pagination="false">
            <a-table-column title="挂载点" data-index="mountpoint" />
            <a-table-column title="设备" data-index="device" />
            <a-table-column title="文件系统" data-index="fstype" />
            <a-table-column title="总量" :width="110">
              <template #default="{ record }">{{ formatBytes(record.total) }}</template>
            </a-table-column>
            <a-table-column title="已用" :width="110">
              <template #default="{ record }">{{ formatBytes(record.used) }}</template>
            </a-table-column>
            <a-table-column title="使用率" :width="160">
              <template #default="{ record }">
                <a-progress :percent="Number(Number(record.used_percent).toFixed(1))" size="small" />
              </template>
            </a-table-column>
          </a-table>
        </a-tab-pane>
        <a-tab-pane key="process" tab="进程">
          <a-table row-key="pid" size="small" :data-source="server.process_info || []" :pagination="false">
            <a-table-column title="PID" data-index="pid" :width="90" />
            <a-table-column title="名称" data-index="name" />
            <a-table-column title="CPU" :width="90">
              <template #default="{ record }">{{ Number(record.cpu_percent).toFixed(1) }}%</template>
            </a-table-column>
            <a-table-column title="内存" :width="90">
              <template #default="{ record }">{{ Number(record.memory_percent).toFixed(1) }}%</template>
            </a-table-column>
            <a-table-column title="状态" data-index="status" />
          </a-table>
        </a-tab-pane>
        <a-tab-pane key="network" tab="网络">
          <a-table row-key="name" size="small" :data-source="server.network_info || []" :pagination="false">
            <a-table-column title="网卡" data-index="name" />
            <a-table-column title="状态" :width="90">
              <template #default="{ record }">
                <a-tag :color="record.is_up ? 'green' : 'default'">{{ record.is_up ? 'UP' : 'DOWN' }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="发送" :width="130">
              <template #default="{ record }">{{ formatBytes(record.bytes_sent) }}</template>
            </a-table-column>
            <a-table-column title="接收" :width="130">
              <template #default="{ record }">{{ formatBytes(record.bytes_recv) }}</template>
            </a-table-column>
            <a-table-column title="发送包" data-index="packets_sent" :width="110" />
            <a-table-column title="接收包" data-index="packets_recv" :width="110" />
          </a-table>
        </a-tab-pane>
      </a-tabs>
      <a-empty v-else description="暂无服务器详细信息" />
    </a-card>
  </page-container>
</template>
