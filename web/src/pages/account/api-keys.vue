<script setup>
import {
  CopyOutlined,
  DeleteOutlined,
  KeyOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons-vue'
import { createApiKeyApi, deleteApiKeyApi, getApiKeysApi } from '~@/api/common/api-key'
import { copyText } from '~@/utils/clipboard'

defineOptions({ name: 'AccountApiKeys' })

const message = useMessage()
const loading = ref(false)
const saving = ref(false)
const list = ref([])
const createOpen = ref(false)
const createRef = ref()
const createModel = reactive({ name: '', expiresInDays: 90 })
const secretOpen = ref(false)
const createdKey = ref(null)
const { isMobile } = useQueryBreakpoints()

const expireOptions = [
  { label: '30 天', value: 30 },
  { label: '90 天', value: 90 },
  { label: '180 天', value: 180 },
  { label: '365 天', value: 365 },
  { label: '永久有效', value: 0 },
]
const createRules = {
  name: [{ required: true, message: '请输入密钥名称' }],
}
const usageSnippet = computed(() => `curl -H "X-API-Key: 你的密钥" ${typeof window !== 'undefined' ? window.location.origin : ''}/v1/menus`)
const statusMap = {
  active: { color: 'green', text: '有效' },
  expired: { color: 'default', text: '已过期' },
}

async function init() {
  loading.value = true
  try {
    const res = await getApiKeysApi()
    if (res.code === 0)
      list.value = res.data?.list ?? []
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

function openCreate() {
  createModel.name = ''
  createModel.expiresInDays = 90
  createOpen.value = true
}

async function submitCreate() {
  try {
    await createRef.value?.validate()
  }
  catch {
    return
  }
  saving.value = true
  try {
    const res = await createApiKeyApi({
      name: createModel.name,
      expiresInDays: createModel.expiresInDays,
    })
    if (res.code === 0) {
      createOpen.value = false
      createdKey.value = res.data
      secretOpen.value = true
      message.success('API 密钥创建成功')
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

async function copyCreatedKey() {
  const ok = await copyText(createdKey.value?.key ?? '')
  if (ok)
    message.success('密钥已复制，请妥善保存')
  else
    message.error('复制失败，请手动选择文本复制')
}

async function copySnippet() {
  const ok = await copyText(usageSnippet.value)
  if (ok)
    message.success('调用示例已复制')
  else
    message.error('复制失败，请手动复制')
}

async function handleDelete(record) {
  try {
    const res = await deleteApiKeyApi({ id: record.id })
    if (res.code === 0) {
      message.success('密钥已删除')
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
  <page-container title="API 密钥">
    <template #extra>
      <a-space wrap>
        <a-button type="primary" @click="openCreate">
          <template #icon>
            <PlusOutlined />
          </template>
          新建密钥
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
        个人 API 密钥用于以你的账号身份调用开放接口：在请求头中携带
        <a-tag color="blue">
          X-API-Key: 你的密钥
        </a-tag>
        即可，接口权限与当前账号的角色权限一致。密钥明文只会在创建时展示一次，请妥善保存。
      </template>
    </a-alert>

    <a-spin :spinning="loading">
      <a-empty v-if="!list.length && !loading" description="还没有 API 密钥，创建一个用于对接脚本或第三方系统">
        <a-button type="primary" @click="openCreate">
          新建 API 密钥
        </a-button>
      </a-empty>

      <div v-else class="key-grid">
        <a-card v-for="item in list" :key="item.id" size="small">
          <template #title>
            <div class="key-title">
              <KeyOutlined />
              <span class="key-name">{{ item.name }}</span>
              <a-tag :color="statusMap[item.status]?.color">
                {{ statusMap[item.status]?.text || item.status }}
              </a-tag>
            </div>
          </template>
          <template #extra>
            <a-popconfirm title="删除后使用该密钥的调用将立即失效，确定删除？" @confirm="handleDelete(item)">
              <a-button type="text" danger size="small">
                <template #icon>
                  <DeleteOutlined />
                </template>
              </a-button>
            </a-popconfirm>
          </template>
          <a-descriptions :column="1" size="small">
            <a-descriptions-item label="密钥前缀">
              <a-typography-text code>
                {{ item.prefix }}
              </a-typography-text>
            </a-descriptions-item>
            <a-descriptions-item label="创建时间">
              {{ item.createdAt }}
            </a-descriptions-item>
            <a-descriptions-item label="最近使用">
              {{ item.lastUsedAt || '从未使用' }}
            </a-descriptions-item>
            <a-descriptions-item label="过期时间">
              {{ item.expiresAt || '永久有效' }}
            </a-descriptions-item>
          </a-descriptions>
        </a-card>
      </div>
    </a-spin>

    <a-card title="调用示例" size="small" mt-4>
      <div class="usage-row">
        <a-typography-text code class="usage-code">
          {{ usageSnippet }}
        </a-typography-text>
        <a-button size="small" @click="copySnippet">
          <template #icon>
            <CopyOutlined />
          </template>
          复制
        </a-button>
      </div>
    </a-card>

    <a-modal
      v-model:open="createOpen"
      title="新建 API 密钥"
      :width="isMobile ? '94%' : 460"
      :confirm-loading="saving"
      @ok="submitCreate"
    >
      <a-form ref="createRef" :model="createModel" :rules="createRules" layout="vertical">
        <a-form-item label="密钥名称" name="name">
          <a-input v-model:value="createModel.name" :maxlength="50" placeholder="例如：晚自习统计脚本" />
        </a-form-item>
        <a-form-item label="有效期">
          <a-select v-model:value="createModel.expiresInDays" :options="expireOptions" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="secretOpen" title="密钥创建成功" :width="isMobile ? '94%' : 520" :footer="null">
      <a-alert type="warning" show-icon mb-4 message="请立即复制并妥善保存，关闭后将无法再次查看完整密钥。" />
      <a-input :value="createdKey?.key" readonly class="secret-input">
        <template #suffix>
          <a-button type="link" size="small" @click="copyCreatedKey">
            <template #icon>
              <CopyOutlined />
            </template>
            复制
          </a-button>
        </template>
      </a-input>
      <a-descriptions v-if="createdKey" :column="1" size="small" mt-4>
        <a-descriptions-item label="名称">
          {{ createdKey.name }}
        </a-descriptions-item>
        <a-descriptions-item label="过期时间">
          {{ createdKey.expiresAt || '永久有效' }}
        </a-descriptions-item>
      </a-descriptions>
      <div flex justify-end mt-4>
        <a-button type="primary" @click="secretOpen = false">
          我已保存
        </a-button>
      </div>
    </a-modal>
  </page-container>
</template>

<style scoped lang="less">
.key-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}
.key-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.key-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}
.usage-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.usage-code {
  flex: 1;
  min-width: 220px;
  word-break: break-all;
}
.secret-input :deep(input) {
  font-family: monospace;
}
@media (max-width: 575px) {
  .key-grid {
    grid-template-columns: 1fr;
  }
}
</style>
