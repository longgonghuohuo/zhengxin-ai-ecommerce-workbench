export interface Showcase {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  pluginKey: string
  title: string
  category: string
  beforeAssetId: number
  afterAssetId: number
  assetOrgId: number
  sourceTaskId?: number | null
  createdBy: number
  sort: number
  visible: boolean
}
export type ShowcaseSide = 'before' | 'after'
export interface CreateShowcaseRequest {
  pluginKey: string
  title: string
  category?: string
  beforeAssetId: number
  afterAssetId: number
  assetOrgId?: number
  sourceTaskId?: number
  sort?: number
}
export interface UpdateShowcaseRequest {
  id: number
  title?: string
  category?: string
  sort?: number
  visible?: boolean
}
