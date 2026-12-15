import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TimelineEvent } from '../types'
import { CustomerTimeline } from './customer-timeline'

const longMeetingSummary =
  '这次会议确认了销售知识库的范围、第一批资料负责人、测试节奏以及下周复盘时间，同时明确先完成可验证的小范围试点再继续扩展。'

const events: TimelineEvent[] = [
  {
    event_id: 'chat-1',
    occurred_at: '2026-08-12T09:00:00+08:00',
    source_type: 'chat',
    source_system: 'wechat_chat',
    title: '客户消息',
    summary: '',
    content: null,
    content_available: false,
    actor_role: 'customer',
    meeting_summary_status: 'missing',
    evidence_id: 'e-chat-1',
    evidence_hash: 'hash-chat',
    run_id: 'run-1',
    data_as_of: '2026-08-12T09:00:00+08:00',
  },
  {
    event_id: 'meeting-1',
    occurred_at: '2026-08-11T16:00:00+08:00',
    source_type: 'meeting',
    source_system: 'feishu_minutes',
    title: '项目推进会议',
    summary: '',
    meeting_summary: longMeetingSummary,
    content_available: true,
    meeting_summary_status: 'confirmed',
    source_url: 'https://meetings.feishu.cn/minutes/meeting-1',
    actor_role: 'unknown',
    evidence_id: 'e-meeting-1',
    evidence_hash: 'hash-meeting',
    run_id: 'run-1',
    data_as_of: '2026-08-12T09:00:00+08:00',
  },
]

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-08-13T12:00:00+08:00'))
})

afterEach(() => {
  vi.useRealTimers()
})

describe('CustomerTimeline', () => {
  it('按统一时间线展示聊天与会议，并把会议总结控制在50字内', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<CustomerTimeline events={events} onOpenEvidence={vi.fn()} />)

    expect(screen.getByText('正文尚未入库')).toBeInTheDocument()
    expect(screen.getByText('会议总结（50字内）')).toBeInTheDocument()
    expect(
      screen.getByText((content) => content.endsWith('…') && Array.from(content).length === 51)
    ).toBeInTheDocument()

    const meetingsOnly = screen.getByRole('checkbox', { name: '只看会议' })
    expect(meetingsOnly).not.toBeChecked()
    await user.click(meetingsOnly)
    expect(meetingsOnly).toBeChecked()
    expect(screen.getByText('项目推进会议')).toBeInTheDocument()
    expect(screen.queryByText('正文尚未入库')).not.toBeInTheDocument()
  })

  it('区分会议摘要待审核与原文缺失', () => {
    render(
      <CustomerTimeline
        events={[
          {
            ...events[1],
            event_id: 'pending',
            meeting_summary: '',
            meeting_summary_candidate: '',
            meeting_summary_status: 'pending',
          },
          {
            ...events[1],
            event_id: 'missing',
            meeting_summary: '',
            meeting_summary_status: 'missing',
          },
        ]}
        onOpenEvidence={vi.fn()}
      />
    )

    expect(screen.getByText('总结待审核确认')).toBeInTheDocument()
    expect(screen.getByText('会议原文尚未入库，暂时无法总结')).toBeInTheDocument()
  })

  it('支持快捷日期和自定义日期过滤沟通卡片', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<CustomerTimeline events={events} onOpenEvidence={vi.fn()} />)
    expect(screen.getByRole('button', { name: '最近30天' })).toHaveAttribute('aria-pressed', 'true')
    await user.click(screen.getByRole('button', { name: '自定义日期' }))
    fireEvent.change(screen.getByLabelText('开始日期'), { target: { value: '2026-08-12' } })
    expect(screen.queryByText('项目推进会议')).not.toBeInTheDocument()
    expect(screen.getByText('正文尚未入库')).toBeInTheDocument()
  })

  it('同一天聊天默认只展示三条，避免大量消息把页面无限拉长', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const dayChats = Array.from({ length: 4 }, (_, index) => ({
      ...events[0],
      event_id: `chat-${index + 1}`,
      content: `第 ${index + 1} 条消息`,
      occurred_at: `2026-08-12T${String(index + 8).padStart(2, '0')}:00:00+08:00`,
    }))
    render(<CustomerTimeline events={dayChats} onOpenEvidence={vi.fn()} />)

    expect(screen.queryByText('第 4 条消息')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '展开全部 4 条' }))
    expect(screen.getByText('第 4 条消息')).toBeInTheDocument()
  })

  it('会议卡片提供回放原文链接并允许从右下角拖动调整高度', () => {
    render(<CustomerTimeline events={events} onOpenEvidence={vi.fn()} />)

    expect(screen.getByRole('link', { name: '查看回放原文' })).toHaveAttribute(
      'href',
      'https://meetings.feishu.cn/minutes/meeting-1'
    )
    const transcript = screen.getByTestId('meeting-transcript-meeting-1')
    expect(transcript).toHaveClass('resize-y')
    expect(transcript).toHaveClass('overflow-auto')
  })
})
