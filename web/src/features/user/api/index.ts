// 用户管理相关API
export {
  getUserList,
  getUserInfo,
  registerUser,
  updateUserInfo,
  updateSelfInfo,
  updateSelfSetting,
  deleteUser,
  setUserAuthority,
  setUserAuthorities,
} from './user-manage'

// 用户认证相关API
export { resetPassword, changePassword } from './user-auth'

// 重新导出类型供外部使用
export type * from '../types'
