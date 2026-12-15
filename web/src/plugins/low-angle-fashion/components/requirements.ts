import { z } from 'zod'
export const categoryValues = ['auto', 'general', 'beauty', 'footwear', 'accessories'] as const
export const requirementsSchema = z.object({
  category: z.enum(categoryValues),
  aspectRatio: z.enum(['1:1', '2:3', '3:2']),
  modelStyle: z.enum(['auto', 'female', 'male']),
  outfit: z.enum(['vivid', 'red', 'teal', 'monochrome']),
  pose: z.enum(['wide', 'stride', 'crouch']),
  requirements: z.string().max(2000),
})
export type Requirements = z.infer<typeof requirementsSchema>
export const defaultRequirements: Requirements = {
  category: 'auto',
  aspectRatio: '2:3',
  modelStyle: 'female',
  outfit: 'vivid',
  pose: 'wide',
  requirements: '',
}
export const categoryLabels: Record<string, string> = {
  auto: '自动识别',
  general: '通用商品',
  beauty: '美妆个护',
  footwear: '鞋履',
  accessories: '时尚配饰',
}
export const categoryLabel = (value: string) => categoryLabels[value] ?? value
