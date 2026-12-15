import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { WorkbenchPanel } from '@/plugins/agent/components/workbench-panel'
import type { Workbench } from '@/plugins/agent/types/workbench'

const navigate = vi.fn()
const startSkill = vi.fn()
const modelFields = { CreatedAt: '', UpdatedAt: '', DeletedAt: '' }

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => navigate,
  }
})

vi.mock('@/plugins/agent/api/workbench', async () => {
  const actual = await vi.importActual<typeof import('@/plugins/agent/api/workbench')>(
    '@/plugins/agent/api/workbench'
  )
  return {
    ...actual,
    getMyToolBans: vi.fn().mockResolvedValue([]),
  }
})

describe('WorkbenchPanel', () => {
  it('merges org and platform agents into one 企业智能体 shelf, keeps 我的智能体 apart', () => {
    const data = {
      myAgents: [
        {
          ID: 1,
          ...modelFields,
          uuid: 'my-agent',
          name: '我的选品助手',
          avatar: '🧭',
        },
      ],
      mySkills: [
        { ID: 21, ...modelFields, name: '我的私房话术', content: '', status: 1, visibilityScope: 'private' },
      ],
      groups: [
        {
          category: {
            ID: 10,
            key: 'xiaohongshu',
            name: '小红书',
            description: '',
            tone: 'rose',
            sortOrder: 10,
            status: 1,
            CreatedAt: '',
            UpdatedAt: '',
            DeletedAt: '',
          },
          total: 2,
          skillTotal: 1,
          skills: [
            {
              ID: 20,
              ...modelFields,
              name: '笔记结构化拆解',
              description: '把爆款笔记拆成可复用结构',
              content: '',
              status: 1,
              visibilityScope: 'organization',
              categoryID: 10,
            },
          ],
          agents: [
            {
              ID: 2,
              ...modelFields,
              uuid: 'public-agent',
              name: '小红书爆款标题',
              avatar: '📕',
              visibilityScope: 'platform',
            },
            {
              ID: 3,
              ...modelFields,
              uuid: 'org-agent',
              name: '货架主图复刻',
              avatar: '🖼',
              visibilityScope: 'organization',
            },
          ],
        },
      ],
      defaultAgentUUID: 'default-agent',
    } satisfies Workbench

    renderWithProviders(
      <WorkbenchPanel data={data} onStartChat={vi.fn()} onStartSkill={startSkill} />
    )

    expect(screen.getByText('企业智能体')).toBeInTheDocument()
    // 个人技能也落在「我的智能体」区块里，标题保持不变
    expect(screen.getByText('我的智能体')).toBeInTheDocument()
    // 合并后不再有按来源拆分的第二个入口
    expect(screen.queryByText('公共智能体')).not.toBeInTheDocument()
    expect(screen.queryByText('可用智能体')).not.toBeInTheDocument()
    // 两个来源同在一个货架里，靠卡片小标区分
    expect(screen.getByText('货架主图复刻')).toBeInTheDocument()
    expect(screen.getByText('小红书爆款标题')).toBeInTheDocument()
    expect(screen.getByText('组织定制')).toBeInTheDocument()
    expect(screen.getByText('平台公用')).toBeInTheDocument()
    expect(screen.getByText('我的选品助手')).toBeInTheDocument()
    // 技能和智能体同框：共享技能进分类货架，个人技能进「我的」
    expect(screen.getByText('笔记结构化拆解')).toBeInTheDocument()
    expect(screen.getByText('我的私房话术')).toBeInTheDocument()
    expect(screen.getAllByText('技能')).toHaveLength(2)
    // 「全部」这一档已经去掉，chips 只剩真实分类
    expect(screen.queryByText('全部')).not.toBeInTheDocument()
    expect(screen.getByText('小红书')).toBeInTheDocument()
  })

  it('点技能卡是开新对话并挂上技能，不是打开技能详情', async () => {
    const user = userEvent.setup()
    const data = {
      myAgents: [],
      mySkills: [],
      groups: [
        {
          category: {
            ID: 10,
            key: 'xiaohongshu',
            name: '小红书',
            description: '',
            tone: 'rose',
            sortOrder: 10,
            status: 1,
            ...modelFields,
          },
          total: 0,
          agents: [],
          skillTotal: 1,
          skills: [
            {
              ID: 20,
              ...modelFields,
              name: '笔记结构化拆解',
              content: '',
              status: 1,
              visibilityScope: 'organization',
            },
          ],
        },
      ],
      defaultAgentUUID: 'default-agent',
    } satisfies Workbench

    renderWithProviders(
      <WorkbenchPanel data={data} onStartChat={vi.fn()} onStartSkill={startSkill} />
    )

    await user.click(screen.getByText('笔记结构化拆解'))
    expect(startSkill).toHaveBeenCalledWith('笔记结构化拆解')
  })
})
