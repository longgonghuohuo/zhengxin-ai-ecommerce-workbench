import service from '@/lib/axios'
import type {
  CreateMenuRequest,
  UpdateMenuRequest,
  MenuResponse,
  MenuTreeResponse,
  MenuDetailResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/menu'

// ==================== 菜单管理 API ====================

/**
 * 获取所有菜单树（用于菜单管理页面）
 */
export const getAllMenuTree = async (): Promise<MenuTreeResponse> => {
  return service.post(`${API_PREFIX}/getBaseMenuTree`)
}

/**
 * 获取菜单列表
 */
export const getMenuList = async (): Promise<MenuResponse[]> => {
  return service.post(`${API_PREFIX}/getMenuList`)
}

/**
 * 根据ID获取菜单详情
 */
export const getMenuById = async (id: number): Promise<MenuDetailResponse> => {
  return service.post(`${API_PREFIX}/getBaseMenuById`, { ID: id })
}

/**
 * 创建菜单
 */
export const createMenu = async (data: CreateMenuRequest): Promise<MenuResponse> => {
  return service.post(`${API_PREFIX}/addBaseMenu`, data)
}

/**
 * 更新菜单
 */
export const updateMenu = async (data: UpdateMenuRequest): Promise<MenuResponse> => {
  return service.post(`${API_PREFIX}/updateBaseMenu`, data)
}

/**
 * 删除菜单
 */
export const deleteMenu = async (id: number): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteBaseMenu`, { ID: id })
}

/**
 * 获取用户动态路由
 */
export const getUserMenus = async (): Promise<MenuTreeResponse> => {
  return service.post(`${API_PREFIX}/getMenu`)
}
