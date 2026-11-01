<script setup>
import { getAdminUserInfoApi, updateAdminUserApi } from '~@/api/common/user'

const { t } = useI18n()
const userStore = useUserStore()
const message = useMessage()
const formRef = ref()
const saving = ref(false)
const formState = reactive({
  id: 0,
  username: '',
  nickname: '',
  email: '',
  phone: '',
  createdAt: '',
})
const rules = computed(() => {
  return {
    username: [
      { required: true, message: '请输入用户名', trigger: 'change' },
    ],
    nickname: [
      { required: true, message: t('account.settings.form-rule-name'), trigger: 'change' },
    ],
    email: [
      {
        validator: (_rule, value) => {
          if (!value)
            return Promise.resolve()
          if (/^[^\s@]+@[^\s@][^\s.@]*\.[^\s@]+$/.test(value))
            return Promise.resolve()
          return Promise.reject(new Error(t('account.settings.form-rule-email')))
        },
        trigger: 'change',
      },
    ],
  }
})
const canEdit = computed(() => Number(userStore.userInfo?.id) === 1)
const displayName = computed(() => formState.nickname || formState.username || 'U')
const avatarText = computed(() => displayName.value.slice(0, 1).toUpperCase())
const roleText = computed(() => (userStore.userInfo?.roles ?? []).join('、') || '—')
const classText = computed(() => {
  const names = userStore.userInfo?.classNames ?? []
  if (Number(userStore.userInfo?.id) === 1)
    return '全部班级'
  return names.length ? names.join('、') : '未分配'
})

function fillForm(info) {
  Object.assign(formState, {
    id: Number(info?.id) || 0,
    username: info?.username ?? '',
    nickname: info?.nickname ?? '',
    email: info?.email ?? '',
    phone: info?.phone ?? '',
    createdAt: info?.createdAt ?? '',
  })
}

async function loadUserInfo() {
  if (userStore.userInfo)
    fillForm(userStore.userInfo)
  try {
    const res = await getAdminUserInfoApi()
    if (res.code === 0 && res.data) {
      userStore.userInfo = res.data
      fillForm(res.data)
    }
  }
  catch (e) {
    console.error(e)
  }
}

async function onSubmit() {
  try {
    await formRef.value?.validate()
  }
  catch {
    return
  }
  saving.value = true
  try {
    const res = await updateAdminUserApi({
      id: formState.id,
      username: formState.username,
      nickname: formState.nickname,
      email: formState.email,
      phone: formState.phone,
      password: '',
    })
    if (res.code === 0) {
      message.success('个人资料已更新')
      const info = await getAdminUserInfoApi()
      if (info.code === 0 && info.data) {
        userStore.userInfo = info.data
        fillForm(info.data)
      }
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    saving.value = false
  }
}

onMounted(loadUserInfo)
</script>

<template>
  <a-card :title="t('account.settings.basic-setting')" :bordered="false">
    <a-row :gutter="[24, 24]">
      <a-col :xs="24" :sm="24" :md="17">
        <a-form
          ref="formRef"
          :model="formState"
          :rules="rules"
          :label-col="{ span: 24 }"
        >
          <a-form-item :label="t('account.settings.form-name')" name="nickname">
            <a-input v-model:value="formState.nickname" :placeholder="t('account.settings.form-input-plac')" style="max-width: 360px;" />
          </a-form-item>
          <a-form-item label="用户名" name="username">
            <a-input v-model:value="formState.username" placeholder="登录用用户名" style="max-width: 360px;" />
          </a-form-item>
          <a-form-item :label="t('account.settings.form-email')" name="email">
            <a-input v-model:value="formState.email" :placeholder="t('account.settings.form-input-plac')" style="max-width: 360px;" />
          </a-form-item>
          <a-form-item :label="t('account.settings.form-phoneNumber')" name="phone">
            <a-input v-model:value="formState.phone" :placeholder="t('account.settings.form-input-plac')" style="max-width: 360px;" />
          </a-form-item>
          <a-form-item :label="t('account.settings.form-submit')">
            <a-space>
              <a-tooltip :title="canEdit ? '' : '仅超级管理员可以修改账号资料，管理员账号请到「权限模块 → 管理员账号」中维护'">
                <a-button type="primary" :loading="saving" :disabled="!canEdit" @click="onSubmit">
                  {{ t('account.settings.form-submit') }}
                </a-button>
              </a-tooltip>
              <a-button :disabled="saving" @click="loadUserInfo">
                重置
              </a-button>
            </a-space>
          </a-form-item>
        </a-form>
      </a-col>
      <a-col :xs="24" :sm="24" :md="7">
        <div class="flex flex-col items-center">
          <a-avatar
            :size="100"
            :style="{ background: 'linear-gradient(135deg, #1677ff, #7b61ff)', fontSize: '38px', fontWeight: 600 }"
          >
            {{ avatarText }}
          </a-avatar>
          <div class="mt-3 text-15px font-600">
            {{ displayName }}
          </div>
          <div class="mt-1 text-12px muted">
            加入时间：{{ formState.createdAt || '—' }}
          </div>
          <a-divider class="my-3" />
          <div class="flex flex-col gap-1 text-13px">
            <span>角色：{{ roleText }}</span>
            <span>班级：{{ classText }}</span>
          </div>
        </div>
      </a-col>
    </a-row>
  </a-card>
</template>

<style scoped lang="less">
.muted {
  color: var(--text-color-1);
}
</style>
