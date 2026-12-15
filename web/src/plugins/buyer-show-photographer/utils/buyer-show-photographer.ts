import type {
  BuyerShowPhotographerTaskStatus,
  BuyerShowScene,
  BuyerShowSceneOption,
} from '../types'

const SUPPORTED_IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])
const MAX_IMAGE_BYTES = 20 * 1024 * 1024

/** 后端 model.OutputCount 的镜像；仅在 config 尚未返回时兜底使用 */
export const BUYER_SHOW_OUTPUT_COUNT = 4

/** config 未加载时的场景兜底文案，保证选择器不会空白 */
export const SCENE_FALLBACK_LABELS: Record<BuyerShowScene, string> = {
  home_lifestyle: '居家使用',
  commute: '通勤随拍',
  unboxing: '桌面开箱',
  handheld_detail: '手持细节',
  outdoor_lifestyle: '户外生活',
}

export const getSceneLabel = (scene?: BuyerShowScene): string =>
  scene ? (SCENE_FALLBACK_LABELS[scene] ?? '买家秀') : '买家秀'

/** getConfig 尚未返回时先渲染出选择器，避免首屏出现空白的场景区 */
export const FALLBACK_SCENE_OPTIONS: BuyerShowSceneOption[] = [
  { value: 'home_lifestyle', label: '居家使用', description: '客厅、卧室或餐桌等真实家居环境' },
  { value: 'commute', label: '通勤随拍', description: '地铁、公交、写字楼或街边的随手记录' },
  { value: 'unboxing', label: '桌面开箱', description: '书桌或餐桌俯拍，包装与配件自然摆放' },
  { value: 'handheld_detail', label: '手持细节', description: '手部持握展示材质、做工与真实尺寸' },
  {
    value: 'outdoor_lifestyle',
    label: '户外生活',
    description: '公园、露营、街道或海边的真实光线',
  },
]

export const getUploadValidationError = (
  currentCount: number,
  files: File[],
  maxCount: number
): string | undefined => {
  if (files.length === 0) return '请选择图片文件'
  if (currentCount + files.length > maxCount) return `最多只能选择 ${maxCount} 张图片`
  if (files.some((file) => !SUPPORTED_IMAGE_TYPES.has(file.type))) {
    return '仅支持 JPG、PNG、WebP 图片'
  }
  if (files.some((file) => file.size > MAX_IMAGE_BYTES)) return '单张图片不能超过 20 MB'
  return undefined
}

export const getTaskProgress = (completed: number, total: number): number => {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((completed / total) * 100)))
}

export const TASK_STATUS_META: Record<
  BuyerShowPhotographerTaskStatus,
  { label: string; className: string }
> = {
  queued: { label: '等待生成', className: 'bg-stone-100 text-stone-700' },
  generating: { label: '生成中', className: 'bg-orange-100 text-orange-800' },
  partial_succeeded: { label: '部分完成', className: 'bg-sky-100 text-sky-800' },
  succeeded: { label: '全部完成', className: 'bg-emerald-100 text-emerald-800' },
  failed: { label: '生成失败', className: 'bg-red-100 text-red-700' },
}
