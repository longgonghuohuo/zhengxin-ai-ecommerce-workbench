import { MemoryRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserInfo } from '@/features/auth/types'
import { useAuthStore } from '@/store/auth.store'
import { useRouterStore } from '@/store/router.store'
import type { AgentCategoryGroup } from '@/plugins/agent/types/agent'
import type { WorkspaceToday } from '../types'
import { EnterpriseAIWorkspacePage } from './enterprise-ai-workspace-page'

const navigate = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return { ...actual, useNavigate: () => navigate }
})

// 企业管理页用到的角色 / Skill 列表，避免真实请求
vi.mock('@/features/role/api', () => ({
  getRoleList: vi.fn(async () => [{ authorityId: 100, authorityName: '电商运营' }]),
}))
vi.mock('@/plugins/agent/api', () => ({
  getAllAgentSkills: vi.fn(async () => []),
  getAgentCategoryGroups: vi.fn(async () => []),
  getAgentSessionList: vi.fn(async () => ({ list: [], total: 0, page: 1, pageSize: 6 })),
}))

const session = {
  ID: 11,
  CreatedAt: '2026-08-23T01:00:00Z',
  UpdatedAt: '2026-08-23T02:00:00Z',
  sessionID: 'sess-1',
  title: '新品主图优化方案',
  hasUnread: true,
  agentUUID: 'agent-ctr',
  agent: { uuid: 'agent-ctr', name: '主图诊断官', description: '诊断主图', avatar: '' },
}

const scheduledTask = {
  ID: 21,
  name: '竞品价格监控日报',
  description: '',
  agentUUID: null,
  prompt: '',
  scheduleType: 'daily' as const,
  hour: 8,
  minute: 0,
  weekday: 1,
  enabled: true,
  sessionID: 'sess-2',
  workDir: '',
  nextRunAt: null,
  lastRunAt: new Date().toISOString(),
  lastError: '',
}

const catalog: AgentCategoryGroup[] = [
  {
    category: { key: 'ecommerce', name: '电商经营', icon: '🛒', tone: 'default' } as never,
    total: 2,
    agents: [
      { uuid: 'agent-ctr', name: '主图诊断官', description: '诊断主图', avatar: '', createdBy: 3 },
      { uuid: 'agent-trend', name: '天猫爆款趋势拆解', description: '拆解趋势', avatar: '', createdBy: 3 },
    ] as never,
  },
  {
    category: { key: 'hr', name: '人事与组织', icon: '👥', tone: 'default' } as never,
    total: 1,
    agents: [{ uuid: 'agent-hr', name: '招聘教练', description: '', avatar: '', createdBy: 1 }] as never,
  },
]

const todayDefault: WorkspaceToday = {
  authorityId: 100,
  authorityName: '电商运营',
  doneCount: 1,
  items: [
    {
      ID: 1,
      title: '回复今日新增评价',
      description: '',
      capabilityType: 'agent',
      agentUUID: 'agent-review',
      agentName: '天猫评价教练',
      skillID: null,
      menuName: '',
      taskKeyword: '',
      sortOrder: 1,
      status: 'open',
      sessionID: '',
      scheduledTaskID: 0,
      lastRunAt: '',
    },
    {
      ID: 2,
      title: '看一眼竞品价格',
      description: '',
      capabilityType: 'scheduled',
      agentUUID: null,
      agentName: '',
      skillID: null,
      menuName: '',
      taskKeyword: '竞品',
      sortOrder: 2,
      status: 'done',
      sessionID: 'sess-2',
      scheduledTaskID: 21,
      lastRunAt: new Date().toISOString(),
    },
    {
      ID: 3,
      title: '准备短视频',
      description: '',
      capabilityType: 'tool',
      agentUUID: null,
      agentName: '',
      skillID: null,
      menuName: 'ViralVideoReplicatorWorkbench',
      taskKeyword: '',
      sortOrder: 3,
      status: 'open',
      sessionID: '',
      scheduledTaskID: 0,
      lastRunAt: '',
    },
  ],
}

// 可切换的「今日工作」返回
const todayState: { data: WorkspaceToday | null; forbidden: boolean } = {
  data: todayDefault,
  forbidden: false,
}

