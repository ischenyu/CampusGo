<script setup>
import { LoginOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import dayjs from 'dayjs'
import { getPublicDeductionsApi } from '~@/api/public/deduction'

defineOptions({ name: 'PublicDeductions' })

const loading = ref(false)
const router = useRouter()
const data = ref({ days: 7, startDate: '', endDate: '', totalRecords: 0, totalPoints: 0, list: [] })
const updatedAt = ref('')
const { isMobile } = useQueryBreakpoints()
const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
  showSizeChanger: false,
  showTotal: total => `共 ${total} 条`,
  onChange: (current) => {
    pagination.current = current
  },
})
const classCount = computed(() => new Set((data.value.list ?? []).map(item => item.className)).size)
let timer

async function load() {
  loading.value = true
  try {
    const res = await getPublicDeductionsApi({ days: 7 })
    if (res?.code === 0 && res.data) {
      data.value = res.data
      pagination.total = res.data.list?.length ?? 0
      pagination.current = 1
      updatedAt.value = dayjs().format('YYYY-MM-DD HH:mm:ss')
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = setInterval(load, 60000)
})
onBeforeUnmount(() => {
  clearInterval(timer)
})
</script>

<template>
  <div class="public-page">
    <div class="public-container">
      <div class="public-header">
        <div>
          <div class="public-title">
            最近一周扣分记录
          </div>
          <div class="public-subtitle">
            {{ data.startDate }} 至 {{ data.endDate }} · 每 60 秒自动刷新
          </div>
        </div>
        <a-space wrap>
          <a-button :loading="loading" @click="load">
            <template #icon>
              <ReloadOutlined />
            </template>
            刷新
          </a-button>
          <a-button type="primary" ghost @click="router.push('/login')">
            <template #icon>
              <LoginOutlined />
            </template>
            登录
          </a-button>
        </a-space>
      </div>

      <a-row :gutter="[12, 12]" class="public-stats">
        <a-col :xs="8" :sm="8" :md="8">
          <a-card size="small">
            <a-statistic title="扣分记录" :value="data.totalRecords" suffix="条" />
          </a-card>
        </a-col>
        <a-col :xs="8" :sm="8" :md="8">
          <a-card size="small">
            <a-statistic title="累计扣分" :value="data.totalPoints" suffix="分" />
          </a-card>
        </a-col>
        <a-col :xs="8" :sm="8" :md="8">
          <a-card size="small">
            <a-statistic title="涉及班级" :value="classCount" suffix="个" />
          </a-card>
        </a-col>
      </a-row>

      <a-card title="扣分明细" size="small" class="public-card">
        <template #extra>
          <span class="public-updated">{{ updatedAt ? `更新于 ${updatedAt}` : '' }}</span>
        </template>

        <a-spin :spinning="loading">
          <template v-if="isMobile">
            <a-list :data-source="data.list" size="small">
              <template #renderItem="{ item }">
                <a-list-item>
                  <a-list-item-meta>
                    <template #title>
                      {{ item.className || '—' }} · {{ item.studentName || '—' }}
                    </template>
                    <template #description>
                      {{ item.reason }} · {{ item.createdAt }}
                    </template>
                  </a-list-item-meta>
                  <a-tag color="red">
                    -{{ item.points }} 分
                  </a-tag>
                </a-list-item>
              </template>
            </a-list>
            <a-empty v-if="!loading && !data.list?.length" description="最近一周暂无扣分记录" />
          </template>

          <template v-else>
            <a-table
              row-key="id"
              :data-source="data.list"
              :pagination="pagination"
              :scroll="{ x: 720 }"
              size="middle"
            >
              <a-table-column title="时间" data-index="createdAt" :width="180" />
              <a-table-column title="班级" data-index="className" :width="160" />
              <a-table-column title="学生" data-index="studentName" :width="120" />
              <a-table-column title="扣分" :width="100">
                <template #default="{ record }">
                  <a-tag color="red">
                    -{{ record.points }} 分
                  </a-tag>
                </template>
              </a-table-column>
              <a-table-column title="扣分原因" data-index="reason" />
            </a-table>
          </template>
        </a-spin>
      </a-card>

      <div class="public-footer">
        仅展示最近 7 天扣分记录 · CampusGo
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.public-page {
  min-height: 100vh;
  padding: 24px 16px 40px;
  background: var(--bg-color-container);
  overflow-x: hidden;
}
.public-container {
  max-width: 1100px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.public-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.public-title {
  font-size: 22px;
  font-weight: 600;
  line-height: 1.3;
}
.public-subtitle {
  margin-top: 4px;
  font-size: 13px;
  color: var(--text-color-1);
}
.public-updated {
  font-size: 12px;
  color: var(--text-color-1);
}
.public-footer {
  text-align: center;
  font-size: 12px;
  color: var(--text-color-1);
}
@media (max-width: 575px) {
  .public-page {
    padding: 16px 10px 32px;
  }
  .public-title {
    font-size: 19px;
  }
}
</style>
