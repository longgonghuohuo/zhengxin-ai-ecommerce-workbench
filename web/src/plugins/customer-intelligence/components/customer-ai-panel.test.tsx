import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { CustomerAIChatSheet } from './customer-ai-panel'

describe('CustomerAIChatSheet', () => {
  it('默认只展示当前客户的三条历史，点击后再展开其余历史', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={queryClient}>
        <CustomerAIChatSheet
          open
          onOpenChange={vi.fn()}
          customerUid="cust_fixture_001"
          customerName="示例客户甲"
          dataMode="fixture"
        />
      </QueryClientProvider>
    )

    expect(screen.getByText('客户现状和下一步')).toBeInTheDocument()
    expect(screen.getByText('首次上线检查会复盘')).toBeInTheDocument()
    expect(screen.getByText('本周产出物整理')).toBeInTheDocument()
    expect(screen.queryByText('试用复盘会结论')).not.toBeInTheDocument()
    expect(screen.getByText('这里只显示你本人和该客户的聊天，其他同事不可见。')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '展开全部（8）' }))
    expect(screen.getByText('试用复盘会结论')).toBeInTheDocument()
  })
})
