// 飞书机器人绑定（智能体 / 项目 一键对接飞书自建应用）

export type FeishuBotTargetType = 'agent' | 'project'

/** 入站接入方式：callback=公网回调URL，websocket=长连接(免公网) */
export type FeishuBotMode = 'callback' | 'websocket'

/** 后端 FeishuBotResponse 的前端视图（密钥不回明文，只回「是否已配置」） */
export interface FeishuBotItem {
  ID: number
  name: string
  appID: string
  hasAppSecret: boolean
  hasVerificationToken: boolean
  hasEncryptKey: boolean
  callbackToken: string
  /** /agent/feishu/callback?bot=<token>，前端拼 origin + API 前缀 */
  callbackPath: string
  targetType: FeishuBotTargetType
  targetUUID: string
  mode: FeishuBotMode
  /** 长连接模式下是否已建连运行中 */
  wsRunning: boolean
  enabled: boolean
  lastEventAt?: string | null
  createdAt: string
}

export interface CreateFeishuBotRequest {
  name?: string
  appID: string
  appSecret: string
  verificationToken?: string
  encryptKey?: string
  targetType: FeishuBotTargetType
  targetUUID: string
  mode?: FeishuBotMode
  enabled?: boolean
}

/** 更新：密钥类字段留空 = 不修改，保留原值 */
export interface UpdateFeishuBotRequest {
  ID: number
  name?: string
  appID?: string
  appSecret?: string
  verificationToken?: string
  encryptKey?: string
  mode?: FeishuBotMode
  enabled?: boolean
}

export interface ListFeishuBotParams {
  targetType?: FeishuBotTargetType
  targetUUID?: string
}
