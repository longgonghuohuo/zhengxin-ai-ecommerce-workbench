// 任务失败告警设置相关类型定义
// 对接后端 /taskMonitor/{getAlertConfig,updateAlertConfig,listNotificationChannels}

// 告警配置（整表单行，run_observer 在任务最终失败/panic 时按此告警）
export interface AlertConfig {
  id: number
  enabled: boolean // 告警总开关
  dedupWindowSec: number // 去重窗口秒（默认 600）
  channelIds: string // 逗号分隔渠道ID；空=发所有启用渠道
  channelNames: string // [deprecated]逗号分隔渠道名，旧配置兜底
  excludeTypes: string // 逗号分隔 task type，这些不告警
  createdAt: string
  updatedAt: string
}

// 更新告警配置请求
export interface UpdateAlertConfigRequest {
  enabled: boolean
  dedupWindowSec: number
  channelIds: string // 逗号分隔渠道ID；空=发所有启用渠道
  channelNames: string // 保留字段：保存时置空以清除旧名单
  excludeTypes: string
}

// 渠道类型
export type NotificationChannelType = 'feishu' | 'wecom' | 'dingtalk' | 'email'

// 告警渠道选项（复用 notification 渠道，仅暴露必要字段）
export interface NotificationChannelItem {
  name: string
  type: NotificationChannelType
  enabled: boolean
}
