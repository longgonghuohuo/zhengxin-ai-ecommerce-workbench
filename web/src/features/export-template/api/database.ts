import service from '@/lib/axios'
import type { DatabaseItem, TableItem, ColumnInfo } from '../types'

const AUTO_CODE_PREFIX = '/autoCode'

/**
 * @description 获取数据库列表
 */
export const getDB = async (): Promise<{ dbList: DatabaseItem[] }> => {
  return service.get(`${AUTO_CODE_PREFIX}/getDB`)
}

/**
 * @description 获取表列表
 */
export const getTable = async (params: {
  businessDB?: string
}): Promise<{ tables: TableItem[] }> => {
  return service.get(`${AUTO_CODE_PREFIX}/getTable`, { params })
}

/**
 * @description 获取列信息
 */
export const getColumn = async (params: {
  businessDB?: string
  tableName: string
}): Promise<{ columns: ColumnInfo[] }> => {
  return service.get(`${AUTO_CODE_PREFIX}/getColumn`, { params })
}