vi.mock('../hooks', () => ({
  useWorkspaceToday: () =>
    todayState.forbidden
      ? { data: undefined, isLoading: false, isError: true, error: { response: { status: 403 } }, refetch: vi.fn() }
      : { data: todayState.data ?? undefined, isLoading: false, isError: false, error: null, refetch: vi.fn() },
  useWorkspaceSessions: () => ({
    data: { list: [session], total: 1, page: 1, pageSize: 6 },
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useWorkspaceScheduledTasks: () => ({
    data: [scheduledTask],
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useWorkspaceAgentCatalog: () => ({
    data: catalog,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useWorkspaceRoleTasks: () => ({ data: [], isLoading: false, isError: false, refetch: vi.fn() }),
  useWorkspaceRoleTaskMutations: () => ({
    create: { mutateAsync: vi.fn(), isPending: false },
    update: { mutateAsync: vi.fn(), mutate: vi.fn(), isPending: false },
    remove: { mutateAsync: vi.fn(), isPending: false },
  }),
}))

const memberUser = { ID: 1, nickName: '测试员工', authorityId: 100 } as unknown as UserInfo
const adminUser = { ID: 2, nickName: '超管', authorityId: 888 } as unknown as UserInfo

const toolMenus = [
  {
    path: 'viralVideoReplicator',
    name: 'ViralVideoReplicator',
    component: 'components/layout/RouterHolder.tsx',
    children: [
      {
        path: 'workbench',
        name: 'ViralVideoReplicatorWorkbench',
        component: 'plugins/viral-video-replicator/pages/workbench-page.tsx',
      },
    ],
  },
]

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <EnterpriseAIWorkspacePage />
      </MemoryRouter>
    </QueryClientProvider>
  )
}

describe('EnterpriseAIWorkspacePage (v3)', () => {
  beforeEach(() => {
    navigate.mockReset()
    window.localStorage.clear()
    todayState.data = todayDefault
    todayState.forbidden = false
    useAuthStore.setState({ user: memberUser })
    useRouterStore.setState({ menus: toolMenus })
  })

  it('从首页提交事项后直接进入对话并自动带入首条消息', async () => {
    const user = userEvent.setup()
    renderPage()

    const input = screen.getByRole('textbox', { name: '描述今天想完成的事项' })
    await user.type(input, '整理客户跟进重点')
    await user.click(within(input.closest('form')!).getByRole('button', { name: '开始处理' }))

    expect(navigate).toHaveBeenCalledWith('/agent/conversations?new=true', {
      state: { initialMessage: '整理客户跟进重点' },
    })
  })

  it('今日工作按岗位模板展示，状态由数据推导，动作按载体区分', async () => {
    const user = userEvent.setup()
    renderPage()

    expect(screen.getByText('电商运营 · 已完成 1/3')).toBeInTheDocument()
    expect(screen.getByText('今日已完成')).toBeInTheDocument()
    expect(screen.getAllByText('待开始')).toHaveLength(2)

    await user.click(screen.getByRole('button', { name: '回复今日新增评价：去对话' }))
    expect(navigate).toHaveBeenCalledWith('/agent/conversations?agentUUID=agent-review&new=true')

    await user.click(screen.getByRole('button', { name: '看一眼竞品价格：查看结果' }))
    expect(navigate).toHaveBeenCalledWith('/agent/conversations?sessionId=sess-2')

    // 页面工具按菜单权限解析真实路径
    await user.click(screen.getByRole('button', { name: '准备短视频：打开工具' }))
    expect(navigate).toHaveBeenCalledWith('/viralVideoReplicator/workbench')
  })

  it('没有模板时显示诚实空态；超管看到配置入口', () => {
    todayState.data = { ...todayDefault, items: [], doneCount: 0 }
    const { unmount } = renderPage()
    expect(screen.getByText('你的岗位还没有配置工作模板')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '去配置' })).not.toBeInTheDocument()
    unmount()

    useAuthStore.setState({ user: adminUser })
    renderPage()
    expect(screen.getByRole('button', { name: '去配置' })).toBeInTheDocument()
  })

  it('角色未授权今日工作时给出开通提示而不是报错', () => {
    todayState.forbidden = true
    renderPage()
    expect(screen.getByText('你的角色还没有开通今日工作')).toBeInTheDocument()
    expect(screen.queryByText('权限不足')).not.toBeInTheDocument()
  })

  it('我的智能体来自最近使用，企业能力目录按分类带计数并含页面工具', async () => {
    const user = userEvent.setup()
    renderPage()

    const mine = screen.getByRole('region', { name: '我的智能体' })
    expect(within(mine).getByText('主图诊断官')).toBeInTheDocument()
    expect(within(mine).getByText('最近使用')).toBeInTheDocument()

    const catalogRegion = screen.getByRole('region', { name: '企业能力目录' })
    expect(within(catalogRegion).getByRole('tab', { name: /电商经营/ })).toHaveTextContent('2')
    expect(within(catalogRegion).getByRole('tab', { name: /页面工具/ })).toHaveTextContent('1')

    await user.click(within(catalogRegion).getByRole('tab', { name: /页面工具/ }))
    expect(within(catalogRegion).getByText('爆款短视频复刻')).toBeInTheDocument()
    expect(within(catalogRegion).queryByText('天猫爆款趋势拆解')).not.toBeInTheDocument()

    await user.click(within(catalogRegion).getByRole('tab', { name: /人事与组织/ }))
    await user.click(within(catalogRegion).getByRole('button', { name: '对话' }))
    expect(navigate).toHaveBeenCalledWith('/agent/conversations?agentUUID=agent-hr&new=true')
  })

  it('能力中心页签已移除，企业管理仅超级管理员可见并含岗位模板管理', async () => {
    const user = userEvent.setup()
    renderPage()
    expect(screen.queryByRole('button', { name: '能力中心' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '企业管理' })).not.toBeInTheDocument()

    useAuthStore.setState({ user: adminUser })
    renderPage()
    await user.click(screen.getAllByRole('button', { name: '企业管理' })[0])
    expect(screen.getByRole('heading', { name: '岗位工作模板' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '新建模板' })).toBeInTheDocument()
  })
})
