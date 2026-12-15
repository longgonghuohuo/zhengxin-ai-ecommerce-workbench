import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import type { CapabilityFilterOptions } from '../types'
import { CapabilityFilterBar } from './capability-filter-bar'

const options = {
  businessModules: ['视觉设计', '运营增长', '选品与竞品'],
  scenes: ['主图点击预测', '详情页复刻'],
  platforms: ['淘宝', '抖音', '小红书'],
  tags: ['主图'],
  categoryTree: [
    { primaryCategory: '通用', secondaryCategories: ['跨品类通用'] },
    { primaryCategory: '服饰鞋包', secondaryCategories: ['女装', '内衣', '家居服'] },
  ],
  agentCount: 90,
  skillCount: 78,
  moduleOptions: [
    { value: '视觉设计', count: 21 },
    { value: '运营增长', count: 16 },
    { value: '选品与竞品', count: 12 },
  ],
  sceneGroups: {
    视觉设计: [
      { value: '主图点击预测', count: 8 },
      { value: '详情页复刻', count: 5 },
    ],
  },
} satisfies CapabilityFilterOptions

describe('CapabilityFilterBar V3', () => {
  it('keeps multiple customer types and problem modules selected at the same time', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onChange = vi.fn()
    const view = renderWithProviders(
      <CapabilityFilterBar
        filters={{
          page: 1,
          pageSize: 18,
          matchMode: 'prescription',
          customerProfiles: ['shelf-ecommerce'],
          businessModules: ['视觉设计'],
          scenes: [],
        }}
        options={options}
        resultCount={116}
        onChange={onChange}
        onReset={vi.fn()}
      />
    )

    await user.click(screen.getByRole('button', { name: /小红书内容电商/ }))
    expect(onChange).toHaveBeenLastCalledWith({
      customerProfiles: ['shelf-ecommerce', 'xiaohongshu'],
      page: 1,
    })

    view.rerender(
      <CapabilityFilterBar
        filters={{
          page: 1,
          pageSize: 18,
          matchMode: 'prescription',
          customerProfiles: ['shelf-ecommerce', 'xiaohongshu'],
          businessModules: ['视觉设计'],
          scenes: [],
        }}
        options={options}
        resultCount={116}
        onChange={onChange}
        onReset={vi.fn()}
      />
    )
    await user.click(screen.getByRole('button', { name: /做运营增长/ }))
    expect(onChange).toHaveBeenLastCalledWith(
      expect.objectContaining({ businessModules: ['视觉设计', '运营增长'], page: 1 })
    )
  })

  it('keeps exactly one primary scene and promotes the next scene when it is removed', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onChange = vi.fn()
    renderWithProviders(
      <CapabilityFilterBar
        filters={{
          page: 1,
          pageSize: 18,
          matchMode: 'prescription',
          businessModules: ['视觉设计'],
          scenes: ['主图点击预测', '详情页复刻'],
          primaryScene: '主图点击预测',
        }}
        options={options}
        resultCount={21}
        onChange={onChange}
        onReset={vi.fn()}
      />
    )

    expect(screen.getByRole('combobox', { name: 'S级首战场景' })).toHaveTextContent('主图点击预测')
    await user.click(screen.getByRole('button', { name: '主图点击预测 8项' }))
    expect(onChange).toHaveBeenLastCalledWith({
      scenes: ['详情页复刻'],
      primaryScene: '详情页复刻',
      page: 1,
    })
  })

  it('supports multi-category diagnosis and product objects without hard filtering', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onChange = vi.fn()
    renderWithProviders(
      <CapabilityFilterBar
        filters={{ page: 1, pageSize: 18, matchMode: 'prescription' }}
        options={options}
        resultCount={168}
        onChange={onChange}
        onReset={vi.fn()}
      />
    )

    expect(screen.getByRole('combobox', { name: '渠道平台' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: '一级品类' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: '二级品类' })).toHaveAttribute('tabindex', '-1')

    const product = screen.getByRole('textbox', { name: '产品对象' })
    await user.type(product, '无痕内衣{enter}')
    expect(onChange).toHaveBeenLastCalledWith({ products: ['无痕内衣'], page: 1 })
  })

  it('keeps exact administrative filters in the advanced area', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onChange = vi.fn()
    renderWithProviders(
      <CapabilityFilterBar
        filters={{ page: 1, pageSize: 18, matchMode: 'prescription' }}
        options={options}
        resultCount={168}
        onChange={onChange}
        onReset={vi.fn()}
      />
    )

    expect(screen.getByLabelText('搜索客户问题或能力')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /更多筛选/ }))
    await user.click(screen.getByRole('combobox', { name: '标签' }))
    await user.click(screen.getByRole('option', { name: '主图' }))
    expect(onChange).toHaveBeenLastCalledWith({ tag: '主图', page: 1 })
  })

  it('surfaces filter-option failures and retries without hiding search', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const retry = vi.fn()
    renderWithProviders(
      <CapabilityFilterBar
        filters={{ page: 1, pageSize: 18, matchMode: 'prescription' }}
        resultCount={12}
        optionsError
        onRetryOptions={retry}
        onChange={vi.fn()}
        onReset={vi.fn()}
      />
    )

    expect(screen.getByRole('alert')).toHaveTextContent('事项与场景加载失败')
    await user.click(screen.getByRole('button', { name: '重新加载' }))
    expect(retry).toHaveBeenCalledOnce()
  })

  it('does not leak scenes from another selected module', () => {
    renderWithProviders(
      <CapabilityFilterBar
        filters={{
          page: 1,
          pageSize: 18,
          matchMode: 'prescription',
          businessModules: ['运营增长'],
          scenes: [],
        }}
        options={options}
        resultCount={16}
        onChange={vi.fn()}
        onReset={vi.fn()}
      />
    )

    expect(screen.getByText('已选事项下暂时没有可用场景。')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '主图点击预测 8项' })).not.toBeInTheDocument()
  })
})
