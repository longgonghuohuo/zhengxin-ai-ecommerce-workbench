import type { PropsWithChildren } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { generateAllFissionPlans } from '@/plugins/main-image-fission/api'
import {
  MAIN_IMAGE_FISSION_QUERY_KEY,
  useGenerateAllFissionPlans,
} from '@/plugins/main-image-fission/hooks/use-main-image-fission'

vi.mock('@/store/auth.store', () => ({
  useAuthStore: (selector: (state: { user: { org_id: number } }) => unknown) =>
    selector({ user: { org_id: 9 } }),
}))

vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}))

vi.mock('@/plugins/main-image-fission/api', () => ({
  createFissionPlans: vi.fn(),
  createFissionTask: vi.fn(),
  deleteFissionTask: vi.fn(),
  generateAllFissionPlans: vi.fn(),
  generateFissionPlan: vi.fn(),
  getFissionConfig: vi.fn(),
  getFissionTask: vi.fn(),
  getFissionTasks: vi.fn(),
  retryFissionPlan: vi.fn(),
  retryFissionTask: vi.fn(),
  updateFissionPlanPrompt: vi.fn(),
}))

describe('useFissionMutation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(console, 'warn').mockImplementation(() => undefined)
  })

  it('mutation 失败后仍使任务缓存失效，以恢复服务端已部分持久化的状态', async () => {
    vi.mocked(generateAllFissionPlans).mockRejectedValueOnce(new Error('部分方案入队失败'))
    const queryClient = new QueryClient({
      defaultOptions: { mutations: { retry: false }, queries: { retry: false } },
    })
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries')
    const wrapper = ({ children }: PropsWithChildren) => (
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    )
    const { result } = renderHook(() => useGenerateAllFissionPlans(), { wrapper })

    await expect(result.current.mutateAsync(17)).rejects.toThrow('部分方案入队失败')
    await waitFor(() => {
      expect(invalidate).toHaveBeenCalledWith({
        queryKey: [MAIN_IMAGE_FISSION_QUERY_KEY, 9],
      })
    })
  })
})
