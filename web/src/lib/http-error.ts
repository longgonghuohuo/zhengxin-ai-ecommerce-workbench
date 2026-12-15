export const TEAM_BALANCE_ERROR_MESSAGE = '团队积分余额不足，请联系团队负责人充值后再试。'

const balanceErrorKeywords = ['组织积分已用完', '组织积分不足', '团队积分余额不足', '积分余额不足']

type ErrorPayload = {
  code?: unknown
  data?: unknown
  msg?: unknown
  message?: unknown
  error?: unknown
  response?: {
    status?: unknown
    data?: unknown
  }
}

export class ApiBusinessError extends Error {
  readonly code?: number
  readonly data: unknown
  readonly payload: unknown

  constructor(message: string, code: number | undefined, data: unknown, payload: unknown) {
    super(message)
    this.name = 'ApiBusinessError'
    this.code = code
    this.data = data
    this.payload = payload
  }
}

export class HttpResponseError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'HttpResponseError'
    this.status = status
  }
}

const stringValue = (value: unknown): string => (typeof value === 'string' ? value.trim() : '')
const isHtmlDocument = (value: string): boolean =>
  /<(?:!doctype|html|head|body|title|h1)(?:\s|>)/i.test(value)

const gatewayErrorMessage = (status: unknown): string => {
  switch (status) {
    case 502:
      return '服务暂时不可用，可能正在启动或发布，请稍后重试。'
    case 503:
      return '服务暂时不可用，请稍后重试。'
    case 504:
      return '服务响应超时，请稍后重试。'
    default:
      return ''
  }
}

const payloadMessage = (payload: unknown): string => {
  if (typeof payload === 'string') {
    const message = payload.trim()
    return isHtmlDocument(message) ? '' : message
  }
  if (!payload || typeof payload !== 'object') return ''

  const data = payload as ErrorPayload
  const direct = stringValue(data.msg) || stringValue(data.message) || stringValue(data.error)
  if (direct) return direct

  if (data.error && typeof data.error === 'object') {
    return payloadMessage(data.error)
  }
  return ''
}

export const getErrorMessage = (error: unknown, fallback = '操作失败'): string => {
  if (error && typeof error === 'object') {
    const payload = error as ErrorPayload & { status?: unknown }
    if (payload.status === 402 || payload.response?.status === 402) {
      return TEAM_BALANCE_ERROR_MESSAGE
    }

    const responseMessage = payloadMessage(payload.response?.data)
    const statusMessage = gatewayErrorMessage(payload.status ?? payload.response?.status)
    const directMessage = error instanceof Error ? error.message : payloadMessage(payload)
    const message = responseMessage || statusMessage || directMessage
    if (balanceErrorKeywords.some((keyword) => message.includes(keyword))) {
      return TEAM_BALANCE_ERROR_MESSAGE
    }
    return message || fallback
  }

  const message = stringValue(error)
  if (balanceErrorKeywords.some((keyword) => message.includes(keyword))) {
    return TEAM_BALANCE_ERROR_MESSAGE
  }
  return message || fallback
}

export const toApiBusinessError = (payload: unknown, fallback = '操作失败'): ApiBusinessError => {
  if (payload instanceof ApiBusinessError) {
    return payload
  }

  const errorPayload =
    payload && typeof payload === 'object' ? (payload as ErrorPayload) : undefined
  const code = typeof errorPayload?.code === 'number' ? errorPayload.code : undefined
  return new ApiBusinessError(getErrorMessage(payload, fallback), code, errorPayload?.data, payload)
}

export const parseFailedResponse = async (response: Response): Promise<HttpResponseError> => {
  let payload: unknown
  const text = await response.text()

  if (text.trim()) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = text
    }
  }

  const message =
    response.status === 402
      ? TEAM_BALANCE_ERROR_MESSAGE
      : payloadMessage(payload) ||
        gatewayErrorMessage(response.status) ||
        response.statusText ||
        `请求失败（HTTP ${response.status}）`

  return new HttpResponseError(response.status, message)
}
