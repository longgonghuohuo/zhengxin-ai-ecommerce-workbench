import { MemoryRouter } from 'react-router-dom'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ServiceCustomerDashboard } from '../components'
import type { ServiceCustomerRecord } from '../types'
import { CustomerListPage } from './customer-list-page'

vi.mock('../hooks', () => ({
  useCreateCustomer: () => ({ mutate: vi.fn(), isPending: false }),
  useCustomerManagers: () => ({ data: [], isLoading: false }),
  useCompanyWeeklyFollowUps: () => ({ data: [], isLoading: false, isError: false }),
  useSourceHealth: () => ({ data: { items: [], data_mode: 'fixture' }, isLoading: false, isError: false }),
  useCustomerList: () => ({
    data: {
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      data_as_of: '2026-08-12T10:30:00+08:00',
      source_status: 'healthy',
      data_mode: 'fixture',
    },
    isLoading: false,
    isError: false,
    error: null,
    refetch: vi.fn(),
  }),
}))

describe('CustomerListPage', () => {
  it('将合成数据展示为服务期客户经营看台', () => {
    render(
      <MemoryRouter>
        <CustomerListPage />
      </MemoryRouter>
    )

    expect(screen.getByRole('heading', { name: '服务期客户看台' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /正在服务期/ })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: /已过期客户/ })).toBeInTheDocument()
    expect(screen.queryByText('最近导入的客户消息')).not.toBeInTheDocument()
    expect(screen.getAllByText('客户成就').length).toBeGreaterThan(0)
    expect(screen.getByRole('heading', { name: '公司本周跟进总览' })).toBeInTheDocument()
  })

  it('移除消息时间列后仍在数据来源卡保留采集范围提示', () => {
    const records: ServiceCustomerRecord[] = [{
      customer_uid: 'customer-lu',
      display_name: '猫课-陆佳君AI陪跑年度 第八期',
      roster_status: 'active',
      service_status: 'active',
      service_ends_at: '2026-12-31T00:00:00Z',
      manager_name: '考拉',
      manager_team: '—',
      last_customer_message_at: '2026-05-11T04:28:48+08:00',
      last_meeting_at: '2026-07-29T15:56:00+08:00',
      achievements: [],
      landed_skills: [],
      current_step: '待确认',
      next_step: '待确认',
      needs_follow_up: false,
      dashboard_status: 'pending',
    }]

    render(
      <ServiceCustomerDashboard
        records={records}
        dataMode="remote"
        sourceHealth={[{
          source_type: 'wechat_chat',
          status: 'error',
          message: 'partial_capture',
          pending_count: 0,
          failed_item_count: 0,
          metadata: { capture_scope: 'at_me_only' },
        }]}
        onOpenCustomer={vi.fn()}
      />
    )

    expect(screen.queryByText('最近导入的客户消息')).not.toBeInTheDocument()
    expect(screen.queryByText('最近已导入：05/11 04:28')).not.toBeInTheDocument()
    expect(screen.getByText('仅含 @ 机器人消息')).toBeInTheDocument()
  })

  it('两张客户表按每页20条独立分页', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const records: ServiceCustomerRecord[] = Array.from({ length: 21 }, (_, index) => ({
      customer_uid: `customer-${index + 1}`,
      display_name: `分页客户${index + 1}`,
      roster_status: 'expired',
      service_status: 'expired',
      service_ends_at: '2026-07-01T00:00:00Z',
      manager_name: '合成经理',
      manager_team: '—',
      last_customer_message_at: null,
      last_meeting_at: null,
      achievements: [],
      landed_skills: [],
      current_step: '待确认',
      next_step: '待确认',
      needs_follow_up: false,
      dashboard_status: 'pending',
    }))

    render(<ServiceCustomerDashboard records={records} onOpenCustomer={vi.fn()} />)

    expect(screen.getByText('分页客户1')).toBeInTheDocument()
    expect(screen.queryByText('分页客户21')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '已过期客户下一页' }))
    expect(screen.queryByText('分页客户1')).not.toBeInTheDocument()
    expect(screen.getByText('分页客户21')).toBeInTheDocument()
  })

  it('主页搜索输入即生效且保留各状态独立表', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(
      <MemoryRouter>
        <CustomerListPage />
      </MemoryRouter>
    )

    await user.type(screen.getByRole('textbox', { name: '搜索服务期客户' }), '示例客户丙')

    expect(screen.getByRole('heading', { name: '正在服务期 （0位）' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '已过期客户 （1位）' })).toBeInTheDocument()
    expect(screen.getByText('示例客户丙｜教育团队')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('当前共找到 1 位客户')
  })
})
