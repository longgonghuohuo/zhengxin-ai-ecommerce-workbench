import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '@/test/render'
import { HeaderExtensions } from '@/lib/header-extensions'
import { TeamWorkspace } from './team-workspace'
import { ProjectManager } from './project-manager'
import type { AnalysisTeam } from '../types'

const mocks = vi.hoisted(() => ({
  getTeam: vi.fn(),
  createConversation: vi.fn(),
  getProjectList: vi.fn(),
  createProject: vi.fn(),
  copyProject: vi.fn(),
  createMember: vi.fn(),
  deleteMember: vi.fn(),
  updateProject: vi.fn(),
  getMemberConfig: vi.fn(),
  getModelOptions: vi.fn(),
  updateMemberConfig: vi.fn(),
  getMemberSessions: vi.fn(),
  createProjectShare: vi.fn(),
  createConversationShare: vi.fn(),
  revokeShare: vi.fn(),
  getSharePreview: vi.fn(),
  importShare: vi.fn(),
  getMyShareList: vi.fn(),
}))
vi.mock('../api', () => mocks)
const sessionMocks = vi.hoisted(() => ({
  updateAgentSession: vi.fn(),
  deleteAgentSession: vi.fn(),
}))
vi.mock('@/plugins/agent/api', () => sessionMocks)
vi.mock('@/plugins/agent/components/standalone-chat-content', () => ({
  StandaloneChatContent: ({
    agentUUID,
    initialSessionId,
    focusExpandableComposer,
    showUserMessageNavigator,
  }: {
    agentUUID: string
    initialSessionId: string
    focusExpandableComposer?: boolean
    showUserMessageNavigator?: boolean
  }) => (
    <div
      data-testid="native-chat"
      data-focus-expandable={focusExpandableComposer || undefined}
      data-user-message-navigator={showUserMessageNavigator || undefined}
    >
      {agentUUID}:{initialSessionId}
    </div>
  ),
}))
const scope = { userID: 1, orgID: 11, tenantID: 1, projectID: 21 }
const project = {
  ID: 21,
  name: '洗发水上市',
  description: '产品运营分析',
  status: 1 as const,
  isDefault: true,
}
const workspace = () => <TeamWorkspace scope={scope} project={project} onBack={() => {}} />
async function renderProjectBreadcrumb() {
  let component: ReactNode
  await waitFor(() => {
    component = HeaderExtensions.getByPosition('breadcrumb')[0]?.component
    expect(component).toBeDefined()
  })
  return render(<>{component}</>)
}
const team: AnalysisTeam = {
  canConfigure: true,
  members: [
    {
      memberKey: 'leader',
      name: '组长',
      description: '协调小组',
      agentUUID: 'leader-agent',
      configured: true,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '请选择模型',
      requiresVision: true,
    },
    {
      memberKey: 'market',
      name: '市场分析',
      description: '市场与竞品数据',
      agentUUID: 'market-agent',
      configured: false,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '',
      requiresVision: true,
    },
    {
      memberKey: 'main_image',
      name: '主图分析',
      description: '主图',
      agentUUID: 'main-agent',
      configured: false,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '',
      requiresVision: true,
    },
    {
      memberKey: 'detail',
      name: '详情分析',
      description: '详情',
      agentUUID: 'detail-agent',
      configured: false,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '',
      requiresVision: true,
    },
    {
      memberKey: 'sku',
      name: 'SKU 分析',
      description: 'sku',
      agentUUID: 'sku-agent',
      configured: false,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '',
      requiresVision: true,
    },
    {
      memberKey: 'review',
      name: '评价分析',
      description: '评价',
      agentUUID: 'review-agent',
      configured: false,
      modelID: null,
      modelName: '',
      modelReady: false,
      reason: '',
      requiresVision: false,
    },
  ],
}
beforeEach(() => {
  vi.resetAllMocks()
  sessionMocks.updateAgentSession.mockResolvedValue(undefined)
  sessionMocks.deleteAgentSession.mockResolvedValue(undefined)
  HeaderExtensions.clear()
  mocks.getTeam.mockResolvedValue(structuredClone(team))
  mocks.getMemberSessions.mockResolvedValue([])
  mocks.getProjectList.mockResolvedValue({
    projects: [project, { ...project, ID: 22, name: '厨房清洁', isDefault: false }],
    canConfigure: true,
  })
  mocks.createConversation.mockResolvedValue({ sessionID: 'project-session' })
  mocks.createProjectShare.mockResolvedValue({
    id: 1,
    scope: 'project',
    token: 'project-token',
    shareURL: '/operations-analysis/share?token=project-token',
    expiresAt: '2026-09-17T12:00:00Z',
    createdAt: '2026-09-10T12:00:00Z',
  })
  mocks.createConversationShare.mockResolvedValue({
    id: 2,
    scope: 'conversation',
    token: 'conversation-token',
    shareURL: '/operations-analysis/share?token=conversation-token',
    expiresAt: '2026-09-17T12:00:00Z',
    createdAt: '2026-09-10T12:00:00Z',
  })
  mocks.copyProject.mockResolvedValue({
    ID: 99,
    name: '洗发水上市 - 副本',
    description: '产品运营分析',
    status: 1,
    isDefault: false,
  })
  mocks.getMemberConfig.mockImplementation((_projectID, memberKey) =>
    Promise.resolve({ memberKey, systemPrompt: '', modelID: null })
  )
  mocks.getModelOptions.mockResolvedValue([])
  mocks.updateMemberConfig.mockResolvedValue(undefined)
  mocks.createMember.mockResolvedValue({
    memberKey: 'custom_price',
    name: '价格策略分析',
    description: '分析价格带与促销结构',
    agentUUID: 'price-agent',
    configured: true,
    modelID: 47,
    modelName: 'Claude Opus 4.7',
    modelReady: true,
    reason: '',
    requiresVision: true,
    custom: true,
  })
  mocks.deleteMember.mockResolvedValue(undefined)
})
describe('运营分析小组', () => {
  it('把项目路径注册到顶栏，并将添加组员收进小组标题行', async () => {
    const onBack = vi.fn()
    const view = renderWithProviders(
      <TeamWorkspace scope={scope} project={project} onBack={onBack} />
    )
    const groupLabel = await screen.findByText('项目小组')
    const header = await renderProjectBreadcrumb()
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    expect(screen.getByRole('navigation', { name: '项目路径' })).toHaveTextContent(
      '项目管理洗发水上市'
    )
    const addMember = screen.getByRole('button', { name: '添加组员' })
    expect(groupLabel.parentElement).toContainElement(addMember)
    expect(screen.queryByText(/分析模型：/)).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '项目管理' }))
    expect(onBack).toHaveBeenCalledTimes(1)

    header.unmount()
    view.unmount()
    await waitFor(() => expect(HeaderExtensions.getByPosition('breadcrumb')).toHaveLength(0))
  })

  it('创建项目时可选择初始分析员，组长始终保留', async () => {
    mocks.createProject.mockResolvedValue({
      ...project,
      ID: 88,
      name: '部分成员项目',
      isDefault: false,
    })
    renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '新建项目' }))

    expect(screen.getByRole('checkbox', { name: '组长（必选）' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: '组长（必选）' })).toBeDisabled()
    await user.click(screen.getByRole('checkbox', { name: '主图分析' }))
    await user.click(screen.getByRole('checkbox', { name: '详情分析' }))
    await user.type(screen.getByLabelText('项目名称'), '部分成员项目')
    await user.click(screen.getByRole('button', { name: /^创建项目$/ }))

    expect(mocks.createProject).toHaveBeenCalledWith({
      name: '部分成员项目',
      description: '',
      memberKeys: ['market', 'sku', 'review'],
    })
  })

  it('从成员右侧更多菜单二次确认删除，并说明保留历史对话', async () => {
    const withoutMarket = {
      ...team,
      members: team.members.filter((member) => member.memberKey !== 'market'),
    }
    mocks.getTeam.mockResolvedValueOnce(structuredClone(team)).mockResolvedValue(withoutMarket)
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    await user.click(await screen.findByRole('button', { name: '更多操作 市场分析' }))
    await user.click(screen.getByRole('menuitem', { name: '删除成员' }))
    expect(screen.getByRole('heading', { name: '删除“市场分析”？' })).toBeInTheDocument()
    expect(screen.getByText(/历史对话将保留/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '取消' }))
    expect(mocks.deleteMember).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: '更多操作 市场分析' }))
    await user.click(screen.getByRole('menuitem', { name: '删除成员' }))
    await user.click(screen.getByRole('button', { name: '确认删除' }))

    expect(mocks.deleteMember).toHaveBeenCalledWith({ projectID: 21, memberKey: 'market' })
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: '更多操作 市场分析' })).not.toBeInTheDocument()
    )
  })

  it('在项目卡片上提供整个项目的分享入口', async () => {
    renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '分享项目 洗发水上市' }))
    expect(screen.getByRole('heading', { name: '分享整个项目' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '生成分享链接' }))
    expect(mocks.createProjectShare).toHaveBeenCalledWith({
      projectID: 21,
      includeConversations: true,
    })
    expect(await screen.findByDisplayValue(/project-token/)).toBeInTheDocument()
  })

  it('分享项目时可选择仅小组配置，不包含聊天记录', async () => {
    renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '分享项目 洗发水上市' }))
    await user.click(screen.getByRole('radio', { name: '仅小组配置' }))
    await user.click(screen.getByRole('button', { name: '生成分享链接' }))
    expect(mocks.createProjectShare).toHaveBeenCalledWith({
      projectID: 21,
      includeConversations: false,
    })
    expect(await screen.findByDisplayValue(/project-token/)).toBeInTheDocument()
  })

  it('在单条历史对话上提供分享入口', async () => {
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-1', title: '组长主对话' }])
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const shareButtons = await screen.findAllByRole('button', { name: '对话操作 组长主对话' })
    await user.click(shareButtons[0])
    expect(screen.getByRole('menuitem', { name: '重命名' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: '删除' })).toBeInTheDocument()
    await user.click(screen.getByRole('menuitem', { name: '分享' }))
    await user.click(screen.getByRole('button', { name: '生成分享链接' }))
    expect(mocks.createConversationShare).toHaveBeenCalledWith({
      projectID: 21,
      memberKey: 'leader',
      sessionID: 'session-1',
    })
    expect(await screen.findByDisplayValue(/conversation-token/)).toBeInTheDocument()
  })

  it('重命名拒绝空白，保存时去除首尾空格并刷新历史', async () => {
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-1', title: '旧名称' }])
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click((await screen.findAllByRole('button', { name: '对话操作 旧名称' }))[0])
    await user.click(screen.getByRole('menuitem', { name: '重命名' }))
    const input = screen.getByRole('textbox', { name: '对话名称' })
    await user.clear(input)
    await user.type(input, '   ')
    expect(screen.getByRole('button', { name: '保存' })).toBeDisabled()
    await user.type(input, '新名称  ')
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-1', title: '新名称' }])
    await user.click(screen.getByRole('button', { name: '保存' }))
    await waitFor(() =>
      expect(sessionMocks.updateAgentSession).toHaveBeenCalledWith({
        sessionID: 'session-1',
        title: '新名称',
      })
    )
    expect(
      (await screen.findAllByRole('button', { name: '对话操作 新名称' })).length
    ).toBeGreaterThan(0)
  })

  it('删除取消不请求，确认删除当前对话后回到空白工作区', async () => {
    mocks.getTeam.mockResolvedValue({
      ...team,
      members: team.members.map((member) => ({ ...member, modelReady: true })),
    })
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-1', title: '待删除对话' }])
    renderWithProviders(
      <TeamWorkspace
        scope={scope}
        project={project}
        onBack={() => {}}
        initialMemberKey="leader"
        initialSessionID="session-1"
      />
    )
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    expect(await screen.findByTestId('native-chat')).toHaveTextContent('session-1')
    await user.click((await screen.findAllByRole('button', { name: '对话操作 待删除对话' }))[0])
    await user.click(screen.getByRole('menuitem', { name: '删除' }))
    expect(screen.getByRole('alertdialog')).toHaveTextContent('待删除对话')
    await user.click(screen.getByRole('button', { name: '取消' }))
    expect(sessionMocks.deleteAgentSession).not.toHaveBeenCalled()
    await user.click(screen.getAllByRole('button', { name: '对话操作 待删除对话' })[0])
    await user.click(screen.getByRole('menuitem', { name: '删除' }))
    mocks.getMemberSessions.mockResolvedValue([])
    await user.click(screen.getByRole('button', { name: '删除对话' }))
    await waitFor(() =>
      expect(sessionMocks.deleteAgentSession).toHaveBeenCalledWith({ sessionID: 'session-1' })
    )
    await waitFor(() => expect(screen.queryByTestId('native-chat')).not.toBeInTheDocument())
    expect(mocks.createConversation).not.toHaveBeenCalled()
  })

  it('删除其他记录不清空当前对话', async () => {
    mocks.getTeam.mockResolvedValue({
      ...team,
      members: team.members.map((member) => ({ ...member, modelReady: true })),
    })
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-2', title: '其他对话' }])
    renderWithProviders(
      <TeamWorkspace
        scope={scope}
        project={project}
        onBack={() => {}}
        initialMemberKey="leader"
        initialSessionID="session-1"
      />
    )
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click((await screen.findAllByRole('button', { name: '对话操作 其他对话' }))[0])
    await user.click(screen.getByRole('menuitem', { name: '删除' }))
    await user.click(screen.getByRole('button', { name: '删除对话' }))
    await waitFor(() => expect(sessionMocks.deleteAgentSession).toHaveBeenCalledOnce())
    expect(screen.getByTestId('native-chat')).toHaveTextContent('session-1')
  })

  it('改名和删除失败保留原记录，允许重试', async () => {
    const warning = vi.spyOn(console, 'warn').mockImplementation(() => {})
    sessionMocks.updateAgentSession.mockRejectedValue(new Error('offline'))
    sessionMocks.deleteAgentSession.mockRejectedValue(new Error('offline'))
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-1', title: '原记录' }])
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click((await screen.findAllByRole('button', { name: '对话操作 原记录' }))[0])
    await user.click(screen.getByRole('menuitem', { name: '重命名' }))
    await user.clear(screen.getByRole('textbox', { name: '对话名称' }))
    await user.type(screen.getByRole('textbox', { name: '对话名称' }), '新名称')
    await user.click(screen.getByRole('button', { name: '保存' }))
    await waitFor(() => expect(screen.getByRole('button', { name: '保存' })).toBeEnabled())
    expect(screen.getByRole('textbox', { name: '对话名称' })).toHaveValue('新名称')
    await user.click(screen.getByRole('button', { name: '取消' }))
    await user.click(screen.getAllByRole('button', { name: '对话操作 原记录' })[0])
    await user.click(screen.getByRole('menuitem', { name: '删除' }))
    await user.click(screen.getByRole('button', { name: '删除对话' }))
    await waitFor(() => expect(sessionMocks.deleteAgentSession).toHaveBeenCalledOnce())
    expect(screen.getAllByRole('button', { name: '对话操作 原记录' })[0]).toBeInTheDocument()
    expect(warning).toHaveBeenCalled()
    warning.mockRestore()
  })

  it('删除请求期间切换到另一记录，不清空新选择', async () => {
    mocks.getTeam.mockResolvedValue({
      ...team,
      members: team.members.map((member) => ({ ...member, modelReady: true })),
    })
    let finish!: () => void
    sessionMocks.deleteAgentSession.mockImplementation(
      () =>
        new Promise<void>((resolve) => {
          finish = resolve
        })
    )
    mocks.getMemberSessions.mockResolvedValue([
      { sessionID: 'session-1', title: '旧记录' },
      { sessionID: 'session-2', title: '新记录' },
    ])
    renderWithProviders(
      <TeamWorkspace
        scope={scope}
        project={project}
        onBack={() => {}}
        initialMemberKey="leader"
        initialSessionID="session-1"
      />
    )
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click((await screen.findAllByRole('button', { name: '对话操作 旧记录' }))[0])
    await user.click(screen.getByRole('menuitem', { name: '删除' }))
    await user.click(screen.getByRole('button', { name: '删除对话' }))
    await user.click(screen.getAllByRole('button', { name: '新记录' })[0])
    mocks.getMemberSessions.mockResolvedValue([{ sessionID: 'session-2', title: '新记录' }])
    finish()
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: '对话操作 旧记录' })).not.toBeInTheDocument()
    )
    expect(screen.getByTestId('native-chat')).toHaveTextContent('session-2')
  })

  it('继承后直达目标成员对话，返回时不会被再次拉回', async () => {
    window.history.replaceState(
      null,
      '',
      '/operations-analysis?projectID=21&memberKey=sku&sessionID=imported-session'
    )
    try {
      renderWithProviders(<ProjectManager scope={scope} />)
      expect(await screen.findByRole('heading', { name: '与SKU 分析单独对话' })).toBeInTheDocument()

      const user = userEvent.setup({ pointerEventsCheck: 0 })
      const breadcrumb = await renderProjectBreadcrumb()
      await user.click(screen.getByRole('button', { name: '项目管理' }))
      breadcrumb.unmount()
      expect(await screen.findByRole('button', { name: '进入项目 洗发水上市' })).toBeInTheDocument()
    } finally {
      window.history.replaceState(null, '', '/')
    }
  })

  it('keeps empty instructions empty and never mounts a model chat', async () => {
    renderWithProviders(workspace())
    expect(
      await screen.findByRole('heading', { name: '组长已就位，连接模型后开始对话' })
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '发送分析（待配置）' })).toBeDisabled()
    expect(screen.queryByTestId('native-chat')).not.toBeInTheDocument()
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(screen.getByRole('button', { name: /市场分析待配置指令/ }))
    expect(screen.getByRole('heading', { name: '市场分析，等待你的指令' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /SKU 分析待配置指令/ }))
    expect(screen.getByRole('heading', { name: 'SKU 分析，等待你的指令' })).toBeInTheDocument()
  })
  it('saves the selected member prompt exactly from a Sheet', async () => {
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '更多操作 组长' }))
    expect(screen.queryByRole('menuitem', { name: '删除成员' })).not.toBeInTheDocument()
    await user.click(screen.getByRole('menuitem', { name: '配置指令' }))
    const input = await screen.findByLabelText('智能体指令')
    expect(input).toHaveValue('')
    await user.type(input, '  只依据上传素材分析。')
    await user.click(screen.getByRole('button', { name: '保存配置' }))
    expect(mocks.updateMemberConfig).toHaveBeenCalledWith({
      projectID: 21,
      memberKey: 'leader',
      systemPrompt: '  只依据上传素材分析。',
      modelID: null,
    })
  })
  it('keeps a configured conversation mounted when switching to an unconfigured member', async () => {
    const configured = structuredClone(team)
    configured.members[0] = {
      ...configured.members[0],
      configured: true,
      modelReady: true,
      modelID: 1,
      modelName: '站内视觉模型',
    }
    mocks.getTeam.mockResolvedValue(configured)
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '开始与组长对话' }))
    expect(await screen.findByTestId('native-chat')).toHaveTextContent(
      'leader-agent:project-session'
    )
    expect(screen.getByTestId('native-chat')).toHaveAttribute('data-focus-expandable', 'true')
    expect(screen.getByTestId('native-chat')).toHaveAttribute('data-user-message-navigator', 'true')
    expect(mocks.createConversation).toHaveBeenCalledWith(21, 'leader')
    await user.click(screen.getByRole('button', { name: /详情分析待配置指令/ }))
    expect(screen.getByTestId('native-chat')).toBeInTheDocument()
    expect(screen.getByTestId('native-chat')).not.toBeVisible()
    expect(screen.getByRole('heading', { name: '详情分析，等待你的指令' })).toBeInTheDocument()
  })
  it('opens each project on the leader and isolates the member and history scope', async () => {
    renderWithProviders(<ProjectManager scope={scope} />)
    expect(await screen.findByText('默认项目')).toBeInTheDocument()
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '进入项目 洗发水上市' }))
    expect(await screen.findByRole('heading', { name: '组长主对话' })).toBeInTheDocument()
    expect(mocks.getTeam).toHaveBeenCalledWith(21)
    await user.click(screen.getByRole('button', { name: /SKU 分析待配置指令/ }))
    expect(mocks.getMemberSessions).toHaveBeenCalledWith(21, 'sku')
    const breadcrumb = await renderProjectBreadcrumb()
    await user.click(screen.getByRole('button', { name: '项目管理' }))
    breadcrumb.unmount()
    await user.click(await screen.findByRole('button', { name: '进入项目 厨房清洁' }))
    expect(await screen.findByRole('heading', { name: '组长主对话' })).toBeInTheDocument()
    expect(mocks.getTeam).toHaveBeenCalledWith(22)
    expect(mocks.getMemberSessions).toHaveBeenCalledWith(22, 'leader')
    expect(screen.queryByTestId('native-chat')).not.toBeInTheDocument()
  })
  it('copies a project configuration from a prefilled Sheet and enters the new copy', async () => {
    const copied = {
      ...project,
      ID: 99,
      name: '洗发水上市 - 副本',
      isDefault: false,
    }
    mocks.getProjectList
      .mockResolvedValueOnce({ projects: [project], canConfigure: true })
      .mockResolvedValue({ projects: [project, copied], canConfigure: true })
    mocks.copyProject.mockResolvedValue(copied)

    renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '创建副本 洗发水上市' }))
    expect(screen.getByRole('heading', { name: '创建项目副本' })).toBeInTheDocument()
    expect(screen.getByLabelText('项目名称')).toHaveValue('洗发水上市 - 副本')
    expect(screen.getByLabelText('项目说明')).toHaveValue('产品运营分析')
    expect(screen.getByText('复制全部成员、提示词和模型配置，不复制聊天记录。')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /^创建副本$/ }))
    expect(mocks.copyProject).toHaveBeenCalledWith({
      sourceProjectID: 21,
      name: '洗发水上市 - 副本',
      description: '产品运营分析',
    })
    expect(await screen.findByRole('heading', { name: '组长主对话' })).toBeInTheDocument()
    expect(mocks.getTeam).toHaveBeenCalledWith(99)
  })
  it('keeps the edited copy form open when creation fails', async () => {
    mocks.getProjectList.mockResolvedValue({ projects: [project], canConfigure: true })
    mocks.copyProject.mockRejectedValue(new Error('复制失败'))
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})

    renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '创建副本 洗发水上市' }))
    const name = screen.getByLabelText('项目名称')
    await user.clear(name)
    await user.type(name, '保留这个副本名称')
    await user.click(screen.getByRole('button', { name: /^创建副本$/ }))

    await waitFor(() => expect(mocks.copyProject).toHaveBeenCalledTimes(1))
    expect(screen.getByRole('heading', { name: '创建项目副本' })).toBeInTheDocument()
    expect(name).toHaveValue('保留这个副本名称')
    expect(warn).toHaveBeenCalledWith(
      '[operations-analysis] 项目副本未创建，保留表单',
      expect.objectContaining({ sourceProjectID: 21 })
    )
    warn.mockRestore()
  })
  it('offers copying for archived projects but hides it from read-only project users', async () => {
    const archivedProject = { ...project, ID: 22, name: '已归档项目', status: 2 as const }
    mocks.getProjectList.mockResolvedValue({
      projects: [archivedProject],
      canConfigure: true,
    })
    const { unmount } = renderWithProviders(<ProjectManager scope={scope} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '已归档' }))
    expect(await screen.findByRole('button', { name: '创建副本 已归档项目' })).toBeInTheDocument()

    unmount()
    mocks.getProjectList.mockResolvedValue({
      projects: [archivedProject],
      canConfigure: false,
    })
    renderWithProviders(<ProjectManager scope={scope} />)
    await user.click(await screen.findByRole('button', { name: '已归档' }))
    expect(screen.queryByRole('button', { name: '创建副本 已归档项目' })).not.toBeInTheDocument()
  })
  it('does not offer configuration to read-only users', async () => {
    mocks.getTeam.mockResolvedValue({ ...team, canConfigure: false })
    renderWithProviders(workspace())
    expect(await screen.findByText('请联系管理员配置该分析员的指令与模型。')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '配置指令' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '添加组员' })).not.toBeInTheDocument()
  })
  it('adds a project member with the preferred Claude model and selects it', async () => {
    const customMember = {
      memberKey: 'custom_price' as const,
      name: '价格策略分析',
      description: '分析价格带与促销结构',
      agentUUID: 'price-agent',
      configured: true,
      modelID: 47,
      modelName: 'Claude Opus 4.7',
      modelReady: true,
      reason: '',
      requiresVision: true,
      custom: true,
    }
    mocks.createMember.mockResolvedValue(customMember)
    mocks.getTeam
      .mockResolvedValueOnce(structuredClone(team))
      .mockResolvedValue({ ...team, members: [...team.members, customMember] })
    mocks.getModelOptions.mockResolvedValue([
      { ID: 12, name: '其他视觉模型', vision: true },
      { ID: 47, name: 'Claude Opus 4.7', vision: true },
    ])
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    await user.click(await screen.findByRole('button', { name: '添加组员' }))
    await user.type(screen.getByLabelText('成员名称'), '价格策略分析')
    await user.type(screen.getByLabelText('职责说明'), '分析价格带与促销结构')
    await user.type(screen.getByLabelText('智能体指令'), '只依据用户资料分析。')
    const submit = screen.getAllByRole('button', { name: '添加组员' }).at(-1)!
    await user.click(submit)
    expect(mocks.createMember).toHaveBeenCalledWith({
      projectID: 21,
      name: '价格策略分析',
      description: '分析价格带与促销结构',
      systemPrompt: '只依据用户资料分析。',
      modelID: 47,
    })
    expect(
      await screen.findByRole('heading', { name: '与价格策略分析单独对话' })
    ).toBeInTheDocument()
  })
  it('collapses both icon panels with one shared toggle and preserves member navigation', async () => {
    renderWithProviders(workspace())
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    const collapseTeam = await screen.findByRole('button', { name: '收起小组与记录' })
    expect(screen.queryByRole('button', { name: /收起组长的记录/ })).not.toBeInTheDocument()
    await user.click(collapseTeam)
    expect(screen.getByRole('button', { name: '展开小组与记录' })).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: '分析员' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /详情分析待配置指令/ }))
    expect(await screen.findByRole('heading', { name: '与详情分析单独对话' })).toBeInTheDocument()
  })
  it('notifies the page to collapse the global sidebar when entering a project', async () => {
    const onProjectOpen = vi.fn()
    renderWithProviders(<ProjectManager scope={scope} onProjectOpen={onProjectOpen} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    await user.click(await screen.findByRole('button', { name: '进入项目 洗发水上市' }))

    expect(onProjectOpen).toHaveBeenCalledTimes(1)
  })
})
