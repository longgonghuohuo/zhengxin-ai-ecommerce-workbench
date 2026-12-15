import axios, {
  AxiosInstance,
  AxiosRequestConfig,
  InternalAxiosRequestConfig,
  AxiosResponse,
} from 'axios'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { useLoadingStore } from '@/store/loading.store'
import { handleAuthRedirect, isStandaloneNoLoginBuild } from '@/lib/auth-utils'
import { TEAM_BALANCE_ERROR_MESSAGE, getErrorMessage, toApiBusinessError } from '@/lib/http-error'
import { ApiResponse } from '@/types'

// 扩展 AxiosRequestConfig 以添加自定义配置
interface CustomAxiosRequestConfig extends AxiosRequestConfig {
  donNotShowLoading?: boolean // 单个请求可关闭 loading
  donNotShowError?: boolean // 单个请求可关闭错误提示
}

// --- 全局状态管理 (这部分逻辑非常完善，予以保留) ---
let activeAxios = 0
let timer: NodeJS.Timeout | null = null
let forceCloseTimer: NodeJS.Timeout | null = null
let errorBoxVisible = false // 用于防止错误弹窗刷屏

// 显示 Loading
const showLoading = () => {
  activeAxios++
  if (timer) clearTimeout(timer)
  if (forceCloseTimer) clearTimeout(forceCloseTimer)

  timer = setTimeout(() => {
    if (activeAxios > 0) {
      const loadingStore = useLoadingStore.getState()
      if (!loadingStore.isLoading) {
        loadingStore.startLoading()
        // 设置30秒超时，强制关闭 loading
        forceCloseTimer = setTimeout(() => {
          console.warn('Loading 强制关闭：超时30秒')
          resetLoading()
        }, 30000)
      }
    }
  }, 400) // 400ms延迟，防止短请求闪烁
}

// 关闭 Loading
const closeLoading = () => {
  activeAxios--
  if (activeAxios <= 0) {
    activeAxios = 0
    if (timer) clearTimeout(timer)
    if (forceCloseTimer) clearTimeout(forceCloseTimer)
    timer = null
    forceCloseTimer = null
    const loadingStore = useLoadingStore.getState()
    if (loadingStore.isLoading) {
      loadingStore.stopLoading()
    }
  }
}

// 全局重置 Loading 状态的函数，用于异常情况
const resetLoading = () => {
  activeAxios = 0
  if (timer) clearTimeout(timer)
  if (forceCloseTimer) clearTimeout(forceCloseTimer)
  timer = null
  forceCloseTimer = null
  const loadingStore = useLoadingStore.getState()
  if (loadingStore.isLoading) {
    try {
      loadingStore.stopLoading()
    } catch (e) {
      console.warn('关闭 loading 时出错:', e)
    }
  }
}

// --- 创建 axios 实例 ---
const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_BASE_API || '/api',
  timeout: 99999,
  withCredentials: true, // 携带 cookie
})

// --- 请求拦截器 (Request Interceptor) ---
service.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const customConfig = config as CustomAxiosRequestConfig

    if (!customConfig.donNotShowLoading) {
      showLoading()
    }

    const authStore = useAuthStore.getState()
    config.headers['Content-Type'] = 'application/json'
    config.headers['x-token'] = authStore.token || ''
    config.headers['x-user-id'] = authStore.user?.ID || ''

    if (config.data instanceof FormData) {
      delete config.headers['Content-Type']
    }

    return config
  },
  (error) => {
    const customConfig = error.config as CustomAxiosRequestConfig
    if (!customConfig?.donNotShowLoading) {
      closeLoading()
    }
    toast.error(error.message || '请求发生错误')
    return Promise.reject(error)
  }
)

