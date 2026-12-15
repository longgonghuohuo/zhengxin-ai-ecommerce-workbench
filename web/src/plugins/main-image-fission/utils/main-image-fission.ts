import type {
  FissionDirection,
  FissionPlanItem,
  FissionTaskStatus,
  RulePack,
  ValidationViolation,
} from '../types'
import { getMediaAssetPreviewUrl } from '@/plugins/media-library/utils'
import { useAuthStore } from '@/store/auth.store'

export const FISSION_PAGE_DESCRIPTION =
  '上传产品白底图和参考图，先拆解并生成设计简报，再直接生成 1024×1024 主图。'

export const FISSION_PROCESSING_BANNER =
  '后台处理中，刷新或离开页面不会丢失进度；方案约 1–3 分钟，每张主图约 1–3 分钟'

export const TASK_STATUS_LABELS: Record<FissionTaskStatus, string> = {
  analysis_queued: '等待拆解',
  analyzing: '正在拆解参考图',
  analysis_ready: '拆解完成',
  planning: '正在扩展方案',
  plans_ready: '方案可编辑',
  generating: '正在生成图片',
  completed: '任务完成',
  failed: '任务失败',
}

export const PLAN_STATUS_LABELS = {
  draft: '草稿',
  blocked: '需调整',
  queued: '排队中',
  processing: '生成中',
  succeeded: '已生成',
  failed: '失败',
} as const

export const getAllowedDirections = (pack?: RulePack | null): FissionDirection[] =>
  pack?.directions ?? []

export const getPlanRequestError = (
  pack: RulePack | null | undefined,
  direction: string,
  count: number
): string | null => {
  if (!pack) return '请选择规则包'
  if (!pack.directions.some((item) => item.id === direction)) return '请选择当前规则包允许的裂变方向'
  if (![3, 4, 5].includes(count)) return '方案数量只能是 3、4、5 个'
  return null
}

export const isTaskPolling = (status: FissionTaskStatus): boolean =>
  ['analysis_queued', 'analyzing', 'planning', 'generating'].includes(status)

export const getValidationSummary = (items: ValidationViolation[]) => {
  const errors = items.filter((item) => item.level === 'error').length
  const warnings = items.filter((item) => item.level === 'warn').length
  return { errors, warnings, blocked: errors > 0 }
}

export const isPlanGeneratable = (item: FissionPlanItem): boolean => {
  const { plan } = item
  if (getValidationSummary(plan.validation ?? []).blocked || plan.status === 'blocked') return false
  if (['queued', 'processing'].includes(plan.status)) return false
  if (plan.status === 'succeeded' && !plan.promptDirty) return false
  return ['draft', 'failed', 'succeeded'].includes(plan.status)
}

export const selectBatchGeneratablePlans = (items: FissionPlanItem[]): FissionPlanItem[] =>
  (items ?? []).filter(isPlanGeneratable)

export const downloadFissionAsset = async (assetId: number, filename: string): Promise<void> => {
  const token = useAuthStore.getState().token
  const response = await fetch(getMediaAssetPreviewUrl(assetId), {
    headers: token ? { 'x-token': token } : undefined,
  })
  if (!response.ok) throw new Error(`素材下载失败: HTTP ${response.status}`)
  const contentType = response.headers.get('content-type') ?? ''
  if (!contentType.startsWith('image/')) throw new Error(`素材下载响应不是图片: ${contentType}`)
  const objectUrl = URL.createObjectURL(await response.blob())
  try {
    const anchor = document.createElement('a')
    anchor.href = objectUrl
    anchor.download = filename || `main-image-fission-${assetId}`
    anchor.click()
  } finally {
    URL.revokeObjectURL(objectUrl)
  }
}

export const getSourceAssetsError = (
  product?: number, reference?: number, portrait?: number, signature?: number
): string | null => {
  if (!product || !reference) return '产品白底图和爆款参考图都必须选择'
  if (Boolean(portrait) !== Boolean(signature)) return '启用代言人时，人物画像和签名素材必须同时上传'
  const ids = [product, reference, portrait, signature].filter((id): id is number => id !== undefined)
  if (new Set(ids).size !== ids.length) return '产品、参考、人物和签名不能使用同一素材'
  return null
}
