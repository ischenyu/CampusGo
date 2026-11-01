<script setup>
import { AlipayCircleFilled, CloseOutlined, LockOutlined, MobileOutlined, TaobaoCircleFilled, UserOutlined, WeiboCircleFilled } from '@ant-design/icons-vue'
import { delayTimer } from '@v-c/utils'
import { AxiosError } from 'axios'
import GlobalLayoutFooter from '~/layouts/components/global-footer/index.vue'
import CaptchaWidget from '~/components/captcha/captcha-widget.vue'
import { loginApi } from '~/api/common/login'
import { loginMfaApi } from '~/api/common/security'
import { getQueryParam } from '~/utils/tools'
import pageBubble from '@/utils/page-bubble'

const message = useMessage()
const notification = useNotification()
const appStore = useAppStore()
const { layoutSetting } = storeToRefs(appStore)
const router = useRouter()
const token = useAuthorization()
const loginModel = reactive({
  username: void 0,
  password: void 0,
  mobile: void 0,
  code: void 0,
  type: 'account',
  remember: true,
})
const { t } = useI18nLocale()
const formRef = shallowRef()
const codeLoading = shallowRef(false)
const resetCounter = 60
const submitLoading = shallowRef(false)
const errorAlert = shallowRef(false)
const bubbleCanvas = ref()
const captchaOpen = shallowRef(false)
const captchaPayload = shallowRef(null)
const mfaRequired = shallowRef(false)
const mfaToken = shallowRef('')
const mfaCode = ref('')
const mfaVerifying = shallowRef(false)
const { counter, pause, reset, resume, isActive } = useInterval(1e3, {
  controls: true,
  immediate: false,
  callback(count) {
    if (count) {
      if (count === resetCounter)
        pause()
    }
  },
})
async function getCode() {
  codeLoading.value = true
  try {
    await formRef.value.validate(['mobile'])
    setTimeout(() => {
      reset()
      resume()
      codeLoading.value = false
      message.success('验证码是：123456')
    }, 3e3)
  }
  catch (error) {
    codeLoading.value = false
  }
}
function openCaptcha() {
  captchaPayload.value = null
  captchaOpen.value = true
}

function onCaptchaClose() {
  captchaOpen.value = false
  captchaPayload.value = null
}

async function onCaptchaVerified(payload) {
  captchaPayload.value = payload ?? {}
  captchaOpen.value = false
  await doLogin()
}

async function doLogin() {
  const params = loginModel.type === 'account'
    ? {
        username: loginModel.username,
        password: loginModel.password,
        ...(captchaPayload.value ?? {}),
      }
    : {
        mobile: loginModel.mobile,
        code: loginModel.code,
        type: 'mobile',
      }
  submitLoading.value = true
  try {
    const { data } = await loginApi(params)
    if (data?.mfaRequired) {
      mfaRequired.value = true
      mfaToken.value = data.mfaToken ?? ''
      mfaCode.value = ''
      submitLoading.value = false
      return
    }
    await completeLogin(data?.accessToken)
  }
  catch (e) {
    errorAlert.value = false
    // 验证码一次性使用，失败后需要重新验证
    captchaPayload.value = null
    if (e instanceof AxiosError && e.response?.status === 400 && loginModel.type === 'account') {
      captchaOpen.value = true
    }
    else if (e instanceof AxiosError) {
      errorAlert.value = true
    }
    submitLoading.value = false
  }
}

async function completeLogin(accessToken) {
  token.value = accessToken
  notification.success({
    message: '登录成功',
    description: '欢迎回来！',
    duration: 3,
  })
  const redirect = getQueryParam('redirect', '/')
  await router.push({
    path: redirect,
    replace: true,
  })
}

function cancelMFA() {
  mfaRequired.value = false
  mfaToken.value = ''
  mfaCode.value = ''
}

