import { useEffect } from 'react'
import { useSSEStore } from '../store/sse-store'

/**
 * SSE连接管理Hook
 * 自动管理SSE连接的生命周期
 */
export function useSSE() {
  const store = useSSEStore()

  const {
    isConnected,
    isConnecting,
    connectionStatus,
    notifications,
    unreadCount,
    autoConnect,
    reconnectAttempts,
    maxReconnectAttempts,

    // Actions
    init,
    connect,
    disconnect,
    reconnect,
    markNotificationAsRead,
    markAllNotificationsAsRead,
    clearNotification,
    clearAllNotifications,
    addEventListener,
    removeEventListener,
    setAutoConnect,
  } = store

  // 计算属性
  const isOnline = isConnected && connectionStatus === 'connected'
  const canReconnect = reconnectAttempts < maxReconnectAttempts

  // 自动初始化
  useEffect(() => {
    init()
  }, [init])

  return {
    // 状态
    isConnected,
    isConnecting,
    connectionStatus,
    isOnline,
    notifications,
    unreadCount,
    autoConnect,
    canReconnect,
    reconnectAttempts,
    maxReconnectAttempts,

    // Actions
    connect,
    disconnect,
    reconnect,
    markNotificationAsRead,
    markAllNotificationsAsRead,
    clearNotification,
    clearAllNotifications,
    addEventListener,
    removeEventListener,
    setAutoConnect,
  }
}

/**
 * SSE通知Hook
 * 专门用于处理通知相关功能
 */
export function useSSENotifications() {
  const {
    notifications,
    unreadCount,
    markNotificationAsRead,
    markAllNotificationsAsRead,
    clearNotification,
    clearAllNotifications,
  } = useSSEStore()

  return {
    notifications,
    unreadCount,
    markNotificationAsRead,
    markAllNotificationsAsRead,
    clearNotification,
    clearAllNotifications,
  }
}
