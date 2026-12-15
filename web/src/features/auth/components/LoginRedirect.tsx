import { useEffect, useState } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/store/auth.store'
import { useRouterStore, useMenus, getDefaultHomePath } from '@/store/router.store'
import { initApi } from '@/features/init/api'
import { sanitizeInternalRedirect } from '../utils/redirect'

interface LoginRedirectProps {
  children: React.ReactNode
}

type RedirectLocationState = {
  from?: {
    pathname?: string
  }
}

/**
 * 登录重定向组件
 * 如果用户已登录，则重定向到目标页面；否则显示登录表单
 */
export function LoginRedirect({ children }: LoginRedirectProps) {
  const location = useLocation()
  const { isAuthenticated } = useAuthStore()
  const { isLoaded } = useRouterStore()
  const menus = useMenus()
  const [initStatus, setInitStatus] = useState<'checking' | 'needInit' | 'ready' | null>(null)

  // 检查是否是直接访问登录页面
  const isDirectLoginAccess = location.pathname === '/login' && !location.state?.from

  // 只有当用户已认证且不是直接访问登录页面时才检查初始化状态
  useEffect(() => {
    if (!isAuthenticated || isDirectLoginAccess) {
      setInitStatus(null)
      return
    }

    if (initStatus !== null) return // 避免重复检查

    const checkInitStatus = async () => {
      setInitStatus('checking')
      try {
        const response = await initApi.checkDB()
        setInitStatus(response.needInit ? 'needInit' : 'ready')
      } catch (error) {
        console.error('检查初始化状态失败:', error)
        setInitStatus('ready') // 检查失败时假设不需要初始化
      }
    }

    checkInitStatus()
  }, [isAuthenticated, initStatus, isDirectLoginAccess])

  // 如果是直接访问登录页面，总是显示登录表单（即使用户已认证）
  if (isDirectLoginAccess) {
    return <>{children}</>
  }

  // 用户未登录，显示登录表单
  if (!isAuthenticated) {
    return <>{children}</>
  }

  // 用户已认证，需要初始化
  if (initStatus === 'needInit') {
    return <Navigate to="/init" replace />
  }

  // 用户已认证，不需要初始化，路由已加载，重定向到目标页面
  if (initStatus === 'ready' && isLoaded) {
    const systemDefaultPath = getDefaultHomePath(menus) || '/dashboard'
    const requestedPath = (location.state as RedirectLocationState | null)?.from?.pathname
    const from = sanitizeInternalRedirect(requestedPath) || systemDefaultPath
    return <Navigate to={from} replace />
  }

  // 用户已认证，但还在检查初始化状态或等待路由加载
  return (
    <div className="flex min-h-svh w-full items-center justify-center p-6 md:p-10">
      <div className="text-center">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
        <p>{initStatus === 'checking' ? '正在检查系统状态...' : '正在等待菜单加载...'}</p>
      </div>
    </div>
  )
}
