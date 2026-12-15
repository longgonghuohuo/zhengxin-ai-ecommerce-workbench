// 系统参数管理API
export {
  getSystemParamList,
  getSystemParam,
  getSystemParamByKey,
  createSystemParam,
  updateSystemParam,
  deleteSystemParam,
  deleteSystemParamByIds,
} from './system-param'

// 重新导出类型供外部使用
export type * from '../types'
