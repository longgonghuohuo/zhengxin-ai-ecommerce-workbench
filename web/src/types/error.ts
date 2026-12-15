/**
 * 错误类型定义
 */

/**
 * 基础错误接口
 */
export interface BaseError {
  message: string
  code?: string | number
  details?: string
}

/**
 * API错误接口
 */
export interface ApiError extends BaseError {
  status?: number
  statusText?: string
  data?: unknown
}

/**
 * 表单验证错误
 */
export interface ValidationError extends BaseError {
  field?: string
  value?: unknown
}

/**
 * 网络错误
 */
export interface NetworkError extends BaseError {
  timeout?: boolean
  offline?: boolean
}

/**
 * 业务逻辑错误
 */
export interface BusinessError extends BaseError {
  errorCode: string
  errorType: 'validation' | 'permission' | 'business' | 'system'
}

/**
 * 错误处理函数类型
 */
export type ErrorHandler = (error: BaseError) => void

/**
 * 通用错误类型联合
 */
export type AppError = ApiError | ValidationError | NetworkError | BusinessError
