<script setup>
import {
  CheckCircleOutlined,
  CopyOutlined,
  HistoryOutlined,
  LeftOutlined,
  ReloadOutlined,
  RightOutlined,
  TeamOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons-vue'
import dayjs from 'dayjs'
import { getAttendanceClassesApi, submitAttendancesApi } from '~@/api/student/attendance'
import { copyText } from '~@/utils/clipboard'

defineOptions({ name: 'StudentAttendance' })

const message = useMessage()
const router = useRouter()

const today = dayjs().format('YYYY-MM-DD')
// setup：选择日期和班级；record：全屏卡片逐个录入；success：完成页
const phase = ref('setup')
const loading = ref(false)
const submitting = ref(false)
const date = ref(today)
const checkMode = ref('evening')
const customModeName = ref('')
const statusOptions = ['正常', '迟到', '早退', '请假', '违纪', '其他'].map(item => ({ label: item, value: item }))
const classes = ref([])
const selectedIds = ref([])
const entries = ref([])
const currentIndex = ref(0)
const submitted = ref(null)
const reportText = ref('')

const dateLabel = computed(() => {
  const d = dayjs(date.value)
  return d.isValid() ? d.format('M月D日') : date.value
})
const modeLabel = computed(() => {
  if (checkMode.value === 'custom')
    return customModeName.value.trim() || '自定义查课'
  return '晚自习'
})
const currentEntry = computed(() => entries.value[currentIndex.value] ?? {})
const isFirst = computed(() => currentIndex.value <= 0)
const isLast = computed(() => currentIndex.value >= entries.value.length - 1)
const progressPercent = computed(() => {
  if (!entries.value.length)
    return 0
  return Math.round(((currentIndex.value + 1) / entries.value.length) * 100)
})
const pendingClasses = computed(() => classes.value.filter(item => !item.recorded))
const classGroups = computed(() => {
  const map = new Map()
  for (const item of classes.value) {
    const key = item.divisionId || 0
    if (!map.has(key))
      map.set(key, { key, name: item.divisionName || '未分学部', items: [] })
    map.get(key).items.push(item)
  }
  return [...map.values()]
})
const recordedClasses = computed(() => classes.value.filter(item => item.recorded))
const selectableAllChecked = computed(() => classes.value.length > 0 && selectedIds.value.length === classes.value.length)
const maxPresent = computed(() => {
  const total = Number(currentEntry.value.total) || 0
  return total > 0 ? total : 999
})
const absenceCount = computed(() => {
  const total = Number(currentEntry.value.total) || 0
  return Math.max(total - (Number(currentEntry.value.present) || 0), 0)
})

function toggleSelected(id) {
  if (selectedIds.value.includes(id))
    selectedIds.value = selectedIds.value.filter(item => item !== id)
  else
    selectedIds.value = [...selectedIds.value, id]
}

function groupAllSelected(group) {
  return group.items.every(item => selectedIds.value.includes(item.id))
}

function groupPartialSelected(group) {
  const count = group.items.filter(item => selectedIds.value.includes(item.id)).length
  return count > 0 && count < group.items.length
}

function toggleGroup(group) {
  const ids = group.items.map(item => item.id)
  if (groupAllSelected(group))
    selectedIds.value = selectedIds.value.filter(id => !ids.includes(id))
  else
    selectedIds.value = [...new Set([...selectedIds.value, ...ids])]
}

function selectUnrecorded() {
  const ids = pendingClasses.value.map(item => item.id)
  selectedIds.value = ids.length ? ids : classes.value.map(item => item.id)
}

function selectAll() {
  selectedIds.value = classes.value.map(item => item.id)
}

async function loadClasses() {
  if (checkMode.value === 'custom' && !customModeName.value.trim()) {
    classes.value = []
    selectedIds.value = []
    return
  }
  loading.value = true
  try {
    const res = await getAttendanceClassesApi({
      date: date.value,
      mode: checkMode.value,
      modeName: checkMode.value === 'custom' ? customModeName.value.trim() : undefined,
    })
    classes.value = res.data?.list ?? []
    const pending = classes.value.filter(item => !item.recorded)
    selectedIds.value = (pending.length ? pending : classes.value).map(item => item.id)
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function onDateChange() {
  phase.value = 'setup'
  loadClasses()
}

function onModeChange() {
  phase.value = 'setup'
  loadClasses()
}

function buildEntries() {
  entries.value = selectedIds.value
    .map((id) => {
      const cls = classes.value.find(item => item.id === id)
      if (!cls)
        return null
      const total = Number(cls.studentCount) || 0
      const present = cls.recorded ? Number(cls.presentCount) || 0 : total
      return {
        classId: cls.id,
        name: cls.name,
        total,
        present: present > total && total > 0 ? total : present,
        status: cls.recorded ? cls.status || '' : '',
        remark: cls.recorded ? cls.remark || '' : '',
        recorded: !!cls.recorded,
      }
    })
    .filter(Boolean)
}

function startRecording() {
  if (!selectedIds.value.length) {
    message.warning('请至少选择一个班级')
    return
  }
  buildEntries()
  if (!entries.value.length) {
    message.warning('没有可录入的班级')
    return
  }
  currentIndex.value = 0
  phase.value = 'record'
}

function adjustPresent(delta) {
  const entry = currentEntry.value
  if (!entry || entry.classId === undefined)
    return
  const step = Math.abs(delta) > 1 ? Math.sign(delta) : delta
  const next = Number(entry.present || 0) + step
  entry.present = Math.min(Math.max(next, 0), maxPresent.value)
}

function fillAllPresent() {
  const entry = currentEntry.value
  if (!entry || entry.classId === undefined)
    return
  entry.present = Number(entry.total) || 0
}

function goPrev() {
  if (!isFirst.value)
    currentIndex.value -= 1
}

function goNext() {
  if (!isLast.value)
    currentIndex.value += 1
}

let touchStartX = 0
function onTouchStart(event) {
  touchStartX = event.changedTouches?.[0]?.clientX ?? 0
}
function onTouchEnd(event) {
  const endX = event.changedTouches?.[0]?.clientX ?? 0
  const delta = endX - touchStartX
  if (Math.abs(delta) < 60)
    return
  if (delta < 0)
    goNext()
  else
    goPrev()
}

function onKeydown(event) {
  if (phase.value !== 'record')
    return
  if (event.key === 'ArrowLeft')
    goPrev()
  else if (event.key === 'ArrowRight')
    goNext()
}

async function submitAll() {
  if (submitting.value)
    return
  submitting.value = true
  try {
    const res = await submitAttendancesApi({
      date: date.value,
      mode: checkMode.value,
      modeName: checkMode.value === 'custom' ? customModeName.value.trim() : '',
      items: entries.value.map(item => ({
        classId: item.classId,
        presentCount: Number(item.present) || 0,
        status: item.status || '',
        remark: item.remark || '',
      })),
    })
    if (res.code === 0) {
      submitted.value = res.data
      reportText.value = res.data?.report ?? ''
      phase.value = 'success'
      message.success('晚自习查课记录已保存')
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    submitting.value = false
  }
}

async function copyReport(text) {
  const value = text ?? reportText.value
  if (!value)
    return
  const ok = await copyText(value)
  if (ok)
    message.success('报告已复制，可直接粘贴发送')
  else
    message.error('复制失败，请长按文本手动复制')
}

function backToSetup() {
  phase.value = 'setup'
  currentIndex.value = 0
  submitted.value = null
  reportText.value = ''
  loadClasses()
}

function goRecords() {
  router.push('/student/attendance-records')
}

onMounted(() => {
  loadClasses()
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div>
    <!-- ================= 选择班级 ================= -->
    <page-container v-if="phase === 'setup'" title="查课模式 · 晚自习">
      <template #extra>
        <a-button type="text" :loading="loading" @click="loadClasses">
          <template #icon>
            <ReloadOutlined />
          </template>
        </a-button>
      </template>

      <a-card mb-4>
        <div flex flex-col gap-16px>
          <div class="flex flex-wrap items-center gap-12px">
            <span class="text-14px muted">查课日期</span>
            <a-date-picker
              v-model:value="date"
              value-format="YYYY-MM-DD"
              :allow-clear="false"
              size="large"
              style="max-width: 200px;"
              @change="onDateChange"
            />
            <a-tag color="blue">
              {{ dateLabel }} · {{ modeLabel }}
            </a-tag>
          </div>
          <div class="mode-row">
            <span class="text-14px muted">查课类型</span>
            <a-radio-group v-model:value="checkMode" button-style="solid" @change="onModeChange">
              <a-radio-button value="evening">
                晚自习（默认）
              </a-radio-button>
              <a-radio-button value="custom">
                自定义查课
              </a-radio-button>
            </a-radio-group>
            <a-input
              v-if="checkMode === 'custom'"
              v-model:value="customModeName"
              :maxlength="50"
              placeholder="查课名称，例如：上午第二节课"
              style="max-width: 260px;"
              @press-enter="onModeChange"
              @blur="onModeChange"
            />
          </div>
          <a-alert type="info" show-icon>
            <template #message>
              依次为每个班级录入{{ modeLabel }}的实到人数，全部录入完成后会生成可一键复制的报告。可填写班级状况（如正常、迟到、违纪）与备注。
              已录入 {{ recordedClasses.length }} / {{ classes.length }} 个班级。
            </template>
          </a-alert>
          <a-alert
            v-if="checkMode === 'custom' && !customModeName.trim()"
            type="warning"
            show-icon
            message="请先填写自定义查课名称（例如：上午第二节课），再选择班级录入。"
          />
          <a-empty v-if="!loading && checkMode === 'custom' && !customModeName.trim()" />
          <a-empty v-else-if="!loading && !classes.length" description="暂无可录入的班级，请先在「班级管理」中创建班级">
            <a-button type="primary" @click="router.push('/student/class')">
              去创建班级
            </a-button>
          </a-empty>
        </div>
      </a-card>

      <a-card v-if="classes.length" title="选择班级" mb-4>
        <template #extra>
          <a-space>
            <a-button size="small" @click="selectUnrecorded">
              仅未录入
            </a-button>
            <a-button size="small" @click="selectAll">
              全选
            </a-button>
          </a-space>
        </template>
        <a-spin :spinning="loading">
          <div class="class-groups">
            <div v-for="group in classGroups" :key="group.key" class="class-group">
              <div class="class-group-head">
                <a-checkbox
                  :checked="groupAllSelected(group)"
                  :indeterminate="groupPartialSelected(group)"
                  @click.stop
                  @change="toggleGroup(group)"
                />
                <span class="class-group-name">{{ group.name }}</span>
                <a-tag>{{ group.items.length }} 个班级</a-tag>
                <a-button type="link" size="small" @click="toggleGroup(group)">
                  {{ groupAllSelected(group) ? '取消全选' : '全选该学部' }}
                </a-button>
              </div>
              <div class="class-select-list">
                <div
                  v-for="item in group.items"
                  :key="item.id"
                  class="class-select-item"
                  :class="{ 'is-checked': selectedIds.includes(item.id) }"
                  @click="toggleSelected(item.id)"
                >
                  <a-checkbox
                    :checked="selectedIds.includes(item.id)"
                    @click.stop
                    @change="toggleSelected(item.id)"
                  />
                  <span class="class-select-name">{{ item.name }}</span>
                  <span class="class-select-meta">
                    <a-tag :color="item.recorded ? 'green' : 'default'">
                      {{ item.recorded ? `已录入 ${item.presentCount} 人` : '待录入' }}
                    </a-tag>
                    <span class="muted">应到 {{ item.studentCount }} 人</span>
                  </span>
                </div>
              </div>
            </div>
          </div>
        </a-spin>
        <div flex justify-between items-center mt-16px flex-wrap gap-12px>
          <span class="muted">
            已选择 <b style="color: #1677ff;">{{ selectedIds.length }}</b> 个班级
          </span>
          <a-button type="primary" size="large" block class="start-btn" @click="startRecording">
            <template #icon>
              <ThunderboltOutlined />
            </template>
            开始逐个录入（{{ selectedIds.length }} 个班级）
          </a-button>
        </div>
      </a-card>
    </page-container>

    <!-- ================= 全屏卡片录入 ================= -->
    <div v-else-if="phase === 'record'" class="attendance-stage">
      <div class="stage-head">
        <a-button shape="round" @click="backToSetup">
          <template #icon>
            <LeftOutlined />
          </template>
          返回
        </a-button>
        <div class="stage-head-center">
          <span class="stage-head-date">{{ dateLabel }} 晚自习</span>
          <span class="stage-head-sub">第 {{ currentIndex + 1 }} / {{ entries.length }} 个班级</span>
        </div>
        <a-tag color="blue">
          {{ progressPercent }}%
        </a-tag>
      </div>
      <a-progress :percent="progressPercent" :show-info="false" size="small" />

      <div
        class="class-card"
        @touchstart.passive="onTouchStart"
        @touchend.passive="onTouchEnd"
      >
        <div class="class-card-inner">
          <div class="class-badge">
            <TeamOutlined />
            <span>{{ currentEntry.recorded ? '今日已录入，可修改' : '待录入' }}</span>
          </div>
          <div class="class-name">
            {{ currentEntry.name }}
          </div>
          <div class="class-total">
            应到 <b>{{ currentEntry.total }}</b> 人
            <span class="divider">|</span>
            缺勤 <b>{{ absenceCount }}</b> 人
          </div>

          <div class="counter">
            <button class="counter-btn" :disabled="Number(currentEntry.present) <= 0" @click="adjustPresent(-1)">
              <span class="counter-btn-icon">−</span>
            </button>
            <div class="counter-value">
              <a-input-number
                v-model:value="currentEntry.present"
                :min="0"
                :max="maxPresent"
                :controls="false"
                class="counter-input"
                size="large"
              />
              <span class="counter-unit">人</span>
            </div>
            <button class="counter-btn" :disabled="Number(currentEntry.present) >= maxPresent" @click="adjustPresent(1)">
              <span class="counter-btn-icon">+</span>
            </button>
          </div>

          <a-space wrap justify="center">
            <a-button size="large" @click="fillAllPresent">
              <template #icon>
                <CheckCircleOutlined />
              </template>
              全员到齐
            </a-button>
            <a-button size="large" :disabled="Number(currentEntry.present) <= 0" @click="adjustPresent(-1)">
              减 1 人
            </a-button>
          </a-space>

          <div class="status-row">
            <span class="status-label">班级状况</span>
            <a-select
              v-model:value="currentEntry.status"
              :options="statusOptions"
              allow-clear
              placeholder="选填，如：正常 / 迟到 / 违纪"
              style="width: 100%; max-width: 260px;"
            />
          </div>

          <a-textarea
            v-model:value="currentEntry.remark"
            class="remark-input"
            :rows="2"
            :maxlength="120"
            placeholder="备注（选填，如：3 人请假、后排有人讲话）"
          />
        </div>
      </div>

      <div class="stage-actions">
        <a-button size="large" :disabled="isFirst" @click="goPrev">
          <template #icon>
            <LeftOutlined />
          </template>
          上一个
        </a-button>
        <a-button v-if="!isLast" type="primary" size="large" @click="goNext">
          下一个
          <template #icon>
            <RightOutlined />
          </template>
        </a-button>
        <a-button v-else type="primary" size="large" :loading="submitting" @click="submitAll">
          <template #icon>
            <CheckCircleOutlined />
          </template>
          完成录入
        </a-button>
      </div>
      <div class="stage-tip">
        左右滑动屏幕可切换班级
      </div>
    </div>

    <!-- ================= 完成页 ================= -->
    <page-container v-else-if="phase === 'success'" title="录入完成">
      <a-card :bordered="false">
        <a-result
          status="success"
          title="查课完成"
          :sub-title="`${dateLabel} · ${modeLabel} · 已保存 ${submitted?.total ?? entries.length} 个班级`"
        >
          <template #extra>
            <a-button type="primary" size="large" @click="copyReport()">
              <template #icon>
                <CopyOutlined />
              </template>
              一键复制报告
            </a-button>
            <a-button size="large" @click="backToSetup">
              再查一次
            </a-button>
            <a-button size="large" @click="goRecords">
              <template #icon>
                <HistoryOutlined />
              </template>
              查看查课记录
            </a-button>
          </template>
        </a-result>

        <div class="report-panel">
          <div class="report-title">
            报告内容（点击右侧图标也可复制）
          </div>
          <a-typography-paragraph
            class="report-text"
            :copyable="{ text: reportText }"
          >
            {{ reportText }}
          </a-typography-paragraph>
          <div class="report-hint">
            <template v-if="checkMode === 'evening'">
              格式示例：{{ dateLabel }}晚自习情况：高一(1)班：38人；高一(2)班：40人；
            </template>
            <template v-else>
              格式示例：{{ dateLabel }}{{ customModeName }}查课情况：高一(1)班：38人（正常）；高一(2)班：40人（迟到）；
            </template>
          </div>
        </div>

        <a-card title="本次录入明细" size="small" mt-24px>
          <div class="detail-list">
            <div v-for="item in submitted?.list ?? []" :key="item.id ?? item.classId" class="detail-item">
              <span class="detail-name">{{ item.className }}</span>
              <span class="detail-meta">
                <a-tag color="green">实到 {{ item.presentCount }} 人</a-tag>
                <a-tag v-if="item.absentCount > 0" color="orange">缺勤 {{ item.absentCount }} 人</a-tag>
                <span v-if="item.remark" class="muted">{{ item.remark }}</span>
              </span>
            </div>
          </div>
        </a-card>
      </a-card>
    </page-container>
  </div>
</template>

<style scoped lang="less">
.muted {
  color: var(--text-color-1);
}
.mode-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.status-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  flex-wrap: wrap;
}
.status-label {
  font-size: 13px;
  opacity: 0.9;
}
.class-groups {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.class-group-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--ant-color-border, #f0f0f0);
  margin-bottom: 8px;
}
.class-group-name {
  font-weight: 600;
}
.class-select-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.class-select-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid var(--ant-color-border, #e5e6eb);
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
  background: var(--bg-color);
  min-height: 52px;
}
.class-select-item.is-checked {
  border-color: var(--ant-color-primary, #1677ff);
  background: color-mix(in srgb, var(--ant-color-primary, #1677ff) 6%, transparent);
}
.class-select-name {
  flex: 1;
  font-size: 15px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.class-select-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.start-btn {
  max-width: 420px;
}

/* 全屏卡片录入 */
.attendance-stage {
  margin: -24px;
  min-height: calc(100vh - 48px);
  min-height: calc(100dvh - 48px);
  padding: 16px;
  padding-bottom: calc(16px + env(safe-area-inset-bottom, 0px));
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: var(--bg-color-container);
  box-sizing: border-box;
}
.stage-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.stage-head-center {
  display: flex;
  flex-direction: column;
  align-items: center;
  line-height: 1.3;
}
.stage-head-date {
  font-size: 15px;
  font-weight: 600;
}
.stage-head-sub {
  font-size: 12px;
  color: var(--text-color-1);
}
.class-card {
  flex: 1;
  display: flex;
  align-items: stretch;
  justify-content: center;
  border-radius: 24px;
  padding: 20px;
  background: linear-gradient(160deg, #1677ff 0%, #4c9aff 45%, #7b61ff 100%);
  box-shadow: 0 12px 32px rgba(22, 119, 255, 0.28);
  color: #fff;
  touch-action: pan-y;
  max-width: 640px;
  width: 100%;
  margin: 0 auto;
  overflow: hidden;
}
.class-card-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  width: 100%;
}
.class-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.18);
  font-size: 12px;
}
.class-name {
  font-size: 30px;
  font-weight: 700;
  text-align: center;
  line-height: 1.25;
  word-break: break-all;
}
.class-total {
  font-size: 14px;
  opacity: 0.92;
}
.class-total b {
  font-size: 18px;
}
.class-total .divider {
  margin: 0 8px;
  opacity: 0.5;
}
.counter {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18px;
  width: 100%;
}
.counter-btn {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  border: none;
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  -webkit-tap-highlight-color: transparent;
}
.counter-btn:active:not(:disabled) {
  transform: scale(0.94);
  background: rgba(255, 255, 255, 0.34);
}
.counter-btn:disabled {
  opacity: 0.38;
  cursor: not-allowed;
}
.counter-btn-icon {
  font-size: 30px;
  line-height: 1;
  font-weight: 600;
}
.counter-value {
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.counter-input {
  width: 128px;
  text-align: center;
  background: transparent;
}
/* 输入框外层容器显式使用深色半透明背景：避免浅色主题下白底白字导致数字看不见 */
.counter-input :deep(.ant-input-number) {
  width: 100%;
  height: 64px;
  border: 1px solid rgba(255, 255, 255, 0.45);
  border-radius: 14px;
  background: rgba(0, 0, 0, 0.18);
  box-shadow: none;
}
.counter-input :deep(.ant-input-number:hover) {
  border-color: rgba(255, 255, 255, 0.7);
  background: rgba(0, 0, 0, 0.24);
}
.counter-input :deep(.ant-input-number-focused) {
  border-color: rgba(255, 255, 255, 0.85);
  background: rgba(0, 0, 0, 0.26);
  box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.3);
}
.counter-input :deep(.ant-input-number-input) {
  height: 62px;
  line-height: 62px;
  font-size: 46px;
  font-weight: 700;
  text-align: center;
  color: #fff;
  background: transparent;
  border: none;
  padding: 0;
  caret-color: #fff;
}
.counter-input :deep(.ant-input-number-input)::placeholder {
  color: rgba(255, 255, 255, 0.7);
}
.counter-unit {
  font-size: 16px;
  opacity: 0.9;
}
.remark-input {
  max-width: 420px;
  width: 100%;
  margin-top: 4px;
  border-radius: 12px;
}
.stage-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  max-width: 640px;
  width: 100%;
  margin: 0 auto;
}
.stage-actions .ant-btn {
  flex: 1;
  min-height: 52px;
  border-radius: 14px;
}
.stage-tip {
  text-align: center;
  font-size: 12px;
  color: var(--text-color-1);
}

/* 完成页 */
.report-panel {
  margin: 8px auto 0;
  max-width: 720px;
  padding: 16px;
  border-radius: 14px;
  background: var(--hover-color);
}
.report-title {
  font-size: 13px;
  color: var(--text-color-1);
  margin-bottom: 8px;
}
.report-text {
  font-size: 16px;
  font-weight: 500;
  word-break: break-all;
  margin-bottom: 0 !important;
}
.report-hint {
  margin-top: 8px;
  font-size: 12px;
  color: var(--text-color-1);
}
.detail-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.detail-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 8px 4px;
  border-bottom: 1px dashed var(--ant-color-border, #f0f0f0);
}
.detail-item:last-child {
  border-bottom: none;
}
.detail-name {
  font-weight: 500;
}
.detail-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

/* 移动端适配 */
@media (max-width: 767px) {
  .attendance-stage {
    margin: -24px;
    padding: 12px;
  }
  .class-name {
    font-size: 26px;
  }
  .counter-btn {
    width: 56px;
    height: 56px;
  }
  .counter-input {
    width: 112px;
  }
  .counter-input :deep(.ant-input-number) {
    height: 56px;
  }
  .counter-input :deep(.ant-input-number-input) {
    height: 54px;
    line-height: 54px;
    font-size: 40px;
  }
  .stage-actions .ant-btn {
    min-height: 48px;
  }
  .class-select-item {
    padding: 14px 12px;
  }
  .start-btn {
    width: 100%;
  }
}
</style>
