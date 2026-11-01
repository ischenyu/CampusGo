export function getMessagesApi(params) {
  return useGet('/v1/message', params)
}

export function createMessageApi(params) {
  return usePost('/v1/message', params)
}

export function deleteMessagesApi(params) {
  return useDelete('/v1/message', params)
}

export function getSystemInfoApi() {
  return useGet('/v1/tools/system-info')
}

export function createPinCodesApi(params) {
  return usePost('/v1/pinCode/add', null, { params })
}

export function getPinCodesApi(params) {
  return useGet('/v1/pinCode/list', params)
}

export function activatePinCodeApi(params) {
  return usePost('/v1/pinCode/active', params)
}

export function getIpInfoApi(params) {
  return useGet('/v1/tools/ip', params)
}

export function getRandomImageApi() {
  return useGet('/v1/tools/random-image')
}

export function changePasswordApi(params) {
  return usePut('/v1/admin/password', params)
}