// --- 响应拦截器 (Response Interceptor) ---
service.interceptors.response.use(
  // [重构核心] 对成功响应的处理
  (response: AxiosResponse<ApiResponse>) => {
    const customConfig = response.config as CustomAxiosRequestConfig

    if (!customConfig?.donNotShowLoading) {
      closeLoading()
    }

    if (response.headers['new-token']) {
      const authStore = useAuthStore.getState()
      authStore.setAuth(authStore.user!, response.headers['new-token'])
    }

    // 如果响应体不是我们约定的 { code, data, msg } 结构 (例如下载文件流)，则直接返回整个响应
    if (typeof response.data.code === 'undefined') {
      return response
    }

    // [优化] 业务成功 (code === 0)，直接返回核心数据 data
    if (response.data.code === 0) {
      return response.data.data
    } else {
      // [优化] 业务失败 (code !== 0)，视为错误，弹出提示并拒绝 Promise
      const businessError = toApiBusinessError(response.data, '操作失败')
      if (!customConfig?.donNotShowError) {
        toast.error(businessError.message)
      }
      return Promise.reject(businessError)
    }
  },
  // [重构核心] 对失败响应的处理 (您的原有逻辑已经非常优秀，予以保留和整理)
  (error) => {
    const customConfig = error.config as CustomAxiosRequestConfig

    if (!customConfig?.donNotShowLoading) {
      closeLoading()
    }

    // 处理网络错误等没有 response 的情况
    if (!error.response) {
      resetLoading() // 网络错误时，强制重置 loading
      errorBoxVisible = true
      toast.error('网络错误', {
        description: `请求无法送达服务器，请检查您的网络连接。`,
        action: {
          label: '我知道了',
          onClick: () => {
            errorBoxVisible = false
          },
        },
        onDismiss: () => {
          errorBoxVisible = false
        },
        onAutoClose: () => {
          errorBoxVisible = false
        },
      })
      return Promise.reject(error)
    }

    const status = error.response.status
    if (status === 402) {
      error.message = TEAM_BALANCE_ERROR_MESSAGE
    }

    if (errorBoxVisible) {
      return Promise.reject(error)
    }

    // 如果 API 单独配置了不显示错误，则直接拒绝
    if (customConfig?.donNotShowError) {
      return Promise.reject(error)
    }

    // 根据 HTTP 状态码进行通用错误处理
    errorBoxVisible = true // 显示一个错误后，在关闭前不再显示新的
    const clearErrorVisibility = () => {
      errorBoxVisible = false
    }

    switch (status) {
      case 402:
        toast.error('团队积分余额不足', {
          description: '请联系团队负责人充值后再试。',
          action: { label: '我知道了', onClick: clearErrorVisibility },
          onDismiss: clearErrorVisibility,
          onAutoClose: clearErrorVisibility,
        })
        break

      case 401:
        if (isStandaloneNoLoginBuild()) {
          toast.error('测试服务身份已失效', {
            description: '请刷新页面重试；若仍未恢复，请联系测试环境维护者。',
            action: {
              label: '刷新',
              onClick: () => {
                window.location.reload()
                clearErrorVisibility()
              },
            },
            onDismiss: clearErrorVisibility,
            onAutoClose: clearErrorVisibility,
          })
          break
        }
        toast.error('身份验证失败', {
          description: `登录状态已过期或无效，请重新登录。错误码: 401`,
          action: {
            label: '重新登录',
            onClick: () => {
              const authStore = useAuthStore.getState()
              authStore.clearAuth()
              handleAuthRedirect('401 认证失败', window.location.pathname)
              clearErrorVisibility()
            },
          },
          onDismiss: clearErrorVisibility,
          onAutoClose: () => {
            handleAuthRedirect('401 认证失败 (自动)', window.location.pathname)
            clearErrorVisibility()
          },
        })
        break

      case 404:
        toast.error('接口未找到', {
          description: `请求的资源不存在。错误码: 404`,
          action: { label: '我知道了', onClick: clearErrorVisibility },
          onDismiss: clearErrorVisibility,
          onAutoClose: clearErrorVisibility,
        })
        break

      case 500:
        toast.error('服务器内部错误', {
          description: `服务器处理请求时发生内部错误。请联系技术支持。错误码: 500`,
          action: { label: '我知道了', onClick: clearErrorVisibility },
          onDismiss: clearErrorVisibility,
          onAutoClose: clearErrorVisibility,
        })
        break

      default:
        toast.error(`请求失败 (${status})`, {
          description: getErrorMessage(error, '未知错误'),
          action: { label: '我知道了', onClick: clearErrorVisibility },
          onDismiss: clearErrorVisibility,
          onAutoClose: clearErrorVisibility,
        })
    }

    return Promise.reject(error)
  }
)

export { resetLoading } // 导出重置函数，以备不时之需
export default service
export type { CustomAxiosRequestConfig }
