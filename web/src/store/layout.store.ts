import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { LayoutState, Theme, LayoutConfig, NotificationItem } from '@/components/layout/types'

const defaultConfig: LayoutConfig = {
  showBreadcrumb: true,
  showPageTitle: true,
  showUserInfo: true,
  showNotifications: true,
  showThemeToggle: true,
  showFullscreen: true,
  sidebarDefaultCollapsed: false,
}

export const useLayoutStore = create<LayoutState>()(
  persist(
    (set, get) => ({
      sidebar: {
        collapsed: false,
        open: false,
      },
      theme: 'system',
      fullscreen: false,
      config: defaultConfig,
      notifications: [],

      toggleSidebar: () => {
        set((state) => ({
          sidebar: {
            ...state.sidebar,
            collapsed: !state.sidebar.collapsed,
          },
        }))
      },

      setSidebarCollapsed: (collapsed: boolean) => {
        set((state) => ({
          sidebar: {
            ...state.sidebar,
            collapsed,
          },
        }))
      },

      setMobileSidebarOpen: (open: boolean) => {
        set((state) => ({
          sidebar: {
            ...state.sidebar,
            open,
          },
        }))
      },

      toggleTheme: () => {
        const { theme } = get()
        const themes: Theme[] = ['light', 'dark', 'system']
        const currentIndex = themes.indexOf(theme)
        const nextTheme = themes[(currentIndex + 1) % themes.length]

        set({ theme: nextTheme })
        applyTheme(nextTheme)
      },

      setTheme: (theme: Theme) => {
        set({ theme })
        applyTheme(theme)
      },

      toggleFullscreen: () => {
        const { fullscreen } = get()

        if (!fullscreen) {
          // 进入全屏
          if (document.documentElement.requestFullscreen) {
            document.documentElement.requestFullscreen()
          }
        } else {
          // 退出全屏
          if (document.exitFullscreen) {
            document.exitFullscreen()
          }
        }

        set({ fullscreen: !fullscreen })
      },

      updateConfig: (newConfig: Partial<LayoutConfig>) => {
        set((state) => ({
          config: {
            ...state.config,
            ...newConfig,
          },
        }))
      },

      addNotification: (notification: Omit<NotificationItem, 'id'>) => {
        const id = Date.now().toString()
        const newNotification: NotificationItem = {
          ...notification,
          id,
        }

        set((state) => ({
          notifications: [newNotification, ...state.notifications],
        }))
      },

      markNotificationRead: (id: string) => {
        set((state) => ({
          notifications: state.notifications.map((notification) =>
            notification.id === id ? { ...notification, read: true } : notification
          ),
        }))
      },

      clearNotifications: () => {
        set({ notifications: [] })
      },
    }),
    {
      name: 'nuwa-layout-storage',
      partialize: (state) => ({
        sidebar: state.sidebar,
        theme: state.theme,
        config: state.config,
      }),
    }
  )
)

/**
 * 应用主题到文档
 */
function applyTheme(theme: Theme) {
  const root = document.documentElement

  // 移除现有主题类
  root.classList.remove('light', 'dark')

  if (theme === 'system') {
    // 系统主题：根据系统偏好设置
    const systemTheme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    root.classList.add(systemTheme)
  } else {
    // 手动设置的主题
    root.classList.add(theme)
  }
}

// 监听系统主题变化
if (typeof window !== 'undefined') {
  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')

  mediaQuery.addEventListener('change', () => {
    const { theme } = useLayoutStore.getState()
    if (theme === 'system') {
      applyTheme('system')
    }
  })

  // 监听全屏状态变化
  document.addEventListener('fullscreenchange', () => {
    const isFullscreen = !!document.fullscreenElement
    useLayoutStore.setState({ fullscreen: isFullscreen })
  })

  // 初始化主题
  const { theme } = useLayoutStore.getState()
  applyTheme(theme)
}

// 导出类型化的 hooks
export const useSidebar = () => useLayoutStore((state) => state.sidebar)
export const useTheme = () => useLayoutStore((state) => state.theme)
export const useLayoutConfig = () => useLayoutStore((state) => state.config)
export const useNotifications = () => useLayoutStore((state) => state.notifications)
export const useFullscreen = () => useLayoutStore((state) => state.fullscreen)
