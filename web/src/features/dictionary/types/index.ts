// 字典管理类型 - 新版本类型定义（推荐使用）
export type {
  DictionaryResponse,
  DictionaryDetailResponse,
  CreateDictionaryRequest,
  UpdateDictionaryRequest,
  CreateDictionaryDetailRequest,
  UpdateDictionaryDetailRequest,
  DictionarySearch,
  DictionaryDetailSearch,
  FindDictionaryResponse,
  FindDictionaryDetailResponse,
} from './dictionary'

// 兼容性类型导出（逐步废弃）
export type {
  NuwaDictionary,
  NuwaDictionaryDetail,
  NuwaDictionaryRequest,
  NuwaDictionaryDetailRequest,
  DictionaryFormData,
  DictionaryDetailFormData,
  DictionarySearchForm,
  DictionaryDetailSearchForm,
  DictionaryListParams,
  DictionaryDetailListParams,
  DictionaryListResponse,
  DictionaryDetailListResponse,
} from './dictionary'
