import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import {
  createSSEConnection,
  getSSEAuthToken,
  getSSEMessageList,
  markAsRead,
} from '../api/sse-message'
import type { SSEMessage, SSENotification } from '../types/sse-message'

let sseStoreInitialized = false
let visibilityChangeHandler: (() => void) | null = null

type SSEEventPayload = Record<string, unknown>
type SSETaskProgressState = {
  taskID: string
  progress?: number
  status?: string
  time: string
  timestamp: number
}
type SSEEventListener = (data: unknown) => void

export interface SSEState {
  // SSE连接状态
  isConnected: boolean
  isConnecting: boolean
  eventSource: EventSource | null
  connectionStatus: 'disconnected' | 'connecting' | 'connected' | 'error'
  lastHeartbeat: number | null
  reconnectAttempts: number
  maxReconnectAttempts: number
  reconnectDelay: number
  autoConnect: boolean

  // 消息相关状态
  unreadCount: number
  messages: SSEMessage[]
  notifications: SSENotification[]
  taskProgress: Map<string, SSETaskProgressState>
  systemStatus: Record<string, unknown>

  // 事件监听器
  eventListeners: Map<string, SSEEventListener[]>

  // Actions - 初始化
  init: () => void
  destroy: () => void

  // Actions - 连接管理
  connect: () => void
  disconnect: () => void
  reconnect: () => void
  resetReconnectAttempts: () => void
  setAutoConnect: (enabled: boolean) => void

  // Actions - 消息管理
  addNotification: (notification: SSENotification) => void
  markNotificationAsRead: (messageId: number) => void
  markAllNotificationsAsRead: () => void
  clearNotification: (notificationId: string) => void
  clearAllNotifications: () => void
  updateUnreadCount: (count: number) => void
  setMessages: (messages: SSEMessage[]) => void

  // Actions - 任务进度管理
  getTaskProgress: (taskID: string) => SSETaskProgressState | undefined
  clearTaskProgress: (taskID: string) => void
  clearAllTaskProgress: () => void

  // Actions - 事件监听
  addEventListener: (eventType: string, callback: SSEEventListener) => () => void
  removeEventListener: (eventType: string, callback: SSEEventListener) => void

  // Internal methods
  handleNotification: (data: SSEEventPayload) => void
  handleTaskProgress: (data: SSEEventPayload) => void
  handleSystemStatus: (data: SSEEventPayload) => void
  showDesktopNotification: (notification: SSENotification) => void
  fetchHistoryMessages: () => Promise<void>
  setupEventListeners: () => void
  triggerEvent: (eventType: string, data: unknown) => void
}

// 登录 token 与连接层共用同一来源（api/sse-message.ts）
const getUserToken = getSSEAuthToken

