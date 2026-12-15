import { Navigate, createBrowserRouter, RouterProvider } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Toaster } from 'sonner'
import { useEffect, useMemo, useState } from 'react'

import { LoginPage } from '@/features/auth/pages/LoginPage'
import { BlankLayout } from '@/components/layout/blank-layout'
import { MainLayout } from '@/components/layout/MainLayout'
import { AuthGuard } from '@/lib/router/guards/AuthGuard'
import { ErrorBoundary } from '@/components/common/ErrorBoundary'
import { useRouterStore, getDefaultHomePath } from '@/store/router.store'
import { useAuthStore } from '@/store/auth.store'
import { autoLoadPlugins } from '@/plugins/core'
import { useSSEStore } from '@/plugins/sse/store/sse-store'
import { InitPage } from '@/features/init'
import { initApi } from '@/features/init/api'
import LandingPage from '@/features/landing-page/Landing'
import { InviteRegisterPage } from '@/plugins/organizational/pages/invite-register-page'
import { ProfilePage } from '@/features/profile/pages/ProfilePage'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { AlertTriangle } from 'lucide-react'

interface RequestLikeError {
  response?: { status?: number }
  code?: string
}

// 创建 QueryClient 实例
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
      refetchOnMount: false, // 关闭组件挂载时的自动重新获取
      refetchOnReconnect: false, // 关闭网络重连时的自动重新获取
      staleTime: 0, // 不缓存，立即过期
      gcTime: 5 * 60 * 1000, // 5分钟后清理垃圾缓存
    },
    mutations: {
      retry: 1,
    },
  },
})

