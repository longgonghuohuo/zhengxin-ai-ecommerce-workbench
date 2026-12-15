import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { AgentCategoryAssignmentSheet } from './agent-category-assignment-sheet'
import type { AgentCategory } from '../types'

const apiMocks = vi.hoisted(() => ({
  assignAgentCategory: vi.fn(),
  getAgentList: vi.fn(),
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
    icon: '🎬',
    tone: 'blue',
    sortOrder: 20,
    status: 1,
  },
]

describe('AgentCategoryAssignmentSheet', () => {
  beforeEach(() => {
    apiMocks.assignAgentCategory.mockResolvedValue({ updated: 2 })
    apiMocks.getAgentList.mockResolvedValue({
      list: [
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
          name: '短视频脚本智能体',
          avatar: '🎬',
          categoryID: 20,
          category: categories[1],
        },
        {
          ID: 3,
          CreatedAt: '',
          UpdatedAt: '',
          uuid: '33333333-3333-4333-8333-333333333333',
          name: '小红书目标分类智能体',
          avatar: '📕',
          categoryID: 10,
          category: categories[0],
        },
      ],
      total: 3,
      page: 1,
      pageSize: 50,
    })
  })

  it('多选智能体并移动到默认目标分类', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onOpenChange = vi.fn()
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={onOpenChange}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await user.click(await screen.findByRole('checkbox', { name: '选择 爆款标题智能体' }))
    await user.click(screen.getByRole('checkbox', { name: '选择 短视频脚本智能体' }))
    await user.click(screen.getByRole('button', { name: '移动所选 2 个智能体' }))

    await waitFor(() => {
      expect(apiMocks.assignAgentCategory.mock.calls[0]?.[0]).toEqual({
        agentUUIDs: [
          '11111111-1111-4111-8111-111111111111',
          '22222222-2222-4222-8222-222222222222',
        ],
        categoryID: 10,
      })
    })
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('选择未分类来源后按未分类条件重新查询', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await screen.findByText('爆款标题智能体')
    await user.click(screen.getByRole('combobox', { name: '来源分类' }))
    await user.click(screen.getByRole('option', { name: '🤖 其他智能体（未分类）' }))

    await waitFor(() => {
      expect(apiMocks.getAgentList).toHaveBeenCalledWith(
        expect.objectContaining({ page: 1, pageSize: 50, uncategorized: true })
      )
    })
  })

  it('选择具体来源分类后按 categoryID 重新查询', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await screen.findByText('爆款标题智能体')
    await user.click(screen.getByRole('combobox', { name: '来源分类' }))
    await user.click(screen.getByRole('option', { name: '🎬 视频内容' }))

    await waitFor(() => {
      expect(apiMocks.getAgentList).toHaveBeenCalledWith(
        expect.objectContaining({ page: 1, pageSize: 50, categoryID: 20 })
      )
    })
  })

  it('全部来源按当前分类分组并隐藏目标分类智能体', async () => {
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    expect(await screen.findByRole('heading', { name: '🎬 视频内容' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '🤖 其他智能体（未分类）' })).toBeInTheDocument()
    expect(screen.queryByText('小红书目标分类智能体')).not.toBeInTheDocument()
  })

  it('切换来源分类后保留勾选并一起提交', async () => {
    apiMocks.getAgentList.mockImplementation(async (params: { categoryID?: number }) => ({
      list:
        params.categoryID === 20
          ? [
              {
                ID: 2,
                CreatedAt: '',
                UpdatedAt: '',
                uuid: '22222222-2222-4222-8222-222222222222',
                name: '短视频脚本智能体',
                avatar: '🎬',
                categoryID: 20,
                category: categories[1],
              },
            ]
          : [
              {
                ID: 1,
                CreatedAt: '',
                UpdatedAt: '',
                uuid: '11111111-1111-4111-8111-111111111111',
                name: '爆款标题智能体',
                avatar: '📕',
                categoryID: null,
              },
            ],
      total: 1,
      page: 1,
      pageSize: 50,
    }))

    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await user.click(await screen.findByRole('checkbox', { name: '选择 爆款标题智能体' }))
    await user.click(screen.getByRole('combobox', { name: '来源分类' }))
    await user.click(screen.getByRole('option', { name: '🎬 视频内容' }))
    await user.click(await screen.findByRole('checkbox', { name: '选择 短视频脚本智能体' }))
    await user.click(screen.getByRole('button', { name: '移动所选 2 个智能体' }))

    await waitFor(() => {
      expect(apiMocks.assignAgentCategory.mock.calls[0]?.[0]).toEqual({
        agentUUIDs: [
          '11111111-1111-4111-8111-111111111111',
          '22222222-2222-4222-8222-222222222222',
        ],
        categoryID: 10,
      })
    })
  })

  it('切换目标分类后移除已经属于新目标的勾选', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await user.click(await screen.findByRole('checkbox', { name: '选择 短视频脚本智能体' }))
    expect(screen.getByRole('button', { name: '移动所选 1 个智能体' })).toBeEnabled()

    await user.click(screen.getByRole('combobox', { name: '目标分类' }))
    await user.click(screen.getByRole('option', { name: '🎬 视频内容' }))

    expect(screen.getByRole('button', { name: '移动所选 0 个智能体' })).toBeDisabled()
    expect(screen.queryByText('短视频脚本智能体')).not.toBeInTheDocument()
  })

  it('当前页全是目标分类时仍可加载后续候选', async () => {
    apiMocks.getAgentList.mockImplementation(async (params: { page: number }) => ({
      list:
        params.page === 1
          ? [
              {
                ID: 3,
                CreatedAt: '',
                UpdatedAt: '',
                uuid: '33333333-3333-4333-8333-333333333333',
                name: '小红书目标分类智能体',
                categoryID: 10,
                category: categories[0],
              },
            ]
          : [
              {
                ID: 2,
                CreatedAt: '',
                UpdatedAt: '',
                uuid: '22222222-2222-4222-8222-222222222222',
                name: '短视频脚本智能体',
                categoryID: 20,
                category: categories[1],
              },
            ],
      total: 2,
      page: params.page,
      pageSize: 1,
    }))

    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    expect(await screen.findByText('当前已加载结果中的智能体已经属于目标分类')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '加载更多' }))

    expect(await screen.findByText('短视频脚本智能体')).toBeInTheDocument()
  })

  it('分类列表后台刷新时保留当前勾选', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const { rerender } = renderWithProviders(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories}
        initialCategoryID={10}
      />
    )

    await user.click(await screen.findByRole('checkbox', { name: '选择 爆款标题智能体' }))
    rerender(
      <AgentCategoryAssignmentSheet
        open
        onOpenChange={vi.fn()}
        categories={categories.map((category) => ({ ...category }))}
        initialCategoryID={10}
      />
    )

    expect(screen.getByRole('button', { name: '移动所选 1 个智能体' })).toBeEnabled()
  })
})
