import type { PageInfo } from '@/types'

/**
 * 状态机（与后端 model 常量一一对应）：
 * transcribing → transcribed → generating → completed → imported
 * 失败分支 transcribe_failed / generate_failed（可重试）。粘贴文本直接从 transcribed 起步。
 */
export type MeetingMinutesStatus =
  | 'transcribing'
  | 'transcribe_failed'
  | 'transcribed'
  | 'generating'
  | 'generate_failed'
  | 'completed'
  | 'imported'

/** 来源类型：粘贴文本 / 上传文稿 / 现场录音（含上传录音文件） */
export type MeetingSourceType = 'paste' | 'file' | 'recording'

/** 各状态的展示文案（进行中/失败态的样式由使用方决定） */
export const MEETING_STATUS_META: Record<MeetingMinutesStatus, { label: string }> = {
  transcribing: { label: '转写中' },
  transcribe_failed: { label: '转写失败' },
  transcribed: { label: '待生成' },
  generating: { label: '生成中' },
  generate_failed: { label: '生成失败' },
  completed: { label: '已完成' },
  imported: { label: '已导入' },
}

/** 进行中的状态：详情页据此开启轮询 */
export const MEETING_ACTIVE_STATUSES: MeetingMinutesStatus[] = ['transcribing', 'generating']

/** 会议纪要记录（后端继承 GVA_MODEL，ID/CreatedAt/UpdatedAt 大写） */
export interface MeetingMinutes {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  createdBy: number
  title: string
  sourceType: MeetingSourceType
  sourceFileUrl: string
  audioDurationSec: number
  transcript: string
  minutesMd: string
  status: MeetingMinutesStatus
  errorMessage: string
  knowledgeBaseId: number | null
  importedDocTitle: string
}

/**
 * 创建请求：sourceType=paste 必带 transcript；file/recording 必带 sourceFileUrl。
 */
export interface CreateMeetingMinutesRequest {
  title?: string
  sourceType: MeetingSourceType
  transcript?: string
  sourceFileUrl?: string
  audioDurationSec?: number
}

/** 编辑标题/转写稿/纪要（只传需要更新的字段） */
export interface UpdateMeetingMinutesRequest {
  id: number
  title?: string
  transcript?: string
  minutesMd?: string
}

/** 分页查询（keyword 按标题模糊） */
export type MeetingMinutesSearch = PageInfo

/** 会议助理 agent 信息（「优化提示词」跳智能体中心用） */
export interface MeetingAgentInfo {
  id: number
  uuid: string
  name: string
  avatar: string
}

/** 知识库导入完成后的回写 */
export interface MarkMeetingMinutesImportedRequest {
  id: number
  knowledgeBaseID: number
  documentTitle: string
}
