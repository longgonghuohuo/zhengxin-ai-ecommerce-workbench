import { beforeEach, describe, expect, it, vi } from 'vitest'

const { serviceMock } = vi.hoisted(() => ({
  serviceMock: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

vi.mock('@/lib/axios', () => ({ default: serviceMock }))

describe('main image fission API', () => {
  beforeEach(() => {
    serviceMock.post.mockReset()
  })

  it('uses the brief endpoint and preserves the editable brief payload', async () => {
    const api = await import('./main-image-fission')
    const updateFissionPlanBrief = Reflect.get(api, 'updateFissionPlanBrief') as unknown as
      | ((input: Record<string, unknown>) => Promise<unknown>)
      | undefined
    const input = {
      planId: 7,
      textBlocks: [{ role: 'title', content: '清爽洁面', zone: '顶部' }],
      sceneDesc: '深绿色石材台面',
      subjectDesc: '两支商品前后错落',
      composition: '视线从标题落到包装',
      atmosphere: '柔和侧光',
    }
    serviceMock.post.mockResolvedValue({ ID: 7 })

    expect(updateFissionPlanBrief).toBeTypeOf('function')
    await updateFissionPlanBrief?.(input)

    expect(serviceMock.post).toHaveBeenCalledWith(
      '/mainImageFission/updatePlanBrief',
      input
    )
  })
})
