import { z } from 'zod'
export const categoryValues = [
  'auto',
  'general',
  'jewelry',
  'hardware',
  'beauty',
  'electronics',
  'footwear',
  'apparel_flat',
] as const
export const requirementsSchema = z.object({
  category: z.enum(categoryValues),
  aspectRatio: z.enum(['1:1', '2:3', '3:2']),
  shadow: z.enum(['none', 'soft']),
  requirements: z.string().max(2000),
})
export type Requirements = z.infer<typeof requirementsSchema>
export const defaultRequirements: Requirements = {
  category: 'auto',
  aspectRatio: '1:1',
  shadow: 'none',
  requirements: '',
}
export const categoryLabels: Record<string, string> = {
  auto: '自动识别',
  general: '通用商品',
  jewelry: '珠宝饰品',
  hardware: '五金工具',
  beauty: '美妆个护',
  electronics: '家电 3C 数码',
  footwear: '鞋类',
  apparel_flat: '服装平铺',
}
export const categoryLabel = (value: string) => categoryLabels[value] ?? value
