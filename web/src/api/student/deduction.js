export function getDeductionsApi(params) {
  return useGet('/v1/student/deductions', params)
}

export function createDeductionApi(params) {
  return usePost('/v1/student/deduction', params)
}

export function batchDeductionApi(params) {
  return usePost('/v1/student/deduction/batch', params)
}

export function deleteDeductionApi(params) {
  return useDelete('/v1/student/deduction', params)
}

export function exportDeductionsApi(params) {
  return useGet('/v1/student/deduction/export', params, { responseType: 'blob' })
}

export function getStatisticsApi(params) {
  return useGet('/v1/student/statistics', params)
}

export function batchDeleteDeductionsApi(params) {
  return useDelete('/v1/student/deductions', params)
}
