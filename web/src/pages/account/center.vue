<script setup>
import {
  ApartmentOutlined,
  CopyOutlined,
  FieldTimeOutlined,
  HistoryOutlined,
  ReadOutlined,
  TeamOutlined,
  TrophyOutlined,
} from '@ant-design/icons-vue'
import dayjs from 'dayjs'
import { getAdminUserInfoApi } from '~@/api/common/user'
import { getAllClassesApi } from '~@/api/student/class'
import { getDeductionsApi, getStatisticsApi } from '~@/api/student/deduction'
import {
  getAttendanceClassesApi,
  getAttendanceSummaryApi,
  getAttendancesApi,
} from '~@/api/student/attendance'
import { copyText } from '~@/utils/clipboard'

defineOptions({ name: 'AccountCenter' })

const message = useMessage()
const router = useRouter()
const userStore = useUserStore()
const today = dayjs().format('YYYY-MM-DD')
const loading = ref(false)
const stats = ref({ totalStudents: 0, totalRecords: 0, totalPoints: 0, topStudents: [] })
const classes = ref([])
const todayClasses = ref([])
const summary = ref({ classCount: 0, todayRecorded: 0, todayPresent: 0, todayAbsent: 0, totalRecords: 0 })
const todayReport = ref('')
const recentAttendances = ref([])
const recentDeductions = ref([])
const activeTab = ref('attendance')

const userInfo = computed(() => userStore.userInfo ?? {})
const displayName = computed(() => userInfo.value.nickname || userInfo.value.username || '未登录用户')
const isSuperAdmin = computed(() => Number(userInfo.value.id) === 1)
const hasStudentAccess = computed(() => isSuperAdmin.value || (userInfo.value.roles ?? []).includes('2000'))
const roleTags = computed(() => (userInfo.value.roles ?? []).map(roleLabel))
const classTags = computed(() => userInfo.value.classNames ?? [])
const avatarText = computed(() => (displayName.value || 'U').slice(0, 1).toUpperCase())
const todayPercent = computed(() => {
  const total = Number(summary.value.classCount) || 0
  if (!total)
    return 0
  return Math.min(100, Math.round(((Number(summary.value.todayRecorded) || 0) / total) * 100))
})

function roleLabel(role) {
  switch (`${role}`) {
    case 'admin':
      return '超级管理员'
    case '2000':
      return '班级管理员'
    case '1000':
      return '运营人员'
    case '1001':
      return '访客'
    default:
      return `${role}`
  }
}

async function loadUserInfo() {
  try {
    const res = await getAdminUserInfoApi()
    if (res.code === 0 && res.data)
      userStore.userInfo = res.data
  }
  catch (e) {
    console.error(e)
  }
}

async function loadStats() {
  try {
    const res = await getStatisticsApi()
    if (res.code === 0 && res.data)
      stats.value = res.data
  }
  catch (e) {
    console.error(e)
  }
}

