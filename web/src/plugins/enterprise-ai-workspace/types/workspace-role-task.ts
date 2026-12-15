import type { NuwaModel } from '@/types'

/** 岗位工作模板条目的载体类型（与后端 model.CapabilityType* 一致） */
export type WorkspaceCapabilityType = 'agent' | 'skill' | 'tool' | 'scheduled'

/** 今日工作条目的推导状态（与后端 response.TodayStatus* 一致） */
export type WorkspaceTodayStatus = 'done' | 'pending' | 'unset' | 'open'

/** 后端 model.WorkspaceRoleTask */
export interface WorkspaceRoleTask extends NuwaModel {
  authorityId: number
  title: string
  description: string
  capabilityType: WorkspaceCapabilityType
  agentUUID: string | null
  skillID: number | null
  menuName: string
  taskKeyword: string
  sortOrder: number
  enabled: boolean
  createdBy?: number
  updatedBy?: number
}

/** 后端 request.WorkspaceRoleTaskInput */
export interface WorkspaceRoleTaskInput {
  authorityId: number
  title: string
  description: string
  capabilityType: WorkspaceCapabilityType
  agentUUID?: string
  skillID?: number | null
  menuName?: string
  taskKeyword?: string
  sortOrder: number
  enabled: boolean
}

export interface WorkspaceRoleTaskSearch {
  authorityId?: number
}

/** 后端 response.WorkspaceTodayItem */
export interface WorkspaceTodayItem {
  ID: number
  title: string
  description: string
  capabilityType: WorkspaceCapabilityType
  agentUUID: string | null
  agentName: string
  skillID: number | null
  menuName: string
  taskKeyword: string
  sortOrder: number
  status: WorkspaceTodayStatus
  sessionID: string
  scheduledTaskID: number
  lastRunAt: string
}

/** 后端 response.WorkspaceToday */
export interface WorkspaceToday {
  authorityId: number
  authorityName: string
  items: WorkspaceTodayItem[]
  doneCount: number
}
