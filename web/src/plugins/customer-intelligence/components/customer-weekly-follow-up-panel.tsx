import { useEffect, useMemo, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useUpdateWeeklyFollowUp, useWeeklyFollowUps } from '../hooks'
import type { WeeklyOutcomeStatus } from '../types'
import { formatTimestamp } from './format'

const currentMonday = (): string => {
  const date = new Date()
  const day = date.getDay() || 7
  date.setDate(date.getDate() - day + 1)
  return date.toISOString().slice(0, 10)
}
export const CustomerWeeklyFollowUpPanel = ({ customerUid }: { customerUid: string }) => {
  const followUps = useWeeklyFollowUps(customerUid)
  const update = useUpdateWeeklyFollowUp(customerUid)
  const [weekStart, setWeekStart] = useState(currentMonday)
  const current = useMemo(() => followUps.data?.find((item) => item.week_start === weekStart), [followUps.data, weekStart])
  const [plan, setPlan] = useState('')
  const [status, setStatus] = useState<WeeklyOutcomeStatus>('pending')
  const [outcome, setOutcome] = useState('')
  useEffect(() => { setPlan(current?.plan_text ?? ''); setStatus(current?.outcome_status ?? 'pending'); setOutcome(current?.outcome_note ?? '') }, [current])

  return <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
    <Card><CardHeader><CardTitle className="text-base">本周计划与落实结果</CardTitle></CardHeader><CardContent className="space-y-4">
      <div><p className="mb-2 text-sm font-medium">周起始日（必须是周一）</p><Input type="date" value={weekStart} onChange={(e) => setWeekStart(e.target.value)} /></div>
      <div><p className="mb-2 text-sm font-medium">下周 / 本周计划</p><Textarea value={plan} onChange={(e) => setPlan(e.target.value)} rows={5} placeholder="写清楚要完成什么、由谁推进、如何验收" /></div>
      <div><p className="mb-2 text-sm font-medium">落实情况</p><Select value={status} onValueChange={(value) => setStatus(value as WeeklyOutcomeStatus)}><SelectTrigger><SelectValue /></SelectTrigger><SelectContent><SelectItem value="pending">待落实</SelectItem><SelectItem value="landed">已落地</SelectItem><SelectItem value="partially_landed">部分落地</SelectItem><SelectItem value="not_landed">未落地</SelectItem><SelectItem value="cancelled">已取消</SelectItem></SelectContent></Select></div>
      <div><p className="mb-2 text-sm font-medium">结果说明</p><Textarea value={outcome} onChange={(e) => setOutcome(e.target.value)} rows={4} placeholder="到了下一周，填写是否解决、实际结果和遗留问题" /></div>
      <Button disabled={!plan.trim() || update.isPending} onClick={() => update.mutate({ customer_uid: customerUid, week_start: weekStart, plan_text: plan.trim(), outcome_status: status, outcome_note: outcome.trim() || null, expected_version: current?.version ?? 0 })}>保存并留下修改记录</Button>
    </CardContent></Card>
    <Card><CardHeader><CardTitle className="text-base">修改历史</CardTitle></CardHeader><CardContent className="space-y-3">
      {current?.history?.map((revision) => <div key={revision.version} className="rounded-lg border p-3 text-sm"><div className="flex justify-between"><p className="font-medium">版本 {revision.version} · {revision.changed_by_name}</p><span className="text-xs text-muted-foreground">{formatTimestamp(revision.changed_at)}</span></div><p className="mt-2">{revision.plan_text}</p>{revision.outcome_note ? <p className="mt-2 text-muted-foreground">结果：{revision.outcome_note}</p> : null}</div>)}
      {!current?.history?.length ? <p className="text-sm text-muted-foreground">这个自然周还没有修改记录。</p> : null}
    </CardContent></Card>
  </div>
}
