<script setup>
import { getSecurityApi, updateSecurityApi } from '~@/api/common/security'

const message = useMessage()
const loading = ref(false)
const saving = ref(false)
const formRef = ref()
const form = reactive({
  password: '',
  securityPhone: '',
  backupEmail: '',
  securityQuestion: '',
  securityAnswer: '',
})
const rules = computed(() => {
  return {
    password: [{ required: true, message: '请输入当前密码以确认修改', trigger: 'blur' }],
    backupEmail: [{
      validator: (_rule, value) => {
        if (!value)
          return Promise.resolve()
        const at = value.indexOf('@')
        const dot = value.lastIndexOf('.')
        if (at > 0 && dot > at + 1 && dot < value.length - 1 && !/\s/.test(value))
          return Promise.resolve()
        return Promise.reject(new Error('备用邮箱格式不正确'))
      },
      trigger: 'blur',
    }],
  }
})
const statusTags = reactive({ question: false })

async function loadSecurity() {
  loading.value = true
  try {
    const res = await getSecurityApi()
    if (res.code === 0 && res.data) {
      form.securityPhone = res.data.securityPhone ?? ''
      form.backupEmail = res.data.backupEmail ?? ''
      form.securityQuestion = res.data.securityQuestion ?? ''
      statusTags.question = !!res.data.hasSecurityAnswer
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

async function submit() {
  try {
    await formRef.value?.validate()
  }
  catch {
    return
  }
  saving.value = true
  try {
    const res = await updateSecurityApi({
      password: form.password,
      securityPhone: form.securityPhone,
      backupEmail: form.backupEmail,
      securityQuestion: form.securityQuestion,
      securityAnswer: form.securityAnswer,
    })
    if (res.code === 0) {
      message.success('密保信息已更新')
      form.password = ''
      form.securityAnswer = ''
      formRef.value?.clearValidate?.()
      loadSecurity()
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    saving.value = false
  }
}

onMounted(loadSecurity)
</script>

<template>
  <a-card title="密保设置" :bordered="false">
    <a-spin :spinning="loading">
      <a-alert
        type="info"
        show-icon
        mb-4
        message="密保信息用于账号安全验证与找回，请填写真实有效的信息；保存时需要验证当前密码。"
      />
      <a-form ref="formRef" :model="form" :rules="rules" layout="vertical" style="max-width: 480px">
        <a-form-item label="密保手机" name="securityPhone">
          <a-input v-model:value="form.securityPhone" :maxlength="30" placeholder="用于账号安全的手机号（选填）" />
        </a-form-item>
        <a-form-item label="备用邮箱" name="backupEmail">
          <a-input v-model:value="form.backupEmail" :maxlength="120" placeholder="用于接收安全通知的备用邮箱（选填）" />
        </a-form-item>
        <a-form-item label="密保问题" name="securityQuestion">
          <div class="question-row">
            <a-input v-model:value="form.securityQuestion" :maxlength="200" placeholder="例如：我的小学班主任姓名是？" />
            <a-tag :color="statusTags.question ? 'green' : 'default'">
              {{ statusTags.question ? '已设置答案' : '未设置答案' }}
            </a-tag>
          </div>
        </a-form-item>
        <a-form-item label="密保答案" name="securityAnswer">
          <a-input-password v-model:value="form.securityAnswer" :maxlength="100" placeholder="留空表示不修改原答案" />
        </a-form-item>
        <a-form-item label="当前密码" name="password">
          <a-input-password v-model:value="form.password" placeholder="保存密保信息需要验证当前密码" />
        </a-form-item>
        <a-form-item>
          <a-button type="primary" :loading="saving" @click="submit">
            保存密保设置
          </a-button>
        </a-form-item>
      </a-form>
    </a-spin>
  </a-card>
</template>

<style scoped lang="less">
.question-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
