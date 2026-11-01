export function getWeeklyReportsApi(params) {
  return useGet('/v1/admin/weekly-reports', params)
}

export function getWeeklyReportApi(params) {
  return useGet('/v1/admin/weekly-report', params)
}

export function generateWeeklyReportApi(params) {
  return usePost('/v1/admin/weekly-report/generate', params)
}

export function deleteWeeklyReportApi(params) {
  return useDelete('/v1/admin/weekly-report', params)
}
