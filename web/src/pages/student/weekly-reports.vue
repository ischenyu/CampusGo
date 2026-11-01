<script setup>
import {
  CopyOutlined,
  DeleteOutlined,
  FileTextOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons-vue'
import {
  deleteWeeklyReportApi,
  generateWeeklyReportApi,
  getWeeklyReportsApi,
} from '~@/api/student/weekly-report'
import { copyText } from '~@/utils/clipboard'

defineOptions({ name: 'StudentWeeklyReports' })

const message = useMessage()
const loading = ref(false)
const generating = ref(false)
const list = ref([])
const detail = ref(null)
const detailOpen = ref(false)
const { isMobile } = useQueryBreakpoints()
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: false,
  onChange: (current) => {
    pagination.current = current
    init()
  },
})

async function init() {
  loading.value = true
  try {
    const res = await getWeeklyReportsApi({
      page: pagination.current,
      pageSize: pagination.pageSize,
    })
    if (res.code === 0) {
      list.value = res.data?.list ?? []
      pagination.total = res.data?.total ?? 0
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function openDetail(report) {
  detail.value = report
  detailOpen.value = true
}

async function generateReport() {
  generating.value = true
  try {
    const res = await generateWeeklyReportApi({})
    if (res.code === 0) {
      message.success('已生成上周学生周报')
      await init()
      if (res.data)
        openDetail(res.data)
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    generating.value = false
  }
}

async function copyReport(report) {
  const text = report?.content || detail.value?.content
  if (!text) {
    message.warning('暂无报告内容')
    return
  }
  const ok = await copyText(text)
  if (ok)
    message.success('周报已复制，可直接粘贴发送')
  else
    message.error('复制失败，请手动选择文本复制')
}

async function handleDelete(report) {
  try {
    const res = await deleteWeeklyReportApi({ id: report.id })
    if (res.code === 0) {
      message.success('周报已删除')
      if (detail.value?.id === report.id)
        detailOpen.value = false
      init()
    }
  }
  catch (e) {
    console.error(e)
  }
}

onMounted(init)
</script>

<template>
  <page-container title="学生周报">
    <template #extra>
      <a-space wrap>
        <a-button type="primary" :loading="generating" @click="generateReport">
          <template #icon>
            <ThunderboltOutlined />
          </template>
          立即生成上周周报
        </a-button>
        <a-button type="text" :loading="loading" @click="init">
          <template #icon>
            <ReloadOutlined />
          </template>
        </a-button>
      </a-space>
    </template>

    <a-alert type="info" show-icon mb-4>
      <template #message>
        系统每周一 08:00 自动汇总上一周的晚自习出勤与扣分情况生成周报（服务器启动时也会补生成缺失的上周报告）。支持手动重新生成或复制报告文本。
      </template>
    </a-alert>

    <a-spin :spinning="loading">
      <a-empty v-if="!list.length && !loading" description="还没有学生周报，点击下方按钮生成本周之前的上周报告">
        <a-button type="primary" :loading="generating" @click="generateReport">
          立即生成上周周报
        </a-button>
      </a-empty>

      <div v-else class="report-grid">
        <a-card v-for="item in list" :key="item.id" size="small">
          <template #title>
            <div class="report-title">
              <FileTextOutlined />
              <span class="report-name">{{ item.title }}</span>
            </div>
          </template>
          <template #extra>
            <a-popconfirm title="确定删除该周报？" @confirm="handleDelete(item)">
              <a-button type="text" danger size="small">
                <template #icon>
                  <DeleteOutlined />
                </template>
              </a-button>
            </a-popconfirm>
          </template>
          <div class="report-period">
            {{ item.periodStart }} 至 {{ item.periodEnd }}
          </div>
          <div class="report-stats">
            <div class="report-stat">
              <span class="report-stat-value">{{ item.summary?.attendance?.present ?? 0 }}</span>
              <span class="report-stat-label">实到合计</span>
            </div>
            <div class="report-stat">
              <span class="report-stat-value">{{ item.summary?.attendance?.absent ?? 0 }}</span>
              <span class="report-stat-label">缺勤合计</span>
            </div>
            <div class="report-stat">
              <span class="report-stat-value">{{ item.summary?.deductions?.records ?? 0 }}</span>
              <span class="report-stat-label">扣分记录</span>
            </div>
            <div class="report-stat">
              <span class="report-stat-value">{{ item.summary?.deductions?.points ?? 0 }}</span>
              <span class="report-stat-label">累计扣分</span>
            </div>
          </div>
          <div class="report-footer">
            <span class="report-created">生成于 {{ item.createdAt }}</span>
            <a-space>
              <a-button size="small" @click="copyReport(item)">
                <template #icon>
                  <CopyOutlined />
                </template>
                复制
              </a-button>
              <a-button size="small" type="primary" ghost @click="openDetail(item)">
                查看详情
              </a-button>
            </a-space>
          </div>
        </a-card>
      </div>

      <div v-if="pagination.total > pagination.pageSize" flex justify-center mt-4>
        <a-pagination v-model:current="pagination.current" :total="pagination.total" :page-size="pagination.pageSize" @change="init" />
      </div>
    </a-spin>

    <a-drawer
      v-model:open="detailOpen"
      :title="detail?.title || '学生周报'"
      :width="isMobile ? '100%' : 760"
      placement="right"
    >
      <template v-if="detail">
        <a-descriptions :column="isMobile ? 1 : 2" size="small" bordered>
          <a-descriptions-item label="统计周期">
            {{ detail.periodStart }} 至 {{ detail.periodEnd }}
          </a-descriptions-item>
          <a-descriptions-item label="生成时间">
            {{ detail.updatedAt || detail.createdAt }}
          </a-descriptions-item>
          <a-descriptions-item label="学生总数">
            {{ detail.summary?.studentCount ?? 0 }} 人
          </a-descriptions-item>
          <a-descriptions-item label="班级数量">
            {{ detail.summary?.classCount ?? 0 }} 个
          </a-descriptions-item>
        </a-descriptions>

        <a-row :gutter="[12, 12]" mt-4>
          <a-col :xs="12" :sm="12" :md="6">
            <a-card size="small">
              <a-statistic title="晚自习实到" :value="detail.summary?.attendance?.present ?? 0" suffix="人" />
            </a-card>
          </a-col>
          <a-col :xs="12" :sm="12" :md="6">
            <a-card size="small">
              <a-statistic title="晚自习缺勤" :value="detail.summary?.attendance?.absent ?? 0" suffix="人" />
            </a-card>
          </a-col>
          <a-col :xs="12" :sm="12" :md="6">
            <a-card size="small">
              <a-statistic title="扣分记录" :value="detail.summary?.deductions?.records ?? 0" suffix="条" />
            </a-card>
          </a-col>
          <a-col :xs="12" :sm="12" :md="6">
            <a-card size="small">
              <a-statistic title="累计扣分" :value="detail.summary?.deductions?.points ?? 0" suffix="分" />
            </a-card>
          </a-col>
        </a-row>

        <a-card title="班级晚自习出勤" size="small" mt-4>
          <a-table
            :data-source="detail.summary?.attendance?.classes ?? []"
            :pagination="false"
            row-key="classId"
            size="small"
            :scroll="{ x: 480 }"
          >
            <a-table-column title="班级" data-index="className" :width="160" />
            <a-table-column title="实到" data-index="present" :width="100">
              <template #default="{ text }">
                <a-tag color="green">
                  {{ text }} 人
                </a-tag>
              </template>
            </a-table-column>
            <a-table-column title="缺勤" data-index="absent" :width="100">
              <template #default="{ text }">
                <a-tag :color="text > 0 ? 'orange' : 'default'">
                  {{ text }} 人
                </a-tag>
              </template>
            </a-table-column>
            <a-table-column title="记录数" data-index="records" :width="100" />
          </a-table>
        </a-card>

        <a-row :gutter="[12, 12]" mt-4>
          <a-col :xs="24" :sm="24" :md="12">
            <a-card title="班级扣分" size="small">
              <a-table
                :data-source="detail.summary?.deductions?.classStats ?? []"
                :pagination="false"
                row-key="classId"
                size="small"
                :scroll="{ x: 320 }"
              >
                <a-table-column title="班级" data-index="className" />
                <a-table-column title="记录" data-index="recordCount" :width="80" />
                <a-table-column title="扣分" data-index="points" :width="80" />
              </a-table>
            </a-card>
          </a-col>
          <a-col :xs="24" :sm="24" :md="12">
            <a-card title="扣分较多学生" size="small">
              <a-table
                :data-source="detail.summary?.deductions?.topStudents ?? []"
                :pagination="false"
                :row-key="record => `${record.studentNo}-${record.name}`"
                size="small"
                :scroll="{ x: 320 }"
              >
                <a-table-column title="学生" data-index="name" />
                <a-table-column title="班级" data-index="className" />
                <a-table-column title="扣分" data-index="points" :width="80" />
              </a-table>
            </a-card>
          </a-col>
        </a-row>

        <a-card title="报告全文" size="small" mt-4>
          <template #extra>
            <a-button size="small" type="primary" @click="copyReport(detail)">
              <template #icon>
                <CopyOutlined />
              </template>
              复制周报
            </a-button>
          </template>
          <pre class="report-content">{{ detail.content }}</pre>
        </a-card>
      </template>
    </a-drawer>
  </page-container>
</template>

<style scoped lang="less">
.report-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}
.report-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.report-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}
.report-period {
  font-size: 12px;
  color: var(--text-color-1);
}
.report-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
}
.report-stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px;
  border-radius: 8px;
  background: var(--hover-color);
  text-align: center;
}
.report-stat-value {
  font-size: 18px;
  font-weight: 600;
}
.report-stat-label {
  font-size: 12px;
  color: var(--text-color-1);
}
.report-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 12px;
}
.report-created {
  font-size: 12px;
  color: var(--text-color-1);
}
.report-content {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-size: 13px;
  line-height: 1.7;
  max-height: 420px;
  overflow: auto;
  font-family: inherit;
}
@media (max-width: 575px) {
  .report-grid {
    grid-template-columns: 1fr;
  }
  .report-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
