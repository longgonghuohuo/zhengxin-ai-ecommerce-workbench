/**
 * 个人中心模块API接口
 */

// 用户档案管理API
export {
  getProfile,
  updateProfile,
  changePassword,
  sendVerificationCode,
  changePhone,
  changeEmail,
  getUserStats,
  getUserActivities,
  getUserSkills,
  addSkill,
  removeSkill,
} from './profile'

// 重新导出类型供外部使用
export type * from '../types'
