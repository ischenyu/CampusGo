export function getPublicDeductionsApi(params) {
  return useGet('/v1/public/deductions', params, { token: false })
}
