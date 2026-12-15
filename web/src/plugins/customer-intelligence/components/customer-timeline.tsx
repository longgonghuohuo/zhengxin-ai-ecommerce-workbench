import { useMemo, useState } from 'react'
import { ArrowRightLeft, Bot, CalendarDays, ChevronDown, ChevronUp, ExternalLink, FileSearch, Inbox, MessageSquareText, Video } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { TimelineEvent } from '../types'
import { formatTimestamp } from './format'

interface CustomerTimelineProps {
  events: TimelineEvent[]
  onOpenEvidence: (eventId: string) => void
  onChatMeeting?: (event: TimelineEvent) => void
  onMoveMeetingToPending?: (event: TimelineEvent) => void
  onReassignMeeting?: (event: TimelineEvent, customerUid: string) => void
  customerOptions?: Array<{ customerUid: string; displayName: string }>
}

type DateRange = '30' | '90' | '365' | 'all' | 'custom'

type TimelineCard =
  | { kind: 'chat-day'; date: string; sortAt: string; events: TimelineEvent[] }
  | { kind: 'meeting'; sortAt: string; event: TimelineEvent }

const dateKeyFormatter = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'Asia/Shanghai',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})

const eventDateKey = (value: string) => {
  const parts = dateKeyFormatter.formatToParts(new Date(value))
  const year = parts.find((part) => part.type === 'year')?.value ?? ''
  const month = parts.find((part) => part.type === 'month')?.value ?? ''
  const day = parts.find((part) => part.type === 'day')?.value ?? ''
  return `${year}-${month}-${day}`
}

const shortMeetingSummary = (text: string) => {
  const chars = Array.from(text.trim())
  return chars.length > 50 ? `${chars.slice(0, 50).join('')}…` : chars.join('')
}

const sourceLabel = (event: TimelineEvent): string =>
  ({
    wechat_chat: '微信聊天',
    feishu_chat: '旧飞书聊天（非微信）',
    feishu_meeting: '飞书会议',
    feishu_minutes: '飞书妙记',
  })[event.source_system]

const meetingSummaryText = (event: TimelineEvent): string => {
  switch (event.meeting_summary_status) {
    case 'confirmed':
      return event.meeting_summary?.trim()
        ? shortMeetingSummary(event.meeting_summary)
        : '已确认状态缺少摘要正文'
    case 'pending':
      return event.meeting_summary_candidate?.trim()
        ? `待审核：${shortMeetingSummary(event.meeting_summary_candidate)}`
        : '总结待审核确认'
    case 'rejected':
      return '候选摘要已驳回，等待新版本'
    case 'missing':
    default:
      return '会议原文尚未入库，暂时无法总结'
  }
}

const dateLabel = (value: string) => {
  const [year, month, day] = value.split('-')
  return `${year}年${Number(month)}月${Number(day)}日`
}

const meetingActionClass = 'h-8 rounded-md border-border bg-background px-3 text-xs font-medium text-muted-foreground shadow-none hover:bg-muted hover:text-foreground'

