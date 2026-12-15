// ================= 菜单基础类型 =================

export type MenuLayoutMode = 'main' | 'blank'

export interface MenuMeta {
  activeName?: string // 高亮菜单
  keepAlive?: boolean // 是否缓存
  defaultMenu?: boolean // 是否默认首页
  title?: string // 菜单名
  icon?: string // 菜单图标
  closeTab?: boolean // 自动关闭tab
  transitionType?: string // 路由切换动画
  layoutMode?: MenuLayoutMode // 页面布局模式
}

export interface MenuParameter {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  menuId?: number // 菜单ID
  type?: string // 参数类型：params或query
  key?: string // 参数key
  value?: string // 参数值
}

export interface MenuButton {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  name?: string // 按钮关键key
  desc?: string // 按钮备注
  menuId?: number // 菜单ID
}

// ================= 菜单请求/响应类型 =================

export interface CreateMenuRequest {
  parentId?: number
  path?: string
  name?: string
  hidden?: boolean
  component?: string
  sort?: number
  meta?: MenuMeta
  parameters?: MenuParameter[]
  menuBtn?: MenuButton[]
}

export interface UpdateMenuRequest {
  ID: number
  parentId?: number
  path?: string
  name?: string
  hidden?: boolean
  component?: string
  sort?: number
  meta?: MenuMeta
  parameters?: MenuParameter[]
  menuBtn?: MenuButton[]
}

export interface MenuResponse {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  menuLevel?: number
  parentId?: number
  path?: string
  name?: string
  hidden?: boolean
  component?: string
  sort?: number
  meta?: MenuMeta
  menuId?: number
  authorityId?: number
  children?: MenuResponse[]
  parameters?: MenuParameter[]
  btns?: Record<string, number>
  menuBtn?: MenuButton[]
  componentLoader?: () => Promise<Record<string, unknown>>
}

export interface MenuTreeResponse {
  menus: MenuResponse[]
}

export interface MenuDetailResponse {
  menu: MenuResponse
}

// ================= 权限相关类型 =================

export interface GetMenuAuthorityRequest {
  authorityId: number
}

export interface AddMenuAuthorityRequest {
  menus: CreateMenuRequest[]
  authorityId: number
}
