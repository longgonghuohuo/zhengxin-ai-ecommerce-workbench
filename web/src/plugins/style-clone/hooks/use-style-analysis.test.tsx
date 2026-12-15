import type { ReactNode } from 'react'
import { act, renderHook, waitFor } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { afterEach, expect, it, vi } from 'vitest'
import { toast } from 'sonner'
import { makeQueryClient } from '@/test/render'
import { useAnalyzeReference } from './use-style-clone'
const analyzeReference = vi.hoisted(() => vi.fn())
vi.mock('../api', () => ({ analyzeReference }))
vi.mock('sonner', () => ({ toast: { error: vi.fn() } }))
afterEach(() => vi.restoreAllMocks())
it('leaves pending after an upstream failure and permits a successful retry', async () => {
  const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
  let rejectRequest!: (reason: Error) => void
  analyzeReference.mockImplementationOnce(
    () =>
      new Promise((_resolve, reject) => {
        rejectRequest = reject
      })
  )
  const client = makeQueryClient()
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  const { result, unmount } = renderHook(() => useAnalyzeReference(), { wrapper })
  const input = { imageUrls: ['a', 'b', 'c'] }
  act(() => result.current.mutate(input))
  await waitFor(() => expect(result.current.isPending).toBe(true))
  act(() => rejectRequest(new Error('默认视觉模型不可用')))
  await waitFor(() => expect(result.current.isError).toBe(true))
  expect(result.current.isPending).toBe(false)
  expect(result.current.data).toBeUndefined()
  expect(toast.error).toHaveBeenCalledWith('默认视觉模型不可用')
  expect(warn).toHaveBeenCalled()
  analyzeReference.mockResolvedValueOnce({ analysisProof: 'verified-retry' })
  act(() => result.current.mutate(input))
  await waitFor(() => expect(result.current.isSuccess).toBe(true))
  expect(result.current.isError).toBe(false)
  expect(result.current.data).toMatchObject({ analysisProof: 'verified-retry' })
  unmount()
  client.clear()
})