async function verifyMFA() {
  const codeValue = `${mfaCode.value ?? ''}`.trim()
  if (!/^\d{6}$/.test(codeValue)) {
    message.warning('请输入 6 位动态验证码')
    return
  }
  mfaVerifying.value = true
  try {
    const { data } = await loginMfaApi({ mfaToken: mfaToken.value, code: codeValue })
    await completeLogin(data?.accessToken)
  }
  catch (e) {
    console.error(e)
  }
  finally {
    mfaVerifying.value = false
  }
}

async function submit() {
  if (submitLoading.value)
    return
  try {
    await formRef.value?.validate()
  }
  catch {
    return
  }
  if (loginModel.type === 'account' && !captchaPayload.value) {
    openCaptcha()
    return
  }
  await doLogin()
}
onMounted(async () => {
  await delayTimer(300)
  pageBubble.init(unref(bubbleCanvas))
})
onBeforeUnmount(() => {
  pageBubble.removeListeners()
})
</script>

<template>
  <div class="login-container">
    <div h-screen w-screen absolute z-10>
      <canvas ref="bubbleCanvas" />
    </div>
    <div class="login-content flex-center">
      <div class="ant-pro-form-login-main rounded">
        <!-- 登录头部 -->
        <div
          class="flex-between h-15 px-4 mb-[2px]"
        >
          <div class="flex-end">
            <span class="ant-pro-form-login-logo">
              <img w-full h-full object-cover src="/logo.svg">
            </span>
            <span class="ant-pro-form-login-title">
              CampusGo
            </span>
            <span class="ant-pro-form-login-desc">
              {{ t("pages.layouts.userLayout.title") }}
            </span>
          </div>
          <div class="login-lang flex-center relative z-11">
            <span
              class="flex-center cursor-pointer text-16px"
              @click="appStore.toggleTheme(layoutSetting.theme === 'dark' ? 'light' : 'dark')"
            >
              <!-- 亮色和暗黑模式切换按钮 -->
              <template v-if="layoutSetting.theme === 'light'">
                <carbon-moon />
              </template>
              <template v-else>
                <carbon-sun />
              </template>
            </span>
            <SelectLang />
          </div>
        </div>
        <a-divider m-0 />
        <!-- 登录主体 -->
        <div class="box-border flex min-h-[520px]">
          <!-- 登录框左侧 -->
          <div class="ant-pro-form-login-main-left min-h-[520px] flex-center  bg-[var(--bg-color-container)]">
            <img src="@/assets/images/login-left.png" class="h-5/6 w-5/6">
          </div>
          <a-divider m-0 type="vertical" class="ant-pro-login-divider  min-h-[520px]" />
          <!-- 登录框右侧 -->
          <div class="ant-pro-form-login-main-right px-5 w-[335px] flex-center flex-col relative z-11">
            <div class="text-center py-6 text-2xl">
              {{ t('pages.login.tips') }}
            </div>
            <a-form ref="formRef" :model="loginModel">
              <a-tabs v-model:active-key="loginModel.type" centered>
                <a-tab-pane key="account" :tab="t('pages.login.accountLogin.tab')" />
                <a-tab-pane key="mobile" :tab="t('pages.login.phoneLogin.tab')" />
              </a-tabs>
              <!-- 判断是否存在error -->
              <a-alert
                v-if="errorAlert && loginModel.type === 'account'" mb-24px
                :message="t('pages.login.accountLogin.errorMessage')" type="error" show-icon
              />
              <a-alert
                v-if="errorAlert && loginModel.type === 'mobile'" mb-24px
                :message="t('pages.login.phoneLogin.errorMessage')" type="error" show-icon
              />
              <template v-if="loginModel.type === 'account'">
                <a-form-item name="username" :rules="[{ required: true, message: t('pages.login.username.required') }]">
                  <a-input
                    v-model:value="loginModel.username" allow-clear
                    autocomplete="off"
                    :placeholder="t('pages.login.username.placeholder')" size="large" @press-enter="submit"
                  >
                    <template #prefix>
                      <UserOutlined />
                    </template>
                  </a-input>
                </a-form-item>
                <a-form-item name="password" :rules="[{ required: true, message: t('pages.login.password.required') }]">
                  <a-input-password
                    v-model:value="loginModel.password" allow-clear
                    :placeholder="t('pages.login.password.placeholder')" size="large" @press-enter="submit"
                  >
                    <template #prefix>
                      <LockOutlined />
                    </template>
                  </a-input-password>
                </a-form-item>
              </template>
              <template v-if="loginModel.type === 'mobile'">
                <a-form-item
                  name="mobile" :rules="[
                    { required: true, message: t('pages.login.phoneNumber.required') },
                    {
                      pattern: /^(86)?1([38][0-9]|4[579]|5[0-35-9]|6[6]|7[0135678]|9[89])[0-9]{8}$/,
                      message: t('pages.login.phoneNumber.invalid'),
                    },
                  ]"
                >
                  <a-input
                    v-model:value="loginModel.mobile" allow-clear
                    :placeholder="t('pages.login.phoneNumber.placeholder')" size="large" @press-enter="submit"
                  >
                    <template #prefix>
                      <MobileOutlined />
                    </template>
                  </a-input>
                </a-form-item>
                <a-form-item name="code" :rules="[{ required: true, message: t('pages.login.captcha.required') }]">
                  <div flex items-center>
                    <a-input
                      v-model:value="loginModel.code"
                      style="flex: 1 1 0%; transition: width 0.3s ease 0s; margin-right: 8px;" allow-clear
                      :placeholder="t('pages.login.captcha.placeholder')" size="large" @press-enter="submit"
                    >
                      <template #prefix>
                        <LockOutlined />
                      </template>
                    </a-input>
                    <a-button :loading="codeLoading" :disabled="isActive" size="large" @click="getCode">
                      <template v-if="!isActive">
                        {{ t('pages.login.phoneLogin.getVerificationCode') }}
                      </template>
                      <template v-else>
                        {{ resetCounter - counter }} {{ t('pages.getCaptchaSecondText') }}
                      </template>
                    </a-button>
                  </div>
                </a-form-item>
              </template>
              <div class="mb-24px flex-between">
                <a-checkbox v-model:checked="loginModel.remember">
                  {{ t('pages.login.rememberMe') }}
                </a-checkbox>
                <a>{{ t('pages.login.forgotPassword') }}</a>
              </div>
              <a-button type="primary" block :loading="submitLoading" size="large" @click="submit">
                {{ t('pages.login.submit') }}
              </a-button>
              <div class="login-captcha-tip">
                登录前需完成行为验证码
              </div>
              <div class="login-public-link">
                <router-link to="/public/deductions" target="_blank">
                  查看最近一周扣分记录 →
                </router-link>
              </div>
            </a-form>
            <a-divider>
              <span class="text-slate-500">{{ t('pages.login.loginWith') }}</span>
            </a-divider>
            <div class="ant-pro-form-login-other">
              <AlipayCircleFilled class="icon" />
              <TaobaoCircleFilled class="icon" />
              <WeiboCircleFilled class="icon" />
            </div>
          </div>
        </div>
      </div>
    </div>
    <div py-24px px-50px fixed bottom-0 z-11 w-screen :data-theme="layoutSetting.theme" text-14px>
      <GlobalLayoutFooter
        :copyright="layoutSetting.copyright"
      >
        <template #renderFooterLinks>
          <footer-links />
        </template>
      </GlobalLayoutFooter>
    </div>

    <div v-if="captchaOpen" class="captcha-overlay" @click.self="onCaptchaClose">
      <div class="captcha-dialog" role="dialog" aria-label="安全验证">
        <div class="captcha-dialog-header">
          <span class="captcha-dialog-title">安全验证</span>
          <a-button type="text" size="small" @click="onCaptchaClose">
            <template #icon>
              <CloseOutlined />
            </template>
          </a-button>
        </div>
        <CaptchaWidget @verified="onCaptchaVerified" />
      </div>
    </div>

    <div v-if="mfaRequired" class="captcha-overlay" @click.self="cancelMFA">
      <div class="captcha-dialog" role="dialog" aria-label="两步验证">
        <div class="captcha-dialog-header">
          <span class="captcha-dialog-title">两步验证</span>
          <a-button type="text" size="small" @click="cancelMFA">
            <template #icon>
              <CloseOutlined />
            </template>
          </a-button>
        </div>
        <div class="mfa-login-tip">
          请输入认证器 App（如 Google Authenticator）中当前显示的 6 位动态验证码。
        </div>
        <a-input
          v-model:value="mfaCode"
          :maxlength="6"
          size="large"
          placeholder="6 位动态验证码"
          class="mfa-login-input"
          @press-enter="verifyMFA"
        />
        <a-space class="mfa-login-actions">
          <a-button @click="cancelMFA">
            返回
          </a-button>
          <a-button type="primary" :loading="mfaVerifying" @click="verifyMFA">
            验证并登录
          </a-button>
        </a-space>
      </div>
    </div>
  </div>
