export function getSecurityApi() {
  return useGet('/v1/admin/security')
}

export function updateSecurityApi(params) {
  return usePut('/v1/admin/security', params)
}

export function changePasswordApi(params) {
  return usePut('/v1/admin/password', params)
}

export function mfaSetupApi() {
  return usePost('/v1/admin/mfa/setup', {})
}

export function mfaEnableApi(params) {
  return usePost('/v1/admin/mfa/enable', params)
}

export function mfaDisableApi(params) {
  return usePost('/v1/admin/mfa/disable', params)
}

export function loginMfaApi(params) {
  return usePost('/v1/login/mfa', params, { token: false })
}
