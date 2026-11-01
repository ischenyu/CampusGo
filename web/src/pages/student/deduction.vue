<script setup>
import { DeleteOutlined, ExportOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import {
  batchDeleteDeductionsApi,
  createDeductionApi,
  deleteDeductionApi,
  exportDeductionsApi,
  getDeductionsApi,
} from '~@/api/student/deduction'
import { getAllClassesApi } from '~@/api/student/class'
import { getStudentsApi } from '~@/api/student/student'
import { downloadBlob, todayStamp } from '~@/utils/download'

const message = useMessage()
const loading = ref(false)
const classes = ref([])
const students = ref([])
const dataSource = ref([])
const selectedRowKeys = ref([])
const dateRange = ref([])
const classOptions = computed(() => classes.value.map(item => ({ label: item.name, value: item.id })))
const studentOptions = computed(() => students.value.map(item => ({
  label: `${item.name}${item.studentNo ? `（${item.studentNo}）` : ''}`,
  value: item.id,
})))

const search = reactive({ classId: undefined, studentId: undefined, keyword: '' })
const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showQuickJumper: true,
  showTotal: total => `共 ${total} 条`,
  onChange: (current, pageSize) => {
    pagination.current = current
    pagination.pageSize = pageSize
    init()
  },
})

const addOpen = ref(false)
const addModel = reactive({ classId: undefined, studentId: undefined, points: 1, reason: '' })

