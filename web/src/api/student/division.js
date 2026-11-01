export function getDivisionsApi(params) {
  return useGet('/v1/student/divisions', params)
}

export function createDivisionApi(params) {
  return usePost('/v1/student/division', params)
}

export function updateDivisionApi(params) {
  return usePut('/v1/student/division', params)
}

export function deleteDivisionApi(params) {
  return useDelete('/v1/student/division', params)
}

export function assignDivisionClassesApi(params) {
  return usePut('/v1/student/division/classes', params)
}
