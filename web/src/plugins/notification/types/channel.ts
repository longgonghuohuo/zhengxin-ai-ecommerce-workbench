// 通知中心 - 渠道相关类型定义
// 后端模型继承 GVA_MODEL，ID/CreatedAt/UpdatedAt 大写

// 渠道类型：feishu=飞书群机器人，wecom=企微群机器人，email=邮箱
export type NotificationChannelType = 'feishu' | 'wecom' | 'dingtalk' | 'email'

// 通知渠道（列表/操作返回共用）
export interface NotificationChannel {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  type: NotificationChannelType
  webhookUrl: string // webhook 类(feishu/wecom)使用，email 类为空
  recipients: string // 邮箱收件人，逗号分隔（仅 email 类型用）
  secret: string // 飞书签名密钥，可空（企微/邮箱不用）
  enabled: boolean
  remark: string
}

// 创建渠道请求
export interface CreateChannelRequest {
  name: string
  type: NotificationChannelType
  webhookUrl?: string // webhook 类必填
  recipients?: string // email 类必填（逗号分隔）
  secret?: string
  enabled?: boolean
  remark?: string
}

// 更新渠道请求
export interface UpdateChannelRequest {
  id: number
  name?: string
  type?: NotificationChannelType
  webhookUrl?: string
  recipients?: string
  secret?: string
  enabled?: boolean
  remark?: string
}

// 删除渠道请求
export interface DeleteChannelRequest {
  id: number
}

// 启停渠道请求
export interface ToggleChannelRequest {
  id: number
  enabled: boolean
}

// 测试发送请求
export interface TestSendRequest {
  id: number
}
