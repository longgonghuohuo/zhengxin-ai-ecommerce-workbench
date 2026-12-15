// 认证相关API
export { login, getCaptcha, logout } from './auth'

// 用户管理API
export {
  getUserInfo,
  setUserInfo,
  changePassword,
  resetPassword,
  getUserList,
  createUser,
  updateUser,
  deleteUser,
  setUserActive,
} from './user'

// 权限管理API
export {
  getAuthorityList,
  createAuthority,
  updateAuthority,
  deleteAuthority,
  getAuthorityById,
  setDataAuthority,
  copyAuthority,
} from './authority'

// 重新导出类型供外部使用
export type * from '../types'

// ==================== 向后兼容的API对象 ====================
// 为了保持向后兼容，保留原有的API对象结构

import * as authAPI from './auth'
import * as userAPI from './user'
import * as authorityAPI from './authority'

export const authApi = {
  ...authAPI,
  ...userAPI,
  getAuthorityList: authorityAPI.getAuthorityList,
}
