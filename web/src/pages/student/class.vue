<script setup>
import { PlusOutlined, ReloadOutlined, UsergroupAddOutlined } from '@ant-design/icons-vue'
import {
  createClassApi,
  deleteClassApi,
  getAllClassesApi,
  updateClassAdminsApi,
  updateClassApi,
} from '~@/api/student/class'
import { getAdminUsersApi } from '~@/api/common/user'
import { getDivisionsApi } from '~@/api/student/division'

const message = useMessage()
const userStore = useUserStore()
const loading = ref(false)
const dataSource = ref([])
const admins = ref([])
const divisions = ref([])
const divisionOptions = computed(() => divisions.value.map(item => ({ label: item.name, value: item.id })))
const search = reactive({ keyword: '', divisionId: undefined })
const isSuperAdmin = computed(() => Number(userStore.userInfo?.id) === 1)
const adminOptions = computed(() => admins.value.map(item => ({
  label: `${item.nickname || item.username}（${item.username}）`,
  value: item.id,
})))
const adminNameMap = computed(() => {
  const map = {}
  admins.value.forEach((item) => {
    map[item.id] = item.nickname || item.username
  })
  return map
})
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

const formOpen = ref(false)
const formRef = ref()
const formModel = reactive({ id: 0, name: '', code: '', remark: '', divisionId: undefined })
const formRules = { name: [{ required: true, message: '请输入班级名称' }] }
const assignOpen = ref(false)
const assignModel = reactive({ classId: 0, className: '', adminUserIds: [] })

