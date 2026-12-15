import { afterEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render'
import { useAuthStore } from '@/store/auth.store'
import type { UserInfo } from '@/features/auth/types'
import { AgentSettingsDialog } from './agent-settings-dialog'

vi.mock('./avatar-picker', () => ({
  DEFAULT_AVATAR: { type: 'emoji', value: '🤖' },
  AvatarPicker: () => <div>头像选择</div>,
}))

const setActiveAuthority = (authorityId: number) => {
  const authority = { authorityId, authorityName: `role-${authorityId}` }
  const user: UserInfo = {
    ID: authorityId,
    UUID: `user-${authorityId}`,
    userName: `user-${authorityId}`,
    nickName: `role-${authorityId}`,
    headerImg: '',
    authorityId,
    authority,
    authorities: [authority],
  }
  useAuthStore.setState({ user })
}

const renderSettings = () =>
  renderWithProviders(
    <AgentSettingsDialog
      open
      onOpenChange={vi.fn()}
      name="测试智能体"
      categoryOptions={[{ value: '10', label: '电商经营', icon: '🛒' }]}
      onSave={vi.fn()}
    />
  )

afterEach(() => {
  useAuthStore.setState({ user: null })
})

describe('AgentSettingsDialog category permission boundary', () => {
  it.each([1112, 8886, 9999])(
    'authorityID=%s can classify agents without platform controls',
    (authorityID) => {
      setActiveAuthority(authorityID)
      renderSettings()

      expect(screen.getByText('智能体分类')).toBeInTheDocument()
      expect(screen.getByText('一级分类')).toBeInTheDocument()
      expect(screen.queryByText('平台展示设置')).not.toBeInTheDocument()
      expect(screen.queryByText('设为推荐')).not.toBeInTheDocument()
    }
  )

  it('superadmin keeps category and platform controls', () => {
    setActiveAuthority(888)
    renderSettings()

    expect(screen.getByText('智能体分类')).toBeInTheDocument()
    expect(screen.getByText('平台展示设置')).toBeInTheDocument()
    expect(screen.getByText('设为推荐')).toBeInTheDocument()
  })

  it.each([8881, 9527, 98881, 99990])(
    'authorityID=%s cannot access category controls',
    (authorityID) => {
      setActiveAuthority(authorityID)
      renderSettings()

      expect(screen.queryByText('智能体分类')).not.toBeInTheDocument()
      expect(screen.queryByText('平台展示设置')).not.toBeInTheDocument()
    }
  )
})
