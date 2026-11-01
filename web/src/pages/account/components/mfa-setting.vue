<script setup>
import { CopyOutlined, SafetyCertificateOutlined } from '@ant-design/icons-vue'
import { getSecurityApi, mfaDisableApi, mfaEnableApi, mfaSetupApi } from '~@/api/common/security'
import { copyText } from '~@/utils/clipboard'

const message = useMessage()
const loading = ref(false)
const saving = ref(false)
const enabled = ref(false)
const setupData = ref(null)
const code = ref('')
const disableForm = reactive({ password: '', code: '' })

async function loadSecurity() {
  loading.value = true
  try {
    const res = await getSecurityApi()
    if (res.code === 0 && res.data)
      enabled.value = !!res.data.mfaEnabled
  }
  catch (e) {
    console.error(e)
  }
  finally {
    loading.value = false
  }
}

async function generateSecret() {
  saving.value = true
  try {
    const res = await mfaSetupApi()
    if (res.code === 0 && res.data) {
      setupData.value = res.data
      code.value = ''
      message.success('密钥已生成，请用认证器 App 扫码或手动添加密钥')
    }
  }
  catch (e) {
    console.error(e)
  }
  finally {
    saving.value = false
  }
}

async function enableMFA() {
  if (!/^\d{6}$/.test(code.value.trim())) {
    message.warning('请输入 6 位动态验证码')
    return
  }
  saving.value = true
  try {
    const res = await mfaEnableApi({ code: code.value.trim() })
    if (res.code === 0) {
      message.success('两步验证已开启')
      setupData.value = null
      code.value = ''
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

async function disableMFA() {
  if (!disableForm.password.trim()) {
    message.warning('请输入当前密码')
    return
  }
  saving.value = true
  try {
    const res = await mfaDisableApi({ password: disableForm.password, code: disableForm.code })
    if (res.code === 0) {
      message.success('两步验证已关闭')
      disableForm.password = ''
      disableForm.code = ''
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

async function copyTextValue(value) {
  const ok = await copyText(value)
  if (ok)
    message.success('已复制')
  else
    message.warning('复制失败，请手动复制')
}

onMounted(loadSecurity)
</script>

<template>
  <a-card title="两步验证（MFA）" :bordered="false">
    <a-spin :spinning="loading">
      <a-alert type="info" show-icon mb-4>
        <template #message>
          开启后，登录时需要额外输入认证器 App（如 Google Authenticator、Microsoft Authenticator）生成的 6 位动态验证码。
        </template>
      </a-alert>

      <div class="mfa-status">
        <span>当前状态：</span>
        <a-tag :color="enabled ? 'green' : 'default'">
          {{ enabled ? '已开启' : '未开启' }}
        </a-tag>
        <SafetyCertificateOutlined v-if="enabled" class="mfa-icon" />
      </div>

      <template v-if="!enabled">
        <div class="mfa-actions">
          <a-button type="primary" :loading="saving" @click="generateSecret">
            {{ setupData ? '重新生成密钥' : '启用两步验证' }}
          </a-button>
        </div>

        <div v-if="setupData" class="mfa-setup">
          <a-alert type="warning" show-icon mb-3 message="密钥仅用于绑定认证器，请妥善保存，不要泄露给他人。若更换设备请先关闭再重新绑定。" />
          <div class="mfa-secret-row">
            <span class="mfa-secret-label">密钥</span>
            <a-typography-text code class="mfa-secret">
              {{ setupData.secret }}
            </a-typography-text>
            <a-button size="small" @click="copyTextValue(setupData.secret)">
              <template #icon>
                <CopyOutlined />
              </template>
              复制
            </a-button>
          </div>
          <div class="mfa-secret-row">
            <span class="mfa-secret-label">绑定地址</span>
            <a-typography-text code class="mfa-url">
              {{ setupData.otpauthUrl }}
            </a-typography-text>
            <a-button size="small" @click="copyTextValue(setupData.otpauthUrl)">
              <template #icon>
                <CopyOutlined />
              </template>
              复制
            </a-button>
          </div>
          <div class="mfa-enable-row">
            <a-input v-model:value="code" :maxlength="6" placeholder="输入认证器中的 6 位验证码" style="max-width: 240px" />
            <a-button type="primary" :loading="saving" @click="enableMFA">
              验证并开启
            </a-button>
          </div>
        </div>
      </template>

      <template v-else>
        <a-alert type="success" show-icon mb-4 message="两步验证已开启，登录时需要输入动态验证码。" />
        <a-form layout="vertical" style="max-width: 420px">
          <a-form-item label="当前密码" required>
            <a-input-password v-model:value="disableForm.password" placeholder="关闭两步验证需要验证当前密码" />
          </a-form-item>
          <a-form-item label="动态验证码（可选）">
            <a-input v-model:value="disableForm.code" :maxlength="6" placeholder="输入认证器中的 6 位验证码" />
          </a-form-item>
          <a-form-item>
            <a-popconfirm title="关闭后登录将不再需要动态验证码，确定关闭？" @confirm="disableMFA">
              <a-button danger :loading="saving">
                关闭两步验证
              </a-button>
            </a-popconfirm>
          </a-form-item>
        </a-form>
      </template>
    </a-spin>
  </a-card>
</template>

<style scoped lang="less">
.mfa-status {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
}
.mfa-icon {
  color: #52c41a;
  font-size: 18px;
}
.mfa-actions {
  margin-bottom: 16px;
}
.mfa-setup {
  max-width: 620px;
}
.mfa-secret-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}
.mfa-secret-label {
  font-size: 13px;
  color: var(--text-color-1);
  flex-shrink: 0;
}
.mfa-secret {
  word-break: break-all;
  max-width: 360px;
}
.mfa-url {
  word-break: break-all;
  max-width: 360px;
  font-size: 12px;
}
.mfa-enable-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  flex-wrap: wrap;
}
@media (max-width: 575px) {
  .mfa-secret,
  .mfa-url {
    max-width: 100%;
  }
}
</style>
