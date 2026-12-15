import type { CreateDetailPageTaskRequest, ProductSetItem } from '../types'

export const getProductSetValidationError = (
  items: ProductSetItem[],
  maxTotal: number,
  maxPerRole: number
): string => {
  if (items.length === 0) return '请至少选择一种图片类型'
  const roles = new Set<string>()
  let total = 0
  for (const item of items) {
    if (roles.has(item.code)) return '同一种图片类型不能重复添加'
    roles.add(item.code)
    if (!Number.isInteger(item.count) || item.count < 1 || item.count > maxPerRole)
      return `每类图片需选择 1–${maxPerRole} 张`
    total += item.count
  }
  return total > maxTotal ? `每组最多生成 ${maxTotal} 张图` : ''
}

/** Each mode carries only the fields its server contract accepts. */
export const buildGenerationRequest = (
  input: CreateDetailPageTaskRequest
): CreateDetailPageTaskRequest => {
  const common = { mode: input.mode, productAssetIds: input.productAssetIds, prompt: input.prompt }
  if (input.mode === 'reference')
    return { ...common, referenceAssetIds: input.referenceAssetIds ?? [] }
  const settings = {
    ...common,
    platform: input.platform,
    language: input.language,
    sellingPoints: input.sellingPoints,
  }
  if (input.mode === 'product_set')
    return { ...settings, productSetItems: input.productSetItems ?? [] }
  return { ...settings, moduleCodes: input.moduleCodes ?? [] }
}
