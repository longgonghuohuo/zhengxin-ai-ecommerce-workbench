import { createElement } from 'react'
import { waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { OrganizationTree } from './OrganizationTree'

const { getOrganizationalTree } = vi.hoisted(() => ({
  getOrganizationalTree: vi.fn(),
}))

vi.mock('../api', () => ({
  getOrganizationalTree,
  createOrganizational: vi.fn(),
  updateOrganizational: vi.fn(),
  deleteOrganizational: vi.fn(),
  setOrgBranding: vi.fn(),
}))

describe('OrganizationTree 余额刷新', () => {
  beforeEach(() => {
    getOrganizationalTree.mockReset()
    getOrganizationalTree.mockResolvedValue([])
  })

  it('余额刷新键变化后重新获取组织树', async () => {
    const { rerender } = renderWithProviders(createElement(OrganizationTree, { refreshKey: 0 }))

    await waitFor(() => expect(getOrganizationalTree).toHaveBeenCalledTimes(1))

    rerender(createElement(OrganizationTree, { refreshKey: 1 }))

    await waitFor(() => expect(getOrganizationalTree).toHaveBeenCalledTimes(2))
  })
})
