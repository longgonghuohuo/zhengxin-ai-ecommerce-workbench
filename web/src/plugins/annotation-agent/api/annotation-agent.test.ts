import { beforeEach, describe, expect, it, vi } from 'vitest'
import service from '@/lib/axios'
import { exportAnnotations, getSourceAgents } from './annotation-agent'

vi.mock('@/lib/axios', () => ({
  default: { get: vi.fn(), post: vi.fn() },
}))

describe('annotation export response', () => {
  beforeEach(() => vi.clearAllMocks())

  it('returns a real attachment blob', async () => {
    const blob = new Blob(['feedback'])
    vi.mocked(service.post).mockResolvedValue({
      data: blob,
      headers: { 'content-disposition': 'attachment; filename=feedback.json' },
    } as never)

    await expect(
      exportAnnotations({ page: 1, pageSize: 100, format: 'json', scope: 'turn' })
    ).resolves.toBe(blob)
  })

  it('does not download a business error as a file', async () => {
    vi.mocked(service.post).mockResolvedValue({
      data: new Blob([JSON.stringify({ code: 7, msg: '没有可导出的组织范围' })], {
        type: 'application/json',
      }),
      headers: {},
    } as never)

    await expect(
      exportAnnotations({ page: 1, pageSize: 100, format: 'excel', scope: 'full' })
    ).rejects.toThrow('没有可导出的组织范围')
  })

  it('accepts a valid JSON export when content-disposition is not exposed', async () => {
    const blob = new Blob([JSON.stringify({ exportedAt: '2026-08-21T00:00:00Z' })], {
      type: 'application/json',
    })
    vi.mocked(service.post).mockResolvedValue({ data: blob, headers: {} } as never)

    await expect(
      exportAnnotations({ page: 1, pageSize: 100, format: 'json', scope: 'full' })
    ).resolves.toBe(blob)
  })
})

describe('annotation source agent summaries', () => {
  beforeEach(() => vi.clearAllMocks())

  it('uses the plugin-safe summary endpoint and normalizes an empty response', async () => {
    vi.mocked(service.get).mockResolvedValue(null as never)

    await expect(getSourceAgents()).resolves.toEqual([])
    expect(service.get).toHaveBeenCalledWith('/annotationAgent/getSourceAgents')
  })
})
