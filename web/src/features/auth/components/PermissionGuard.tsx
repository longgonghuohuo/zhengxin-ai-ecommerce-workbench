import { useAuthStore } from '@/store/auth.store'
import type { PermissionGuardProps } from '../types'

/**
 * 权限验证组件
 * 根据用户权限控制子组件的显示
 */
export function PermissionGuard({
  children,
  permission,
  authority,
  fallback = null,
}: PermissionGuardProps) {
  const user = useAuthStore((state) => state.user)

  // 如果用户未登录，不显示
  if (!user) {
    return <>{fallback}</>
  }

  // 检查权限字符串
  const hasPermission = (requiredPermission: string | string[]): boolean => {
    if (!requiredPermission) return true

    // 获取用户所有权限
    const userPermissions = getUserPermissions(user)

    if (Array.isArray(requiredPermission)) {
      // 数组权限：需要满足其中任意一个
      return requiredPermission.some((perm) => userPermissions.includes(perm))
    } else {
      // 单个权限
      return userPermissions.includes(requiredPermission)
    }
  }

  // 检查权限ID
  const hasAuthority = (requiredAuthority: number | number[]): boolean => {
    if (!requiredAuthority) return true

    const userAuthorityIds = getUserAuthorityIds(user)

    if (Array.isArray(requiredAuthority)) {
      // 数组权限ID：需要满足其中任意一个
      return requiredAuthority.some((authId) => userAuthorityIds.includes(authId))
    } else {
      // 单个权限ID
      return userAuthorityIds.includes(requiredAuthority)
    }
  }

  // 权限验证
  let hasAccess = true

  if (permission) {
    hasAccess = hasAccess && hasPermission(permission)
  }

  if (authority) {
    hasAccess = hasAccess && hasAuthority(authority)
  }

  return hasAccess ? <>{children}</> : <>{fallback}</>
}

/**
 * 获取用户所有权限字符串
 */
function getUserPermissions(user: any): string[] {
  const permissions: string[] = []

  // 从用户的权限组中提取权限
  if (user.authorities && Array.isArray(user.authorities)) {
    user.authorities.forEach((auth: any) => {
      if (auth.authorityName) {
        permissions.push(auth.authorityName)
      }

      // 如果有菜单权限，也加入
      if (auth.menus && Array.isArray(auth.menus)) {
        auth.menus.forEach((menu: any) => {
          if (menu.name) {
            permissions.push(menu.name)
          }
        })
      }
    })
  }

  // 从当前权限中提取
  if (user.authority?.authorityName) {
    permissions.push(user.authority.authorityName)
  }

  return [...new Set(permissions)] // 去重
}

/**
 * 获取用户所有权限ID
 */
function getUserAuthorityIds(user: any): number[] {
  const authorityIds: number[] = []

  // 当前权限ID
  if (user.authorityId) {
    authorityIds.push(user.authorityId)
  }

  // 所有权限ID
  if (user.authorities && Array.isArray(user.authorities)) {
    user.authorities.forEach((auth: any) => {
      if (auth.authorityId) {
        authorityIds.push(auth.authorityId)
      }
    })
  }

  return [...new Set(authorityIds)] // 去重
}

/**
 * 权限验证 Hook
 * 用于在组件中检查权限
 */
export function usePermission() {
  const user = useAuthStore((state) => state.user)

  const checkPermission = (permission: string | string[]): boolean => {
    if (!user) return false

    const userPermissions = getUserPermissions(user)

    if (Array.isArray(permission)) {
      return permission.some((perm) => userPermissions.includes(perm))
    } else {
      return userPermissions.includes(permission)
    }
  }

  const checkAuthority = (authority: number | number[]): boolean => {
    if (!user) return false

    const userAuthorityIds = getUserAuthorityIds(user)

    if (Array.isArray(authority)) {
      return authority.some((authId) => userAuthorityIds.includes(authId))
    } else {
      return userAuthorityIds.includes(authority)
    }
  }

  return {
    user,
    checkPermission,
    checkAuthority,
    isAdmin: user?.authorityId === 1, // 假设1是管理员权限ID
    permissions: user ? getUserPermissions(user) : [],
    authorityIds: user ? getUserAuthorityIds(user) : [],
  }
}
