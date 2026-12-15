import { beforeEach, expect, it, vi } from 'vitest'
import { analyzeProduct, analyzeReference } from './style-clone'
const post = vi.hoisted(() => vi.fn())
vi.mock('@/lib/axios', () => ({ default: { post } }))
beforeEach(() => post.mockResolvedValue({}))
it('allows the server analysis deadlines to finish without an earlier browser timeout', async () => {
  await analyzeReference({ imageUrls: ['a', 'b', 'c'] })
  await analyzeProduct({ imageUrls: ['p'] })
  expect(post.mock.calls[0][2]?.timeout).toBeGreaterThan(240_000)
  expect(post.mock.calls[1][2]?.timeout).toBeGreaterThan(180_000)
})
