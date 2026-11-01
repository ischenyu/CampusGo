export function getAttendanceClassesApi(params) {
  return useGet('/v1/student/attendance/classes', params)
}

export function submitAttendancesApi(params) {
  return usePost('/v1/student/attendance/batch', params)
}

export function getAttendancesApi(params) {
  return useGet('/v1/student/attendance', params)
}

export function getAttendanceSummaryApi(params) {
  return useGet('/v1/student/attendance/summary', params)
}

export function batchDeleteAttendancesApi(params) {
  return useDelete('/v1/student/attendance', params)
}

export function exportAttendancesApi(params) {
  return useGet('/v1/student/attendance/export', params, { responseType: 'blob' })
}
