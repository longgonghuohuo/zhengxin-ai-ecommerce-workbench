import { beforeEach, describe, expect, it, vi } from 'vitest'
import service from '@/lib/axios'
import { analyzeNeigongTask, analyzeProduct } from './product-analysis'

vi.mock('@/lib/axios', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
}))

describe('product analysis API adapter', () => {
  beforeEach(() => vi.clearAllMocks())

  it('sends generic analysis only through the Nuwa axios client', async () => {
    vi.mocked(service.post).mockResolvedValue({ module: 'market', result: 'report' })
    const form = new FormData()
    form.append('module', 'market')
    const signal = new AbortController().signal

    await expect(analyzeProduct(form, signal)).resolves.toEqual({
      module: 'market',
      result: 'report',
    })
    expect(service.post).toHaveBeenCalledWith(
      '/productAnalysis/analyze',
      form,
      expect.objectContaining({ signal, donNotShowError: true })
    )
  })

  it('preserves the inner-diagnosis failure envelope for the existing retry state machine', async () => {
    vi.mocked(service.post).mockRejectedValue({
      message: '模型响应超时，请重试',
      data: {
        ok: false,
        code: 'MODEL_TIMEOUT',
        error: '模型响应超时，请重试',
        retryable: true,
      },
    })

    await expect(
      analyzeNeigongTask({ task: 'review-taxonomy' })
    ).resolves.toEqual({
      ok: false,
      code: 'MODEL_TIMEOUT',
      error: '模型响应超时，请重试',
      retryable: true,
    })
    expect(service.post).toHaveBeenCalledWith(
      '/productAnalysis/analyzeNeigong',
      { task: { task: 'review-taxonomy' } },
      expect.objectContaining({ donNotShowLoading: true })
    )
  })

  it('rethrows unclassified Nuwa failures so the original client keeps its retryable network path', async () => {
    const failure = new Error('gateway timeout')
    vi.mocked(service.post).mockRejectedValue(failure)
    await expect(analyzeNeigongTask({ task: 'review-taxonomy' })).rejects.toBe(failure)
  })
})