async function loadStudents(classId, resetSearch = true) {
  students.value = []
  if (resetSearch)
    search.studentId = undefined
  if (!classId)
    return
  try {
    const res = await getStudentsApi({ page: 1, pageSize: 200, classId })
    students.value = res.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
}

async function init() {
  loading.value = true
  try {
    const [classRes, listRes] = await Promise.all([
      getAllClassesApi(),
      getDeductionsApi({
        page: pagination.current,
        pageSize: pagination.pageSize,
        classId: search.classId,
        studentId: search.studentId,
        keyword: search.keyword || undefined,
        startDate: dateRange.value?.[0],
        endDate: dateRange.value?.[1],
      }),
    ])
    classes.value = classRes.data?.list ?? []
    dataSource.value = listRes.data?.list ?? []
    pagination.total = listRes.data?.total ?? 0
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

async function batchDeleteDeductions() {
  if (!selectedRowKeys.value.length) {
    message.warning('请先选择扣分记录')
    return
  }
  const close = message.loading('批量删除中...')
  try {
    const res = await batchDeleteDeductionsApi({ ids: selectedRowKeys.value })
    if (res.code === 0) {
      const result = res.data ?? {}
      if (result.deleted)
        message.success(`已删除 ${result.deleted} 条扣分记录，学生累计扣分已同步`)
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

function onReset() {
  search.classId = undefined
  search.studentId = undefined
  search.keyword = ''
  dateRange.value = []
  students.value = []
  selectedRowKeys.value = []
  pagination.current = 1
  init()
}

function onClassChange(value) {
  loadStudents(value)
}

function openAdd() {
  Object.assign(addModel, { classId: search.classId, studentId: undefined, points: 1, reason: '' })
  if (search.classId)
    loadStudents(search.classId, false)
  addOpen.value = true
}

async function onAddClassChange(value) {
  addModel.studentId = undefined
  if (!value) {
    students.value = []
    return
  }
  try {
    const res = await getStudentsApi({ page: 1, pageSize: 200, classId: value })
    students.value = res.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
}

async function submitAdd() {
  if (!addModel.studentId || !addModel.reason.trim()) {
    message.warning('请选择学生并填写扣分原因')
    return
  }
  const close = message.loading('提交中...')
  try {
    const res = await createDeductionApi({
      studentId: addModel.studentId,
      points: addModel.points,
      reason: addModel.reason,
    })
    if (res.code === 0) {
      message.success('扣分成功')
      addOpen.value = false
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

async function handleDelete(record) {
  const close = message.loading('删除中...')
  try {
    const res = await deleteDeductionApi({ id: record.id })
    if (res.code === 0)
      message.success('删除成功，学生累计扣分已同步')
    init()
  }
  catch (e) {
    console.error(e)
  }
  finally {
    close()
  }
}

async function exportData() {
  const close = message.loading('导出中...')
  try {
    const blob = await exportDeductionsApi({
      classId: search.classId,
      studentId: search.studentId,
      keyword: search.keyword || undefined,
      startDate: dateRange.value?.[0],
      endDate: dateRange.value?.[1],
    })
    downloadBlob(blob, `扣分记录_${todayStamp()}.xlsx`)
    message.success('导出成功')
  }
  catch (e) {
    console.error(e)
  }
  finally {
    close()
  }
}

onMounted(init)
</script>

<template>
  <page-container>
    <a-card mb-4>
      <a-form :model="search" layout="inline">
        <a-form-item label="班级">
          <a-select
            v-model:value="search.classId"
            :options="classOptions"
            allow-clear
            placeholder="全部班级"
            style="width: 160px"
            @change="onClassChange"
          />
        </a-form-item>
        <a-form-item label="学生">
          <a-select
            v-model:value="search.studentId"
            :options="studentOptions"
            allow-clear
            show-search
            :filter-option="(input, option) => option.label.includes(input)"
            placeholder="全部学生"
            style="width: 200px"
          />
        </a-form-item>
        <a-form-item label="关键字">
          <a-input v-model:value="search.keyword" placeholder="姓名 / 学号 / 原因" allow-clear style="width: 180px" @press-enter="onSearch" />
        </a-form-item>
        <a-form-item label="日期">
          <a-range-picker v-model:value="dateRange" value-format="YYYY-MM-DD" style="width: 240px" />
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

    <a-card title="扣分记录">
      <template #extra>
        <a-space>
          <a-button type="primary" @click="openAdd">
            <template #icon>
              <PlusOutlined />
            </template>
            新增扣分
          </a-button>
          <a-button @click="exportData">
            <template #icon>
              <ExportOutlined />
            </template>
            导出报表
          </a-button>
          <a-popconfirm
            :title="`确定删除选中的 ${selectedRowKeys.length} 条扣分记录？删除后学生累计扣分会同步减少`"
            :disabled="!selectedRowKeys.length"
            @confirm="batchDeleteDeductions"
          >
            <a-button danger :disabled="!selectedRowKeys.length">
              <template #icon>
                <DeleteOutlined />
              </template>
              批量删除{{ selectedRowKeys.length ? `(${selectedRowKeys.length})` : '' }}
            </a-button>
          </a-popconfirm>
          <a-tooltip title="刷新">
            <a-button type="text" :loading="loading" @click="init">
              <template #icon>
                <ReloadOutlined />
              </template>
            </a-button>
          </a-tooltip>
        </a-space>
      </template>

      <a-table
        row-key="id"
        :loading="loading"
        :data-source="dataSource"
        :pagination="pagination"
        :row-selection="{ selectedRowKeys, onChange: onSelectChange, preserveSelectedRowKeys: true }"
        :scroll="{ x: 1000 }"
      >
        <a-table-column title="班级" data-index="className" :width="140" />
        <a-table-column title="学生" data-index="studentName" :width="120" />
        <a-table-column title="学号" data-index="studentNo" :width="140" />
        <a-table-column title="扣分" data-index="points" :width="90">
          <template #default="{ text }">
            <a-tag color="red">
              -{{ text }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="扣分原因" data-index="reason" :width="260" />
        <a-table-column title="操作人员" data-index="operator" :width="140" />
        <a-table-column title="扣分时间" data-index="createdAt" :width="180" />
        <a-table-column title="操作" :width="90" fixed="right">
          <template #default="{ record }">
            <a-popconfirm title="删除后学生累计扣分会同步减少，确定删除？" @confirm="handleDelete(record)">
              <a c-error>删除</a>
            </a-popconfirm>
          </template>
        </a-table-column>
      </a-table>
    </a-card>

    <a-modal v-model:open="addOpen" title="新增扣分记录" @ok="submitAdd">
      <a-form layout="vertical">
        <a-form-item label="班级" required>
          <a-select v-model:value="addModel.classId" :options="classOptions" placeholder="请选择班级" @change="onAddClassChange" />
        </a-form-item>
        <a-form-item label="学生" required>
          <a-select
            v-model:value="addModel.studentId"
            :options="studentOptions"
            show-search
            :filter-option="(input, option) => option.label.includes(input)"
            placeholder="请选择学生"
          />
        </a-form-item>
        <a-form-item label="扣分数值" required>
          <a-input-number v-model:value="addModel.points" :min="1" :max="100" style="width: 100%" />
        </a-form-item>
        <a-form-item label="扣分原因" required>
          <a-textarea v-model:value="addModel.reason" :rows="3" placeholder="例如：自习课说话" />
        </a-form-item>
      </a-form>
    </a-modal>
  </page-container>
</template>
