// 企业微信机器人绑定（智能体 / 项目 一键对接企微自建应用）
import type { FeishuBotTargetType } from './feishu-bot'

export interface WecomBotItem {
  ID: number
  name: string
  corpID: string
  agentID: number
  hasSecret: boolean
  hasToken: boolean
  hasEncodingAESKey: boolean
  callbackToken: string
  /** /agent/wecom/callback?bot=<token> */
  callbackPath: string
  targetType: FeishuBotTargetType
  targetUUID: string
  enabled: boolean
  lastEventAt?: string | null
  createdAt: string
}

export interface CreateWecomBotRequest {
  name?: string
  corpID: string
  agentID: number
  secret: string
  token?: string
  encodingAESKey?: string
  targetType: FeishuBotTargetType
  targetUUID: string
  enabled?: boolean
}

/** 更新：密钥类字段留空 = 不修改 */
export interface UpdateWecomBotRequest {
  ID: number
  name?: string
  corpID?: string
  agentID?: number
  secret?: string
  token?: string
  encodingAESKey?: string
  enabled?: boolean
}

export interface ListWecomBotParams {
  targetType?: FeishuBotTargetType
  targetUUID?: string
}
