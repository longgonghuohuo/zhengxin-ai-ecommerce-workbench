import type { NuwaModel, PageInfo } from '@/types'

/** 素材角色：决定 imageUrls 的排列顺序，提示词里的「图N」按此定序，与上传先后无关 */
export type MaterialRole =
  | 'base'
  | 'product'
  | 'reference'
  | 'previous'
  | 'mood'
  | 'model'
  | 'supplement'
  | 'logo'

export interface MaterialSlot {
  role: MaterialRole
  urls?: string[]
  subjectIds?: number[]
}

export const MATERIAL_ROLE_OPTIONS: Array<{
  value: MaterialRole
  label: string
  hint: string
}> = [
  { value: 'base', label: '修改基准图', hint: '待精修图 / 上一张结果 / 当前分镜板，唯一编辑对象' },
  { value: 'product', label: '商品素材', hint: '产品外观、包装、标签、logo 的唯一依据' },
  { value: 'reference', label: '参考版式', hint: '只决定版式与信息层级，不覆盖产品信息' },
  { value: 'previous', label: '上一段结果', hint: '分镜/套图连续性参考' },
  { value: 'mood', label: '氛围风格', hint: '环境、光线、道具、机位与调性参考' },
  { value: 'model', label: '模特人物', hint: '气质与穿搭参考，不复制同一张脸' },
  { value: 'supplement', label: '补充参考', hint: '点名的局部替换或新增元素' },
  { value: 'logo', label: '品牌 Logo', hint: '仅还原我方品牌标识' },
]

export type SchemePlanStatus = 'planning' | 'ready' | 'failed'
export type SchemeStatus = 'draft' | 'generating' | 'completed' | 'failed'

export interface Scheme extends NuwaModel {
  planId: number
  seq: number
  title: string
  intent: string
  content: string
  copy: string
  selected: boolean
  status: SchemeStatus
  imageId?: number
  resultImage: string
  errorMessage: string
}

export interface SchemePlan extends NuwaModel {
  scene: string
  title: string
  productInfo: string
  demand: string
  templateId: number
  modelId: number
  model: string
  aspectRatio: string
  count: number
  status: SchemePlanStatus
  errorMessage: string
  completedAt?: string
  schemes: Scheme[]
}

export interface SchemeScene {
  value: string
  label: string
}

export interface CreateSchemePlanRequest {
  scene: string
  title?: string
  productInfo?: string
  demand?: string
  materials?: MaterialSlot[]
  vars?: Record<string, string>
  templateId?: number
  modelId?: number
  model?: string
  aspectRatio?: string
  count?: number
}

export interface SchemePlanSearch extends PageInfo {
  scene?: string
  status?: string
}

export interface UpdateSchemeRequest {
  id: number
  title?: string
  intent?: string
  content: string
  copy?: string
}

export interface GenerateSchemesRequest {
  planId: number
  schemeIds?: number[]
  modelId?: number
  model?: string
  aspectRatio?: string
}

export interface AssemblePromptRequest {
  templateId?: number
  prompt?: string
  vars?: Record<string, string>
  materials?: MaterialSlot[]
}

export interface AssembledPrompt {
  prompt: string
  imageUrls: string[]
  roleBlock: string
}