async function init() {
  loading.value = true
  try {
    const [classRes, divisionRes, userRes] = await Promise.all([
      getAllClassesApi(),
      getDivisionsApi(),
      isSuperAdmin.value ? getAdminUsersApi({ page: 1, pageSize: 200 }) : Promise.resolve({ data: { list: [] } }),
    ])
    const list = classRes.data?.list ?? []
    const filtered = list.filter((item) => {
      if (search.divisionId && item.divisionId !== search.divisionId)
        return false
      if (search.keyword && !`${item.name}${item.code}${item.remark}${item.divisionName ?? ''}`.includes(search.keyword))
        return false
      return true
    })
    dataSource.value = filtered
    pagination.total = filtered.length
    admins.value = userRes.data?.list ?? []
    divisions.value = divisionRes.data?.list ?? []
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

function onReset() {
  search.keyword = ''
  search.divisionId = undefined
  pagination.current = 1
  init()
}

function openCreate() {
  Object.assign(formModel, { id: 0, name: '', code: '', remark: '', divisionId: undefined })
  formOpen.value = true
}

function openEdit(record) {
  Object.assign(formModel, {
    id: record.id,
    name: record.name,
    code: record.code,
    remark: record.remark,
    divisionId: record.divisionId || undefined,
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
      name: formModel.name,
      code: formModel.code,
      remark: formModel.remark,
      divisionId: formModel.divisionId ?? 0,
    }
    const res = formModel.id > 0
      ? await updateClassApi(payload)
      : await createClassApi(payload)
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
    const res = await deleteClassApi({ id: record.id })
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

function openAssign(record) {
  Object.assign(assignModel, {
    classId: record.id,
    className: record.name,
    adminUserIds: [...(record.adminUserIds ?? [])],
  })
  assignOpen.value = true
}

async function submitAssign() {
  const close = message.loading('保存中...')
  try {
    const res = await updateClassAdminsApi({
      classId: assignModel.classId,
      adminUserIds: assignModel.adminUserIds,
    })
    if (res.code === 0) {
      message.success('班级管理员分配成功')
      assignOpen.value = false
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

function adminNames(record) {
  if (record.adminUserNames?.length)
    return record.adminUserNames
  return (record.adminUserIds ?? []).map(id => adminNameMap.value[id] || `#${id}`)
}

onMounted(init)
</script>

<template>
  <page-container>
    <a-alert
      v-if="!isSuperAdmin"
      type="info"
      show-icon
      mb-4
      message="您当前只能查看被分配的班级。班级的创建、修改、删除与管理员分配仅超级管理员可操作。"
    />
    <a-card mb-4>
      <a-form :model="search" layout="inline">
        <a-form-item label="学部">
          <a-select
            v-model:value="search.divisionId"
            :options="divisionOptions"
            allow-clear
            placeholder="全部学部"
            style="width: 160px"
            @change="onSearch"
          />
        </a-form-item>
        <a-form-item label="关键字">
          <a-input v-model:value="search.keyword" placeholder="班级名称 / 编号 / 备注" allow-clear style="width: 240px" @press-enter="onSearch" />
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

    <a-card title="班级列表">
      <template #extra>
        <a-space>
          <a-button v-if="isSuperAdmin" type="primary" @click="openCreate">
            <template #icon>
              <PlusOutlined />
            </template>
            新增班级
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

      <a-table row-key="id" :loading="loading" :data-source="dataSource" :pagination="pagination">
        <a-table-column title="ID" data-index="id" :width="80" />
        <a-table-column title="学部" :width="140">
          <template #default="{ record }">
            <a-tag v-if="record.divisionName" color="blue">
              {{ record.divisionName }}
            </a-tag>
            <span v-else text-gray-400>未分学部</span>
          </template>
        </a-table-column>
        <a-table-column title="班级名称" data-index="name" :width="160" />
        <a-table-column title="班级编号" data-index="code" :width="140" />
        <a-table-column title="学生人数" data-index="studentCount" :width="100" />
        <a-table-column title="班级管理员" :width="240">
          <template #default="{ record }">
            <a-space wrap>
              <a-tag v-for="name in adminNames(record)" :key="name">
                {{ name }}
              </a-tag>
              <span v-if="!adminNames(record).length" text-gray-400>未分配</span>
            </a-space>
          </template>
        </a-table-column>
        <a-table-column title="备注" data-index="remark" />
        <a-table-column title="创建时间" data-index="createdAt" :width="180" />
        <a-table-column v-if="isSuperAdmin" title="操作" :width="220" fixed="right">
          <template #default="{ record }">
            <a-space>
              <a @click="openEdit(record)">编辑</a>
              <a @click="openAssign(record)">
                <UsergroupAddOutlined /> 分配管理员
              </a>
              <a-popconfirm title="确定删除该班级？班级下存在学生时无法删除。" @confirm="handleDelete(record)">
                <a c-error>删除</a>
              </a-popconfirm>
            </a-space>
          </template>
        </a-table-column>
      </a-table>
    </a-card>

    <a-drawer :title="formModel.id > 0 ? '编辑班级' : '新增班级'" :width="460" :open="formOpen" @close="formOpen = false">
      <a-form ref="formRef" :model="formModel" :rules="formRules" layout="vertical">
        <a-form-item label="所属学部">
          <a-select v-model:value="formModel.divisionId" :options="divisionOptions" allow-clear placeholder="不选择表示未分学部" />
        </a-form-item>
        <a-form-item label="班级名称" name="name">
          <a-input v-model:value="formModel.name" placeholder="例如：高一(1)班" />
        </a-form-item>
        <a-form-item label="班级编号">
          <a-input v-model:value="formModel.code" placeholder="例如：G1-01" />
        </a-form-item>
        <a-form-item label="备注">
          <a-textarea v-model:value="formModel.remark" :rows="3" />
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

    <a-modal v-model:open="assignOpen" :title="`分配班级管理员 - ${assignModel.className}`" @ok="submitAssign">
      <a-form layout="vertical">
        <a-form-item label="管理员">
          <a-select
            v-model:value="assignModel.adminUserIds"
            mode="multiple"
            :options="adminOptions"
            show-search
            :filter-option="(input, option) => option.label.includes(input)"
            placeholder="选择需要管理该班级的账号"
            style="width: 100%"
          />
        </a-form-item>
      </a-form>
      <a-alert
        type="info"
        show-icon
        message="被分配的管理员登录后只能查看/管理这些班级的学生与扣分记录。如需要角色权限，请在“权限模块-角色管理”中为其配置“班级管理员”角色。"
      />
    </a-modal>
  </page-container>
</template>
