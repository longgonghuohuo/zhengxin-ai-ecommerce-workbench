// 新的 Provider + Model 架构
export type {
  ModelProvider,
  CreateProviderRequest,
  UpdateProviderRequest,
  ProviderSearchParams,
  CheckProviderRequest,
  CheckProviderResponse,
  ProviderBalance,
} from './provider'

export type {
  Model,
  ModelType,
  ModelCapabilities,
  CreateModelRequest,
  UpdateModelRequest,
  ModelSearchParams,
} from './model-new'

export { MODEL_TYPE_OPTIONS, MODEL_CAPABILITY_ICONS } from './model-new'

// 默认模型配置
export type {
  AllModelInfo,
  DefaultModelConfig,
  DefaultsConfig,
  DefaultKey,
  SetDefaultRequest,
} from './default'

export { DEFAULT_KEYS, DEFAULT_KEY_LABELS } from './default'

// 图片识别 (OCR)
export type { OcrMode, OcrBlock, OcrOutcome, RecognizeImageRequest } from './ocr'
export { OCR_MODE_OPTIONS } from './ocr'

export type {
  LLMGenerationConfig,
  LLMGenerationCapableModel,
  LLMThinkingType,
  LLMReasoningEffort,
} from './llm-generation-config'

export {
  THINKING_TYPE_OPTIONS,
  REASONING_EFFORT_OPTIONS,
  CLAUDE_EFFORT_OPTIONS,
  supportsThinkingType,
  supportsReasoningEffort,
  supportsClaudeEffort,
  sanitizeLLMGenerationConfigForModel,
} from './llm-generation-config'

// ==================== 旧代码 (deprecated) ====================
export type {
  SupportedInputs,
  SupportedOutputs,
  ModelManager,
  ModelManagerSearchParams,
  CreateModelManagerRequest,
  UpdateModelManagerRequest,
  ModelType as OldModelType,
  InputType,
  OutputType
} from './model'

export { MODEL_TYPES, INPUT_TYPES, OUTPUT_TYPES } from './model'
