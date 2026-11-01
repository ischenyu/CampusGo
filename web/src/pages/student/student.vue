<script setup>
import {
  DeleteOutlined,
  ExportOutlined,
  MinusCircleOutlined,
  PlusOutlined,
  ReloadOutlined,
  UploadOutlined,
} from '@ant-design/icons-vue'
import {
  batchDeleteStudentsApi,
  createStudentApi,
  deleteStudentApi,
  downloadImportTemplateApi,
  exportStudentsApi,
  getStudentsApi,
  importStudentsApi,
  updateStudentApi,
} from '~@/api/student/student'
import { getAllClassesApi } from '~@/api/student/class'
import { getDivisionsApi } from '~@/api/student/division'
import { batchDeductionApi, createDeductionApi } from '~@/api/student/deduction'
import { downloadBlob, todayStamp } from '~@/utils/download'

const message = useMessage()
const loading = ref(false)
const classes = ref([])
const dataSource = ref([])
const selectedRowKeys = ref([])
const divisions = ref([])
const search = reactive({ classId: undefined, divisionId: undefined, keyword: '', gender: undefined })
const divisionOptions = computed(() => divisions.value.map(item => ({ label: item.name, value: item.id })))
const filteredClasses = computed(() => search.divisionId ? classes.value.filter(item => item.divisionId === search.divisionId) : classes.value)
const classOptions = computed(() => filteredClasses.value.map(item => ({ label: item.name, value: item.id })))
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

const formOpen = ref(false)
const formRef = ref()
const formModel = reactive({ id: 0, classId: undefined, name: '', studentNo: '', gender: '男' })
const formRules = {
  classId: [{ required: true, message: '请选择班级' }],
  name: [{ required: true, message: '请输入学生姓名' }],
}
const deductOpen = ref(false)
const deductModel = reactive({ studentId: 0, studentName: '', points: 1, reason: '' })
const batchOpen = ref(false)
const batchModel = reactive({ points: 1, reason: '' })
const importOpen = ref(false)
const importFile = ref(null)
const importClassId = ref(undefined)
const importMode = ref('upsert')
const importing = ref(false)
const importResult = ref(null)
const selectedStudents = computed(() => dataSource.value.filter(item => selectedRowKeys.value.includes(item.id)))

