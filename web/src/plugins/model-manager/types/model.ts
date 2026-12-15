// ==================== 类型定义 ====================

export interface SupportedInputs {
  text?: boolean
  image?: boolean
  video?: boolean
  file?: boolean
  audio?: boolean
}

export interface SupportedOutputs {
  text?: boolean
  image?: boolean
  video?: boolean
  audio?: boolean
}

export interface ModelManager {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string
  name: string
  status: boolean
  baseUrl: string
  modelType: 'llm' | 'embedding' | 'rerank' | 'image' | 'video'
  apiKey?: string
  displayName: string
  provider: string
  multiplier: number
  supportedInputs?: SupportedInputs
  supportedOutputs?: SupportedOutputs
}

export interface ModelManagerSearchParams {
  page?: number
  pageSize?: number
  name?: string
  baseUrl?: string
  modelType?: 'llm' | 'embedding' | 'rerank' | 'image' | 'video'
  displayName?: string
  provider?: string
  status?: boolean
  startCreatedAt?: string
  endCreatedAt?: string
}

export interface CreateModelManagerRequest {
  name: string
  status: boolean
  baseUrl: string
  modelType: 'llm' | 'embedding' | 'rerank' | 'image' | 'video'
  apiKey?: string
  displayName: string
  provider: string
  multiplier: number
  supportedInputs?: SupportedInputs
  supportedOutputs?: SupportedOutputs
}

export interface UpdateModelManagerRequest extends CreateModelManagerRequest {
  ID: number
}

// 模型类型选项
export const MODEL_TYPES = [
  { value: 'llm', label: 'LLM (大语言模型)', icon: 'Bot' },
  { value: 'embedding', label: 'Embedding (嵌入模型)', icon: 'Database' },
  { value: 'rerank', label: 'Rerank (重排序模型)', icon: 'ArrowUpDown' },
  { value: 'image', label: 'Image (图像生成模型)', icon: 'Image' },
  { value: 'video', label: 'Video (视频生成模型)', icon: 'Video' },
  { value: 'music', label: 'Music (音乐生成模型)', icon: 'Music' },
  { value: 'asr', label: 'ASR (语音识别模型)', icon: 'Mic' },
  { value: 'voice', label: '语音生成 (TTS)', icon: 'AudioLines' },
  { value: 'digital_human', label: '数字人', icon: 'UserRound' }
] as const

// 输入类型配置
export const INPUT_TYPES = [
  { key: 'text', label: '文本', icon: 'Type' },
  { key: 'image', label: '图像', icon: 'Image' },
  { key: 'video', label: '视频', icon: 'Video' },
  { key: 'file', label: '文件', icon: 'File' },
  { key: 'audio', label: '语音', icon: 'Mic' }
] as const

// 输出类型配置
export const OUTPUT_TYPES = [
  { key: 'text', label: '文本', icon: 'Type' },
  { key: 'image', label: '图像', icon: 'Image' },
  { key: 'video', label: '视频', icon: 'Video' },
  { key: 'audio', label: '语音', icon: 'Mic' }
] as const

export type ModelType = typeof MODEL_TYPES[number]['value']
export type InputType = typeof INPUT_TYPES[number]['key']
export type OutputType = typeof OUTPUT_TYPES[number]['key']