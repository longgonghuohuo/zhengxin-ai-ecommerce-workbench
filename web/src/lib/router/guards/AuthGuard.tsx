import { Navigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/store/auth.store'
import { ReactNode, useEffect, useState } from 'react'

interface AuthGuardProps {
  children: ReactNode
}

export function AuthGuard({ children }: AuthGuardProps) {
  const location = useLocation()
  const { isAuthenticated, token, getUserInfo, clearAuth, isTokenValid } = useAuthStore()
  const [isInitialized, setIsInitialized] = useState(false)
  const [authCheckFailed, setAuthCheckFailed] = useState(false)

  useEffect(() => {
    const initAuth = async () => {
      // 首先进行快速的本地检查
      if (!isTokenValid()) {
        console.log('本地 token 检查失败，需要进行服务器验证')

        // 如果本地检查失败，尝试服务器验证
        try {
          const success = await getUserInfo()

          if (success) {
            setAuthCheckFailed(false)
          } else {
            clearAuth()
            setAuthCheckFailed(true)
          }
        } catch (error) {
          console.error('服务器验证过程中发生错误:', error)
          clearAuth()
          setAuthCheckFailed(true)
        }
      } else {
        setAuthCheckFailed(false)
      }

      setIsInitialized(true)
    }

    // 添加一个小延迟，确保 zustand persist 有时间恢复状态
    const timer = setTimeout(initAuth, 100)
    return () => clearTimeout(timer)
  }, [isAuthenticated, token, getUserInfo, clearAuth, isTokenValid, location.pathname])

  // 等待初始化完成
  if (!isInitialized) {
    return (
      <div className="flex items-center justify-center h-screen">
        <div className="text-center">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
          <p>正在验证身份...</p>
        </div>
      </div>
    )
  }

  // 如果认证检查失败或用户未认证，重定向到登录页
  if (authCheckFailed || !isAuthenticated) {
    console.log('重定向到登录页:', {
      authCheckFailed,
      isAuthenticated,
      currentPath: location.pathname,
    })
    // 保存当前路径，登录后可以跳转回来
    return <Navigate to="/login" state={{ from: location }} replace />
  }

  return <>{children}</>
}
