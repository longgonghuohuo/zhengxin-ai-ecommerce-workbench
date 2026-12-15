import type { PageInfo } from '@/types'

/** 三个服饰原子操作。新增操作时后端会自动下发，这里只需补一个字面量。 */
export type ApparelOperation = 'garment_extract' | 'garment_swap' | 'pose_change'

/** 输入素材在提示词里扮演的角色。 */
export type ApparelAssetRole = 'source' | 'model' | 'garment' | 'reference'

export type ApparelTaskStatus =
  'queued' | 'generating' | 'partial_succeeded' | 'succeeded' | 'failed' | 'canceled'

export type ApparelResultStatus = 'queued' | 'processing' | 'succeeded' | 'failed' | 'canceled'

/** 单个上传槽的契约，由后端下发，前端照此渲染。 */
export interface ApparelSlotSpec {
  role: ApparelAssetRole
  title: string
  hint: string
  required: boolean
  minCount: number
  maxCount: number
}

export interface ApparelOperationSpec {
  operation: ApparelOperation
  title: string
  description: string
  slots: ApparelSlotSpec[]
  /** 默认出图数量；用户可在 1 ~ maxOutputCount 之间自选。 */
  defaultOutputCount: number
  /** 出图数量上限，等于该操作差异化取景指令的条数，再多只会出几乎一样的图。 */
  maxOutputCount: number
  /** 所有槽位合计的输入图上限。各槽单独看都合法时仍可能超它（换装 5+5），据此提前拦截。 */
  maxTotalInputs: number
  outputWidth: number
  outputHeight: number
  /** 后端替用户预填的品类硬约束，展示出来避免「我没让它保持花色」的误解。 */
  constraintPreview: string
}

export interface ApparelAvailabilityStatus {
  generationAvailable: boolean
  unavailableReason?: string
  imageModel?: string
}

export interface ApparelOperationCatalog {
  operations: ApparelOperationSpec[]
  availability: ApparelAvailabilityStatus
}

export interface ApparelTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  operation: ApparelOperation
  status: ApparelTaskStatus
  outputCount: number
  resultCount: number
  outputWidth: number
  outputHeight: number
  userInstruction: string
  constraintText: string
  constraintVersion: string
  imageModelId?: number
  imageModelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface ApparelTaskListItem extends ApparelTask {
  previewAssetId: number | null
  canManage: boolean
}

export interface ApparelTaskAssetView {
  assetId: number
  role: ApparelAssetRole
  /** 角色的中文标题，由后端按操作契约下发，前端不再自己维护一份映射。 */
  roleTitle: string
  position: number
  name: string
  mimeType: string
  width: number
  height: number
}

export interface ApparelResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  taskId: number
  slot: number
  generatedAssetId: number | null
  prompt: string
  status: ApparelResultStatus
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface ApparelTaskDetail {
  task: ApparelTask
  assets: ApparelTaskAssetView[]
  results: ApparelResult[]
  canManage: boolean
}

/** 「某个角色用哪几张素材」，数组顺序即提示词里的图序。 */
export interface ApparelAssetRoleBinding {
  role: ApparelAssetRole
  assetIds: number[]
}

export interface CreateApparelTaskRequest {
  operation: ApparelOperation
  assets: ApparelAssetRoleBinding[]
  /** 缺省时后端沿用该操作的默认张数。 */
  outputCount?: number
  userInstruction?: string
}

export interface ApparelTaskSearch extends PageInfo {
  operation?: ApparelOperation
  status?: ApparelTaskStatus
}