async function loadClasses() {
  try {
    const res = await getAllClassesApi()
    if (res.code === 0)
      classes.value = res.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
}

async function loadAttendance() {
  const results = await Promise.allSettled([
    getAttendanceSummaryApi({ date: today }),
    getAttendanceClassesApi({ date: today }),
    getAttendancesApi({ date: today, page: 1, pageSize: 200 }),
    getAttendancesApi({ page: 1, pageSize: 5 }),
  ])
  const [summaryRes, classesRes, todayRes, recentRes] = results
  if (summaryRes.status === 'fulfilled' && summaryRes.value.code === 0)
    summary.value = summaryRes.value.data ?? summary.value
  if (classesRes.status === 'fulfilled' && classesRes.value.code === 0)
    todayClasses.value = classesRes.value.data?.list ?? []
  if (todayRes.status === 'fulfilled' && todayRes.value.code === 0)
    todayReport.value = todayRes.value.data?.report ?? ''
  if (recentRes.status === 'fulfilled' && recentRes.value.code === 0)
    recentAttendances.value = recentRes.value.data?.list ?? []
}

async function loadDeductions() {
  try {
    const res = await getDeductionsApi({ page: 1, pageSize: 5 })
    if (res.code === 0)
      recentDeductions.value = res.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
}

async function init() {
  loading.value = true
  try {
    await Promise.allSettled([
      loadUserInfo(),
      loadStats(),
      loadClasses(),
      loadAttendance(),
      loadDeductions(),
    ])
  }
  finally {
    loading.value = false
  }
}

async function copyTodayReport() {
  if (!todayReport.value) {
    message.warning('今日还没有查课记录，先去录入吧')
    return
  }
  const ok = await copyText(todayReport.value)
  if (ok)
    message.success('今日报告已复制，可直接粘贴发送')
  else
    message.error('复制失败，请手动选择文本复制')
}

function goAttendance() {
  router.push('/student/attendance')
}

function goRecords() {
  router.push('/student/attendance-records')
}

onMounted(init)
</script>

<template>
  <div class="gutter-example">
    <a-spin :spinning="loading">
      <a-row :gutter="[16, 16]">
        <a-col :xs="24" :sm="24" :md="24" :lg="8">
          <a-card>
            <div class="flex flex-col items-center text-center">
              <a-avatar
                :size="86"
                :style="{ background: 'linear-gradient(135deg, #1677ff, #7b61ff)', fontSize: '32px', fontWeight: 600 }"
              >
                {{ avatarText }}
              </a-avatar>
              <div class="mt-5 text-18px font-600">
                {{ displayName }}
              </div>
              <div class="mt-1 text-13px muted">
                @{{ userInfo.username || '—' }}
              </div>
              <div class="mt-3 flex flex-wrap justify-center gap-6px">
                <a-tag v-for="role in roleTags" :key="role" color="blue">
                  {{ role }}
                </a-tag>
                <a-tag color="green">
                  {{ isSuperAdmin ? '全部班级权限' : `${classTags.length} 个班级权限` }}
                </a-tag>
              </div>
            </div>
            <a-divider class="my-16px" />
            <a-descriptions :column="1" size="small">
              <a-descriptions-item label="账号状态">
                <a-badge status="processing" text="正常" />
              </a-descriptions-item>
              <a-descriptions-item label="邮箱">
                {{ userInfo.email || '未设置' }}
              </a-descriptions-item>
              <a-descriptions-item label="手机号">
                {{ userInfo.phone || '未设置' }}
              </a-descriptions-item>
              <a-descriptions-item label="加入时间">
                {{ userInfo.createdAt || '—' }}
              </a-descriptions-item>
              <a-descriptions-item label="负责班级">
                <template v-if="isSuperAdmin">
                  全部班级
                </template>
                <template v-else-if="classTags.length">
                  {{ classTags.join('、') }}
                </template>
                <template v-else>
                  未分配班级
                </template>
              </a-descriptions-item>
            </a-descriptions>
            <div class="mt-4 flex gap-8px">
              <a-button block @click="router.push('/account/settings')">
                个人设置
              </a-button>
              <a-button v-if="hasStudentAccess" block type="primary" @click="goAttendance">
                去查晚自习
              </a-button>
            </div>
          </a-card>
        </a-col>

        <a-col :xs="24" :sm="24" :md="24" :lg="16">
          <a-row :gutter="[16, 16]">
            <a-col :xs="12" :sm="12" :md="6">
              <a-card>
                <a-statistic title="管理班级" :value="classes.length" suffix="个">
                  <template #prefix>
                    <ApartmentOutlined class="mr-1" style="color: #1677ff" />
                  </template>
                </a-statistic>
              </a-card>
            </a-col>
            <a-col :xs="12" :sm="12" :md="6">
              <a-card>
                <a-statistic title="学生总数" :value="stats.totalStudents" suffix="人">
                  <template #prefix>
                    <TeamOutlined class="mr-1" style="color: #13c2c2" />
                  </template>
                </a-statistic>
              </a-card>
            </a-col>
            <a-col :xs="12" :sm="12" :md="6">
              <a-card>
                <a-statistic title="晚自习记录" :value="summary.totalRecords" suffix="条">
                  <template #prefix>
                    <ReadOutlined class="mr-1" style="color: #722ed1" />
                  </template>
                </a-statistic>
              </a-card>
            </a-col>
            <a-col :xs="12" :sm="12" :md="6">
              <a-card>
                <a-statistic title="累计扣分" :value="stats.totalPoints" suffix="分">
                  <template #prefix>
                    <TrophyOutlined class="mr-1" style="color: #fa8c16" />
                  </template>
                </a-statistic>
              </a-card>
            </a-col>
          </a-row>

          <a-row :gutter="[16, 16]" class="mt-4">
            <a-col :xs="24" :sm="24" :md="hasStudentAccess ? 12 : 24">
              <a-card title="我负责的班级" size="small">
                <template #extra>
                  <a-button v-if="hasStudentAccess" type="link" size="small" @click="router.push('/student/class')">
                    班级管理
                  </a-button>
                </template>
                <a-empty v-if="!classes.length" description="暂无班级" />
                <div v-else class="class-grid">
                  <div v-for="item in classes" :key="item.id" class="class-chip">
                    <div class="class-chip-name">
                      {{ item.name }}
                    </div>
                    <div class="class-chip-meta">
                      {{ item.studentCount }} 名学生
                    </div>
                  </div>
                </div>
              </a-card>
            </a-col>
            <a-col v-if="hasStudentAccess" :xs="24" :sm="24" :md="12">
              <a-card title="今日查课" size="small">
                <template #extra>
                  <a-button type="link" size="small" @click="goRecords">
                    查课记录
                  </a-button>
                </template>
                <div class="flex flex-col gap-12px">
                  <a-progress
                    :percent="todayPercent"
                    :status="todayPercent >= 100 ? 'success' : 'active'"
                    :format="() => `${summary.todayRecorded || 0}/${summary.classCount || 0}`"
                  />
                  <div class="today-list">
                    <div v-for="item in todayClasses" :key="item.id" class="today-item">
                      <span class="today-name">{{ item.name }}</span>
                      <a-tag v-if="item.recorded" color="green">
                        实到 {{ item.presentCount }} 人
                      </a-tag>
                      <a-tag v-else>
                        待录入
                      </a-tag>
                    </div>
                    <a-empty v-if="!todayClasses.length" description="暂无可录入班级" />
                  </div>
                  <div v-if="todayReport" class="today-report">
                    <div class="today-report-text">
                      {{ todayReport }}
                    </div>
                    <a-button type="primary" block @click="copyTodayReport">
                      <template #icon>
                        <CopyOutlined />
                      </template>
                      复制今日报告
                    </a-button>
                  </div>
                  <a-button v-else block @click="goAttendance">
                    <template #icon>
                      <FieldTimeOutlined />
                    </template>
                    去录入今日晚自习
                  </a-button>
                </div>
              </a-card>
            </a-col>
          </a-row>

          <a-card :bordered="false" class="mt-4">
            <a-tabs v-model:active-key="activeTab">
              <a-tab-pane key="attendance">
                <template #tab>
                  <span><HistoryOutlined /> 最近查课</span>
                </template>
                <a-list :data-source="recentAttendances" size="small">
                  <template #renderItem="{ item }">
                    <a-list-item>
                      <a-list-item-meta>
                        <template #title>
                          {{ item.studyDate }} · {{ item.className }}
                        </template>
                        <template #description>
                          实到 {{ item.presentCount }} / 应到 {{ item.totalCount }} 人 · 记录人：{{ item.operator || '—' }}
                        </template>
                      </a-list-item-meta>
                      <a-tag :color="item.absentCount > 0 ? 'orange' : 'green'">
                        缺勤 {{ item.absentCount }} 人
                      </a-tag>
                    </a-list-item>
                  </template>
                </a-list>
              </a-tab-pane>
              <a-tab-pane key="deduction">
                <template #tab>
                  <span><TrophyOutlined /> 最近扣分</span>
                </template>
                <a-list :data-source="recentDeductions" size="small">
                  <template #renderItem="{ item }">
                    <a-list-item>
                      <a-list-item-meta>
                        <template #title>
                          {{ item.className }} · {{ item.studentName }}
                        </template>
                        <template #description>
                          {{ item.reason }} · {{ item.operator }} · {{ item.createdAt }}
                        </template>
                      </a-list-item-meta>
                      <a-tag color="red">
                        -{{ item.points }} 分
                      </a-tag>
                    </a-list-item>
                  </template>
                </a-list>
              </a-tab-pane>
            </a-tabs>
          </a-card>
        </a-col>
      </a-row>
    </a-spin>
  </div>
</template>

<style scoped lang="less">
.muted {
  color: var(--text-color-1);
}
.class-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 10px;
}
.class-chip {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--hover-color);
  border: 1px solid var(--ant-color-border-secondary, #f0f0f0);
}
.class-chip-name {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.class-chip-meta {
  font-size: 12px;
  color: var(--text-color-1);
  margin-top: 2px;
}
.today-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 190px;
  overflow: auto;
}
.today-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}
.today-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.today-report {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.today-report-text {
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--hover-color);
  font-size: 13px;
  line-height: 1.6;
  word-break: break-all;
}
</style>
