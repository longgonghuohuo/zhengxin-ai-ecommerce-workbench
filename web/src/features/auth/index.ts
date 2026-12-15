/**
 * 认证模块导出
 */

// API导出
export * from './api'

// 类型导出
export type * from './types'

// Hooks导出
export * from './hooks/useAuthority'

// 组件导出
export { LoginForm } from './components/LoginForm'
export { UserDropdown, UserAvatar } from './components/UserDropdown'
export { PermissionGuard, usePermission } from './components/PermissionGuard'
export { LoginRedirect } from './components/LoginRedirect'

// 页面导出
export { LoginPage } from './pages/LoginPage'

// 常用导出（向后兼容）
export { authApi } from './api'
