import { useMemo, useState } from 'react'
import { Check, FileSearch, X } from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useCustomerEvidence, useReviewMeetingSummary } from '../hooks'
import type { DataMode, TimelineEvent } from '../types'
import { CustomerErrorState } from './customer-error-state'
import { formatTimestamp } from './format'
import { countSummaryChars, meetingSummaryStatusLabel } from './meeting-summary-review'

interface MeetingSummaryReviewWorkbenchProps {
  customerUid: string
  dataMode: DataMode
  events: TimelineEvent[]
}

const isFeishuMeetingEvent = (event: TimelineEvent): boolean =>
  event.source_type === 'meeting' &&
  (event.source_system === 'feishu_meeting' || event.source_system === 'feishu_minutes')

const sourceLabel = (event: TimelineEvent): string =>
  event.source_system === 'feishu_minutes' ? '飞书妙记' : '飞书会议'

export const MeetingSummaryReviewWorkbench = ({
  customerUid,
  dataMode,
  events,
}: MeetingSummaryReviewWorkbenchProps) => {
  const meetings = useMemo(() => events.filter(isFeishuMeetingEvent), [events])
  const [selected, setSelected] = useState<TimelineEvent>()
  const [draft, setDraft] = useState('')
  const evidence = useCustomerEvidence(customerUid, selected?.event_id)
  const review = useReviewMeetingSummary(customerUid)

  const openReview = (event: TimelineEvent) => {
    setSelected(event)
    setDraft(event.meeting_summary || event.meeting_summary_candidate || '')
    review.reset()
  }

  const submit = async (decision: 'confirmed' | 'rejected') => {
    if (!selected?.meeting_summary_review) return
    try {
      await review.mutateAsync({
      customer_uid: customerUid,
      event_id: selected.event_id,
      candidate_id: selected.meeting_summary_review.candidate_id || '',
      candidate_summary:
        selected.meeting_summary_review.candidate_summary ||
        selected.meeting_summary_candidate ||
        '',
      decision,
      ...(decision === 'confirmed' ? { summary: draft.trim() } : {}),
      reason: decision === 'confirmed' ? '女娲客户情报台人工确认' : '女娲客户情报台人工驳回',
        expected_version: selected.meeting_summary_review.version,
        evidence_content_hash: selected.meeting_summary_review.evidence_content_hash,
      })
      setSelected(undefined)
    } catch (error) {
      console.warn('[customer-intelligence] 会议摘要审核提交失败:', error)
    }
  }

  return (
    <div className="space-y-4">
      {dataMode === 'fixture' ? (
        <Alert>
          <AlertTitle>摘要审核预览模式</AlertTitle>
          <AlertDescription>
            确认和驳回只保存在本地插件后端的内存 fixture，进程重启即清空，未写入正式客户数据服务；不能作为正式审核结果。
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="flex items-end justify-between gap-4">
        <div>
          <h2 className="font-semibold">飞书会议摘要审核</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            只展示带明确飞书会议/妙记来源标识的事件，共 {meetings.length} 场。
          </p>
        </div>
      </div>

      {meetings.length === 0 ? (
        <div className="rounded-lg border py-14 text-center">
          <p className="text-sm font-medium">没有可审核的飞书会议</p>
          <p className="mt-1 text-sm text-muted-foreground">
            未标注飞书来源的历史会议不会被猜测或混入。
          </p>
        </div>
      ) : (
        <div className="grid gap-4 xl:grid-cols-2">
          {meetings.map((event) => {
            const status = event.meeting_summary_status ?? 'missing'
            const reviewMeta = event.meeting_summary_review
            return (
              <Card key={event.event_id}>
                <CardHeader className="pb-3">
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <CardTitle className="text-base">{event.title}</CardTitle>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {sourceLabel(event)} · {formatTimestamp(event.occurred_at)}
                      </p>
                    </div>
                    <Badge variant="outline">{meetingSummaryStatusLabel(status)}</Badge>
                  </div>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div>
                    <p className="text-xs text-muted-foreground">50 字内候选摘要</p>
                    <p className="mt-1 text-sm leading-relaxed">
                      {event.meeting_summary_candidate || '暂无候选摘要'}
                    </p>
                  </div>
                  {status === 'confirmed' ? (
                    <div className="rounded-lg bg-muted p-3">
                      <p className="text-xs text-muted-foreground">已确认摘要</p>
                      <p className="mt-1 text-sm">{event.meeting_summary}</p>
                    </div>
                  ) : null}
                  <div className="grid gap-1 font-mono text-xs text-muted-foreground sm:grid-cols-2">
                    <span>version: v{reviewMeta?.version ?? 0}</span>
                    <span>operator: {reviewMeta?.reviewer_name || '—'}</span>
                    <span>reviewed: {formatTimestamp(reviewMeta?.reviewed_at)}</span>
                    <span className="truncate">evidence: {reviewMeta?.evidence_id || event.evidence_id}</span>
                    <span className="truncate">candidate: {reviewMeta?.candidate_id || '—'}</span>
                  </div>
                  <div className="flex justify-end border-t pt-3">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={status === 'missing' || !reviewMeta?.candidate_id}
                      onClick={() => openReview(event)}
                    >
                      <FileSearch className="mr-2 h-4 w-4" />
                      查看原文并审核
                    </Button>
                  </div>
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      <Sheet open={Boolean(selected)} onOpenChange={(open) => !open && setSelected(undefined)}>
        <SheetContent className="w-full overflow-y-auto sm:w-[820px] sm:max-w-[820px]">
          <SheetHeader>
            <SheetTitle>{selected?.title || '会议摘要审核'}</SheetTitle>
            <SheetDescription>
              核对当前证据原文后编辑摘要。远程模式由独立客户数据服务保存新版本；预览模式仅临时生效。
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-5 px-4 py-6">
            {evidence.isLoading ? (
              <Skeleton className="h-52 w-full" />
            ) : evidence.isError ? (
              <CustomerErrorState error={evidence.error} onRetry={() => evidence.refetch()} />
            ) : evidence.data ? (
              <div className="space-y-2">
                <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                  <span>{evidence.data.source_system}</span>
                  <span>截止：{formatTimestamp(evidence.data.data_as_of)}</span>
                  <span className="break-all font-mono">hash: {evidence.data.content_hash}</span>
                </div>
                <div className="max-h-72 overflow-y-auto whitespace-pre-wrap rounded-lg border bg-muted/30 p-4 text-sm leading-relaxed">
                  {evidence.data.content || '证据原文缺失'}
                </div>
              </div>
            ) : null}

            <div className="space-y-2">
              <div className="flex items-center justify-between gap-3">
                <label htmlFor="meeting-summary-draft" className="text-sm font-medium">
                  说人话摘要
                </label>
                <span className="text-xs text-muted-foreground">
                  {countSummaryChars(draft)}/50
                </span>
              </div>
              <Textarea
                id="meeting-summary-draft"
                value={draft}
                maxLength={50}
                className="min-h-24"
                onChange={(event) => setDraft(event.target.value)}
              />
            </div>

            {review.error ? <CustomerErrorState error={review.error} /> : null}

            <div className="flex flex-wrap justify-end gap-2 border-t pt-4">
              <Button
                variant="outline"
                disabled={
                  review.isPending ||
                  selected?.meeting_summary_status !== 'pending' ||
                  !selected?.meeting_summary_review?.candidate_id
                }
                onClick={() => void submit('rejected')}
              >
                <X className="mr-2 h-4 w-4" />
                驳回
              </Button>
              <Button
                disabled={
                  review.isPending ||
                  selected?.meeting_summary_status !== 'pending' ||
                  !selected?.meeting_summary_review?.candidate_id ||
                  countSummaryChars(draft) < 1 ||
                  countSummaryChars(draft) > 50 ||
                  !evidence.data?.content
                }
                onClick={() => void submit('confirmed')}
              >
                <Check className="mr-2 h-4 w-4" />
                确认摘要
              </Button>
            </div>
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}
