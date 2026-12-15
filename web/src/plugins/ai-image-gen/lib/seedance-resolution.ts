// 视频分辨率档位与计费倍率。Seedance 与后端 seedanceAllowedResolutions /
// videoResolutionMultiplier 保持一致；MiniMax H3 以 768P 为基准，2K 使用 2 倍算力倍率。

export type Resolution = '480p' | '720p' | '1080p' | '4K' | '768P' | '2K'

export const RESOLUTION_POINT_FACTOR: Record<Resolution, number> = {
  '480p': 0.45,
  '720p': 1,
  '1080p': 2.25,
  '4K': 9,
  '768P': 1,
  '2K': 2,
}

const FULL: Resolution[] = ['480p', '720p', '1080p', '4K']
const LITE: Resolution[] = ['480p', '720p']

// 只认已接入的火山 ark 原生模型全名：网关(new-api 等)登记的 seedance 同名模型走别的驱动、
// 不消费 resolution（后端会拒绝显式传入），按名字模糊匹配会给它们展示假选择器。
const ARK_SEEDANCE_RESOLUTIONS: Record<string, Resolution[]> = {
  'doubao-seedance-2-5-260628': LITE,
  'doubao-seedance-2-0-260128': FULL,
  'doubao-seedance-2-0-fast-260128': LITE,
  'doubao-seedance-2-0-mini-260615': LITE,
}

const FIXED_PRICE_VIDEO_RESOLUTIONS: Record<string, Resolution[]> = {
  'MiniMax-H3': ['768P', '2K'],
}

export const isMiniMaxH3Model = (model: string) => model.trim().toLowerCase() === 'minimax-h3'

export const MINIMAX_H3_DURATION_OPTIONS = Array.from({ length: 12 }, (_, index) => index + 4)

// 返回模型可售分辨率档位；空数组 = 不显示分辨率选择器。
export const getResolutionOptions = (model: string): Resolution[] =>
  ARK_SEEDANCE_RESOLUTIONS[model.trim()] ?? FIXED_PRICE_VIDEO_RESOLUTIONS[model.trim()] ?? []
