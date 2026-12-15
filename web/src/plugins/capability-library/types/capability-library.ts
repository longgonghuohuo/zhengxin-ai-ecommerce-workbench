import type { NuwaModel, PageInfo } from '@/types'

export type CapabilityAssetType = 'agent' | 'skill'
export type ClientPlanStatus = 'draft' | 'ready'
export type CapabilityMatchGroup = 'primary-scene' | 'category-product' | 'channel' | 'general'
export type ClientPlanStage = 'diagnosis' | 'pilot' | 'iteration'
export type ClientPlanPriority = 'S级首战' | '并行试点' | '第二阶段' | '长期储备'

export interface CapabilityFile {
  path: string
  content: string
}

export interface CapabilityAsset extends NuwaModel {
  assetUUID: string
  name: string
  assetType: CapabilityAssetType
  businessModule: string
  scene: string
  primaryCategory: string
  secondaryCategory: string
  description: string
  problem: string
  input: string
  output: string
  platforms: string[]
  tags: string[]
  masterContent: string
  files: CapabilityFile[]
  internalNote: string
  sourceAgentUUID: string | null
  sourceSkillID: number | null
  seedKey: string | null
  status: number
  createdBy: number
  updatedBy: number
  matchScore: number
  matchGroup: CapabilityMatchGroup | ''
  matchReasons: string[]
}

export interface CapabilityAssetInput {
  assetUUID?: string
  name: string
  assetType: CapabilityAssetType
  businessModule?: string
  scene?: string
  primaryCategory?: string
  secondaryCategory?: string
  description?: string
  problem?: string
  input?: string
  output?: string
  platforms?: string[]
  tags?: string[]
  masterContent: string
  files?: CapabilityFile[]
  internalNote?: string
  sourceAgentUUID?: string | null
  sourceSkillID?: number | null
  status?: number
}

export interface UpdateCapabilityAssetRequest extends CapabilityAssetInput {
  id: number
}

export interface CapabilityAssetSearch extends PageInfo {
  assetType?: CapabilityAssetType
  businessModule?: string
  scene?: string
  primaryCategory?: string
  secondaryCategory?: string
  platform?: string
  tag?: string
  status?: number
  matchMode?: 'prescription'
  customerProfiles?: string[]
  businessModules?: string[]
  scenes?: string[]
  primaryScene?: string
  platforms?: string[]
  primaryCategories?: string[]
  secondaryCategories?: string[]
  products?: string[]
}

export interface CapabilityFilterOption {
  value: string
  count: number
}

export interface CapabilityCategoryOption {
  primaryCategory: string
  secondaryCategories: string[]
}

export interface CapabilityFilterOptions {
  businessModules: string[]
  scenes: string[]
  platforms: string[]
  tags: string[]
  categoryTree: CapabilityCategoryOption[]
  agentCount: number
  skillCount: number
  moduleOptions?: CapabilityFilterOption[]
  sceneGroups?: Record<string, CapabilityFilterOption[]>
}

export interface CapabilityImportEnvelope {
  schema: 'nuwa-capability-library/v1'
  exportedAt?: string
  assets: CapabilityAssetInput[]
}

export interface CapabilityImportResult {
  total: number
  created: number
  updated: number
}

export interface ClientPlanItem extends NuwaModel {
  planID: number
  assetID: number | null
  assetUUID: string
  assetName: string
  assetType: CapabilityAssetType
  businessModule: string
  scene: string
  primaryCategory: string
  secondaryCategory: string
  problem: string
  input: string
  output: string
  tags: string[]
  files: CapabilityFile[]
  priority: string
  reason: string
  adaptedContent: string
  note: string
  sortOrder: number
}

export interface ClientPlanMatchContext {
  customerProfiles: string[]
  platforms: string[]
  businessModules: string[]
  scenes: string[]
  primaryScene: string
  primaryCategories: string[]
  secondaryCategories: string[]
  products: string[]
  currentStage: ClientPlanStage
  owner: string
  successMetric: string
  availableMaterials: string
}

export interface ClientPlan extends NuwaModel {
  planUUID: string
  customerName: string
  customerContext: string
  diagnosis: string
  matchContext: ClientPlanMatchContext
  status: ClientPlanStatus
  createdBy: number
  updatedBy: number
  items: ClientPlanItem[]
}

export interface ClientPlanItemInput {
  assetID: number
  priority?: string
  reason?: string
  adaptedContent?: string
  note?: string
  sortOrder?: number
}

export interface ClientPlanInput {
  customerName: string
  customerContext?: string
  diagnosis?: string
  matchContext?: ClientPlanMatchContext
  status?: ClientPlanStatus
  items?: ClientPlanItemInput[]
}

export interface UpdateClientPlanRequest extends ClientPlanInput {
  id: number
}

export interface ClientPlanSearch extends PageInfo {
  status?: ClientPlanStatus
}
