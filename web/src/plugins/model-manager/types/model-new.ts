import type { NuwaModel, PageInfo } from '@/types'

/**
 * 模型类型
 */
export type ModelType =
  | 'llm'
  | 'embedding'
  | 'rerank'
  | 'image'
  | 'video'
  | 'music'
  | 'asr'
  | 'voice'
  | 'digital_human'
  | 'search'
  | 'doc_parse'
  | 'ocr'

/**
 * 模型能力
 */
export interface ModelCapabilities {
  /** 嵌入模型支持的模态(逗号分隔: text,image,video) */
  modalities?: string
  /** 视觉能力 */
  vision?: boolean
  /** 联网搜索 */
  webSearch?: boolean
  /** 工具调用 */
  functionCall?: boolean
  /** 推理能力 */
  reasoning?: boolean
  /** 是否支持思考强度 */
  reasoningEffortSupported?: boolean
  /** 是否支持 thinking.type 深度思考开关 */
  thinkingTypeSupported?: boolean
}

/**
 * 模型
 */
export interface Model extends NuwaModel, ModelCapabilities {
  /** 服务商ID */
  providerId: number
  /** 模型ID (用于 API 调用，如 gpt-4o, deepseek-chat) */
  name: string
  /** 展示名称 (可为空，默认等于 name) */
  displayName?: string
  /** 模型类型 */
  modelType: ModelType
  /** 启用状态 */
  status: boolean
  /** 分组名称 */
  groupName?: string
  /** 上下文窗口(最大token，llm)；0=自动(按模型名推断) */
  contextWindow?: number
  /** 输入价(元/百万token，llm/embedding) */
  inputPrice?: number
  /** 输出价(元/百万token，llm) */
  outputPrice?: number
  /** 缓存命中输入价倍率(llm，如 0.1；<=0 视为 1 不打折) */
  cachedInputRatio?: number
  /** 每小时价(元/小时，asr) */
  hourPrice?: number
  /** 每张价(元/张，image) */
  imagePrice?: number
  /** 每秒价(元/秒，video) */
  secondPrice?: number
  /** 每页价(元/页，doc_parse) */
  pagePrice?: number
}

/**
 * 创建模型请求
 */
export interface CreateModelRequest extends ModelCapabilities {
  providerId: number
  name: string
  displayName?: string
  modelType?: ModelType
  status?: boolean
  groupName?: string
  contextWindow?: number
  inputPrice?: number
  outputPrice?: number
  cachedInputRatio?: number
  hourPrice?: number
  imagePrice?: number
  secondPrice?: number
  pagePrice?: number
}

/**
 * 更新模型请求
 */
export interface UpdateModelRequest extends CreateModelRequest {
  ID: number
}

/**
 * 模型搜索参数
 */
export interface ModelSearchParams extends PageInfo {
  providerId?: number
  name?: string
  modelType?: ModelType
  status?: boolean
}

/**
 * 模型类型选项 (用于 UI 下拉)
 */
export const MODEL_TYPE_OPTIONS = [
  { value: 'llm', label: 'LLM 语言模型' },
  { value: 'embedding', label: 'Embedding 嵌入模型' },
  { value: 'rerank', label: 'Rerank 重排序模型' },
  { value: 'image', label: 'Image 图像模型' },
  { value: 'video', label: 'Video 视频模型' },
  { value: 'music', label: 'Music 音乐模型' },
  { value: 'asr', label: 'ASR 语音识别' },
  { value: 'voice', label: '语音生成 (TTS)' },
  { value: 'digital_human', label: '数字人' },
  { value: 'search', label: 'AI 搜索' },
  { value: 'doc_parse', label: '文档解析' },
  { value: 'ocr', label: '图片识别 (OCR)' },
] as const

/**
 * 模型能力图标配置
 */
export const MODEL_CAPABILITY_ICONS = {
  vision: { label: '视觉', icon: 'Eye' },
  webSearch: { label: '联网', icon: 'Globe' },
  functionCall: { label: '工具', icon: 'Wrench' },
  reasoning: { label: '推理', icon: 'Sparkles' },
} as const
