// 字典管理相关API - 新版本（推荐使用）
export {
  getDictionaryList,
  createDictionary,
  getDictionary,
  updateDictionary,
  deleteDictionary,
} from './dictionary-manage'

// 字典详情管理相关API - 新版本（推荐使用）
export {
  getDictionaryDetailList,
  createDictionaryDetail,
  getDictionaryDetail,
  updateDictionaryDetail,
  deleteDictionaryDetail,
} from './dictionary-detail'

// 兼容性API导出（逐步废弃）
export {
  getSysDictionaryList,
  createSysDictionary,
  findSysDictionary,
  updateSysDictionary,
  deleteSysDictionary,
} from './dictionary-manage'

export {
  getSysDictionaryDetailList,
  createSysDictionaryDetail,
  findSysDictionaryDetail,
  updateSysDictionaryDetail,
  deleteSysDictionaryDetail,
} from './dictionary-detail'

// 重新导出类型供外部使用
export type * from '../types'
