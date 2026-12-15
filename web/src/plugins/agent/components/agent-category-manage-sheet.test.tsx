import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { AgentCategoryManageSheet } from './agent-category-manage-sheet'
import type { AgentCategory } from '../types'

const apiMocks = vi.hoisted(() => ({
  assignAgentCategory: vi.fn(),
  createAgentCategory: vi.fn(),
  deleteAgentCategory: vi.fn(),
  getAgentCategoryGroups: vi.fn(),
  getAgentCategoryList: vi.fn(),
  getAgentList: vi.fn(),
  reorderAgentCategories: vi.fn(),
  updateAgentCategory: vi.fn(),
}))

vi.mock('../api', () => apiMocks)

const categories: AgentCategory[] = [
  {
    ID: 10,
    CreatedAt: '',
    UpdatedAt: '',
    DeletedAt: '',
    key: 'xiaohongshu',
    name: '小红书',
    description: '笔记、标题、图文与评论运营',
    icon: '📕',
    tone: 'rose',
    sortOrder: 10,
    status: 1,
  },
  {
    ID: 20,
    CreatedAt: '',
    UpdatedAt: '',
    DeletedAt: '',
    key: 'video',
    name: '视频内容',
    description: '短视频策划、脚本与剪辑',
    icon: '🎬',
    tone: 'blue',
    sortOrder: 20,
    status: 1,
  },
]

const uncategorizedAgents = [
  {
    ID: 1,
    CreatedAt: '',
    UpdatedAt: '',
    uuid: '11111111-1111-4111-8111-111111111111',
    name: '爆款标题智能体',
    avatar: '📕',
    categoryID: null,
  },
  {
    ID: 2,
    CreatedAt: '',
    UpdatedAt: '',
    uuid: '22222222-2222-4222-8222-222222222222',
    name: '评论盖楼智能体',
    avatar: '💬',
    categoryID: null,
  },
]