export const useSSEStore = create<SSEState>()(
  persist(
    (set, get) => ({
      // Initial state
      isConnected: false,
      isConnecting: false,
      eventSource: null,
      connectionStatus: 'disconnected',
      lastHeartbeat: null,
      reconnectAttempts: 0,
      maxReconnectAttempts: 5,
      reconnectDelay: 1000,
      autoConnect: true,
      unreadCount: 0,
      messages: [],
      notifications: [],
      taskProgress: new Map(),
      systemStatus: {},
      eventListeners: new Map(),

      // 初始化SSE - 在应用启动时调用
      init: () => {
        if (sseStoreInitialized) {
          return
        }

        sseStoreInitialized = true
        const state = get()
        const token = getUserToken()

        if ('Notification' in window && Notification.permission === 'default') {
          Notification.requestPermission()
        }

        if (token) {
          state.fetchHistoryMessages()

          if (state.autoConnect) {
            setTimeout(() => {
              state.connect()
            }, 100)
          }
        }

        visibilityChangeHandler = () => {
          const currentState = get()
          if (document.visibilityState === 'visible') {
            if (
              !currentState.isConnected &&
              !currentState.isConnecting &&
              getUserToken() &&
              currentState.autoConnect
            ) {
              currentState.connect()
            }
            return
          }

          if (document.visibilityState === 'hidden' && currentState.isConnected) {
            currentState.disconnect()
          }
        }

        document.addEventListener('visibilitychange', visibilityChangeHandler)
      },

      // 销毁SSE连接
      destroy: () => {
        const state = get()
        state.disconnect()

        if (visibilityChangeHandler) {
          document.removeEventListener('visibilitychange', visibilityChangeHandler)
          visibilityChangeHandler = null
        }

        sseStoreInitialized = false

        set({
          notifications: [],
          taskProgress: new Map(),
          systemStatus: {},
          eventListeners: new Map(),
          reconnectAttempts: 0,
        })
      },

      // 连接SSE
      connect: () => {
        const state = get()
        if (state.isConnecting || state.isConnected) {
          return
        }

        const token = getUserToken()
        if (!token) {
          return
        }

        set({ isConnecting: true, connectionStatus: 'connecting' })

        const handleMessage = (data: unknown) => {
          get().triggerEvent('message', { type: 'message', data })
        }

        const handleError = () => {
          const currentState = get()
          const currentEventSource = currentState.eventSource

          if (
            !currentEventSource ||
            currentState.connectionStatus === 'disconnected' ||
            currentEventSource.readyState === EventSource.CLOSED
          ) {
            return
          }

          console.warn('SSE连接中断，准备重连')

          // 必须先 close：EventSource 出错后会原生自动重连，
          // 不关掉就换新连接会留下僵尸连接（原生重连 + 手动重连并存）
          currentEventSource.close()

          set({
            isConnected: false,
            isConnecting: false,
            connectionStatus: 'error',
            eventSource: null,
          })

          currentState.triggerEvent('disconnected', { reason: 'error', timestamp: Date.now() })

          const canReconnect = currentState.reconnectAttempts < currentState.maxReconnectAttempts
          if (canReconnect && getUserToken() && currentState.autoConnect) {
            setTimeout(() => {
              get().reconnect()
            }, currentState.reconnectDelay)
          }
        }

        const handleOpen = () => {
          const currentState = get()

          set({
            isConnected: true,
            isConnecting: false,
            connectionStatus: 'connected',
            reconnectAttempts: 0,
            reconnectDelay: 1000,
          })

          // 触发连接成功事件
          currentState.triggerEvent('connected', { timestamp: Date.now() })
        }

        const eventSource = createSSEConnection(handleMessage, handleError, handleOpen)

        if (eventSource) {
          set({ eventSource })

          // 设置事件监听器
          get().setupEventListeners()
        } else {
          set({ isConnecting: false, connectionStatus: 'error' })
        }
      },

      // 设置事件监听器
      setupEventListeners: () => {
        const state = get()
        if (!state.eventSource) return

        // 连接成功事件
        state.eventSource.addEventListener('connected', () => {})

        // 心跳事件
        state.eventSource.addEventListener('ping', (event) => {
          const data = JSON.parse((event as MessageEvent).data) as SSEEventPayload
          const timestamp = data.timestamp
          set({ lastHeartbeat: typeof timestamp === 'number' ? timestamp : null })
        })

        // 通知事件
        state.eventSource.addEventListener('notification', (event) => {
          const data = JSON.parse((event as MessageEvent).data) as SSEEventPayload
          state.handleNotification(data)
        })

        // 任务进度事件
        state.eventSource.addEventListener('task_progress', (event) => {
          const data = JSON.parse((event as MessageEvent).data) as SSEEventPayload
          state.handleTaskProgress(data)
        })

        // 系统状态事件
        state.eventSource.addEventListener('system_status', (event) => {
          const data = JSON.parse((event as MessageEvent).data) as SSEEventPayload
          state.handleSystemStatus(data)
        })

        // 业务事件（各插件自定义的实时推送，payload 带 scope 字段区分业务域，不落库不进通知中心）
        state.eventSource.addEventListener('biz_event', (event) => {
          const data = JSON.parse((event as MessageEvent).data) as SSEEventPayload
          state.triggerEvent('bizEvent', data)
        })
      },

      // 断开SSE连接
      disconnect: () => {
        const state = get()
        if (state.eventSource) {
          state.eventSource.close()
        }

        set({
          isConnected: false,
          isConnecting: false,
          connectionStatus: 'disconnected',
          eventSource: null,
          lastHeartbeat: null,
        })

        state.triggerEvent('disconnected', { reason: 'manual', timestamp: Date.now() })
      },

      // 重新连接（指数退避；错误路径由 handleError 定时调度，手动调用则立即重建）
      reconnect: () => {
        const state = get()
        if (state.reconnectAttempts >= state.maxReconnectAttempts) {
          console.warn('已达到最大重连次数')
          return
        }

        set({
          reconnectAttempts: state.reconnectAttempts + 1,
          reconnectDelay: Math.min(state.reconnectDelay * 2, 30000), // 最大30秒
        })

        state.disconnect()
        get().connect()
      },

      // 重置重连计数
      resetReconnectAttempts: () => {
        set({
          reconnectAttempts: 0,
          reconnectDelay: 1000,
        })
      },

      // 设置自动连接
      setAutoConnect: (enabled: boolean) => {
        set({ autoConnect: enabled })

        const state = get()
        if (enabled && getUserToken() && !state.isConnected) {
          state.connect()
        } else if (!enabled && state.isConnected) {
          state.disconnect()
        }
      },

      // 处理通知消息
      handleNotification: (data: SSEEventPayload) => {
        const id = data.id
        const title = data.title
        const content = data.content
        const type = data.type
        const time = data.time
        const userID = data.userID
        const link = data.link
        const notification: SSENotification = {
          id: typeof id === 'number' || typeof id === 'string' ? String(id) : Date.now().toString(),
          title: typeof title === 'string' ? title : '新消息',
          content: typeof content === 'string' ? content : '',
          type: typeof type === 'string' ? (type as SSENotification['type']) : 'info',
          time: typeof time === 'string' ? time : new Date().toISOString(),
          read: false,
          userID: typeof userID === 'number' ? userID : undefined,
          link: typeof link === 'string' && link ? link : undefined,
        }

        const state = get()
        const newNotifications = [notification, ...state.notifications].slice(0, 50)

        set({
          notifications: newNotifications,
          unreadCount: state.unreadCount + 1,
        })

        // 显示桌面通知
        state.showDesktopNotification(notification)

        // 触发事件
        state.triggerEvent('notification', notification)
      },

      // 处理任务进度
      handleTaskProgress: (data: SSEEventPayload) => {
        const taskIDValue = data.taskID ?? data.task_id
        const taskID = typeof taskIDValue === 'string' ? taskIDValue : ''
        const progress = {
          taskID,
          progress: typeof data.progress === 'number' ? data.progress : undefined,
          status:
            typeof data.status === 'string'
              ? data.status
              : typeof data.message === 'string'
                ? data.message
                : undefined,
          time: typeof data.time === 'string' ? data.time : new Date().toLocaleString(),
          timestamp: Date.now(),
        }

        const state = get()
        const newTaskProgress = new Map(state.taskProgress)
        if (taskID) {
          newTaskProgress.set(taskID, progress)
        }

        set({ taskProgress: newTaskProgress })

        // 触发自定义事件
        state.triggerEvent('taskProgress', progress)
      },

      // 处理系统状态
      handleSystemStatus: (data: SSEEventPayload) => {
        const state = get()
        const newSystemStatus = {
          ...state.systemStatus,
          ...data,
          timestamp: Date.now(),
        }

        set({ systemStatus: newSystemStatus })

        // 触发自定义事件
        state.triggerEvent('systemStatus', data)
      },

      // 显示桌面通知：只在已授权且页面不可见时弹（授权在 init 时请求一次，不在每条消息上重复请求）
      showDesktopNotification: (notification: SSENotification) => {
        if (
          !('Notification' in window) ||
          Notification.permission !== 'granted' ||
          document.visibilityState === 'visible'
        ) {
          return
        }
        const n = new Notification(notification.title, {
          body: notification.content,
          icon: '/favicon.ico',
        })
        // 点击通知时聚焦窗口
        n.onclick = () => {
          window.focus()
        }
      },

      // 获取历史消息
      fetchHistoryMessages: async () => {
        try {
          const res = await getSSEMessageList({ page: 1, pageSize: 999, isRead: false })

          // service已经解包，直接返回 { list: [], total, page, pageSize } 格式
          if (res && res.list && Array.isArray(res.list)) {
            const historyMessages: SSENotification[] = res.list.map((item: SSEMessage) => ({
              id: item.ID?.toString() || Date.now().toString(),
              title: item.title,
              content: item.content,
              type: item.type || 'info',
              time: item.CreatedAt || item.UpdatedAt || new Date().toISOString(),
              read: item.isRead || false,
              link: item.link || undefined,
            }))

            const state = get()
            const existingIds = new Set(state.notifications.map((n) => n.id))
            const newMessages = historyMessages.filter((m) => !existingIds.has(m.id))

            // 计算未读数量
            const unreadMessages = newMessages.filter((m) => !m.read)

            set({
              notifications: [...newMessages, ...state.notifications],
              unreadCount: state.unreadCount + unreadMessages.length,
            })
          }
        } catch (error) {
          console.error('获取历史消息失败:', error)
        }
      },

      // 添加通知
      addNotification: (notification: SSENotification) => {
        const state = get()
        set({
          notifications: [notification, ...state.notifications].slice(0, 50),
          unreadCount: state.unreadCount + (notification.read ? 0 : 1),
        })
      },

      // 标记为已读
      markNotificationAsRead: (messageId: number) => {
        const state = get()
        const target = state.notifications.find((n) => parseInt(n.id) === messageId)
        const notifications = state.notifications.map((n) =>
          parseInt(n.id) === messageId ? { ...n, read: true } : n
        )

        set({
          notifications,
          unreadCount:
            target && !target.read ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
        })

        if (target && !target.read) {
          void markAsRead({ ID: messageId }).catch((error) => {
            console.error('同步消息已读状态失败:', error)
          })
        }
      },

      // 标记所有通知为已读
      markAllNotificationsAsRead: () => {
        const state = get()
        const unreadNotifications = state.notifications.filter((n) => !n.read)
        const notifications = state.notifications.map((n) => ({ ...n, read: true }))

        set({
          notifications,
          unreadCount: 0,
        })

        if (unreadNotifications.length > 0) {
          void Promise.allSettled(
            unreadNotifications
              .map((notification) => parseInt(notification.id))
              .filter((id) => !Number.isNaN(id))
              .map((id) => markAsRead({ ID: id }))
          ).catch((error) => {
            console.error('批量同步消息已读状态失败:', error)
          })
        }
      },

      // 清除单个通知
      clearNotification: (notificationId: string) => {
        const state = get()
        const notifications = state.notifications.filter((n) => n.id !== notificationId)
        const removedNotification = state.notifications.find((n) => n.id === notificationId)

        set({
          notifications,
          unreadCount:
            removedNotification && !removedNotification.read
              ? Math.max(0, state.unreadCount - 1)
              : state.unreadCount,
        })
      },

      // 清空通知
      clearAllNotifications: () => {
        set({
          notifications: [],
          unreadCount: 0,
        })
      },

      // 更新未读数量
      updateUnreadCount: (count: number) => {
        set({ unreadCount: Math.max(0, count) })
      },

      // 设置消息列表
      setMessages: (messages: SSEMessage[]) => {
        set({ messages })
      },

      // 获取任务进度
      getTaskProgress: (taskID: string) => {
        return get().taskProgress.get(taskID)
      },

      // 清除任务进度
      clearTaskProgress: (taskID: string) => {
        const state = get()
        const newTaskProgress = new Map(state.taskProgress)
        newTaskProgress.delete(taskID)
        set({ taskProgress: newTaskProgress })
      },

      // 清除所有任务进度
      clearAllTaskProgress: () => {
        set({ taskProgress: new Map() })
      },

      // 添加事件监听器（不可变更新，避免 triggerEvent 遍历期间数组被原地修改）
      addEventListener: (eventType: string, callback: SSEEventListener) => {
        const eventListeners = new Map(get().eventListeners)
        eventListeners.set(eventType, [...(eventListeners.get(eventType) ?? []), callback])
        set({ eventListeners })

        // 返回移除监听器的函数
        return () => {
          get().removeEventListener(eventType, callback)
        }
      },

      // 移除事件监听器
      removeEventListener: (eventType: string, callback: SSEEventListener) => {
        const state = get()
        const listeners = state.eventListeners.get(eventType)
        if (!listeners?.includes(callback)) return

        const eventListeners = new Map(state.eventListeners)
        const next = listeners.filter((cb) => cb !== callback)
        if (next.length > 0) {
          eventListeners.set(eventType, next)
        } else {
          eventListeners.delete(eventType)
        }
        set({ eventListeners })
      },

      // 触发事件
      triggerEvent: (eventType: string, data: unknown) => {
        const state = get()
        const listeners = state.eventListeners.get(eventType)

        if (listeners) {
          listeners.forEach((callback) => {
            try {
              callback(data)
            } catch (error) {
              console.error(`事件监听器执行失败 (${eventType}):`, error)
            }
          })
        }
      },
    }),
    {
      name: 'sse-store',
      // 只持久化部分状态，不持久化连接状态和事件监听器
      partialize: (state) => ({
        notifications: state.notifications,
        unreadCount: state.unreadCount,
        messages: state.messages,
        autoConnect: state.autoConnect,
        maxReconnectAttempts: state.maxReconnectAttempts,
      }),
    }
  )
)
