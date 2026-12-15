import { act, renderHook, waitFor } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { afterEach, expect, it, vi } from 'vitest'
import type { ReactNode } from 'react'
import { makeQueryClient } from '@/test/render'
import { useAuthStore } from '@/store/auth.store'
import type { UserInfo } from '@/features/auth/types'
import type { PageResult } from '@/types'
import type { StyleTable } from '../types'
import { useStyleTables } from './use-style-clone'

const state = vi.hoisted(() => ({ list: vi.fn() }))
vi.mock('../api', () => ({ getStyleTableList: state.list }))
afterEach(() => {
  useAuthStore.setState({ user: null })
  state.list.mockReset()
})

it('does not expose cached private styles after an organization switch', async () => {
  const client = makeQueryClient()
  const user = { ID: 11, org_id: 1 } as UserInfo
  useAuthStore.setState({ user })
  let finishSecond: (value: PageResult<StyleTable>) => void = () => {
    throw new Error('second query has not started')
  }
  state.list
    .mockResolvedValueOnce({
      list: [{ ID: 1, name: '组织 A 私有' }],
      total: 1,
      page: 1,
      pageSize: 12,
    })
    .mockImplementationOnce(
      () =>
        new Promise<PageResult<StyleTable>>((resolve) => {
          finishSecond = resolve
        })
    )
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  const { result, unmount } = renderHook(() => useStyleTables({ page: 1, pageSize: 12 }), { wrapper })
  await waitFor(() => expect(result.current.data?.list[0].name).toBe('组织 A 私有'))
  act(() => useAuthStore.setState({ user: { ...user, org_id: 2 } }))
  expect(result.current.data).toBeUndefined()
  await waitFor(() => expect(state.list).toHaveBeenCalledTimes(2))
  act(() => finishSecond({ list: [], total: 0, page: 1, pageSize: 12 }))
  await waitFor(() => expect(result.current.data?.list).toEqual([]))
  unmount()
  client.clear()
})
