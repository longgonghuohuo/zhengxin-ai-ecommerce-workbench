import { ASPECT_RATIO_OPTIONS, type AspectRatio } from '../types'

// 每个预设比例的数值(宽/高)，用于把按钮画成「真实比例」缩略形状 + 跟随原图就近吸附
export const RATIO_VALUE: Record<AspectRatio, number> = {
  '1:1': 1,
  '5:4': 1.25,
  '4:5': 0.8,
  '4:3': 4 / 3,
  '3:4': 0.75,
  '3:2': 1.5,
  '2:3': 2 / 3,
  '16:9': 16 / 9,
  '9:16': 9 / 16,
  '21:9': 21 / 9,
}

/** 把任意真实宽高比就近吸附到受支持的预设(后端只认预设尺寸) */
export function nearestAspectPreset(ratio: number): AspectRatio {
  let best: AspectRatio = '1:1'
  let bestDiff = Infinity
  for (const opt of ASPECT_RATIO_OPTIONS) {
    const diff = Math.abs(RATIO_VALUE[opt.value] - ratio)
    if (diff < bestDiff) {
      bestDiff = diff
      best = opt.value
    }
  }
  return best
}

/** 把选择值(可为 'auto'=跟随原图)解析成最终下发的预设比例 */
export function resolveAspectRatio(value: AspectRatio | 'auto', sourceRatio?: number | null): AspectRatio {
  if (value !== 'auto') return value
  if (!sourceRatio || !isFinite(sourceRatio) || sourceRatio <= 0) return '1:1'
  return nearestAspectPreset(sourceRatio)
}
