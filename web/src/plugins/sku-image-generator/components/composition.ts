import type { SKUComponent } from '../types'
export function removeComponent(items: SKUComponent[], index: number): SKUComponent[] {
  return items
    .filter((_, i) => i !== index)
    .map((c) => {
      if (c.role !== 'reference') return c
      if (c.referenceTo === index + 1) return { ...c, referenceTo: 0 } // Require reassignment; never silently add a sale unit.
      return { ...c, referenceTo: c.referenceTo > index + 1 ? c.referenceTo - 1 : c.referenceTo }
    })
}
export function compositionError(items: SKUComponent[]): string | undefined {
  if (!items.length || items.length > 8) return '请上传 1–8 张产品图'
  for (const [i, c] of items.entries()) {
    if (c.role === 'reference') {
      const target = items[c.referenceTo - 1]
      if (!target || target.role === 'reference' || c.referenceTo === i + 1)
        return `请为图片 ${i + 1} 选择对应商品`
    } else if (!Number.isInteger(c.quantity) || c.quantity < 1 || c.quantity > 20)
      return '商品或套装数量应为 1–20 的整数'
  }
  if (!items.some((c) => c.role !== 'reference')) return '至少需要一个商品组成部分'
  return undefined
}