</template>

<style lang="less" scoped>
.login-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: auto;
  background: var(--bg-color-container);
}

.login-lang {
  height: 40px;
  line-height: 44px;
}

.login-captcha-tip {
  margin-top: 8px;
  text-align: center;
  font-size: 12px;
  color: var(--text-color-1);
}

.login-public-link {
  margin-top: 6px;
  text-align: center;
  font-size: 12px;
}

.captcha-overlay {
  position: fixed;
  inset: 0;
  z-index: 2000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(0, 0, 0, 0.45);
}

.captcha-dialog {
  width: min(460px, 100%);
  max-height: 92vh;
  overflow: auto;
  padding: 16px;
  border-radius: 12px;
  background: var(--bg-color, #fff);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.25);
}

.captcha-dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.captcha-dialog-title {
  font-size: 16px;
  font-weight: 600;
}

.mfa-login-tip {
  margin: 8px 0 16px;
  font-size: 13px;
  color: var(--text-color-1);
  line-height: 1.6;
}

.mfa-login-input {
  letter-spacing: 6px;
  text-align: center;
  font-size: 20px;
}

.mfa-login-actions {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  width: 100%;
}

@media screen and (max-width: 575px) {
  .captcha-overlay {
    padding: 10px;
  }
  .captcha-dialog {
    padding: 12px;
    max-height: 94vh;
  }
}

.login-content {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
}

.ant-pro-form-login-container {
  display: flex;
  flex: 1 1;
  flex-direction: column;
  height: 100%;
  padding: 32px 0;
  overflow: auto;
  background: inherit
}

.ant-pro-form-login-header a {
  text-decoration: none
}

.ant-pro-form-login-title {
  color: var(--text-color);
  font-weight: 600;
  font-size: 33px;
  line-height: 1;
}

.ant-pro-form-login-logo {
  width: 44px;
  height: 44px;
  margin-right: 16px;
  vertical-align: top
}

.ant-pro-form-login-desc {
  color: var(--text-color-1);
  font-size: 14px;
  margin-left: 16px
}

.ant-pro-form-login-main-right {
  .ant-tabs-nav-list {
    margin: 0 auto;
    font-size: 16px;
  }

  .ant-pro-form-login-other {
    line-height: 22px;
    text-align: center
  }

}

.ant-pro-form-login-main{
  box-shadow: var(--c-shadow);
}

.icon {
  margin-left: 8px;
  color: var(--text-color-2);
  font-size: 24px;
  vertical-align: middle;
  cursor: pointer;
  transition: color .3s;

  &:hover {
    color: var(--pro-ant-color-primary);
  }
}
.login-media(@width:100%) {
  .ant-pro-form-login-main{
    width: @width;
  }
  .ant-pro-form-login-main-left{
    display: none;
  }
  .ant-pro-form-login-main-right{
    width: 100%;
  }
  .ant-pro-form-login-desc{
    display: none;
  }
}
@media (min-width : 992px) {
  .ant-pro-form-login-main-left{
    width: 700px;
  }
}
@media(min-width:768px) and (max-width:991px){
  .ant-pro-login-divider{
    display: none;
  }
  .login-media(400px)
}
@media screen and (max-width:767px) {
  .login-media(350px);

  .ant-pro-login-divider{
    display: none;
  }
}
</style>
