// ================= 用户档案基础类型 =================

export interface Authority {
  authorityId: number
  authorityName: string
}

export interface UserProfile {
  ID: number
  userName: string
  nickName: string
  headerImg: string
  phone?: string
  email?: string
  createdAt: string
  updatedAt: string
  authority?: Authority
  authorities?: Authority[]
}

export interface UserStats {
  projectCount: number
  commitCount: number
  taskCompletionRate: number
  medalCount: number
}

export interface UserActivity {
  id: string
  title: string
  content: string
  timestamp: string
  type: 'primary' | 'success' | 'warning' | 'danger' | 'info'
}

export interface UserSkill {
  id: string
  name: string
  type: 'success' | 'warning' | 'danger' | 'info'
}

// ================= 用户档案请求/响应类型 =================

export interface ChangePasswordRequest {
  password: string
  newPassword: string
}

export interface UpdateProfileRequest {
  nickName?: string
  headerImg?: string
  phone?: string
  email?: string
}

export interface VerificationCodeRequest {
  target: string
  type: 'phone' | 'email'
}

export interface ChangePhoneRequest {
  phone: string
  code: string
}

export interface ChangeEmailRequest {
  email: string
  code: string
}

export interface GetProfileResponse {
  userInfo: UserProfile
}

export interface UpdateProfileResponse {
  message: string
}

export interface ChangePasswordResponse {
  message: string
}

export interface AddSkillRequest {
  name: string
  type: 'success' | 'warning' | 'danger' | 'info'
}

// ================= 状态类型 =================

export interface ProfileState {
  profile: UserProfile | null
  stats: UserStats | null
  activities: UserActivity[]
  skills: UserSkill[]
  loading: boolean
  error: string | null
}
