export function getStudentsApi(params) {
  return useGet('/v1/student/students', params)
}

export function createStudentApi(params) {
  return usePost('/v1/student/student', params)
}

export function updateStudentApi(params) {
  return usePut('/v1/student/student', params)
}

export function deleteStudentApi(params) {
  return useDelete('/v1/student/student', params)
}

export function importStudentsApi(formData) {
  return usePost('/v1/student/student/import', formData)
}

export function exportStudentsApi(params) {
  return useGet('/v1/student/student/export', params, { responseType: 'blob' })
}

export function downloadImportTemplateApi() {
  return useGet('/v1/student/student/import/template', null, { responseType: 'blob' })
}

export function batchDeleteStudentsApi(params) {
  return useDelete('/v1/student/students', params)
}
