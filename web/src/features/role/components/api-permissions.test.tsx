import { act, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Role } from '../types'

const apiMocks = vi.hoisted(() => ({
  getAllApis: vi.fn(),
  getRoleApis: vi.fn(),
}))
vi.mock('../api', () => apiMocks)
import { ApiPermissions } from './ApiPermissions'

const parentRole: Role = { authorityId: 8886, authorityName: '客户-陪跑AI负责人', parentId: 0, defaultRouter: 'dashboard' }
const childRole: Role = { authorityId: 98881, authorityName: '陪跑团队员工', parentId: 8886, defaultRouter: 'dashboard' }

describe('ApiPermissions', () => {
  beforeEach(() => {
    apiMocks.getAllApis.mockResolvedValue({
      apis: [
        { ID: 1, path: '/one', method: 'GET', apiGroup: '测试' },
        { ID: 2, path: '/two', method: 'POST', apiGroup: '测试' },
      ],
    })
  })

  it('忽略已切换角色的迟到API权限响应', async () => {
    const resolvers = new Map<number, (value: unknown) => void>()
    apiMocks.getRoleApis.mockImplementation(
      ({ authorityId }: { authorityId: number }) => new Promise((resolve) => resolvers.set(authorityId, resolve))
    )
    const { rerender } = render(<ApiPermissions role={parentRole} onSave={vi.fn()} />)
    await waitFor(() => expect(resolvers.has(parentRole.authorityId)).toBe(true))
    rerender(<ApiPermissions role={childRole} onSave={vi.fn()} />)
    await waitFor(() => expect(resolvers.has(childRole.authorityId)).toBe(true))
    await act(async () => {
      resolvers.get(childRole.authorityId)?.({ paths: [{ path: '/one', method: 'GET' }] })
    })
    expect(await screen.findByText('已选择 1 个API')).toBeInTheDocument()
    await act(async () => {
      resolvers.get(parentRole.authorityId)?.({
        paths: [
          { path: '/one', method: 'GET' },
          { path: '/two', method: 'POST' },
        ],
      })
    })
    expect(screen.getByText('已选择 1 个API')).toBeInTheDocument()
    expect(screen.queryByText('已选择 2 个API')).not.toBeInTheDocument()
  })
})
