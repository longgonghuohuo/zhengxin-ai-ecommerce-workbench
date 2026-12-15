// ==================== 新架构 (Provider + Model) ====================

// 类型导出
export type {
  ModelProvider,
  CreateProviderRequest,
  UpdateProviderRequest,
  ProviderSearchParams,
  Model,
  ModelType,
  CreateModelRequest,
  UpdateModelRequest,
  ModelSearchParams,
  AllModelInfo,
  LLMGenerationConfig,
  LLMGenerationCapableModel,
  LLMThinkingType,
  LLMReasoningEffort,
} from './types'

export {
  MODEL_TYPE_OPTIONS,
  THINKING_TYPE_OPTIONS,
  REASONING_EFFORT_OPTIONS,
  supportsThinkingType,
  supportsReasoningEffort,
  sanitizeLLMGenerationConfigForModel,
} from './types'

// API 导出
export {
  createProvider,
  updateProvider,
  deleteProvider,
  findProvider,
  getProviderList,
  createModel,
  updateModel,
  deleteModel,
  getModelList,
  getAllModels,
} from './api'

// 页面导出
export { ModelManagerPage } from './pages'

// ==================== 旧架构 (deprecated) ====================

// 类型导出
export type {
  SupportedInputs,
  SupportedOutputs,
  ModelManager,
  ModelManagerSearchParams,
  CreateModelManagerRequest,
  UpdateModelManagerRequest,
  OldModelType,
  InputType,
  OutputType
} from './types'

// 常量导出
export { MODEL_TYPES, INPUT_TYPES, OUTPUT_TYPES } from './types'

// API 导出
export {
  createModelManager,
  deleteModelManager,
  deleteModelManagerByIds,
  updateModelManager,
  findModelManager,
  getModelManagerList,
  getModelManagerPublic
} from './api'

// Hooks 导出
export * from './hooks'

// 组件导出
export * from './components'
