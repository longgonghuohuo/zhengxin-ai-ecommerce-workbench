// 初始化管理API
export { initDB, checkDB } from './init'

// 重新导出类型供外部使用
export type * from '../types'

// ==================== 向后兼容的API对象 ====================
// 为了保持向后兼容，保留原有的API对象结构

export * as initApi from './init'
