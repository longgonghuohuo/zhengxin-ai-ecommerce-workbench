// 用户相关类型
export type {
  UserInfo,
  UserProfile,
  Authority,
  UpdateUserRequest,
  ChangePasswordRequest,
  ResetPasswordRequest,
  UserListRequest,
  UserListResponse,
} from './user'

// 认证相关类型
export type {
  LoginRequest,
  LoginResponse,
  CaptchaResponse,
  AuthState,
  PermissionGuardProps,
  AuthorityListRequest,
  CreateAuthorityRequest,
  UpdateAuthorityRequest,
  UserDropdownProps,
  UserMenuItem,
} from './auth'

// 向后兼容的类型别名
export type { Authority as NuwaAuthority } from './user'
