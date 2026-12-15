// ================= 权限相关类型 =================

export interface MenuAuthorityRequest {
  authorityId: number
}

export interface SetMenuAuthorityRequest {
  menus: number[] // 菜单ID数组
  authorityId: number
}

export interface MenuAuthorityResponse {
  authorityId: number
  menus: number[] // 已分配的菜单ID数组
}

export interface AuthorityMenuTreeRequest {
  authorityId: number
}

export interface AuthorityMenuTreeResponse {
  authorityId: number
  menuTree: MenuTreeNode[]
}

export interface MenuTreeNode {
  ID: number
  name: string
  title?: string
  parentId?: number
  checked: boolean // 是否已分配
  children?: MenuTreeNode[]
}
