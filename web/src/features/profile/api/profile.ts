import service from '@/lib/axios'
import type {
  UserProfile,
  GetProfileResponse,
  UpdateProfileRequest,
  UpdateProfileResponse,
  ChangePasswordRequest,
  ChangePasswordResponse,
  VerificationCodeRequest,
  ChangePhoneRequest,
  ChangeEmailRequest,
  UserStats,
  UserActivity,
  UserSkill,
  AddSkillRequest,
} from '../types'

// ================= API 路径常量 =================

const USER_PREFIX = '/user'
const API_PREFIX = '/api/user'

// ==================== 用户档案管理 API ====================

/**
 * 获取个人信息
 */
export const getProfile = async (): Promise<UserProfile> => {
  const response: GetProfileResponse = await service.get(`${USER_PREFIX}/getUserInfo`)
  return response.userInfo
}

/**
 * 更新个人信息
 */
export const updateProfile = async (data: UpdateProfileRequest): Promise<string> => {
  const response: UpdateProfileResponse = await service.put(`${USER_PREFIX}/setSelfInfo`, data)
  return response.message
}

/**
 * 修改密码
 */
export const changePassword = async (data: ChangePasswordRequest): Promise<string> => {
  const response: ChangePasswordResponse = await service.post(`${USER_PREFIX}/changePassword`, data)
  return response.message
}

/**
 * 发送验证码
 */
export const sendVerificationCode = async (data: VerificationCodeRequest): Promise<string> => {
  const response: { message: string } = await service.post(
    `${API_PREFIX}/sendVerificationCode`,
    data
  )
  return response.message
}

/**
 * 修改手机号
 */
export const changePhone = async (data: ChangePhoneRequest): Promise<string> => {
  const response: { message: string } = await service.post(`${USER_PREFIX}/changePhone`, data)
  return response.message
}

/**
 * 修改邮箱
 */
export const changeEmail = async (data: ChangeEmailRequest): Promise<string> => {
  const response: { message: string } = await service.post(`${USER_PREFIX}/changeEmail`, data)
  return response.message
}

// ==================== 用户统计和活动 API ====================

/**
 * 获取用户统计数据
 */
export const getUserStats = async (): Promise<UserStats> => {
  // 模拟数据，实际应该从后端获取
  return {
    projectCount: 138,
    commitCount: 2300,
    taskCompletionRate: 95,
    medalCount: 12,
  }
}

/**
 * 获取用户活动记录
 */
export const getUserActivities = async (): Promise<UserActivity[]> => {
  // 模拟数据，实际应该从后端获取
  return [
    {
      id: '1',
      title: '完成项目里程碑',
      content: '成功完成第三季度主要项目开发任务，获得团队一致好评',
      timestamp: '2024-01-10',
      type: 'primary',
    },
    {
      id: '2',
      title: '代码审核完成',
      content: '完成核心模块代码审核，提出多项改进建议并获采纳',
      timestamp: '2024-01-11',
      type: 'success',
    },
    {
      id: '3',
      title: '技术分享会',
      content: '主持团队技术分享会，分享前端性能优化经验',
      timestamp: '2024-01-12',
      type: 'warning',
    },
    {
      id: '4',
      title: '新功能上线',
      content: '成功上线用户反馈的新特性，显著提升用户体验',
      timestamp: '2024-01-13',
      type: 'danger',
    },
  ]
}

// ==================== 用户技能管理 API ====================

/**
 * 获取用户技能标签
 */
export const getUserSkills = async (): Promise<UserSkill[]> => {
  // 模拟数据，实际应该从后端获取
  return [
    { id: '1', name: 'GoLang', type: 'success' },
    { id: '2', name: 'JavaScript', type: 'warning' },
    { id: '3', name: 'Vue', type: 'danger' },
    { id: '4', name: 'React', type: 'info' },
    { id: '5', name: 'TypeScript', type: 'success' },
  ]
}

/**
 * 添加技能标签
 */
export const addSkill = async (skill: AddSkillRequest): Promise<UserSkill> => {
  // 模拟数据，实际应该调用后端API
  const newSkill: UserSkill = {
    id: Date.now().toString(),
    ...skill,
  }
  return newSkill
}

/**
 * 删除技能标签
 */
export const removeSkill = async (skillId: string): Promise<string> => {
  // 模拟数据，实际应该调用后端API
  return '技能删除成功'
}