describe('AgentCategoryManageSheet', () => {
  beforeEach(() => {
    apiMocks.assignAgentCategory.mockReset().mockResolvedValue({ updated: 2 })
    apiMocks.createAgentCategory.mockReset().mockResolvedValue({
      ...categories[0],
      ID: 30,
      key: 'ecommerce',
      name: '电商经营',
    })
    apiMocks.deleteAgentCategory.mockReset().mockResolvedValue(undefined)
    apiMocks.getAgentCategoryList.mockReset().mockResolvedValue(categories)
    apiMocks.getAgentCategoryGroups.mockReset().mockResolvedValue([
      { category: categories[0], agents: [], total: 1 },
      { category: categories[1], agents: [], total: 1 },
      { agents: [], total: 2 },
    ])
    apiMocks.getAgentList.mockReset().mockImplementation(async (params: { categoryID?: number }) => ({
      list:
        params.categoryID === 10
          ? [
              {
                ID: 3,
                CreatedAt: '',
                UpdatedAt: '',
                uuid: '33333333-3333-4333-8333-333333333333',
                name: '小红书爆款笔记智能体',
                avatar: '📕',
                categoryID: 10,
                category: categories[0],
              },
            ]
          : uncategorizedAgents,
      total: params.categoryID === 10 ? 1 : 2,
      page: 1,
      pageSize: 50,
    }))
    apiMocks.reorderAgentCategories.mockReset().mockResolvedValue(undefined)
    apiMocks.updateAgentCategory.mockReset().mockResolvedValue(undefined)
  })

  it('默认展示当前分类工作台并将新增分类放进独立视图', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    expect(await screen.findByRole('heading', { name: '未分类智能体' })).toBeInTheDocument()
    expect(screen.queryByLabelText('分类名称')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '新建分类' }))

    expect(screen.getByRole('heading', { name: '新建分类' })).toBeInTheDocument()
    expect(screen.getByLabelText('分类名称')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '返回分类管理' }))
    expect(await screen.findByRole('heading', { name: '未分类智能体' })).toBeInTheDocument()
  })

  it('点击分类后按该分类查询并展示智能体', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await screen.findByText('爆款标题智能体')
    await user.click(screen.getByRole('button', { name: '查看分类 小红书' }))

    await waitFor(() => {
      expect(apiMocks.getAgentList).toHaveBeenCalledWith(
        expect.objectContaining({ page: 1, pageSize: 50, categoryID: 10 })
      )
    })
    expect(await screen.findByText('小红书爆款笔记智能体')).toBeInTheDocument()
  })

  it('搜索词进入当前来源的智能体查询', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await screen.findByText('爆款标题智能体')
    await user.type(screen.getByRole('textbox', { name: '搜索智能体' }), '标题')

    await waitFor(() => {
      expect(apiMocks.getAgentList).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 1,
          pageSize: 50,
          uncategorized: true,
          name: '标题',
        })
      )
    })
  })

  it('选择当前结果后批量移动并保持工作台打开', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onOpenChange = vi.fn()
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={onOpenChange} />)

    await user.click(await screen.findByRole('checkbox', { name: '选择当前已加载结果' }))
    await user.click(screen.getByRole('combobox', { name: '移动到分类' }))
    await user.click(screen.getByRole('option', { name: '📕 小红书' }))
    await user.click(screen.getByRole('button', { name: '移动 2 个智能体' }))

    await waitFor(() => {
      expect(apiMocks.assignAgentCategory.mock.calls[0]?.[0]).toEqual({
        agentUUIDs: [
          '11111111-1111-4111-8111-111111111111',
          '22222222-2222-4222-8222-222222222222',
        ],
        categoryID: 10,
      })
    })
    expect(onOpenChange).not.toHaveBeenCalled()
    expect(screen.getByText('已选择 0 个，单次最多 200 个')).toBeInTheDocument()
  })

  it('切换来源分类后保留已选智能体并一起移动', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('checkbox', { name: '选择 爆款标题智能体' }))
    await user.click(screen.getByRole('button', { name: '查看分类 小红书' }))
    await user.click(
      await screen.findByRole('checkbox', { name: '选择 小红书爆款笔记智能体' })
    )
    expect(screen.getByText('已选择 2 个，单次最多 200 个')).toBeInTheDocument()

    await user.click(screen.getByRole('combobox', { name: '移动到分类' }))
    await user.click(screen.getByRole('option', { name: '🎬 视频内容' }))
    await user.click(screen.getByRole('button', { name: '移动 2 个智能体' }))

    await waitFor(() => {
      expect(apiMocks.assignAgentCategory.mock.calls[0]?.[0]).toEqual({
        agentUUIDs: [
          '11111111-1111-4111-8111-111111111111',
          '33333333-3333-4333-8333-333333333333',
        ],
        categoryID: 20,
      })
    })
  })

  it('当前来源分类不能再次作为目标分类', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('button', { name: '查看分类 小红书' }))
    await user.click(screen.getByRole('combobox', { name: '移动到分类' }))

    expect(screen.getByRole('option', { name: '📕 小红书' })).toHaveAttribute('data-disabled')
  })

  it('创建分类后返回工作台并选中新分类', async () => {
    const createdCategory: AgentCategory = {
      ...categories[0],
      ID: 30,
      key: 'ecommerce',
      name: '电商经营',
      icon: '🛒',
    }
    apiMocks.createAgentCategory.mockResolvedValue(createdCategory)
    apiMocks.getAgentCategoryList
      .mockResolvedValueOnce(categories)
      .mockResolvedValue([...categories, createdCategory])
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('button', { name: '新建分类' }))
    await user.clear(screen.getByLabelText('分类图标'))
    await user.type(screen.getByLabelText('分类图标'), '🛒')
    await user.type(screen.getByLabelText('分类名称'), '电商经营')
    await user.type(screen.getByLabelText('稳定标识'), 'ecommerce')
    await user.click(screen.getByRole('button', { name: '创建分类' }))

    await waitFor(() => {
      expect(apiMocks.createAgentCategory).toHaveBeenCalledWith(
        expect.objectContaining({ key: 'ecommerce', name: '电商经营', icon: '🛒' })
      )
    })
    expect(await screen.findByRole('heading', { name: '电商经营智能体' })).toBeInTheDocument()
  })

  it('编辑分类使用独立表单并锁定稳定标识', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('button', { name: '管理分类 小红书' }))
    await user.click(screen.getByRole('menuitem', { name: '编辑分类' }))

    expect(screen.getByRole('heading', { name: '编辑分类' })).toBeInTheDocument()
    expect(screen.getByLabelText('分类名称')).toHaveValue('小红书')
    expect(screen.getByLabelText('稳定标识')).toHaveValue('xiaohongshu')
    expect(screen.getByLabelText('稳定标识')).toBeDisabled()
  })

  it('分类标识必须与后端一致为 2-64 位', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('button', { name: '新建分类' }))
    await user.type(screen.getByLabelText('分类名称'), '短标识分类')
    await user.type(screen.getByLabelText('稳定标识'), 'a')

    expect(screen.getByRole('button', { name: '创建分类' })).toBeDisabled()
  })

  it('批量选择不会超过后端单次 200 个的限制', async () => {
    apiMocks.getAgentList.mockResolvedValue({
      list: Array.from({ length: 201 }, (_, index) => ({
        ID: index + 1,
        CreatedAt: '',
        UpdatedAt: '',
        uuid: `agent-${index + 1}`,
        name: `测试智能体 ${index + 1}`,
        categoryID: null,
      })),
      total: 201,
      page: 1,
      pageSize: 201,
    })
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentCategoryManageSheet open onOpenChange={vi.fn()} />)

    await user.click(await screen.findByRole('checkbox', { name: '选择当前已加载结果' }))

    expect(screen.getByText('已选择 200 个，单次最多 200 个')).toBeInTheDocument()
  })
})
