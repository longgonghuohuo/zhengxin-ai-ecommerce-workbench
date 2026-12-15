// 菜单管理API
export {
  getAllMenuTree,
  getMenuList,
  getMenuById,
  createMenu,
  updateMenu,
  deleteMenu,
  getUserMenus,
} from './menu'

// 菜单权限API
export {
  getMenuAuthority,
  setMenuAuthority,
  getAuthorityMenuTree,
  removeMenuAuthority,
} from './authority'

// 重新导出类型供外部使用
export type * from '../types'

// ==================== 向后兼容的API别名 ====================
// 为了保持向后兼容，保留一些旧的API函数名

export { getUserMenus as getAsyncMenus } from './menu'
export { createMenu as addBaseMenu } from './menu'
export { updateMenu as updateBaseMenu } from './menu'
export { deleteMenu as deleteBaseMenu } from './menu'
export { setMenuAuthority as addMenuAuthority } from './authority'
