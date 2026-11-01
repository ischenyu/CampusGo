<script setup>
import {
  CopyOutlined,
  DeleteOutlined,
  ExportOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons-vue'
import dayjs from 'dayjs'
import { getAllClassesApi } from '~@/api/student/class'
import { getDivisionsApi } from '~@/api/student/division'
import { batchDeleteAttendancesApi, exportAttendancesApi, getAttendancesApi } from '~@/api/student/attendance'
import { copyText } from '~@/utils/clipboard'
import { downloadBlob, todayStamp } from '~@/utils/download'

defineOptions({ name: 'StudentAttendanceRecords' })

const message = useMessage()
const router = useRouter()
const loading = ref(false)
const classes = ref([])
const divisions = ref([])
const today = dayjs().format('YYYY-MM-DD')
const search = reactive({ date: today, classId: undefined, divisionId: undefined, mode: undefined })
const modeOptions = [
  { label: '晚自习', value: 'evening' },
  { label: '自定义查课', value: 'custom' },
]
const divisionOptions = computed(() => divisions.value.map(item => ({ label: item.name, value: item.id })))
const classOptions = computed(() => search.divisionId
  ? classes.value.filter(item => item.divisionId === search.divisionId).map(item => ({ label: item.name, value: item.id }))
  : classes.value.map(item => ({ label: item.name, value: item.id })))
const dataSource = ref([])
const selectedRowKeys = ref([])
const report = ref('')
const summary = computed(() => {
  const list = dataSource.value
  return {
    count: list.length,
    present: list.reduce((total, item) => total + (Number(item.presentCount) || 0), 0),
    absent: list.reduce((total, item) => total + (Number(item.absentCount) || 0), 0),
  }
})
const pagination = reactive({
  current: 1,
  pageSize: 20,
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
    const [classRes, divisionRes, listRes] = await Promise.all([
      getAllClassesApi(),
      getDivisionsApi(),
      getAttendancesApi({
        page: pagination.current,
        pageSize: pagination.pageSize,
        classId: search.classId,
        divisionId: search.divisionId,
        mode: search.mode,
        date: search.date || undefined,
      }),
    ])
    classes.value = classRes.data?.list ?? []
    divisions.value = divisionRes.data?.list ?? []
    dataSource.value = listRes.data?.list ?? []
    pagination.total = listRes.data?.total ?? 0
    report.value = listRes.data?.report ?? ''
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function onSearch() {
  pagination.current = 1
  selectedRowKeys.value = []
  init()
}

function onSelectChange(keys) {
  selectedRowKeys.value = keys
}

async function batchDeleteAttendances() {
  if (!selectedRowKeys.value.length) {
    message.warning('请先选择查课记录')
    return
  }
  const close = message.loading('批量删除中...')
  try {
    const res = await batchDeleteAttendancesApi({ ids: selectedRowKeys.value })
    if (res.code === 0) {
      const result = res.data ?? {}
      if (result.deleted)
        message.success(`已删除 ${result.deleted} 条查课记录`)
      if (result.failed) {
        const detail = (result.errors ?? []).slice(0, 3).join('；')
        message.warning(`${result.failed} 条删除失败：${detail}${(result.errors?.length ?? 0) > 3 ? ' 等' : ''}`)
      }
      selectedRowKeys.value = []
      init()
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    close()
  }
}

function onDivisionChange() {
  if (search.classId && !classes.value.some(item => item.id === search.classId && (!search.divisionId || item.divisionId === search.divisionId)))
    search.classId = undefined
  onSearch()
}

function onReset() {
  search.date = today
  search.classId = undefined
  search.divisionId = undefined
  search.mode = undefined
  selectedRowKeys.value = []
  pagination.current = 1
  init()
}

async function exportData() {
  const close = message.loading('导出中...')
  try {
    const blob = await exportAttendancesApi({
      classId: search.classId,
      divisionId: search.divisionId,
      mode: search.mode,
      date: search.date || undefined,
    })
    downloadBlob(blob, `查课记录_${todayStamp()}.xlsx`)
    message.success('导出成功')
  }
  catch (e) {
    console.error(e)
  }
  finally {
    close()
  }
}

async function copyReport() {
  if (!report.value) {
    message.warning('请先选择查课日期，生成报告')
    return
  }
  const ok = await copyText(report.value)
  if (ok)
    message.success('报告已复制，可直接粘贴发送')
  else
    message.error('复制失败，请长按文本手动复制')
}

function goAttendance() {
  router.push('/student/attendance')
}

onMounted(init)
</script>

<template>
  <page-container title="查课记录 · 晚自习">
    <template #extra>
      <a-space wrap>
        <a-button type="primary" @click="goAttendance">
          <template #icon>
            <PlusOutlined />
          </template>
          去查晚自习
        </a-button>
        <a-button @click="exportData">
          <template #icon>
            <ExportOutlined />
          </template>
          导出报表
        </a-button>
        <a-button type="text" :loading="loading" @click="init">
          <template #icon>
            <ReloadOutlined />
          </template>
        </a-button>
      </a-space>
    </template>

    <a-card mb-4>
      <a-form :model="search" layout="inline" class="record-search">
        <a-form-item label="日期">
          <a-date-picker
            v-model:value="search.date"
            value-format="YYYY-MM-DD"
            allow-clear
            placeholder="全部日期"
            style="width: 180px"
            @change="onSearch"
          />
        </a-form-item>
        <a-form-item label="学部">
          <a-select
            v-model:value="search.divisionId"
            :options="divisionOptions"
            allow-clear
            placeholder="全部学部"
            style="width: 160px"
            @change="onDivisionChange"
          />
        </a-form-item>
        <a-form-item label="查课类型">
          <a-select
            v-model:value="search.mode"
            :options="modeOptions"
            allow-clear
            placeholder="全部类型"
            style="width: 150px"
            @change="onSearch"
          />
        </a-form-item>
        <a-form-item label="班级">
          <a-select
            v-model:value="search.classId"
            :options="classOptions"
            allow-clear
            placeholder="全部班级"
            style="width: 180px"
            @change="onSearch"
          />
        </a-form-item>
        <a-form-item>
          <a-space>
            <a-button type="primary" :loading="loading" @click="onSearch">
              查询
            </a-button>
            <a-button :loading="loading" @click="onReset">
              重置
            </a-button>
          </a-space>
        </a-form-item>
      </a-form>
    </a-card>

    <a-row :gutter="[16, 16]" mb-4>
      <a-col :xs="24" :sm="12" :md="8">
        <a-card>
          <a-statistic title="记录条数" :value="summary.count" suffix="条" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="8">
        <a-card>
          <a-statistic title="实到合计" :value="summary.present" suffix="人" :value-style="{ color: '#3f8600' }" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="8">
        <a-card>
          <a-statistic title="缺勤合计" :value="summary.absent" suffix="人" :value-style="{ color: summary.absent > 0 ? '#cf1322' : undefined }" />
        </a-card>
      </a-col>
    </a-row>

    <a-card title="当日报告">
      <template #extra>
        <a-button type="primary" :disabled="!report" @click="copyReport">
          <template #icon>
            <CopyOutlined />
          </template>
          一键复制报告
        </a-button>
      </template>
      <a-alert v-if="!report" type="info" show-icon message="选择某一天后即可生成可复制的晚自习报告" />
      <a-typography-paragraph v-else class="report-text" :copyable="{ text: report }">
        {{ report }}
      </a-typography-paragraph>
    </a-card>

    <a-card title="查课明细" mt-4>
      <template #extra>
        <a-popconfirm
          :title="`确定删除选中的 ${selectedRowKeys.length} 条查课记录？`"
          :disabled="!selectedRowKeys.length"
          @confirm="batchDeleteAttendances"
        >
          <a-button danger size="small" :disabled="!selectedRowKeys.length">
            <template #icon>
              <DeleteOutlined />
            </template>
            批量删除{{ selectedRowKeys.length ? `(${selectedRowKeys.length})` : '' }}
          </a-button>
        </a-popconfirm>
      </template>
      <a-table
        row-key="id"
        :loading="loading"
        :data-source="dataSource"
        :pagination="pagination"
        :row-selection="{ selectedRowKeys, onChange: onSelectChange, preserveSelectedRowKeys: true }"
        :scroll="{ x: 900 }"
      >
        <a-table-column title="日期" data-index="studyDate" :width="120" />
        <a-table-column title="查课类型" data-index="modeName" :width="150">
          <template #default="{ text }">
            <a-tag :color="text === '晚自习' ? 'blue' : 'purple'">
              {{ text || '晚自习' }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="班级" data-index="className" :width="160" />
        <a-table-column title="应到" data-index="totalCount" :width="90" />
        <a-table-column title="实到" data-index="presentCount" :width="90">
          <template #default="{ text }">
            <a-tag color="green">
              {{ text }} 人
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="缺勤" data-index="absentCount" :width="90">
          <template #default="{ text }">
            <a-tag :color="text > 0 ? 'orange' : 'default'">
              {{ text }} 人
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="班级状况" data-index="status" :width="130">
          <template #default="{ text }">
            <a-tag v-if="text" color="purple">
              {{ text }}
            </a-tag>
            <span v-else class="muted">—</span>
          </template>
        </a-table-column>
        <a-table-column title="备注" data-index="remark" :width="180">
          <template #default="{ text }">
            <span class="muted">{{ text || '—' }}</span>
          </template>
        </a-table-column>
        <a-table-column title="记录人" data-index="operator" :width="120" />
        <a-table-column title="录入时间" data-index="createdAt" :width="180" />
      </a-table>
    </a-card>
  </page-container>
</template>

<style scoped lang="less">
.muted {
  color: var(--text-color-1);
}
.report-text {
  margin-bottom: 0 !important;
  font-size: 15px;
  font-weight: 500;
  word-break: break-all;
}
@media (max-width: 767px) {
  .record-search :deep(.ant-form-item) {
    margin-bottom: 12px;
  }
  .record-search :deep(.ant-form-item-control),
  .record-search :deep(.ant-picker),
  .record-search :deep(.ant-select) {
    width: 100% !important;
  }
}
</style>
