import type { ReactNode } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { KnowledgeBaseMultiSelect } from './knowledge-base-multi-select'

const apiMocks = vi.hoisted(() => ({
  getKnowledgeBaseList: vi.fn(),
}))

vi.mock('@/plugins/knowledge/api', () => apiMocks)

describe('KnowledgeBaseMultiSelect', () => {
  it('重新进入智能体编辑页时不复用创建知识库前的空缓存', async () => {
    const client = new QueryClient({
      defaultOptions: {
        queries: {
          retry: false,
          refetchOnMount: false,
          staleTime: 0,
        },
      },
    })
    client.setQueryData(['knowledgeBaseMultiSelect'], {
      list: [],
      total: 0,
      page: 1,
      pageSize: 999,
    })

    apiMocks.getKnowledgeBaseList.mockResolvedValue({
      list: [
        {
          ID: 10,
          name: '新建产品知识库',
          description: '智能体应可检索到这个知识库',
          tags: '',
          documentCount: 1,
          chunkCount: 3,
          CreatedAt: '2026-09-01T15:40:16+08:00',
          UpdatedAt: '2026-09-01T15:40:16+08:00',
          status: 1,
          contentType: 'document',
          visibilityScope: 'private',
        },
      ],
      total: 1,
      page: 1,
      pageSize: 999,
    })

    const Wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    render(<KnowledgeBaseMultiSelect value={[]} onChange={vi.fn()} />, {
      wrapper: Wrapper,
    })

    await user.click(screen.getByRole('combobox'))

    expect(await screen.findByText('新建产品知识库')).toBeInTheDocument()
    expect(apiMocks.getKnowledgeBaseList).toHaveBeenCalledWith({ page: 1, pageSize: 999 })
  })
})
