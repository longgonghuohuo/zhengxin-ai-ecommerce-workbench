// SSE Message Core Types
export interface SSEMessage {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  title: string
  content: string
  isRead?: boolean
  type: MessageType
  link?: string
  senderId?: number
  recipientId?: number
  Receiver?: {
    ID: number
    nickName: string
    username: string
  }
}

export type MessageType = 'primary' | 'success' | 'warning' | 'info' | 'error'

export interface SSEMessageEvent {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  clientID: string
  event: string
  data: unknown
  retry: number
  timestamp?: number
}

export interface UserMessageStatus {
  ID?: number
  userId: number
  messageId: number
  isRead: boolean
  readTime?: string
}

// Search and Filter Types
export interface SSEMessageSearch {
  page: number
  pageSize: number
  title?: string
  isRead?: boolean | null
  type?: MessageType | null
  startCreatedAt?: string
  endCreatedAt?: string
  sort?: string
  order?: string
}

// Form Types
export interface CreateSSEMessageRequest {
  title: string
  content: string
  type: MessageType
  recipientId?: number
}

export interface UpdateSSEMessageRequest {
  ID: number
  title: string
  content: string
  type: MessageType
  recipientId?: number
}

export interface MarkAsReadRequest {
  ID: number
  isRead?: boolean
}

// SSE Connection Types
export interface SSENotification {
  id: string
  title: string
  content: string
  type: MessageType
  time: string
  read: boolean
  userID?: number
  link?: string // 点击跳转的站内路由，空 = 弹详情框
}

export interface SSETaskProgress {
  userID: number
  taskID: string
  progress: number
  status: 'running' | 'completed' | 'failed' | 'paused'
  time: string
}

export interface SendNotificationRequest {
  userID?: number | null
  title: string
  content: string
  type: MessageType
}

export interface SendTaskProgressRequest {
  userID: number
  taskID: string
  progress: number
  status: string
}

export interface SSEStatusResponse {
  connectedClients: number
  status: string
}

// User Selection Types
export interface User {
  ID: number
  nickName: string
  username: string
}

export interface UserOption {
  label: string
  value: number
}

// Message Type Options
export const MESSAGE_TYPE_OPTIONS = [
  { label: '默认', value: 'primary' as const },
  { label: '成功', value: 'success' as const },
  { label: '警告', value: 'warning' as const },
  { label: '信息', value: 'info' as const },
  { label: '危险', value: 'error' as const },
] as const