export const CustomerTimeline = ({
  events,
  onOpenEvidence,
  onChatMeeting,
  onMoveMeetingToPending,
  onReassignMeeting,
  customerOptions = [],
}: CustomerTimelineProps) => {
  const [startedAt, setStartedAt] = useState('')
  const [endedAt, setEndedAt] = useState('')
  const [meetingsOnly, setMeetingsOnly] = useState(false)
  const [range, setRange] = useState<DateRange>('30')
  const [expandedChatDays, setExpandedChatDays] = useState<Set<string>>(() => new Set())

  const cards = useMemo(() => {
    const filtered = events
      .filter((event) => !meetingsOnly || event.source_type === 'meeting')
      .filter((event) => {
        const date = eventDateKey(event.occurred_at)
        if (range === 'custom') return (!startedAt || date >= startedAt) && (!endedAt || date <= endedAt)
        if (range === 'all') return true
        const rangeDays = Number(range)
        const cutoff = new Date()
        cutoff.setDate(cutoff.getDate() - rangeDays)
        return Date.parse(event.occurred_at) >= cutoff.getTime()
      })
      .sort((left, right) => Date.parse(left.occurred_at) - Date.parse(right.occurred_at))

    const chatDays = new Map<string, TimelineEvent[]>()
    const result: TimelineCard[] = []
    filtered.forEach((event) => {
      if (event.source_type === 'meeting') {
        result.push({ kind: 'meeting', sortAt: event.occurred_at, event })
        return
      }
      const date = eventDateKey(event.occurred_at)
      const sameDay = chatDays.get(date) ?? []
      sameDay.push(event)
      chatDays.set(date, sameDay)
    })
    chatDays.forEach((dayEvents, date) => {
      result.push({ kind: 'chat-day', date, sortAt: dayEvents[0].occurred_at, events: dayEvents })
    })
    return result.sort((left, right) => Date.parse(left.sortAt) - Date.parse(right.sortAt))
  }, [endedAt, events, meetingsOnly, range, startedAt])

  if (events.length === 0) {
    return (
      <div className="py-14 text-center">
        <p className="text-sm font-medium">暂无已确认沟通记录</p>
        <p className="mt-1 text-sm text-muted-foreground">弱证据和待复核事件不会进入正式客户时间线。</p>
      </div>
    )
  }

  return (
    <div className="space-y-4 py-4 font-sans">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          {([
            ['30', '最近30天'],
            ['90', '最近90天'],
            ['365', '最近1年'],
            ['all', '全部'],
          ] as Array<[DateRange, string]>).map(([value, label]) => (
            <Button
              key={value}
              type="button"
              variant="outline"
              size="sm"
              aria-pressed={range === value}
              className={range === value ? 'border-[#c95c3a] bg-[#fff5f0] text-[#b94727] hover:bg-[#ffede4]' : 'bg-white'}
              onClick={() => setRange(value)}
            >
              {label}
            </Button>
          ))}
          <Popover>
            <PopoverTrigger asChild>
              <Button type="button" variant="outline" size="icon" aria-label="自定义日期" className={range === 'custom' ? 'border-[#c95c3a] bg-[#fff5f0] text-[#b94727]' : 'bg-white'}>
                <CalendarDays className="h-4 w-4" />
              </Button>
            </PopoverTrigger>
            <PopoverContent align="start" className="w-80 space-y-3">
              <div className="space-y-1.5">
                <Label htmlFor="timeline-started-at" className="text-xs">开始日期</Label>
                <Input id="timeline-started-at" type="date" value={startedAt} onChange={(changeEvent) => { setStartedAt(changeEvent.target.value); setRange('custom') }} />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="timeline-ended-at" className="text-xs">结束日期</Label>
                <Input id="timeline-ended-at" type="date" value={endedAt} onChange={(changeEvent) => { setEndedAt(changeEvent.target.value); setRange('custom') }} />
              </div>
              <Button type="button" variant="ghost" size="sm" onClick={() => { setStartedAt(''); setEndedAt(''); setRange('all') }}>清除日期</Button>
            </PopoverContent>
          </Popover>
        </div>
        <label
          htmlFor="meetings-only"
          className="flex h-9 cursor-pointer items-center gap-2 rounded-md border border-border bg-background px-3 text-xs font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
        >
          <Checkbox
            id="meetings-only"
            checked={meetingsOnly}
            onCheckedChange={(checked) => setMeetingsOnly(checked === true)}
          />
          <span>只看会议</span>
        </label>
      </div>

      <div className="relative space-y-4 before:absolute before:bottom-5 before:left-[19px] before:top-5 before:w-px before:bg-stone-200">
        {cards.map((card) => {
          if (card.kind === 'chat-day') {
            const isExpanded = expandedChatDays.has(card.date)
            const dayEvents = isExpanded ? card.events : card.events.slice(0, 3)
            return (
              <article key={`chat-${card.date}`} className="relative grid grid-cols-[40px_minmax(0,1fr)] gap-4">
                <div className="z-[1] flex h-10 w-10 items-center justify-center rounded-full border-4 border-[#f7f5f0] bg-[#dceadf] text-[#4d7b5c]">
                  <MessageSquareText className="h-4 w-4" />
                </div>
                <div className="overflow-hidden rounded-xl border border-stone-200 bg-white shadow-[0_3px_14px_rgba(69,56,45,0.05)]">
                  <div className="flex flex-wrap items-center justify-between gap-2 border-b border-stone-100 bg-[#fbfaf7] px-5 py-3">
                    <div className="flex items-center gap-2">
                      <h3 className="font-semibold">{dateLabel(card.date)}·微信聊天</h3>
                      <Badge variant="outline">{card.events.length} 条</Badge>
                    </div>
                    <span className="text-xs text-muted-foreground">同一天消息已合并</span>
                  </div>
                  <div className="divide-y divide-stone-100">
                    {dayEvents.map((event) => {
                      const actor = event.actor_name?.trim()
                        || (event.actor_role === 'customer' ? '客户' : event.actor_role === 'staff' ? '服务团队' : '未知发言人')
                      const content = event.content?.trim() || event.summary?.trim() || '正文尚未入库'
                      return (
                        <div key={event.event_id} className="grid gap-2 px-4 py-3 text-sm md:grid-cols-[120px_80px_minmax(0,1fr)_auto] md:items-start">
                          <span className="truncate font-medium" title={actor}>{actor}</span>
                          <time className="text-xs text-muted-foreground">{formatTimestamp(event.occurred_at).slice(-5)}</time>
                          <p className="whitespace-pre-wrap leading-6">{content}</p>
                          <Button variant="ghost" size="sm" className="text-stone-500" onClick={() => onOpenEvidence(event.event_id)}>
                            <FileSearch className="mr-1 h-4 w-4" />来源
                          </Button>
                        </div>
                      )
                    })}
                    {card.events.length > 3 ? (
                      <Button
                        type="button"
                        variant="ghost"
                        className="h-11 w-full rounded-none text-xs text-stone-500"
                        onClick={() => setExpandedChatDays((current) => {
                          const next = new Set(current)
                          if (next.has(card.date)) next.delete(card.date)
                          else next.add(card.date)
                          return next
                        })}
                      >
                        {isExpanded ? <ChevronUp className="mr-1 h-3.5 w-3.5" /> : <ChevronDown className="mr-1 h-3.5 w-3.5" />}
                        {isExpanded ? '收起当日消息' : `展开全部 ${card.events.length} 条`}
                      </Button>
                    ) : null}
                  </div>
                </div>
              </article>
            )
          }

          const event = card.event
          return (
            <article key={event.event_id} className="relative grid grid-cols-[40px_minmax(0,1fr)] gap-4">
              <div className="z-[1] flex h-10 w-10 items-center justify-center rounded-full border-4 border-[#f7f5f0] bg-[#e3e1f2] text-[#5b568a]">
                <Video className="h-4 w-4" />
              </div>
              <div className="overflow-hidden rounded-xl border border-stone-200 bg-white shadow-[0_3px_14px_rgba(69,56,45,0.05)]">
                <div className="flex flex-wrap items-start justify-between gap-3 border-b border-stone-100 px-5 py-4">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="secondary">{sourceLabel(event)}</Badge>
                      <h3 className="font-semibold">{event.title}</h3>
                    </div>
                    <p className="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
                      <CalendarDays className="h-3.5 w-3.5" />{formatTimestamp(event.occurred_at)}
                    </p>
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    {event.source_url ? (
                      <Button asChild size="sm" variant="outline" className={meetingActionClass}>
                        <a href={event.source_url} target="_blank" rel="noreferrer"><ExternalLink className="mr-1.5 h-3.5 w-3.5" />查看回放原文</a>
                      </Button>
                    ) : <span className="px-2 text-xs text-muted-foreground">原文链接暂不可用</span>}
                    {onChatMeeting ? <Button size="sm" variant="outline" className={meetingActionClass} onClick={() => onChatMeeting(event)}><Bot className="mr-1.5 h-3.5 w-3.5" />聊这场会议</Button> : null}
                    {onReassignMeeting && customerOptions.length ? (
                      <Select onValueChange={(customerUid) => onReassignMeeting(event, customerUid)}>
                        <SelectTrigger size="sm" aria-label="重新归属会议" className={`${meetingActionClass} w-[124px]`}>
                          <span className="flex min-w-0 items-center gap-1.5">
                            <ArrowRightLeft className="h-3.5 w-3.5 shrink-0" />
                            <SelectValue placeholder="重新归属" />
                          </span>
                        </SelectTrigger>
                        <SelectContent>
                          {customerOptions.map((option) => <SelectItem key={option.customerUid} value={option.customerUid}>{option.displayName}</SelectItem>)}
                        </SelectContent>
                      </Select>
                    ) : null}
                    {onMoveMeetingToPending ? <Button variant="outline" size="sm" className={meetingActionClass} onClick={() => onMoveMeetingToPending(event)}><Inbox className="mr-1.5 h-3.5 w-3.5" />移入待分配会议池</Button> : null}
                    <Button variant="ghost" size="sm" className="h-8 px-2 text-xs text-muted-foreground" onClick={() => onOpenEvidence(event.event_id)}><FileSearch className="mr-1.5 h-3.5 w-3.5" />来源</Button>
                  </div>
                </div>

                <div className="p-5">
                  <p className="mb-2 text-xs font-medium text-muted-foreground">会议原文（卡片内滚动）</p>
                  <div data-testid={`meeting-transcript-${event.event_id}`} className="h-36 min-h-36 max-h-[70vh] resize-y overflow-auto rounded-lg border border-stone-200 bg-[#fbfaf7] p-3 text-sm leading-6">
                    <p className="whitespace-pre-wrap">{event.content?.trim() || '会议原文尚未入库'}</p>
                  </div>
                  <div className="mt-3 rounded-lg border border-stone-200 bg-[#faf8f4] p-3">
                    <p className="text-xs font-medium text-stone-500">会议总结（50字内）</p>
                    <p className="mt-1 text-sm leading-relaxed">{meetingSummaryText(event)}</p>
                  </div>
                </div>
              </div>
            </article>
          )
        })}
      </div>

      {!cards.length ? (
        <div className="rounded-xl border border-dashed py-12 text-center text-sm text-muted-foreground">当前日期和类型筛选下没有沟通记录。</div>
      ) : null}
    </div>
  )
}