function App() {
  const { routes, blankRoutes, menus, isLoaded, setDynamicRoutes } = useRouterStore()
  const { isAuthenticated } = useAuthStore()
  const { init: initSSE, disconnect: disconnectSSE } = useSSEStore()
  const [needInit, setNeedInit] = useState(false)
  const [initChecked, setInitChecked] = useState(false)
  const [serverError, setServerError] = useState(false)

  // 检查当前是否在初始化页面或登录页面
  const isOnInitPage = window.location.pathname === '/init'
  const isOnLoginPage = window.location.pathname === '/login'

  // 当用户已认证且路由未加载时，加载动态路由
  useEffect(() => {
    // 只有在不需要初始化且不在登录页面的情况下才加载动态路由
    if (isAuthenticated && !isLoaded && initChecked && !needInit && !isOnLoginPage) {
      setDynamicRoutes().catch(console.error)
    }
  }, [isAuthenticated, isLoaded, setDynamicRoutes, initChecked, needInit, isOnLoginPage])

  // 自动加载插件
  useEffect(() => {
    // 添加错误处理和检查
    if (typeof autoLoadPlugins === 'function') {
      autoLoadPlugins().catch((error) => {
        console.error('Failed to auto-load plugins:', error)
      })
    } else {
      console.warn('autoLoadPlugins is not available')
    }
  }, [])

  // 初始化SSE连接 (仅在用户已认证且不在公开页面时)
  useEffect(() => {
    if (
      isAuthenticated &&
      initChecked &&
      !needInit &&
      !serverError &&
      !isOnLoginPage &&
      !isOnInitPage
    ) {
      initSSE()
      return
    }

    disconnectSSE()
  }, [
    disconnectSSE,
    initChecked,
    initSSE,
    isAuthenticated,
    isOnInitPage,
    isOnLoginPage,
    needInit,
    serverError,
  ])

  useEffect(() => {
    const checkDBStatus = async () => {
      try {
        const response = await initApi.checkDB()
        setNeedInit(response.needInit)
        setServerError(false)
      } catch (error: unknown) {
        console.error('检查数据库状态失败:', error)
        const requestError = typeof error === 'object' && error !== null ? (error as RequestLikeError) : {}

        // 检查是否是服务器错误（500等）
        const status = requestError.response?.status
        if ((status !== undefined && status >= 500) || requestError.code === 'NETWORK_ERROR' || !requestError.response) {
          // 服务器连接失败时，不直接显示错误页面，而是设置标志位
          // 让用户可以看到登录页面，在尝试登录时再提醒连接问题
          setServerError(true)
          setNeedInit(false)
        } else {
          // 其他错误情况下才设置需要初始化
          setNeedInit(true)
          setServerError(false)
        }
      } finally {
        setInitChecked(true)
      }
    }

    checkDBStatus()
  }, [])

  // 创建路由配置
  const router = useMemo(() => {
    const staticRoutes = [
      {
        path: '/landing',
        element: <LandingPage />,
      },
      {
        path: '/login',
        element: <LoginPage />,
      },
      {
        path: '/init',
        element: <InitPage />,
      },

      {
        // 免登录的团队邀请注册页(凭邀请码注册并加入团队)
        path: '/invite',
        element: <InviteRegisterPage />,
      },
      // 插件的「免登录公开页」在此追加：它们不走 AuthGuard，也不进侧边栏菜单。
    ]

    // 如果需要初始化，重定向到初始化页面
    if (initChecked && needInit && !serverError) {
      return createBrowserRouter([
        ...staticRoutes,
        {
          path: '*',
          element: <Navigate to="/init" replace />,
        },
      ])
    }

    // 如果已加载动态路由，则创建包含动态路由的配置
    if (isLoaded) {
      const systemDefaultPath = getDefaultHomePath(menus) || '/dashboard'

      return createBrowserRouter([
        ...staticRoutes,
        {
          path: '/',
          element: (
            <AuthGuard>
              <BlankLayout />
            </AuthGuard>
          ),
          children: [...blankRoutes],
        },
        {
          path: '/',
          element: (
            <AuthGuard>
              <MainLayout />
            </AuthGuard>
          ),
          children: [
            {
              index: true,
              element: <Navigate to={systemDefaultPath} replace />,
            },
            // Personal profile is reachable from the always-visible user menu, so it must not
            // depend on the role-specific menu payload used to build navigation routes.
            {
              path: 'person',
              element: <ProfilePage />,
            },
            ...routes,
          ],
        },
        {
          path: '*',
          element: (
            <AuthGuard>
              <div className="flex items-center justify-center h-screen">
                <div className="text-center">
                  <h2 className="text-xl font-semibold mb-2">页面未找到</h2>
                  <p className="text-muted-foreground mb-4">请检查URL是否正确</p>
                  <button
                    onClick={() => (window.location.href = systemDefaultPath)}
                    className="px-4 py-2 bg-primary text-primary-foreground rounded-md"
                  >
                    返回首页
                  </button>
                </div>
              </div>
            </AuthGuard>
          ),
        },
      ])
    }

    // 如果用户已认证但路由未加载，显示加载状态
    if (isAuthenticated && !isLoaded) {
      // 如果需要初始化，不显示加载状态，而是重定向到登录页面
      if (initChecked && needInit) {
        return createBrowserRouter([
          ...staticRoutes,
          {
            path: '*',
            element: <Navigate to="/init" replace />,
          },
        ])
      }

      return createBrowserRouter([
        ...staticRoutes,
        {
          path: '/',
          element: (
            <AuthGuard>
              <div className="flex items-center justify-center h-screen">
                <div className="text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
                  <p>正在加载菜单...</p>
                </div>
              </div>
            </AuthGuard>
          ),
        },
        {
          path: '*',
          element: (
            <AuthGuard>
              <div className="flex items-center justify-center h-screen">
                <div className="text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
                  <p>正在加载菜单...</p>
                </div>
              </div>
            </AuthGuard>
          ),
        },
      ])
    }

    // 如果未认证，显示基本路由（登录页等）
    return createBrowserRouter([
      ...staticRoutes,
      {
        path: '*',
        element: <Navigate to="/login" replace />,
      },
    ])
  }, [isLoaded, routes, blankRoutes, menus, initChecked, needInit, serverError, isAuthenticated])

  // 如果还在检查初始化状态，显示加载界面
  if (!initChecked) {
    return (
      <ErrorBoundary>
        <div className="flex items-center justify-center h-screen">
          <div className="text-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
            <p>正在检查系统状态...</p>
          </div>
        </div>
      </ErrorBoundary>
    )
  }

  const handleGoToInit = () => {
    window.location.href = '/init'
  }

  return (
    <ErrorBoundary>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
        <Toaster position="bottom-right" expand={false} duration={4000} />
        {/* <GlobalLoading /> */}

        {/* 初始化提醒弹窗 */}
        <Dialog open={needInit && !serverError && !isOnInitPage} onOpenChange={() => {}}>
          <DialogContent className="sm:max-w-md">
            <DialogHeader>
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-full bg-yellow-100 dark:bg-yellow-900">
                  <AlertTriangle className="h-5 w-5 text-yellow-600 dark:text-yellow-400" />
                </div>
                <div>
                  <DialogTitle>系统需要初始化</DialogTitle>
                </div>
              </div>
            </DialogHeader>
            <DialogDescription className="text-base">
              检测到系统尚未初始化，请先完成数据库配置和系统初始化设置。
            </DialogDescription>
            <div className="flex justify-end gap-3 mt-6">
              <Button onClick={handleGoToInit} className="w-full">
                前往初始化
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </QueryClientProvider>
    </ErrorBoundary>
  )
}

export default App
