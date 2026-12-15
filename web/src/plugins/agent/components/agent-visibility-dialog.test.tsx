import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { AgentVisibilityDialog } from './agent-visibility-dialog'
import type { AgentVisibilityScope } from '../types/agent'

const onOpenChange = vi.fn()
const onConfirm = vi.fn()

function renderDialog(overrides: Partial<{
  currentScope: AgentVisibilityScope
  currentIsPublic: boolean
  isSuperAdmin: boolean
  variant: 'post-create' | 'manage'
}> = {}) {
  return renderWithProviders(
    <AgentVisibilityDialog
      open
      onOpenChange={onOpenChange}
      agentUUID="uuid-1"
      currentScope={overrides.currentScope ?? 'organization'}
      currentIsPublic={overrides.currentIsPublic ?? false}
      isSuperAdmin={overrides.isSuperAdmin ?? false}
      isSaving={false}
      onConfirm={onConfirm}
      variant={overrides.variant ?? 'manage'}
    />
  )
}

beforeEach(() => {
  onOpenChange.mockReset()
  onConfirm.mockReset()
})

describe('AgentVisibilityDialog', () => {
  it('档位未变更时点保存只关弹窗，不发起保存', async () => {
    renderDialog({ currentScope: 'organization' })
    await userEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(onConfirm).not.toHaveBeenCalled()
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('切到仅自己可见后保存，回传 private 且关闭链接', async () => {
    renderDialog({ currentScope: 'organization' })
    await userEvent.click(screen.getByRole('radio', { name: /仅自己可见/ }))
    await userEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(onConfirm).toHaveBeenCalledWith({ visibilityScope: 'private', isPublic: false })
  })

  it('未持久化前链接的复制按钮禁用并提示保存后生效', async () => {
    renderDialog({ currentScope: 'organization', currentIsPublic: false })
    await userEvent.click(screen.getByRole('radio', { name: /互联网获得链接的人可见/ }))
    expect(screen.getByRole('button', { name: /复制/ })).toBeDisabled()
    expect(screen.getByText(/保存后链接才会生效/)).toBeInTheDocument()
  })

  it('已持久化（isPublic=true）时复制按钮可用', () => {
    renderDialog({ currentScope: 'organization', currentIsPublic: true })
    expect(screen.getByRole('button', { name: /复制/ })).toBeEnabled()
  })

  it('platform 档不预选任何档位，超管直接点保存不会静默降级', async () => {
    renderDialog({ currentScope: 'platform', isSuperAdmin: true })
    expect(screen.queryByRole('radio', { checked: true })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(onConfirm).not.toHaveBeenCalled()
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('非超管的 platform 档：前两档禁用，选链接档只回传 isPublic 且保持 platform', async () => {
    renderDialog({ currentScope: 'platform', isSuperAdmin: false })
    expect(screen.getByRole('radio', { name: /仅自己可见/ })).toBeDisabled()
    expect(screen.getByRole('radio', { name: /组织成员都能在后台/ })).toBeDisabled()
    await userEvent.click(screen.getByRole('radio', { name: /互联网获得链接的人可见/ }))
    await userEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(onConfirm).toHaveBeenCalledWith({ visibilityScope: 'platform', isPublic: true })
  })
})
