import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type { InitDBRequest, InitDBResponse, CheckDBResponse } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/init'

// ==================== 初始化管理 API ====================

/**
 * 初始化数据库
 */
export const initDB = async (data: InitDBRequest): Promise<InitDBResponse> => {
  return service.post(`${API_PREFIX}/initdb`, data)
}

/**
 * 检查数据库状态
 */
export const checkDB = async (): Promise<CheckDBResponse> => {
  return service.post(`${API_PREFIX}/checkdb`, {}, {
    donNotShowError: true, // 不显示全局错误提示
  } as CustomAxiosRequestConfig)
}