async function init() {
  loading.value = true
  try {
    const [divisionRes, classRes, listRes] = await Promise.all([
      getDivisionsApi(),
      getAllClassesApi(),
      getStudentsApi({
        page: pagination.current,
        pageSize: pagination.pageSize,
        classId: search.classId,
        divisionId: search.divisionId,
        keyword: search.keyword || undefined,
        gender: search.gender,
      }),
    ])
    divisions.value = divisionRes.data?.list ?? []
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
  init()
}

function onDivisionChange() {
  if (search.classId && !filteredClasses.value.some(item => item.id === search.classId))
    search.classId = undefined
  onSearch()
}

function onReset() {
  search.classId = undefined
  search.divisionId = undefined
  search.keyword = ''
  search.gender = undefined
  pagination.current = 1
  init()
}

function resetForm() {
  Object.assign(formModel, { id: 0, classId: undefined, name: '', studentNo: '', gender: '男' })
}

function openCreate() {
  resetForm()
  if (search.classId)
    formModel.classId = search.classId
  formOpen.value = true
}

function openEdit(record) {
  Object.assign(formModel, {
    id: record.id,
    classId: record.classId,
    name: record.name,
    studentNo: record.studentNo,
    gender: record.gender || '男',
  })
  formOpen.value = true
}

async function submitForm() {
  try {
    await formRef.value?.validate()
  }
  catch {
    return
  }
  const close = message.loading('保存中...')
  try {
    const payload = {
      id: formModel.id,
      classId: formModel.classId,
      name: formModel.name,
      studentNo: formModel.studentNo,
      gender: formModel.gender,
    }
    const res = formModel.id > 0
      ? await updateStudentApi(payload)
      : await createStudentApi(payload)
    if (res.code === 0) {
      message.success(formModel.id > 0 ? '修改成功' : '创建成功')
      formOpen.value = false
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
    const res = await deleteStudentApi({ id: record.id })
    if (res.code === 0)
      message.success('删除成功')
    init()
  }
  catch (e) {
    console.error(e)
  }
  finally {
    close()
  }
}

async function batchDeleteStudents() {
  if (!selectedRowKeys.value.length) {
    message.warning('请先选择学生')
    return
  }
  const close = message.loading('批量删除中...')
  try {
    const res = await batchDeleteStudentsApi({ ids: selectedRowKeys.value })
    if (res.code === 0) {
      const result = res.data ?? {}
      if (result.deleted)
        message.success(`已删除 ${result.deleted} 名学生`)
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

function openDeduct(record) {
  Object.assign(deductModel, {
    studentId: record.id,
    studentName: record.name,
    points: 1,
    reason: '',
  })
  deductOpen.value = true
}

async function submitDeduct() {
  if (!deductModel.reason.trim()) {
    message.warning('请填写扣分原因')
    return
  }
  const close = message.loading('提交中...')
  try {
    const res = await createDeductionApi({
      studentId: deductModel.studentId,
      points: deductModel.points,
      reason: deductModel.reason,
    })
    if (res.code === 0) {
      message.success('扣分成功')
      deductOpen.value = false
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

function openBatch() {
  if (!selectedRowKeys.value.length) {
    message.warning('请先选择学生')
    return
  }
  batchModel.points = 1
  batchModel.reason = ''
  batchOpen.value = true
}

async function submitBatch() {
  if (!batchModel.reason.trim()) {
    message.warning('请填写扣分原因')
    return
  }
  const close = message.loading('批量扣分中...')
  try {
    const res = await batchDeductionApi({
      studentIds: selectedRowKeys.value,
      points: batchModel.points,
      reason: batchModel.reason,
    })
    if (res.code === 0) {
      message.success(`已为 ${selectedRowKeys.value.length} 名学生扣分`)
      batchOpen.value = false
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

function onSelectChange(keys) {
  selectedRowKeys.value = keys
}

function handleBeforeUpload(file) {
  importFile.value = file
  return false
}

function openImport() {
  importFile.value = null
  importClassId.value = search.classId
  importMode.value = 'upsert'
  importResult.value = null
  importOpen.value = true
}

async function submitImport() {
  if (!importFile.value) {
    message.warning('请先选择 Excel 文件')
    return
  }
  const formData = new FormData()
  formData.append('file', importFile.value)
  if (importClassId.value)
    formData.append('classId', `${importClassId.value}`)
  formData.append('mode', importMode.value)
  importing.value = true
  try {
    const res = await importStudentsApi(formData)
    if (res.code === 0) {
      importResult.value = res.data
      message.success(`导入完成：新增 ${res.data.inserted}，更新 ${res.data.updated}，跳过 ${res.data.skipped}`)
      init()
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    importing.value = false
  }
}

async function downloadTemplate() {
  try {
    const blob = await downloadImportTemplateApi()
    downloadBlob(blob, '学生导入模板.xlsx')
  }
  catch (e) {
    console.error(e)
  }
}

async function exportData() {
  const close = message.loading('导出中...')
  try {
    const blob = await exportStudentsApi({
      classId: search.classId,
      divisionId: search.divisionId,
      keyword: search.keyword || undefined,
    })
    downloadBlob(blob, `学生列表_${todayStamp()}.xlsx`)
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
        <a-form-item label="班级">
          <a-select v-model:value="search.classId" :options="classOptions" allow-clear placeholder="全部班级" style="width: 180px" />
        </a-form-item>
        <a-form-item label="关键字">
          <a-input v-model:value="search.keyword" placeholder="姓名 / 学号" allow-clear style="width: 180px" @press-enter="onSearch" />
        </a-form-item>
        <a-form-item label="性别">
          <a-select v-model:value="search.gender" allow-clear placeholder="全部" style="width: 100px">
            <a-select-option value="男">
              男
            </a-select-option>
            <a-select-option value="女">
              女
            </a-select-option>
            <a-select-option value="其他">
              其他
            </a-select-option>
          </a-select>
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

    <a-card title="学生列表">
      <template #extra>
        <a-space wrap>
          <a-button type="primary" @click="openCreate">
            <template #icon>
              <PlusOutlined />
            </template>
            新增学生
          </a-button>
          <a-button :disabled="!selectedRowKeys.length" @click="openBatch">
            <template #icon>
              <MinusCircleOutlined />
            </template>
            批量扣分{{ selectedRowKeys.length ? `(${selectedRowKeys.length})` : '' }}
          </a-button>
          <a-popconfirm
            :title="`确定删除选中的 ${selectedRowKeys.length} 名学生？存在扣分记录的学生会被跳过`"
            :disabled="!selectedRowKeys.length"
            @confirm="batchDeleteStudents"
          >
            <a-button danger :disabled="!selectedRowKeys.length">
              <template #icon>
                <DeleteOutlined />
              </template>
              批量删除{{ selectedRowKeys.length ? `(${selectedRowKeys.length})` : '' }}
            </a-button>
          </a-popconfirm>
          <a-button @click="openImport">
            <template #icon>
              <UploadOutlined />
            </template>
            导入
          </a-button>
          <a-button @click="exportData">
            <template #icon>
              <ExportOutlined />
            </template>
            导出
          </a-button>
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
        :scroll="{ x: 900 }"
      >
        <a-table-column title="班级" data-index="className" :width="140" />
        <a-table-column title="姓名" data-index="name" :width="120" />
        <a-table-column title="学号" data-index="studentNo" :width="140" />
        <a-table-column title="性别" data-index="gender" :width="80" />
        <a-table-column title="累计扣分" data-index="totalDeduction" :width="100">
          <template #default="{ text }">
            <a-tag :color="text > 0 ? 'red' : 'green'">
              {{ text }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="创建时间" data-index="createdAt" :width="180" />
        <a-table-column title="操作" :width="220" fixed="right">
          <template #default="{ record }">
            <a-space>
              <a @click="openDeduct(record)">扣分</a>
              <a @click="openEdit(record)">编辑</a>
              <a-popconfirm title="确定删除该学生？" @confirm="handleDelete(record)">
                <a c-error>删除</a>
              </a-popconfirm>
            </a-space>
          </template>
        </a-table-column>
      </a-table>
    </a-card>

    <a-drawer :title="formModel.id > 0 ? '编辑学生' : '新增学生'" :width="480" :open="formOpen" @close="formOpen = false">
      <a-form ref="formRef" :model="formModel" :rules="formRules" layout="vertical">
        <a-form-item label="班级" name="classId">
          <a-select v-model:value="formModel.classId" :options="classOptions" placeholder="请选择班级" />
        </a-form-item>
        <a-form-item label="姓名" name="name">
          <a-input v-model:value="formModel.name" placeholder="请输入学生姓名" />
        </a-form-item>
        <a-form-item label="学号">
          <a-input v-model:value="formModel.studentNo" placeholder="选填，同班级内建议唯一" />
        </a-form-item>
        <a-form-item label="性别">
          <a-radio-group v-model:value="formModel.gender">
            <a-radio value="男">
              男
            </a-radio>
            <a-radio value="女">
              女
            </a-radio>
            <a-radio value="其他">
              其他
            </a-radio>
          </a-radio-group>
        </a-form-item>
      </a-form>
      <template #footer>
        <a-space>
          <a-button @click="formOpen = false">
            取消
          </a-button>
          <a-button type="primary" @click="submitForm">
            保存
          </a-button>
        </a-space>
      </template>
    </a-drawer>

    <a-modal v-model:open="deductOpen" title="学生扣分" @ok="submitDeduct">
      <a-form layout="vertical">
        <a-form-item label="学生">
          <a-input :value="deductModel.studentName" disabled />
        </a-form-item>
        <a-form-item label="扣分数值" required>
          <a-input-number v-model:value="deductModel.points" :min="1" :max="100" style="width: 100%" />
        </a-form-item>
        <a-form-item label="扣分原因" required>
          <a-textarea v-model:value="deductModel.reason" :rows="3" placeholder="例如：上课说话" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="batchOpen" title="批量扣分" @ok="submitBatch">
      <a-alert :message="`已选择 ${selectedRowKeys.length} 名学生`" type="info" show-icon mb-4 />
      <a-form layout="vertical">
        <a-form-item label="扣分数值" required>
          <a-input-number v-model:value="batchModel.points" :min="1" :max="100" style="width: 100%" />
        </a-form-item>
        <a-form-item label="扣分原因" required>
          <a-textarea v-model:value="batchModel.reason" :rows="3" placeholder="本次扣分原因会应用到所有选中的学生" />
        </a-form-item>
      </a-form>
      <div max-h-40 overflow-auto>
        <a-tag v-for="item in selectedStudents" :key="item.id" mb-1>
          {{ item.className }} · {{ item.name }}
        </a-tag>
      </div>
    </a-modal>

    <a-modal v-model:open="importOpen" title="导入学生信息" :width="560" :footer="null">
      <a-alert type="info" show-icon mb-4>
        <template #message>
          支持 .xlsx 文件，表头需包含“姓名”，可选择“班级 / 学号 / 性别”列。
          <a @click="downloadTemplate">下载导入模板</a>
        </template>
      </a-alert>
      <a-form layout="vertical">
        <a-form-item label="指定班级（可选）">
          <a-select v-model:value="importClassId" :options="classOptions" allow-clear placeholder="不指定则读取 Excel 中的班级列" />
        </a-form-item>
        <a-form-item label="导入模式">
          <a-radio-group v-model:value="importMode">
            <a-radio value="upsert">
              更新或新增（按学号/姓名匹配）
            </a-radio>
            <a-radio value="append">
              仅新增（已存在则跳过）
            </a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item label="Excel 文件">
          <a-upload
            :before-upload="handleBeforeUpload"
            :show-upload-list="false"
            accept=".xlsx,.xls"
          >
            <a-button>
              <template #icon>
                <UploadOutlined />
              </template>
              选择文件
            </a-button>
          </a-upload>
          <span v-if="importFile" ml-3>{{ importFile.name }}</span>
        </a-form-item>
      </a-form>
      <a-alert
        v-if="importResult"
        type="success"
        show-icon
        :message="`新增 ${importResult.inserted} 条，更新 ${importResult.updated} 条，跳过 ${importResult.skipped} 条`"
      >
        <template v-if="importResult.errors?.length" #description>
          <div v-for="(item, index) in importResult.errors" :key="index" text-xs>
            {{ item }}
          </div>
        </template>
      </a-alert>
      <div flex justify-end gap-2 mt-4>
        <a-button @click="importOpen = false">
          关闭
        </a-button>
        <a-button type="primary" :loading="importing" @click="submitImport">
          开始导入
        </a-button>
      </div>
    </a-modal>
  </page-container>
</template>
