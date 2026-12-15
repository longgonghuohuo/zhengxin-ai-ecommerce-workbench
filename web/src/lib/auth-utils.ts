/**
 * 认证相关的工具函数
 */

import { useAuthStore } from '@/store/auth.store'

export const isStandaloneNoLoginBuild = () => import.meta.env.VITE_STANDALONE_NO_LOGIN === 'true'

/**
 * 统一的认证重定向处理
 * @param reason 重定向原因
 * @param currentPath 当前路径
 */
export const handleAuthRedirect = (reason: string, currentPath?: string) => {
  console.log(`认证重定向: ${reason}`, { currentPath })

  // 清除认证状态
  const authStore = useAuthStore.getState()
  authStore.clearAuth()

  if (isStandaloneNoLoginBuild()) {
    window.dispatchEvent(new CustomEvent('nuwa:standalone-auth-failed', { detail: { reason } }))
    return
  }

  // 构建重定向 URL，保存当前路径以便登录后返回
  const redirectUrl =
    currentPath && currentPath !== '/login'
      ? `/login?redirect=${encodeURIComponent(currentPath)}`
      : '/login'

  // 使用 window.location.href 确保完全重新加载页面，清除所有状态
  window.location.href = redirectUrl
}

/**
 * 检查 token 是否可能过期（基于本地时间估算）
 * @param token JWT token
 * @returns 是否可能过期
 */
export const isTokenLikelyExpired = (token: string | null): boolean => {
  if (!token || typeof token !== 'string') return true

  try {
    // 验证 token 格式（JWT 应该是三段，用 . 分隔）
    const parts = token.split('.')
    if (parts.length !== 3 || !parts[1]) {
      console.warn('Token 格式不正确，应该是 JWT 格式')
      return true
    }

    // 简单的 JWT 解析（仅用于获取过期时间）
    const payload = JSON.parse(atob(parts[1]))
    const currentTime = Math.floor(Date.now() / 1000)

    // 如果 token 在 5 分钟内过期，认为可能已过期
    return payload.exp && payload.exp - currentTime < 300
  } catch (error) {
    // 如果无法解析 token，认为可能已过期
    console.warn('无法解析 token:', error)
    return true
  }
}

/**
 * 获取 token 的剩余有效时间（秒）
 * @param token JWT token
 * @returns 剩余秒数，如果无法解析则返回 0
 */
export const getTokenRemainingTime = (token: string | null): number => {
  if (!token || typeof token !== 'string') return 0

  try {
    // 验证 token 格式（JWT 应该是三段，用 . 分隔）
    const parts = token.split('.')
    if (parts.length !== 3 || !parts[1]) {
      console.warn('Token 格式不正确，应该是 JWT 格式')
      return 0
    }

    const payload = JSON.parse(atob(parts[1]))
    const currentTime = Math.floor(Date.now() / 1000)

    return Math.max(0, (payload.exp || 0) - currentTime)
  } catch (error) {
    console.warn('无法解析 token:', error)
    return 0
  }
}

/**
 * 检查当前认证状态是否有效
 * @returns 认证状态检查结果
 */
export const checkAuthStatus = () => {
  const authStore = useAuthStore.getState()
  const storedToken = localStorage.getItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token')

  return {
    hasStoredToken: !!storedToken,
    isAuthenticated: authStore.isAuthenticated,
    hasUser: !!authStore.user,
    tokenValid: authStore.isTokenValid?.() || false,
    tokenRemainingTime: getTokenRemainingTime(storedToken),
  }
}
