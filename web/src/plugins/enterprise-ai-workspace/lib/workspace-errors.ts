/** 判断请求错误是否为 403（角色未被授权该接口）。axios 静默模式下 reject 的是原始 AxiosError。 */
export function isForbiddenError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const status = (error as { response?: { status?: number } }).response?.status
  return status === 403
}
