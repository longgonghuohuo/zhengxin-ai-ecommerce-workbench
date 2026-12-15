import { act, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Role } from '../types'

const apiMocks = vi.hoisted(() => ({
  getBaseMenuTree: vi.fn(),
  getRoleMenus: vi.fn(),
  updateRole: vi.fn(),
}))
vi.mock('../api', () => apiMocks)
import { MenuPermissions } from './MenuPermissions'

const parentRole: Role = { authorityId: 8886, authorityName: '客户-陪跑AI负责人', parentId: 0, defaultRouter: 'dashboard' }
const childRole: Role = { authorityId: 98881, authorityName: '陪跑团队员工', parentId: 8886, defaultRouter: 'dashboard' }

describe('MenuPermissions', () => {
  beforeEach(() => {
    apiMocks.getBaseMenuTree.mockResolvedValue({
      menus: [
        { ID: 1, name: 'dashboard', meta: { title: '仪表盘' } },
        { ID: 2, name: 'workspace', meta: { title: '工作台' } },
      ],
    })
  })

  it('忽略已切换角色的迟到权限响应', async () => {
    const resolvers = new Map<number, (value: unknown) => void>()
    apiMocks.getRoleMenus.mockImplementation(
      ({ authorityId }: { authorityId: number }) => new Promise((resolve) => resolvers.set(authorityId, resolve))
    )
    const { rerender } = render(<MenuPermissions role={parentRole} onSave={vi.fn()} />)
    await waitFor(() => expect(resolvers.has(parentRole.authorityId)).toBe(true))
    rerender(<MenuPermissions role={childRole} onSave={vi.fn()} />)
    await waitFor(() => expect(resolvers.has(childRole.authorityId)).toBe(true))
    await act(async () => {
      resolvers.get(childRole.authorityId)?.({ menus: [{ ID: 1, name: 'dashboard', meta: { title: '仪表盘' } }] })
    })
    expect(await screen.findByText('已选择 1 个菜单')).toBeInTheDocument()
    await act(async () => {
      resolvers.get(parentRole.authorityId)?.({
        menus: [
          { ID: 1, name: 'dashboard', meta: { title: '仪表盘' } },
          { ID: 2, name: 'workspace', meta: { title: '工作台' } },
        ],
      })
    })
    expect(screen.getByText('已选择 1 个菜单')).toBeInTheDocument()
    expect(screen.queryByText('已选择 2 个菜单')).not.toBeInTheDocument()
  })
})
