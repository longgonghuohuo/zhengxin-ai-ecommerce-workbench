import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { UserInfo, LoginRequest, AuthState } from '@/features/auth/types'
import { authApi } from '@/features/auth/api'
import { toast } from 'sonner'
import { isTokenLikelyExpired } from '@/lib/auth-utils'
import { isAxiosError } from 'axios'
import { ApiBusinessError, getErrorMessage } from '@/lib/http-error'

export const getLoginErrorMessage = (error: unknown): string => {
  if (error instanceof ApiBusinessError) {
    return error.message
  }

  if (isAxiosError(error)) {
    const status = error.response?.status
    if (status === 401) return '用户名或密码错误'
    if (status === 403) return '账户被禁用或权限不足'
    if (status === undefined) return '无法连接到后端服务，请检查服务器是否正常运行'
    if (status >= 500) return '服务暂时不可用，请稍后重试'
  }

  return getErrorMessage(error, '登录失败')
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      loading: false,

      setAuth: (user: UserInfo, token: string) => {
        // 将 token 保存到 localStorage（axios 拦截器会自动使用）
        localStorage.setItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token', token)

        // 同时将 token 保存到 Cookie 中（用于 SSE 连接等无法自定义 Header 的场景）
        document.cookie = `x-token=${encodeURIComponent(token)}; path=/; SameSite=Lax`

        set({
          user,
          token,
          isAuthenticated: true,
        })
      },

      clearAuth: () => {
        // 清除 token
        localStorage.removeItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token')

        // 清除 Cookie 中的 token
        document.cookie = 'x-token=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT'

        // 清除所有认证相关的状态
        set({
          user: null,
          token: null,
          isAuthenticated: false,
          loading: false,
        })

        console.log('认证状态已清除')
      },

      updateUser: (userData: Partial<UserInfo>) =>
        set((state: AuthState) => ({
          user: state.user ? { ...state.user, ...userData } : null,
        })),

      setLoading: (loading: boolean) => set({ loading }),

      // 检查 token 是否有效（不发送网络请求）
      isTokenValid: () => {
        const state = get()
        const storedToken = localStorage.getItem(
          import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token'
        )

        // 如果没有 token 或认证状态不一致，返回 false
        if (!storedToken || !state.token || !state.isAuthenticated) {
          return false
        }

        // 检查 token 是否可能过期
        if (isTokenLikelyExpired(storedToken)) {
          console.log('Token 可能已过期，需要验证')
          return false
        }

        return true
      },

      login: async (credentials: LoginRequest) => {
        set({ loading: true })
        try {
          const response = await authApi.login(credentials)

          // 设置认证信息
          const { user, token } = response
          get().setAuth(user, token)

          // 检查系统是否需要初始化，只有在不需要初始化的情况下才加载动态路由
          try {
            const { initApi } = await import('@/features/init/api')
            const initResponse = await initApi.checkDB()

            // 只有在不需要初始化的情况下才加载动态路由
            if (!initResponse.needInit) {
              const { useRouterStore } = await import('@/store/router.store')
              await useRouterStore.getState().setDynamicRoutes()
            }
          } catch (error) {
            console.error('检查初始化状态或加载路由失败:', error)
            // 如果检查初始化状态失败，仍然尝试加载路由（向后兼容）
            try {
              const { useRouterStore } = await import('@/store/router.store')
              await useRouterStore.getState().setDynamicRoutes()
            } catch (routeError) {
              console.error('加载路由失败:', routeError)
            }
          }

          // 登录成功
          toast.success('登录成功')
          return true
        } catch (error: unknown) {
          toast.error(getLoginErrorMessage(error))
          return false
        } finally {
          set({ loading: false })
        }
      },

      logout: async () => {
        set({ loading: true })
        try {
          // 调用登出接口，将 JWT 加入黑名单
          await authApi.logout()

          // 清除本地认证信息
          get().clearAuth()

          // 清除 sessionStorage
          sessionStorage.clear()

          // 跳转到登录页
          window.location.href = '/login'
        } catch (error: unknown) {
          toast.error(getErrorMessage(error, '登出失败'))
        } finally {
          set({ loading: false })
        }
      },

      getUserInfo: async () => {
        set({ loading: true })
        try {
          // 检查是否有 token
          const token = localStorage.getItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token')

          if (!token) {
            console.log('getUserInfo: 没有找到 token')
            get().clearAuth()
            return false
          }

          const userInfo = await authApi.getUserInfo()

          set({
            user: userInfo,
            token: token,
            isAuthenticated: true,
          })
          return true
        } catch (error: unknown) {

          // 如果是 401 错误，说明 token 已过期或无效
          if (isAxiosError(error) && error.response?.status === 401) {
            console.log('getUserInfo: Token 已过期或无效 (401)')
          }

          // 获取用户信息失败，清除认证状态
          get().clearAuth()
          return false
        } finally {
          set({ loading: false })
        }
      },
    }),
    {
      name: 'nuwa-auth-storage',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
)
