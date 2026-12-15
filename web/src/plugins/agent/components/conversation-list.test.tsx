import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ConversationList, type ConversationItem } from './conversation-list'

describe('ConversationList', () => {
  it('shows time on the title row and prompt version as separate primary metadata', () => {
    const item = {
      key: 'session-1',
      label: '退款回复检查',
      timestamp: Date.now(),
      group: '今天',
      meta: '成员可见',
      badge: 'v3',
      timeLabel: '2分钟前',
    } as ConversationItem

    render(<ConversationList items={[item]} activeKey="session-1" onActiveChange={vi.fn()} />)

    expect(screen.getByText('退款回复检查')).toBeInTheDocument()
    expect(screen.getByText('2分钟前')).toBeInTheDocument()
    expect(screen.getByText('v3')).toBeInTheDocument()
    expect(screen.getByText('成员可见')).toBeInTheDocument()
  })
})
