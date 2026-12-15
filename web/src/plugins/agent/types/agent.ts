import type { NuwaModel } from '@/types'
import type { KnowledgeBase } from './knowledge'
import type { McpServer } from './mcp'
import type { ModelManager } from './model'
import type { Org } from './org'
import type { AgentTag } from './agent-tag'
import type { AgentCategory } from './agent-category'
import type { AgentSkill } from './agent-skill'
import type { LLMGenerationConfig } from '@/plugins/model-manager/types'

/** 开场变量类型：文本 / 段落 / 下拉选项 / 数字 */
export type AgentVariableType = 'text' | 'paragraph' | 'select' | 'number'

/** 可见范围：私有 / 组织内 / 平台公用（platform 仅超管可设，所有组织可见） */
export type AgentVisibilityScope = 'private' | 'organization' | 'platform'

/** 开场变量定义：新会话开场填写，提示词中用 {{key}} 引用 */
export interface AgentVariable {
  key: string
  label: string
  type: AgentVariableType
  required?: boolean
  options?: string[]
  default?: string
  maxLength?: number
}

export interface Agent extends NuwaModel {
  uuid?: string | null
  name?: string | null
  // 描述：展示用简介（智能体中心卡片/设置弹窗）
  description?: string | null
  avatar?: string | null
  systemPrompt?: string | null
  // 能力声明：用于多智能体编排时组长按能力派活；留空则用系统提示词摘要代替
  capability?: string | null
  // 开场白：新会话首屏由智能体先说的一段话（仅展示，不入库、不进模型上下文）
  openingRemark?: string | null
  // 输入引导：选中该智能体后聊天输入框的 placeholder（发什么、什么格式、带示例）
  inputGuide?: string | null
  categoryID?: number | null
  category?: AgentCategory | null
  displayOrder?: number
  featured?: boolean
  showInWorkbench?: boolean
  skillNames?: string[] | null
  workflowIDs?: number[] | null
  subAgentUUIDs?: string[] | null
  variables?: AgentVariable[] | null
  status?: number | null
  llmID?: string | number | null
  imageGenLLMID?: string | number | null
  modelConfig?: LLMGenerationConfig | null
  contextConfig?: unknown
  usageCount?: number | null
  orgID?: number | null
  initials?: string
  color?: string
  llm?: ModelManager | null
  kbs?: KnowledgeBase[] | null
  mcpServers?: McpServer[] | null
  tags?: AgentTag[] | null
  org?: Org | null
  createdBy?: number
  updatedBy?: number
  deletedBy?: number
  // 公开访问配置
  isPublic?: boolean
  visibilityScope?: AgentVisibilityScope
  // 生成式 UI(A2UI)：开启后该 agent 装配 render_ui 工具
  enableUI?: boolean | null
  // 代码沙箱：开启后该 agent 默认装配 code_interpreter/shell/file 工具(会话「+」菜单可临时覆盖)
  enableSandbox?: boolean | null
  // 浏览器：开启后该 agent 默认装配 browser_navigate/click/type 等工具
  enableBrowser?: boolean | null
}

export interface CreateAgentRequest {
  name: string
  description?: string
  avatar: string
  systemPrompt?: string
  // 能力声明：用于多智能体编排时组长按能力派活
  capability?: string
  // 开场白：新会话首屏展示
  openingRemark?: string
  // 输入引导：聊天输入框 placeholder
  inputGuide?: string
  categoryID?: number
  displayOrder?: number
  featured?: boolean
  showInWorkbench?: boolean
  skillNames?: string[]
  workflowIDs?: number[]
  subAgentUUIDs?: string[]
  variables?: AgentVariable[]
  llmID: string | number
  imageGenLLMID?: string | number
  mcpServerIDs?: number[]
  kbIDs?: number[]
  tagIDs?: number[]
  modelConfig?: LLMGenerationConfig
  contextConfig?: string
  status?: number
  isPublic?: boolean
  visibilityScope?: AgentVisibilityScope
  enableUI?: boolean
  enableSandbox?: boolean
  enableBrowser?: boolean
}

export interface UpdateAgentRequest extends Partial<Omit<Agent, 'kbIDs' | 'mcpServerIDs' | 'tagIDs'>> {
  uuid: string
  kbIDs?: number[]
  mcpServerIDs?: number[]
  tagIDs?: number[]
  skillNames?: string[]
  workflowIDs?: number[]
  subAgentUUIDs?: string[]
  modelConfig?: LLMGenerationConfig
  visibilityScope?: AgentVisibilityScope
  enableUI?: boolean
}

export interface AgentSearch {
  page: number
  pageSize: number
  name?: string
  startCreatedAt?: string
  endCreatedAt?: string
  tagID?: number // 按标签过滤（展开某分类时用）
  tagIDs?: string // 多标签 AND 匹配，逗号分隔
  untagged?: boolean // 仅未分类（无标签）的 Agent
  categoryID?: number
  uncategorized?: boolean
}

export type AgentResponse = Agent

/** 按标签分组的 Agent 预览（每组前 N 个 + 总数，支持展开加载全部） */
export interface AgentTagGroup {
  tag?: AgentTag | null // null = 未分类
  total: number
  agents: Agent[]
}

export interface AgentCategoryGroup {
  category?: AgentCategory | null
  /** 该分类下对我可见的智能体总数（agents 是预览，可能被截断） */
  total: number
  agents: Agent[]
  /** 该分类下对我可见的团队共享技能预览（仅工作台货架接口下发） */
  skills?: AgentSkill[]
  skillTotal?: number
}

export interface CustomClaims {
  ID: number
  username: string
  nickName: string
  authorityId: number
  authorities: SysAuthority[]
}

export interface SysAuthority {
  authorityId: number
  authorityName: string
  parentId?: number
}

export interface AgentSkillOption {
  name: string
  description?: string
}
