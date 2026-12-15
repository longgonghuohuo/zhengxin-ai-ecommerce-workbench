export const MAX_IMAGES = 4
/** 把第 index 张移到最前，成为主视角；其余相对顺序不变。 */
export function makePrimary<T>(items: T[], index: number): T[] {
  if (index <= 0 || index >= items.length) return items
  return [items[index], ...items.filter((_, i) => i !== index)]
}
export function removeAt<T>(items: T[], index: number): T[] {
  return items.filter((_, i) => i !== index)
}
export function inputError(assetIds: number[]): string | undefined {
  if (!assetIds.length) return `请上传同一商品的 1–${MAX_IMAGES} 张图片`
  if (assetIds.length > MAX_IMAGES) return `最多 ${MAX_IMAGES} 张图片`
  if (new Set(assetIds).size !== assetIds.length) return '图片重复，请移除重复项'
  return undefined
}
