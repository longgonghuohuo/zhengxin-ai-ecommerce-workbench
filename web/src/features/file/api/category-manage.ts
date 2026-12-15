import service from '@/lib/axios'
import type { FileCategory, CategoryRequest, DeleteCategoryRequest } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/fileUploadAndDownload'

// ==================== 文件分类管理 API ====================

/**
 * 创建分类
 */
export const createCategory = async (params: CategoryRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/createCategory`, params)
}

/**
 * 删除分类
 */
export const deleteCategory = async (params: DeleteCategoryRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteCategory`, params)
}

/**
 * 获取分类列表
 */
export const getCategoryList = async (): Promise<FileCategory[]> => {
  return service.post(`${API_PREFIX}/getCategoryList`, {})
}
