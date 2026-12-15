export type BuiltinMemberKey = 'leader' | 'market' | 'main_image' | 'detail' | 'sku' | 'review'
export type BuiltinAnalystKey = Exclude<BuiltinMemberKey, 'leader'>
export type CustomMemberKey = `custom_${string}`
export type MemberKey = BuiltinMemberKey | CustomMemberKey
export interface TeamMember {
  memberKey: MemberKey
  name: string
  description: string
  agentUUID: string
  configured: boolean
  requiresVision: boolean
  modelID: number | null
  modelName: string
  modelReady: boolean
  reason: string
  custom?: boolean
}
export interface AnalysisTeam {
  members: TeamMember[]
  canConfigure: boolean
}
export interface MemberConfig {
  memberKey: MemberKey
  systemPrompt: string
  modelID: number | null
}
export interface ModelOption {
  ID: number
  name: string
  vision: boolean
}
export interface TeamScope {
  orgID: number
  tenantID: number
  userID: number
  projectID?: number
}
export interface AnalysisSession {
  sessionID: string
  title: string
}

export interface AnalysisProject {
  ID: number
  name: string
  description: string
  status: 1 | 2
  isDefault: boolean
  createdAt?: string
}
export interface ProjectListResponse {
  projects: AnalysisProject[]
  canConfigure: boolean
}
export interface CreateProjectRequest {
  name: string
  description: string
  memberKeys: BuiltinAnalystKey[]
}
export interface CopyProjectRequest {
  sourceProjectID: number
  name: string
  description: string
}
export interface UpdateProjectRequest {
  projectID: number
  name: string
  description: string
  status: 1 | 2
}
export interface CreateMemberRequest {
  projectID: number
  name: string
  description: string
  systemPrompt: string
  modelID: number | null
}
export interface DeleteMemberRequest {
  projectID: number
  memberKey: MemberKey
}
