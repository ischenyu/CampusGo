<script setup>
import basicSetting from './components/basic-setting.vue'
import passwordSetting from './components/password-setting.vue'
import securitySetting from './components/security-setting.vue'
import mfaSetting from './components/mfa-setting.vue'

const { isMobile } = useQueryBreakpoints()
const selectedKeys = ref(['1'])
const mobileTab = computed({
  get: () => selectedKeys.value[0],
  set: (value) => {
    selectedKeys.value = [value]
  },
})
const items = computed(() => {
  return [
    { key: '1', label: '基础资料' },
    { key: '2', label: '账户密码' },
    { key: '3', label: '密保设置' },
    { key: '4', label: '两步验证' },
  ]
})
</script>

<template>
  <a-card>
    <template v-if="isMobile">
      <a-tabs v-model:active-key="mobileTab">
        <a-tab-pane key="1" tab="基础资料">
          <basicSetting />
        </a-tab-pane>
        <a-tab-pane key="2" tab="账户密码">
          <passwordSetting />
        </a-tab-pane>
        <a-tab-pane key="3" tab="密保设置">
          <securitySetting />
        </a-tab-pane>
        <a-tab-pane key="4" tab="两步验证">
          <mfaSetting />
        </a-tab-pane>
      </a-tabs>
    </template>
    <a-row v-else :gutter="24">
      <a-col :span="5" style="padding-left: 0;">
        <a-menu
          v-model:selected-keys="selectedKeys"
          style="width: 100%; max-width: 220px"
          mode="inline"
          :items="items"
        />
      </a-col>
      <a-col :span="19">
        <basicSetting v-if="selectedKeys[0] === '1'" />
        <passwordSetting v-if="selectedKeys[0] === '2'" />
        <securitySetting v-if="selectedKeys[0] === '3'" />
        <mfaSetting v-if="selectedKeys[0] === '4'" />
      </a-col>
    </a-row>
  </a-card>
</template>
