<script setup>
import {
  ApartmentOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  TeamOutlined,
} from '@ant-design/icons-vue'
import {
  assignDivisionClassesApi,
  createDivisionApi,
  deleteDivisionApi,
  getDivisionsApi,
  updateDivisionApi,
} from '~@/api/student/division'
import { getAllClassesApi } from '~@/api/student/class'

defineOptions({ name: 'StudentDivisions' })

const message = useMessage()
const loading = ref(false)
const saving = ref(false)
const divisions = ref([])
const classes = ref([])
const formOpen = ref(false)
const formRef = ref()
const formModel = reactive({ id: 0, name: '', code: '', remark: '', sort: 0 })
const formRules = {
  name: [{ required: true, message: '请输入学部名称' }],
}
const assignOpen = ref(false)
const assignModel = reactive({ divisionId: 0, className: '', classIds: [] })
const assignRules = {
  divisionId: [{ required: true, message: '请选择学部' }],
}
const assignFormRef = ref()
const { isMobile } = useQueryBreakpoints()
const unassignedClasses = computed(() => classes.value.filter(item => !item.divisionId))

const assignOptions = computed(() => divisions.value.map(item => ({ label: item.name, value: item.id })))

async function init() {
  loading.value = true
  try {
    const [divisionRes, classRes] = await Promise.all([getDivisionsApi(), getAllClassesApi()])
    divisions.value = divisionRes.data?.list ?? []
    classes.value = classRes.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(formModel, { id: 0, name: '', code: '', remark: '', sort: 0 })
  formOpen.value = true
}

function openEdit(record) {
  Object.assign(formModel, {
    id: record.id,
    name: record.name,
    code: record.code,
    remark: record.remark,
    sort: record.sort ?? 0,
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
  saving.value = true
  try {
    const payload = {
      id: formModel.id,
      name: formModel.name,
      code: formModel.code,
      remark: formModel.remark,
      sort: formModel.sort ?? 0,
    }
    const res = formModel.id > 0
      ? await updateDivisionApi(payload)
      : await createDivisionApi(payload)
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
    saving.value = false
  }
}

function openAssign(division) {
  Object.assign(assignModel, {
    divisionId: division?.id ?? (divisions.value[0]?.id ?? undefined),
    className: division?.name ?? '',
    classIds: division ? classes.value.filter(item => item.divisionId === division.id).map(item => item.id) : [],
  })
  assignOpen.value = true
}

function toggleClass(id) {
  if (assignModel.classIds.includes(id))
    assignModel.classIds = assignModel.classIds.filter(item => item !== id)
  else
    assignModel.classIds = [...assignModel.classIds, id]
}

function selectAllClasses() {
  assignModel.classIds = classes.value.map(item => item.id)
}

function clearAllClasses() {
  assignModel.classIds = []
}

async function submitAssign() {
  try {
    await assignFormRef.value?.validate()
  }
  catch {
    return
  }
  const targetDivisionID = assignModel.divisionId
  const division = divisions.value.find(item => item.id === targetDivisionID)
  if (!division)
    return
  const originalIds = classes.value.filter(item => item.divisionId === targetDivisionID).map(item => item.id)
  const keepIds = originalIds.filter(id => assignModel.classIds.includes(id))
  saving.value = true
  try {
    if (assignModel.classIds.length > 0) {
      const res = await assignDivisionClassesApi({ divisionId: targetDivisionID, classIds: assignModel.classIds })
      if (res.code !== 0)
        return
    }
    const removedIds = originalIds.filter(id => !keepIds.includes(id))
    if (removedIds.length > 0)
      await assignDivisionClassesApi({ divisionId: 0, classIds: removedIds })
    message.success('班级分配已更新')
    assignOpen.value = false
    init()
  }
  catch (e) {
    console.error(e)
  }
  finally {
    saving.value = false
  }
}

async function handleDelete(record) {
  try {
    const res = await deleteDivisionApi({ id: record.id })
    if (res.code === 0) {
      message.success('学部已删除')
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
  <page-container title="学部管理">
    <template #extra>
      <a-space wrap>
        <a-button type="primary" @click="openCreate">
          <template #icon>
            <PlusOutlined />
          </template>
          新建学部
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
        创建学部后可批量把班级划入不同学部；班级管理、学生、查课等页面均可按学部筛选，查课模式支持按学部快速选中班级。
      </template>
    </a-alert>

    <a-spin :spinning="loading">
      <a-empty v-if="!loading && !divisions.length" description="还没有学部，先创建一个吧">
        <a-button type="primary" @click="openCreate">
          新建学部
        </a-button>
      </a-empty>

      <div v-else class="division-grid">
        <a-card v-for="item in divisions" :key="item.id" size="small">
          <template #title>
            <div class="division-title">
              <ApartmentOutlined />
              <span class="division-name">{{ item.name }}</span>
              <a-tag v-if="item.code" color="blue">
                {{ item.code }}
              </a-tag>
            </div>
          </template>
          <template #extra>
            <a-space size="small">
              <a-button type="text" size="small" @click="openEdit(item)">
                <template #icon>
                  <EditOutlined />
                </template>
              </a-button>
              <a-popconfirm title="确定删除该学部？需先移出学部下所有班级" @confirm="handleDelete(item)">
                <a-button type="text" danger size="small">
                  <template #icon>
                    <DeleteOutlined />
                  </template>
                </a-button>
              </a-popconfirm>
            </a-space>
          </template>
          <div class="division-meta">
            <span><TeamOutlined /> {{ item.classCount }} 个班级 · {{ item.studentCount }} 名学生</span>
            <a-button type="link" size="small" @click="openAssign(item)">
              分配班级
            </a-button>
          </div>
          <div v-if="item.classNames?.length" class="division-classes">
            <a-tag v-for="name in item.classNames" :key="name">
              {{ name }}
            </a-tag>
          </div>
          <div v-else class="division-empty">
            尚未分配班级
          </div>
          <div v-if="item.remark" class="division-remark">
            {{ item.remark }}
          </div>
          <a-tag color="default" class="division-sort">
            排序 {{ item.sort ?? 0 }}
          </a-tag>
        </a-card>
      </div>

      <a-card v-if="classes.length" title="未分配学部的班级" size="small" mt-4>
        <template #extra>
          <a-button size="small" @click="openAssign(null)">
            批量分配班级
          </a-button>
        </template>
        <div v-if="unassignedClasses.length" class="unassigned-list">
          <a-tag v-for="item in unassignedClasses" :key="item.id">
            {{ item.name }}
          </a-tag>
        </div>
        <a-empty v-else description="所有班级都已分配学部" />
      </a-card>
    </a-spin>

    <a-modal
      v-model:open="formOpen"
      :title="formModel.id > 0 ? '编辑学部' : '新建学部'"
      :width="isMobile ? '94%' : 480"
      :confirm-loading="saving"
      @ok="submitForm"
    >
      <a-form ref="formRef" :model="formModel" :rules="formRules" layout="vertical">
        <a-form-item label="学部名称" name="name">
          <a-input v-model:value="formModel.name" :maxlength="100" placeholder="例如：高中部 / 初中部" />
        </a-form-item>
        <a-form-item label="学部编号">
          <a-input v-model:value="formModel.code" :maxlength="50" placeholder="选填，例如：GZ" />
        </a-form-item>
        <a-form-item label="排序">
          <a-input-number v-model:value="formModel.sort" :min="0" :max="9999" style="width: 100%" />
        </a-form-item>
        <a-form-item label="备注">
          <a-textarea v-model:value="formModel.remark" :rows="2" :maxlength="255" placeholder="选填" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal
      v-model:open="assignOpen"
      title="分配班级到学部"
      :width="isMobile ? '94%' : 620"
      :confirm-loading="saving"
      @ok="submitAssign"
    >
      <a-form ref="assignFormRef" :model="assignModel" :rules="assignRules" layout="vertical">
        <a-form-item label="目标学部" name="divisionId">
          <a-select v-model:value="assignModel.divisionId" :options="assignOptions" placeholder="请选择学部" />
        </a-form-item>
        <a-form-item label="选择班级">
          <div class="assign-toolbar">
            <a-space>
              <a-button size="small" @click="selectAllClasses">
                全选
              </a-button>
              <a-button size="small" @click="clearAllClasses">
                清空
              </a-button>
            </a-space>
            <span class="assign-count">已选 {{ assignModel.classIds.length }} 个班级</span>
          </div>
          <div class="assign-class-list">
            <div
              v-for="item in classes"
              :key="item.id"
              class="assign-class-item"
              :class="{ 'is-checked': assignModel.classIds.includes(item.id) }"
              @click="toggleClass(item.id)"
            >
              <a-checkbox :checked="assignModel.classIds.includes(item.id)" @click.stop @change="toggleClass(item.id)" />
              <span class="assign-class-name">{{ item.name }}</span>
              <a-tag :color="item.divisionId ? 'blue' : 'default'">
                {{ item.divisionName || '未分学部' }}
              </a-tag>
            </div>
          </div>
        </a-form-item>
      </a-form>
    </a-modal>
  </page-container>
</template>

<style scoped lang="less">
.division-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}
.division-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.division-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}
.division-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: var(--text-color-1);
  gap: 8px;
}
.division-classes {
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.division-empty {
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-color-1);
}
.division-remark {
  margin-top: 8px;
  font-size: 12px;
  color: var(--text-color-1);
}
.division-sort {
  margin-top: 10px;
}
.unassigned-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.assign-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  gap: 8px;
}
.assign-count {
  font-size: 12px;
  color: var(--text-color-1);
}
.assign-class-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 320px;
  overflow: auto;
}
.assign-class-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--ant-color-border, #e5e6eb);
  border-radius: 10px;
  cursor: pointer;
  min-height: 46px;
}
.assign-class-item.is-checked {
  border-color: var(--ant-color-primary, #1677ff);
  background: color-mix(in srgb, var(--ant-color-primary, #1677ff) 6%, transparent);
}
.assign-class-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 575px) {
  .division-grid {
    grid-template-columns: 1fr;
  }
}
</style>
