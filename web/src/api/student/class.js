export function getClassesApi(params) {
  return useGet('/v1/student/classes', params)
}

export function getAllClassesApi() {
  return useGet('/v1/student/classes/all')
}

export function createClassApi(params) {
  return usePost('/v1/student/class', params)
}

export function updateClassApi(params) {
  return usePut('/v1/student/class', params)
}

export function deleteClassApi(params) {
  return useDelete('/v1/student/class', params)
}

export function updateClassAdminsApi(params) {
  return usePut('/v1/student/class/admins', params)
}
