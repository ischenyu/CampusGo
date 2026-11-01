<script setup>
import { changePasswordApi } from '~@/api/common/security'

const message = useMessage()
const formRef = ref()
const saving = ref(false)
const form = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })
const rules = computed(() => {
  return {
    oldPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
    newPassword: [
      { required: true, message: '请输入新密码', trigger: 'blur' },
      { min: 6, message: '新密码至少 6 位', trigger: 'blur' },
    ],
    confirmPassword: [
      { required: true, message: '请再次输入新密码', trigger: 'blur' },
      {
        validator: (_rule, value) => {
          if (!value || value === form.newPassword)
            return Promise.resolve()
          return Promise.reject(new Error('两次输入的密码不一致'))
        },
        trigger: 'blur',
      },
    ],
  }
})

async function submit() {
  try {
    await formRef.value?.validate()
  }
  catch {
    return
  }
  if (form.oldPassword === form.newPassword) {
    message.warning('新密码不能与当前密码相同')
    return
  }
  saving.value = true
  try {
    const res = await changePasswordApi({ oldPassword: form.oldPassword, newPassword: form.newPassword })
    if (res.code === 0) {
      message.success('密码修改成功，请牢记新密码')
      form.oldPassword = ''
      form.newPassword = ''
      form.confirmPassword = ''
      formRef.value?.clearValidate?.()
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    saving.value = false
  }
}
</script>

<template>
  <a-card title="账户密码" :bordered="false">
    <a-alert type="info" show-icon mb-4 message="修改密码后，当前登录状态保持有效；建议使用 8 位以上且包含字母和数字的密码。" />
    <a-form ref="formRef" :model="form" :rules="rules" layout="vertical" style="max-width: 420px">
      <a-form-item label="当前密码" name="oldPassword">
        <a-input-password v-model:value="form.oldPassword" placeholder="请输入当前密码" />
      </a-form-item>
      <a-form-item label="新密码" name="newPassword">
        <a-input-password v-model:value="form.newPassword" placeholder="至少 6 位" />
      </a-form-item>
      <a-form-item label="确认新密码" name="confirmPassword">
        <a-input-password v-model:value="form.confirmPassword" placeholder="再次输入新密码" />
      </a-form-item>
      <a-form-item>
        <a-button type="primary" :loading="saving" @click="submit">
          修改密码
        </a-button>
      </a-form-item>
    </a-form>
  </a-card>
</template>
