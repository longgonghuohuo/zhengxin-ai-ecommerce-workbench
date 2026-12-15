import { Navigate, useLocation } from 'react-router-dom'
import { usePermission } from '@/features/auth'
import type { RouteGuardConfig } from '../types'

interface PermissionGuardProps {
  children: React.ReactNode
  config?: RouteGuardConfig
}

/**
 * 权限路由守卫
 * 根据用户权限控制路由访问
 */
export function PermissionGuard({ children, config = {} }: PermissionGuardProps) {
  const location = useLocation()
  const { user, checkPermission, checkAuthority } = usePermission()

  const { requiresAuth = true, permissions = [], roles = [], redirectTo = '/login', guard } = config

  // 检查是否需要认证
  if (requiresAuth && !user) {
    return <Navigate to={redirectTo} state={{ from: location }} replace />
  }

  // 检查权限
  if (permissions.length > 0) {
    const hasPermission = permissions.some((permission) => checkPermission(permission))

    if (!hasPermission) {
      return <Navigate to="/403" state={{ from: location }} replace />
    }
  }

  // 检查角色权限
  if (roles.length > 0 && user) {
    const userRoles = [
      user.authority?.authorityName,
      ...(user.authorities?.map((auth) => auth.authorityName) || []),
    ].filter(Boolean)

    const hasRole = roles.some((role) => userRoles.includes(role))

    if (!hasRole) {
      return <Navigate to="/403" state={{ from: location }} replace />
    }
  }

  // 自定义守卫检查
  if (guard) {
    const currentRoute = {
      path: location.pathname,
      meta: {
        requiresAuth,
        permission: permissions,
        roles,
      },
    }

    try {
      const guardResult = guard(currentRoute)

      // 如果是 Promise，需要处理异步结果
      if (guardResult instanceof Promise) {
        // 这里可以使用 Suspense 或者状态管理来处理异步守卫
        // 为简化实现，这里直接返回 children
        console.warn('异步守卫暂不支持，请使用同步守卫函数')
      } else if (!guardResult) {
        return <Navigate to="/403" state={{ from: location }} replace />
      }
    } catch (error) {
      console.error('路由守卫执行失败:', error)
      return <Navigate to="/500" state={{ from: location }} replace />
    }
  }

  return <>{children}</>
}

/**
 * 创建权限守卫的高阶组件
 */
export function withPermissionGuard(Component: React.ComponentType, config?: RouteGuardConfig) {
  return function PermissionGuardedComponent(props: any) {
    return (
      <PermissionGuard config={config}>
        <Component {...props} />
      </PermissionGuard>
    )
  }
}

/**
 * 权限守卫 Hook
 * 在组件内部使用，进行权限检查
 */
export function useRouteGuard(config?: RouteGuardConfig) {
  const location = useLocation()
  const { user, checkPermission } = usePermission()

  const checkAccess = () => {
    if (!config) return true

    const { requiresAuth = true, permissions = [], roles = [], guard } = config

    // 检查认证
    if (requiresAuth && !user) {
      return false
    }

    // 检查权限
    if (permissions.length > 0) {
      const hasPermission = permissions.some((permission) => checkPermission(permission))
      if (!hasPermission) return false
    }

    // 检查角色
    if (roles.length > 0 && user) {
      const userRoles = [
        user.authority?.authorityName,
        ...(user.authorities?.map((auth) => auth.authorityName) || []),
      ].filter(Boolean)

      const hasRole = roles.some((role) => userRoles.includes(role))
      if (!hasRole) return false
    }

    // 自定义守卫
    if (guard) {
      const currentRoute = {
        path: location.pathname,
        meta: {
          requiresAuth,
          permission: permissions,
          roles,
        },
      }

      try {
        return guard(currentRoute)
      } catch (error) {
        console.error('路由守卫执行失败:', error)
        return false
      }
    }

    return true
  }

  return {
    hasAccess: checkAccess(),
    user,
    checkPermission,
  }
}
