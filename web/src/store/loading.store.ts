import { create } from 'zustand'

interface LoadingState {
  activeRequests: number
  isLoading: boolean
  loadingTimer: NodeJS.Timeout | null

  // Actions
  startLoading: () => void
  stopLoading: () => void
  resetLoading: () => void
}

export const useLoadingStore = create<LoadingState>((set, get) => ({
  activeRequests: 0,
  isLoading: false,
  loadingTimer: null,

  startLoading: () => {
    const state = get()
    const newCount = state.activeRequests + 1

    // 清除现有的定时器
    if (state.loadingTimer) {
      clearTimeout(state.loadingTimer)
    }

    // 设置新的定时器，延迟400ms显示loading（与Vue版本保持一致）
    const timer = setTimeout(() => {
      if (get().activeRequests > 0) {
        set({ isLoading: true })
      }
    }, 400)

    set({
      activeRequests: newCount,
      loadingTimer: timer,
    })
  },

  stopLoading: () => {
    const state = get()
    const newCount = Math.max(0, state.activeRequests - 1)

    set({ activeRequests: newCount })

    // 如果没有活跃的请求了，清除loading状态
    if (newCount === 0) {
      if (state.loadingTimer) {
        clearTimeout(state.loadingTimer)
      }
      set({
        isLoading: false,
        loadingTimer: null,
      })
    }
  },

  resetLoading: () => {
    const state = get()
    if (state.loadingTimer) {
      clearTimeout(state.loadingTimer)
    }
    set({
      activeRequests: 0,
      isLoading: false,
      loadingTimer: null,
    })
  },
}))
