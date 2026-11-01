<script setup>
import { DeleteOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { createMessageApi, deleteMessagesApi, getMessagesApi } from '~@/api/tools'

const message = useMessage()
const loading = ref(false)
const dataSource = ref([])
const cursor = ref(0)
const hasNext = ref(false)
const selectedRowKeys = ref([])
const addOpen = ref(false)
const messageText = ref('')
const sending = ref(false)

async function load(reset = false) {
  loading.value = true
  try {
    const res = await getMessagesApi({
      cursor: reset ? 0 : cursor.value,
      pageSize: 20,
    })
    if (res.code === 0) {
      const list = res.data?.list ?? []
      dataSource.value = reset ? list : [...dataSource.value, ...list]
      hasNext.value = !!res.data?.hasNext
      if (list.length)
        cursor.value = list[list.length - 1].id
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function openAdd() {
  messageText.value = ''
  addOpen.value = true
}

async function submitAdd() {
  if (!messageText.value.trim()) {
    message.warning('请输入消息内容')
    return
  }
  sending.value = true
  try {
    const res = await createMessageApi({ text: messageText.value })
    if (res.code === 0) {
      message.success('新增成功')
      addOpen.value = false
      query()
    }
  } catch (e) {
    console.error(e)
  } finally {
    sending.value = false
  }
}

async function handleDelete(record) {
  const close = message.loading('删除中...')
  try {
    const res = await deleteMessagesApi({ ids: [record.id] })
    if (res.code === 0)
      message.success('删除成功')
    query()
  } catch (e) {
    console.error(e)
  } finally {
    close()
  }
}

async function handleBatchDelete() {
  if (!selectedRowKeys.value.length)
    return
  const close = message.loading('删除中...')
  try {
    const res = await deleteMessagesApi({ ids: selectedRowKeys.value })
    if (res.code === 0)
      message.success('删除成功')
    selectedRowKeys.value = []
    query()
  } catch (e) {
    console.error(e)
  } finally {
    close()
  }
}

function query() {
  cursor.value = 0
  return load(true)
}

function onSelectChange(keys) {
  selectedRowKeys.value = keys
}

onMounted(() => load(true))
</script>

<template>
  <page-container>
    <a-card title="消息管理" :loading="loading">
      <template #extra>
        <a-space>
          <a-button type="primary" @click="openAdd">
            <template #icon><PlusOutlined /></template>
            新增消息
          </a-button>
          <a-button :disabled="!selectedRowKeys.length" @click="handleBatchDelete">
            <template #icon><DeleteOutlined /></template>
            删除所选
          </a-button>
          <a-tooltip title="刷新">
            <a-button type="text" :loading="loading" @click="query">
              <template #icon><ReloadOutlined /></template>
            </a-button>
          </a-tooltip>
        </a-space>
      </template>

      <a-table
        row-key="id"
        :data-source="dataSource"
        :pagination="false"
        :row-selection="{ selectedRowKeys, onChange: onSelectChange }"
        :scroll="{ x: 700 }"
      >
        <a-table-column title="ID" data-index="id" :width="80" />
        <a-table-column title="消息内容" data-index="text" />
        <a-table-column title="创建时间" data-index="createdAt" :width="180" />
        <a-table-column title="更新时间" data-index="updatedAt" :width="180" />
        <a-table-column title="操作" :width="90">
          <template #default="{ record }">
            <a-popconfirm title="确定删除该消息？" @confirm="handleDelete(record)">
              <a c-error>删除</a>
            </a-popconfirm>
          </template>
        </a-table-column>
      </a-table>

      <div flex justify-center mt-4>
        <a-button v-if="hasNext" :loading="loading" @click="load(false)">加载更多</a-button>
        <span v-else text-gray-400>没有更多消息了</span>
      </div>
    </a-card>

    <a-modal v-model:open="addOpen" title="新增消息" :confirm-loading="sending" @ok="submitAdd">
      <a-textarea v-model:value="messageText" :rows="4" placeholder="请输入消息内容" show-count :maxlength="2000" />
    </a-modal>
  </page-container>
</template>
