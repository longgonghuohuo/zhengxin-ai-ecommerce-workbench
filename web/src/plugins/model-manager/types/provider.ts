import type { NuwaModel, PageInfo } from '@/types'
import type { Model } from './model-new'

/**
 * 模型服务商
 */
export interface ModelProvider extends NuwaModel {
  /** 服务商名称 */
  name: string
  /** 服务商类型 (openai, anthropic, deepseek 等，用于匹配 logo) */
  type: string
  /** API 密钥，仅创建或显式更新时传入，列表/详情不回显 */
  apiKey?: string
  apiSecret?: string
  /** 是否已配置 API 密钥 */
  hasApiKey?: boolean
  hasApiSecret?: boolean
  /** 该服务商类型是否需要第二凭证(SK)，由后端按 type 判定 */
  needsApiSecret?: boolean
  /** API 地址 */
  baseUrl: string
  /** 启用状态 */
  status: boolean
  /** 是否系统预置 */
  isSystem: boolean
  /** 该服务商类型是否支持余额查询 */
  supportsBalance?: boolean
  /** 是否开启低余额预警 */
  balanceAlertEnabled?: boolean
  /** 低余额预警阈值 */
  balanceAlertThreshold?: number
  /** 计费倍率（默认 1.0） */
  billingMultiplier?: number
  /** 关联的模型列表 */
  models?: Model[]
}

/**
 * 创建服务商请求
 */
export interface CreateProviderRequest {
  name: string
  type: string
  apiKey?: string
  apiSecret?: string
  baseUrl: string
  status?: boolean
}

/**
 * 更新服务商请求
 */
export interface UpdateProviderRequest extends CreateProviderRequest {
  ID: number
  /** 是否开启低余额预警，不传则保持原值 */
  balanceAlertEnabled?: boolean
  /** 低余额预警阈值，不传则保持原值 */
  balanceAlertThreshold?: number
  /** 计费倍率，不传则保持原值 */
  billingMultiplier?: number
}

/**
 * 服务商搜索参数
 */
export interface ProviderSearchParams extends PageInfo {
  name?: string
  type?: string
  status?: boolean
}

/**
 * 检测服务商连接请求
 */
export interface CheckProviderRequest {
  /** 已保存的服务商 ID；后端只使用库内地址、凭证和模型 */
  id: number
  /** 超时时间（秒），默认 15 */
  timeout?: number
}

/**
 * 检测服务商连接响应
 */
export interface CheckProviderResponse {
  /** 是否连接成功 */
  success: boolean
  /** 延迟时间（毫秒） */
  latency: number
  /** 错误信息（如果失败） */
  error?: string
  /** 测试用的模型名称 */
  model: string
}

/**
 * 服务商账户余额响应
 */
export interface ProviderBalance {
  /** 该服务商类型是否支持余额查询 */
  supported: boolean
  /** 账户当前是否可用（有余额） */
  isAvailable: boolean
  /** 币种，如 CNY / USD */
  currency?: string
  /** 可用总余额 */
  totalBalance: number
  /** 赠送/代金券余额 */
  grantedBalance?: number
  /** 充值余额 */
  toppedUpBalance?: number
  /** 查询失败信息（supported=true 但查询出错时） */
  error?: string
}
