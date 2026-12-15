import { z } from 'zod'
export const requirementsSchema = z.object({
  name: z.string().max(120),
  specification: z.string().max(500),
  aspectRatio: z.enum(['1:1', '2:3', '3:2']),
  includeText: z.boolean(),
  platform: z.string().max(80),
  theme: z.string().max(120),
  style: z.string().max(300),
  requirements: z.string().max(2000),
})
export type Requirements = z.infer<typeof requirementsSchema>
export const defaultRequirements: Requirements = {
  name: '',
  specification: '',
  aspectRatio: '1:1',
  includeText: true,
  platform: '',
  theme: '',
  style: '',
  requirements: '',
}
