// 默认模型配置类型

// 模型简要信息（用于默认配置展示）
export interface AllModelInfo {
  id: number
  providerId: number
  providerName: string
  providerType: string
  name: string
  displayName: string
  modelType: string
  baseUrl: string
  modalities?: string
  vision?: boolean | null
  reasoning?: boolean | null
  reasoningEffortSupported?: boolean | null
  thinkingTypeSupported?: boolean | null
  claudeEffortSupported?: boolean | null
}

// 单个默认模型配置
export interface DefaultModelConfig {
  key: string
  modelId: number
  model?: AllModelInfo
}

// 默认配置键
export type DefaultKey = 'llm' | 'embedding' | 'fast' | 'image' | 'video' | 'music' | 'asr' | 'rerank' | 'image_embedding' | 'vision' | 'digital_human' | 'search' | 'doc_parse' | 'ocr'

// 所有默认模型配置
export interface DefaultsConfig {
  llm?: DefaultModelConfig
  embedding?: DefaultModelConfig
  fast?: DefaultModelConfig
  image?: DefaultModelConfig
  video?: DefaultModelConfig
  music?: DefaultModelConfig
  asr?: DefaultModelConfig
  rerank?: DefaultModelConfig
  image_embedding?: DefaultModelConfig
  vision?: DefaultModelConfig
  digital_human?: DefaultModelConfig
  search?: DefaultModelConfig
  doc_parse?: DefaultModelConfig
  ocr?: DefaultModelConfig
}

// 设置默认模型请求
export interface SetDefaultRequest {
  key: DefaultKey
  modelId: number
}

// 默认配置键常量
export const DEFAULT_KEYS = {
  LLM: 'llm' as const,
  EMBEDDING: 'embedding' as const,
  FAST: 'fast' as const,
  IMAGE: 'image' as const,
  VIDEO: 'video' as const,
  MUSIC: 'music' as const,
  ASR: 'asr' as const,
}

export const DEFAULT_KEY_LABELS: Record<string, string> = {
  llm: '默认对话模型',
  embedding: '默认向量模型',
  fast: '快速模型',
  image: '默认图片模型',
  video: '默认视频模型',
  music: '默认音乐模型',
  asr: '默认语音识别模型',
  digital_human: '默认数字人模型',
  search: '默认搜索引擎',
  doc_parse: '默认文档解析服务',
  ocr: '默认图片识别模型',
}
