export function getApiKeysApi(params) {
  return useGet('/v1/admin/api-keys', params)
}

export function createApiKeyApi(params) {
  return usePost('/v1/admin/api-key', params)
}

export function deleteApiKeyApi(params) {
  return useDelete('/v1/admin/api-key', params)
}
