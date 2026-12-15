import type { NuwaModel, PageInfo } from '@/types'
import type { AgentCategory } from './agent-category'

/** 技能可见范围：private=个人技能(仅自己) organization=团队共享技能 */
export type SkillVisibilityScope = 'private' | 'organization'

/** 技能自带文本文件：会话同时开启该技能与代码沙箱时写入沙箱 /home/gem/skills/<slug>/ */
export interface SkillFile {
  path: string
  content: string
}

export interface AgentSkill extends NuwaModel {
  name: string
  description?: string
  content: string
  status: number
  visibilityScope?: SkillVisibilityScope
  files?: SkillFile[] | null
  /** 一级分类：与智能体共用同一套分类，落地页按分类把技能和智能体混排；空 = 未分类 */
  categoryID?: number | null
  category?: AgentCategory | null
  orgID?: number | null
  usageCount?: number
  createdBy?: number
  updatedBy?: number
  /** 当前用户是否可管理(编辑/删除/查看详情)：创建者本人或超管。false 时后端已裁掉 content/files，仅剩「名片」 */
  canManage?: boolean
}

export interface CreateAgentSkillRequest {
  name: string
  description?: string
  content: string
  status?: number
  visibilityScope?: SkillVisibilityScope
  files?: SkillFile[]
  /** 一级分类；0 或不传 = 未分类。更新时不传 = 保持原分类，传 0 = 显式清空 */
  categoryID?: number
}

export interface UpdateAgentSkillRequest extends CreateAgentSkillRequest {
  id: number
}

export interface AgentSkillSearch extends PageInfo {
  name?: string
  status?: number
  /** 筛选：organization=团队共享 private=我的私有 mine=我创建的(不限范围) */
  scope?: 'organization' | 'private' | 'mine'
}
