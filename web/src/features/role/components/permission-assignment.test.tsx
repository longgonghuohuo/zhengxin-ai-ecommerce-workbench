import { forwardRef, useImperativeHandle } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Role } from '../types'

const saveMenuPermissions = vi.fn(async () => true)
const saveApiPermissions = vi.fn(async () => true)
const saveDataPermissions = vi.fn(async () => true)

vi.mock('./MenuPermissions', () => ({
  MenuPermissions: forwardRef(function MockMenuPermissions(_, ref) {
    useImperativeHandle(ref, () => ({ save: saveMenuPermissions }))
    return <div>菜单面板</div>
  }),
}))
vi.mock('./ApiPermissions', () => ({
  ApiPermissions: forwardRef(function MockApiPermissions(_, ref) {
    useImperativeHandle(ref, () => ({ save: saveApiPermissions }))
    return <div>API面板</div>
  }),
}))
vi.mock('./DataPermissions', () => ({
  DataPermissions: forwardRef(function MockDataPermissions(_, ref) {
    useImperativeHandle(ref, () => ({ save: saveDataPermissions }))
    return <div>资源面板</div>
  }),
}))

import { PermissionAssignment } from './PermissionAssignment'

const role: Role = {
  authorityId: 8886,
  authorityName: '客户-陪跑AI负责人',
  parentId: 0,
  defaultRouter: 'dashboard',
}

describe('PermissionAssignment', () => {
  it('切换权限标签时不自动保存当前标签', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<PermissionAssignment role={role} open onOpenChange={vi.fn()} />)
    await user.click(screen.getByRole('tab', { name: 'API权限' }))
    expect(screen.getByText('API面板')).toBeInTheDocument()
    expect(saveMenuPermissions).not.toHaveBeenCalled()
    expect(saveApiPermissions).not.toHaveBeenCalled()
    expect(saveDataPermissions).not.toHaveBeenCalled()
  })
})
