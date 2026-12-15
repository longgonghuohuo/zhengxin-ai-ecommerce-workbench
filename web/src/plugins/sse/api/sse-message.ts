import service from '@/lib/axios'
import type { PageResult } from '@/types/api'
import type {
  SSEMessage,
  SSEMessageSearch,
  MarkAsReadRequest,
  SendNotificationRequest,
  SendTaskProgressRequest,
  SSEStatusResponse,
  SSENotification,
  SSETaskProgress,
} from '../types/sse-message'

// @Tags SSEMessage
// @Summary 创建消息体
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body SSEMessage true "创建消息体"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /SSEMsg/createSSEMessage [post]
export const createSSEMessage = (data: SSEMessage) => {
  return service({
    url: '/SSEMsg/createSSEMessage',
    method: 'post',
    data,
  })
}

// @Tags SSEMessage
// @Summary 删除消息体
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body {ID: number} true "删除消息体"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /SSEMsg/deleteSSEMessage [delete]
export const deleteSSEMessage = (params: { ID: number }) => {
  return service({
    url: '/SSEMsg/deleteSSEMessage',
    method: 'delete',
    params,
  })
}

export const deleteSSEMessageByIds = (params: { IDs: number[] }) => {
  return service({
    url: '/SSEMsg/deleteSSEMessageByIds',
    method: 'delete',
    params,
  })
}

// @Tags SSEMessage
// @Summary 管理员批量删除消息体
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body {IDs: number[]} true "批量删除消息体"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /SSEMsg/deleteSSEMessageByIdsAsAdmin [delete]
export const deleteSSEMessageByIdsAsAdmin = (params: { IDs: number[] }) => {
  return service({
    url: '/SSEMsg/deleteSSEMessageByIdsAsAdmin',
    method: 'delete',
    params,
  })
}

export const deleteSSEMessageAsAdmin = (params: { ID: number }) => {
  return service({
    url: '/SSEMsg/deleteSSEMessageAsAdmin',
    method: 'delete',
    params,
  })
}

export const markAsRead = (data: MarkAsReadRequest) => {
  return service({
    url: '/SSEMsg/markAsRead',
    method: 'put',
    data,
  })
}

export const updateSSEMessageStatus = (data: MarkAsReadRequest) => {
  return service({
    url: '/SSEMsg/updateSSEMessageStatus',
    method: 'put',
    data,
  })
}

// @Tags SSEMessage
// @Summary 更新消息体
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body SSEMessage true "更新消息体"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /SSEMsg/updateSSEMessage [put]
export const updateSSEMessage = (data: SSEMessage) => {
  return service({
    url: '/SSEMsg/updateSSEMessage',
    method: 'put',
    data,
  })
}

// @Tags SSEMessage
// @Summary 用id查询消息体
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query {ID: number} true "用id查询消息体"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /SSEMsg/findSSEMessage [get]
export const findSSEMessage = (params: { ID: number }): Promise<SSEMessage> => {
  return service({
    url: '/SSEMsg/findSSEMessage',
    method: 'get',
    params,
  })
}

// @Tags SSEMessage
// @Summary 分页获取消息体列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query SSEMessageSearch true "分页获取消息体列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /SSEMsg/getSSEMessageList [get]
export const getSSEMessageList = (
  params: Partial<SSEMessageSearch>
): Promise<PageResult<SSEMessage>> => {
  return service({
    url: '/SSEMsg/getSSEMessageList',
    method: 'get',
    params,
  })
}

export const getSSEMessageListAll = (
  params: Partial<SSEMessageSearch>
): Promise<PageResult<SSEMessage>> => {
  return service({
    url: '/SSEMsg/getSSEMessageListAll',
    method: 'get',
    params,
  })
}

// ============== SSE 相关接口 ==============

// @Tags SSE
// @Summary 获取SSE连接状态
// @Accept application/json
// @Produce application/json
// @Success 200 {object} SSEStatusResponse "获取成功"
// @Router /sse/status [get]
export const getSSEStatus = (): Promise<SSEStatusResponse> => {
  return service({
    url: '/sse/status',
    method: 'get',
  })
}

// @Tags SSE
// @Summary 发送通知
// @Accept application/json
// @Produce application/json
// @Param data body SendNotificationRequest true "通知信息"
// @Success 200 {object} response.Response{msg=string} "发送成功"
// @Router /sse/notification [post]
export const sendNotification = (data: SendNotificationRequest) => {
  return service({
    url: '/sse/notification',
    method: 'post',
    data,
  })
}

// @Tags SSE
// @Summary 发送任务进度
// @Accept application/json
// @Produce application/json
// @Param data body SendTaskProgressRequest true "任务进度信息"
// @Success 200 {object} response.Response{msg=string} "发送成功"
// @Router /sse/task-progress [post]
export const sendTaskProgress = (data: SendTaskProgressRequest) => {
  return service({
    url: '/sse/task-progress',
    method: 'post',
    data,
  })
}

/** 获取登录 token（SSE 连接与 store 共用同一来源） */
export const getSSEAuthToken = () => {
  const tokenStorageKey = import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_auth_token'
  return (
    localStorage.getItem(tokenStorageKey) ||
    sessionStorage.getItem(tokenStorageKey) ||
    localStorage.getItem('nuwa_auth_token') ||
    sessionStorage.getItem('nuwa_auth_token')
  )
}

/**
 * 建立 SSE 连接。EventSource 无法带自定义 header，token 通过 x-token Cookie 携带。
 * 具体事件（notification/task_progress/biz_event 等）由 store 的 setupEventListeners 统一注册，
 * 这里只暴露连接生命周期回调，避免同一事件被解析两遍。
 */
export const createSSEConnection = (
  onMessage?: (data: SSENotification | SSETaskProgress | Record<string, unknown>) => void,
  onError?: (event: Event) => void,
  onOpen?: (event: Event) => void
): EventSource | null => {
  const token = getSSEAuthToken()

  if (token) {
    document.cookie = `x-token=${encodeURIComponent(token)}; path=/; SameSite=Lax`
  }

  const baseAPI = import.meta.env.VITE_BASE_API || '/api'
  const normalizedBaseAPI = baseAPI.startsWith('/') ? baseAPI : `/${baseAPI}`
  const sseUrl = new URL(`${normalizedBaseAPI}/sse/connect`, window.location.origin).toString()

  try {
    const eventSource = new EventSource(sseUrl)
    const originalClose = eventSource.close.bind(eventSource)

    // 标记主动关闭，onerror 里据此忽略，避免主动断开触发误重连
    ;(eventSource as EventSource & { __closedByApp?: boolean }).close = () => {
      ;(eventSource as EventSource & { __closedByApp?: boolean }).__closedByApp = true
      originalClose()
    }

    eventSource.onopen = (event) => {
      onOpen?.(event)
    }

    // 未命名事件的兜底通道（后端消息均带 event 名，正常不会走到）
    eventSource.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        onMessage?.(data)
      } catch (error) {
        console.error('解析SSE消息失败:', error)
      }
    }

    eventSource.onerror = (event) => {
      const closedByApp = (eventSource as EventSource & { __closedByApp?: boolean }).__closedByApp
      if (closedByApp || eventSource.readyState === EventSource.CLOSED) {
        return
      }
      onError?.(event)
    }

    return eventSource
  } catch (error) {
    console.error('创建SSE连接失败:', error)
    onError?.(error as Event)
    return null
  }
}
