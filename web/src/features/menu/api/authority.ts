import service from '@/lib/axios'
import type {
  MenuAuthorityRequest,
  SetMenuAuthorityRequest,
  MenuAuthorityResponse,
  AuthorityMenuTreeRequest,
  AuthorityMenuTreeResponse,
  MenuTreeResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/menu'

// ==================== 菜单权限 API ====================

/**
 * 获取指定角色的菜单权限
 */
export const getMenuAuthority = async (params: MenuAuthorityRequest): Promise<MenuTreeResponse> => {
  return service.post(`${API_PREFIX}/getMenuAuthority`, params)
}

/**
 * 为角色分配菜单权限
 */
export const setMenuAuthority = async (data: SetMenuAuthorityRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/addMenuAuthority`, {
    menus: data.menus.map((menuId) => ({ ID: menuId })),
    authorityId: data.authorityId,
  })
}

/**
 * 获取角色的菜单树（包含选中状态）
 */
export const getAuthorityMenuTree = async (
  params: AuthorityMenuTreeRequest
): Promise<AuthorityMenuTreeResponse> => {
  return service.post(`${API_PREFIX}/getAuthorityMenuTree`, params)
}

/**
 * 删除角色的菜单权限
 */
export const removeMenuAuthority = async (data: {
  authorityId: number
  menuIds: number[]
}): Promise<void> => {
  return service.post(`${API_PREFIX}/removeMenuAuthority`, data)
}
