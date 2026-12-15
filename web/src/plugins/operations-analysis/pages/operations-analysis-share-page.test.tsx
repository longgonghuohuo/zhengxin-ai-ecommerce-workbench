import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { renderWithProviders } from '@/test/render'
import { OperationsAnalysisSharePage } from './operations-analysis-share-page'

const mocks = vi.hoisted(() => ({
  getSharePreview: vi.fn(),
  importShare: vi.fn(),
  createProjectShare: vi.fn(),
  createConversationShare: vi.fn(),
  revokeShare: vi.fn(),
  getMyShareList: vi.fn(),
}))

vi.mock('../api', () => mocks)
vi.mock('@/store/auth.store', () => ({
  useAuthStore: (
    selector: (state: { user: { ID: number; org_id: number; tenant_id: number } }) => unknown
  ) => selector({ user: { ID: 9, org_id: 22, tenant_id: 4 } }),
}))

function LocationProbe() {
  const location = useLocation()
  return <p data-testid="location">{location.pathname + location.search}</p>
}

beforeEach(() => {
  vi.resetAllMocks()
  mocks.getSharePreview.mockResolvedValue({
    scope: 'conversation',
    expiresAt: '2026-09-17T12:00:00Z',
    project: {
      name: '洗发水上市',
      description: '单对话继承测试',
      memberCount: 6,
      conversationCount: 1,
    },
    members: [{ memberKey: 'leader', name: '组长', description: '协调小组' }],
    conversations: [
      {
        memberKey: 'leader',
        title: '组长主对话',
        createdAt: '2026-09-10T12:00:00Z',
        messages: [
          {
            role: 'user',
            content: [{ type: 'text', text: '请分析这个商品' }],
            createdAt: '2026-09-10T12:00:00Z',
          },
        ],
      },
    ],
  })
  mocks.importShare.mockResolvedValue({
    projectID: 88,
    memberKey: 'leader',
    sessionID: 'imported-session',
    imported: true,
  })
})

describe('运营分析分享接收页', () => {
  it('仅配置分享展示成员且继承后进入没有历史会话的新项目', async () => {
    mocks.getSharePreview.mockResolvedValue({
      scope: 'project',
      includeConversations: false,
      expiresAt: '2026-09-29T12:00:00Z',
      project: { name: '配置分享', description: '', memberCount: 1, conversationCount: 0 },
      members: [{ memberKey: 'leader', name: '项目组长', description: '负责协调分析' }],
      conversations: [],
    })
    mocks.importShare.mockResolvedValue({ projectID: 88, imported: true })
    renderWithProviders(
      <MemoryRouter initialEntries={['/operations-analysis/share?token=config-token']}>
        <Routes>
          <Route path="/operations-analysis/share" element={<OperationsAnalysisSharePage />} />
          <Route path="/operations-analysis" element={<LocationProbe />} />
        </Routes>
      </MemoryRouter>
    )
    expect(await screen.findByText('仅小组配置')).toBeInTheDocument()
    expect(screen.getByText(/这份分享仅包含小组配置，不含聊天记录/)).toBeInTheDocument()
    expect(screen.getByText('项目组长')).toBeInTheDocument()
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(screen.getByRole('button', { name: '继承到我的女娲项目' }))
    expect(await screen.findByTestId('location')).toHaveTextContent(
      '/operations-analysis?projectID=88'
    )
    expect(screen.getByTestId('location')).not.toHaveTextContent('sessionID')
  })

  it('预览快照并继承后直达新项目对话', async () => {
    renderWithProviders(
      <MemoryRouter initialEntries={['/operations-analysis/share?token=share-token']}>
        <Routes>
          <Route path="/operations-analysis/share" element={<OperationsAnalysisSharePage />} />
          <Route path="/operations-analysis" element={<LocationProbe />} />
        </Routes>
      </MemoryRouter>
    )

    expect(await screen.findByRole('heading', { name: '洗发水上市' })).toBeInTheDocument()
    expect(screen.getByText('请分析这个商品')).toBeInTheDocument()

    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(screen.getByRole('button', { name: '继承到我的女娲项目' }))

    expect(mocks.importShare).toHaveBeenCalledWith('share-token')
    expect(await screen.findByTestId('location')).toHaveTextContent(
      '/operations-analysis?projectID=88&memberKey=leader&sessionID=imported-session'
    )
  })
})
