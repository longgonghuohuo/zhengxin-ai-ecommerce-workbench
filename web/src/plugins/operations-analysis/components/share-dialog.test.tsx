import { useState } from 'react'
import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import type { ShareItem } from '../types'
import { ShareDialog } from './share-dialog'

const mocks = vi.hoisted(() => ({
  createProjectShare: vi.fn(),
  createConversationShare: vi.fn(),
  revokeShare: vi.fn(),
}))
vi.mock('../api', () => mocks)
const scope = { orgID: 11, tenantID: 3, userID: 7 }
const target = { scope: 'project' as const, projectID: 21, title: '测试项目' }
const share: ShareItem = {
  id: 1,
  scope: 'project',
  token: 'config-token',
  shareURL: '/operations-analysis/share?token=config-token',
  expiresAt: '2026-09-29T12:00:00Z',
  createdAt: '2026-09-22T12:00:00Z',
}
beforeEach(() => {
  vi.resetAllMocks()
  mocks.createProjectShare.mockResolvedValue(share)
  mocks.revokeShare.mockResolvedValue(undefined)
})

describe('项目分享内容选择', () => {
  it('生成期间及成功后锁定选择，撤销后可重新选择', async () => {
    let resolve!: (value: ShareItem) => void
    mocks.createProjectShare.mockReturnValue(
      new Promise<ShareItem>((done) => {
        resolve = done
      })
    )
    renderWithProviders(<ShareDialog scope={scope} target={target} open onOpenChange={vi.fn()} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(screen.getByRole('radio', { name: '仅小组配置' }))
    await user.click(screen.getByRole('button', { name: '生成分享链接' }))
    await waitFor(() =>
      expect(screen.getByRole('radio', { name: '小组配置和我的聊天记录' })).toBeDisabled()
    )
    await act(async () => resolve(share))
    expect(await screen.findByDisplayValue(/config-token/)).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: '仅小组配置' })).toBeChecked()
    expect(screen.getByRole('radio', { name: '小组配置和我的聊天记录' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: '撤销这条链接' }))
    await waitFor(() =>
      expect(screen.getByRole('radio', { name: '小组配置和我的聊天记录' })).toBeEnabled()
    )
    expect(screen.queryByDisplayValue(/config-token/)).not.toBeInTheDocument()
  })

  it('关闭后再次打开恢复默认分享范围并清除旧链接', async () => {
    function Harness() {
      const [open, setOpen] = useState(true)
      return (
        <>
          <button onClick={() => setOpen(true)}>重新分享</button>
          <ShareDialog scope={scope} target={target} open={open} onOpenChange={setOpen} />
        </>
      )
    }
    renderWithProviders(<Harness />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(screen.getByRole('radio', { name: '仅小组配置' }))
    await user.click(screen.getByRole('button', { name: '生成分享链接' }))
    await user.click(await screen.findByRole('button', { name: '完成' }))
    await user.click(screen.getByRole('button', { name: '重新分享' }))
    expect(screen.getByRole('radio', { name: '小组配置和我的聊天记录' })).toBeChecked()
    expect(screen.queryByDisplayValue(/config-token/)).not.toBeInTheDocument()
  })

  it('生成失败保留选择并允许重试，不展示旧链接', async () => {
    const warning = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    try {
      mocks.createProjectShare.mockRejectedValueOnce(new Error('测试网络失败'))
      renderWithProviders(<ShareDialog scope={scope} target={target} open onOpenChange={vi.fn()} />)
      const user = userEvent.setup({ pointerEventsCheck: 0 })
      await user.click(screen.getByRole('radio', { name: '仅小组配置' }))
      await user.click(screen.getByRole('button', { name: '生成分享链接' }))
      await waitFor(() => expect(warning).toHaveBeenCalled())
      expect(screen.getByRole('radio', { name: '仅小组配置' })).toBeChecked()
      expect(screen.queryByDisplayValue(/config-token/)).not.toBeInTheDocument()
      await user.click(screen.getByRole('button', { name: '生成分享链接' }))
      expect(await screen.findByDisplayValue(/config-token/)).toBeInTheDocument()
    } finally {
      warning.mockRestore()
    }
  })

  it('单对话分享不显示小组配置选择', () => {
    renderWithProviders(
      <ShareDialog
        scope={scope}
        target={{ ...target, scope: 'conversation', memberKey: 'leader', sessionID: 'session-id' }}
        open
        onOpenChange={vi.fn()}
      />
    )
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '分享这段对话' })).toBeInTheDocument()
  })
})
