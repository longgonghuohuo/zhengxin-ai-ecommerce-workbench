import type { KnowledgeBase } from './knowledge'

/** 项目可见范围 */
export type ProjectVisibilityScope = 'private' | 'organization'

/** 项目记忆条目 */
export interface ProjectMemory {
  ID: number
  projectID?: number | null
  title?: string | null
  content: string
  source?: string | null
  CreatedAt?: string
}

/** 项目（类 Claude Projects） */
export interface Project {
  ID: number
  uuid: string
  name: string
  description?: string | null
  icon?: string | null
  instructions?: string | null
  status?: number | null
  isPinned?: boolean
  orgID?: number | null
  visibilityScope?: ProjectVisibilityScope | null
  kbs?: KnowledgeBase[] | null
  memories?: ProjectMemory[] | null
  /** 项目组长提示词：定义组长的角色/风格；留空用默认（编排纪律由系统自动注入） */
  leaderSystemPrompt?: string
  /** 项目组长模型 LLM id；0 或留空表示使用默认模型 */
  leaderLLMID?: number
  /** 团队专家 agent UUID 列表（组长按能力把子任务派给这些专家） */
  memberAgentUUIDs?: string[]
  CreatedAt?: string
  UpdatedAt?: string
}

/** 创建项目请求 */
export interface CreateProjectRequest {
  name: string
  description?: string
  icon?: string
  instructions?: string
  visibilityScope?: ProjectVisibilityScope
  kbIDs?: number[]
  /** 项目组长提示词，可空（留空用默认） */
  leaderSystemPrompt?: string
  /** 项目组长模型 LLM id，0 或不传表示使用默认模型 */
  leaderLLMID?: number
  /** 团队专家 agent UUID 列表（组长按能力派活），可为空 */
  memberAgentUUIDs?: string[]
}

/** 更新项目请求 */
export interface UpdateProjectRequest {
  uuid: string
  name?: string
  description?: string
  icon?: string
  instructions?: string
  visibilityScope?: ProjectVisibilityScope
  status?: number
  isPinned?: boolean
  kbIDs?: number[]
  /** 项目组长提示词，可空（留空用默认） */
  leaderSystemPrompt?: string
  /** 项目组长模型 LLM id，0 或不传表示使用默认模型 */
  leaderLLMID?: number
  /** 团队专家 agent UUID 列表；不传表示不更新，空数组表示清空 */
  memberAgentUUIDs?: string[]
}

/** 项目列表搜索 */
export interface ProjectSearch {
  page: number
  pageSize: number
  name?: string
  /** 不传=只看正常(排除归档)；传 2 看归档 */
  status?: number
}

/** 创建项目记忆请求 */
export interface CreateProjectMemoryRequest {
  projectID: number
  title?: string
  content: string
}

/** 更新项目记忆请求 */
export interface UpdateProjectMemoryRequest {
  ID: number
  title?: string
  content?: string
}

/** 项目记忆列表搜索 */
export interface ProjectMemorySearch {
  projectID: number
  page?: number
  pageSize?: number
}
