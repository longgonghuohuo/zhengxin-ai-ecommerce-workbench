import { useMemo, useState } from 'react'
import { Bot, CalendarRange, Pencil, UserRound } from 'lucide-react'
import { useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  CustomerAIChatSheet,
  CustomerErrorState,
  CustomerIdentityEditor,
  CustomerTimeline,
  CustomerWeeklyFollowUpPanel,
  formatTimestamp,
} from '../components'
import type { CustomerIdentityDraft } from '../components'
import { useCustomerDetail, useCustomerEvidence } from '../hooks'
import type { TimelineEvent } from '../types'
import {
  movePreviewMeetingToPending,
  previewCustomerDetails,
  serviceCustomerPreviewRecords,
} from '../fixtures'

const statusLabel = {
  active: '正在服务期',
  expired: '已过期',
  refunded: '已退费',
  unassigned: '待分配',
}

export const CustomerDetailPage = () => {
  const [searchParams] = useSearchParams()
  const customerUid = searchParams.get('customerUid')?.trim() || undefined
  const [evidenceId, setEvidenceId] = useState<string>()
  const [aiOpen, setAiOpen] = useState(false)
  const [aiEvent, setAiEvent] = useState<TimelineEvent>()
  const [movedMeetingIDs, setMovedMeetingIDs] = useState<string[]>([])
  const [activeTab, setActiveTab] = useState('timeline')
  const [identityEditorOpen, setIdentityEditorOpen] = useState(false)
  const [identityOverride, setIdentityOverride] = useState<CustomerIdentityDraft>()
  const detail = useCustomerDetail(customerUid)
  const evidence = useCustomerEvidence(customerUid, evidenceId)
  const previewDetail = customerUid ? previewCustomerDetails[customerUid] : undefined
  const resolvedDetail = previewDetail ?? detail.data
  const previewEvidence = previewDetail?.timeline.find((event) => event.event_id === evidenceId)
  const visibleTimeline = useMemo(
    () => resolvedDetail?.timeline.filter((event) => !movedMeetingIDs.includes(event.event_id)) ?? [],
    [movedMeetingIDs, resolvedDetail]
  )

  if (!customerUid) {
    return <CustomerErrorState error={{ data: { kind: 'invalid_request', message: '请从客户列表选择客户。', retryable: false } }} />
  }

  if (!previewDetail && detail.isLoading) {
    return <div className="w-full space-y-4"><Skeleton className="h-20 w-full" /><Skeleton className="h-96 w-full" /></div>
  }

  if (!resolvedDetail) {
    return <CustomerErrorState error={detail.error} onRetry={() => detail.refetch()} />
  }

  const { customer } = resolvedDetail
  const effectiveStatus = identityOverride?.rosterStatus
    ?? customer.roster_status
    ?? (customer.service_period?.status === 'active' ? 'active' : customer.service_period?.status === 'expired' ? 'expired' : 'unassigned')
  const isActive = effectiveStatus === 'active'
  const identityValue: CustomerIdentityDraft = identityOverride ?? {
    rosterStatus: effectiveStatus,
    managerName: customer.manager.manager_name || '',
    serviceStartedAt: customer.service_period?.started_at?.slice(0, 10) || '',
    serviceEndsAt: customer.service_period?.ends_at?.slice(0, 10) || '',
  }
  const customerOptions = serviceCustomerPreviewRecords
    .filter((item) => item.customer_uid !== customer.customer_uid && item.roster_status !== 'unassigned')
    .map((item) => ({ customerUid: item.customer_uid, displayName: item.display_name }))
  const managerNames = serviceCustomerPreviewRecords
    .map((item) => item.manager_name)
    .filter((name) => name && !['未分配', '待分配', '暂未分配'].includes(name))

  const openCustomerChat = () => {
    setAiEvent(undefined)
    setAiOpen(true)
  }

  const openMeetingChat = (event: TimelineEvent) => {
    setAiEvent(event)
    setAiOpen(true)
  }

  const moveMeetingToPending = (event: TimelineEvent) => {
    movePreviewMeetingToPending(event)
    setMovedMeetingIDs((current) => [...current, event.event_id])
    toast.success('会议已移入待分配会议池')
  }

  const reassignMeeting = (event: TimelineEvent, targetCustomerUid: string) => {
    setMovedMeetingIDs((current) => [...current, event.event_id])
    const target = customerOptions.find((item) => item.customerUid === targetCustomerUid)
    toast.success(`会议已重新归属给“${target?.displayName ?? targetCustomerUid}”`, { description: '本地预览动作，正式数据需由 MCP 回读确认。' })
  }

  return (
    <div className="w-full space-y-5 font-sans text-stone-900">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-start gap-3">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-2xl font-semibold tracking-tight text-stone-900">{customer.display_name}</h1>
              {resolvedDetail.data_mode === 'fixture' ? <Badge variant="outline" className="font-normal text-stone-500">本地模拟数据</Badge> : null}
            </div>
            <p className="mt-1 text-[11px] tracking-wide text-stone-400">{customer.customer_uid}</p>
          </div>
        </div>
      </div>

      <Card className="border-stone-200 bg-[#fffdfa] py-0 shadow-[0_4px_18px_rgba(74,57,42,0.05)]">
        <CardContent className="grid gap-0 p-0 md:grid-cols-[1fr_1fr_1.55fr_auto]">
          <button type="button" className="group flex min-h-20 items-center justify-between gap-3 border-b border-stone-200 px-4 text-left hover:bg-stone-50 md:border-b-0 md:border-r" onClick={() => setIdentityEditorOpen(true)}>
            <div>
              <p className="text-[11px] font-medium text-stone-400">客户状态</p>
              <p className="mt-1.5 text-[13px] font-medium text-stone-700">{statusLabel[effectiveStatus]}</p>
            </div>
            <Pencil className="h-3.5 w-3.5 text-stone-400 group-hover:text-stone-700" />
          </button>
          <button type="button" className="group flex min-h-20 items-center justify-between gap-3 border-b border-stone-200 px-4 text-left hover:bg-stone-50 md:border-b-0 md:border-r" onClick={() => setIdentityEditorOpen(true)}>
            <div>
              <p className="text-[11px] font-medium text-stone-400">客户经理</p>
              <p className="mt-1.5 flex items-center gap-1.5 text-[13px] font-medium text-stone-700"><UserRound className="h-3.5 w-3.5 text-stone-400" />{identityValue.managerName || '待分配'}</p>
            </div>
            <Pencil className="h-3.5 w-3.5 text-stone-400 group-hover:text-stone-700" />
          </button>
          <button type="button" className="group flex min-h-20 items-center justify-between gap-3 border-b border-stone-200 px-4 text-left hover:bg-stone-50 md:border-b-0 md:border-r" onClick={() => setIdentityEditorOpen(true)}>
            <div>
              <p className="text-[11px] font-medium text-stone-400">服务周期</p>
              <p className="mt-1.5 flex items-center gap-1.5 text-[13px] font-medium text-stone-700">
                <CalendarRange className="h-3.5 w-3.5 text-stone-400" />
                {identityValue.serviceStartedAt ? identityValue.serviceStartedAt.replace(/-/g, '/') : '未设置'}
                <span className="font-normal text-stone-400">至</span>
                {identityValue.serviceEndsAt ? identityValue.serviceEndsAt.replace(/-/g, '/') : '未设置'}
              </p>
            </div>
            <Pencil className="h-3.5 w-3.5 text-stone-400 group-hover:text-stone-700" />
          </button>
          <div className="flex min-h-20 items-center justify-center px-4">
            <Button className="h-9 bg-[#c75a3a] px-4 text-xs font-medium text-white hover:bg-[#b84d2f]" onClick={openCustomerChat}>
              <Bot className="mr-1.5 h-3.5 w-3.5" />聊这个客户
            </Button>
          </div>
        </CardContent>
      </Card>

      <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
        <TabsList className="h-auto w-full justify-start rounded-none border-b border-stone-200 bg-transparent p-0">
          <TabsTrigger value="timeline" className="flex-none rounded-none border-b-2 border-transparent px-5 py-3 text-stone-500 shadow-none data-[state=active]:border-[#c75a3a] data-[state=active]:bg-transparent data-[state=active]:text-[#b84d2f] data-[state=active]:shadow-none">沟通记录</TabsTrigger>
          <TabsTrigger value="weekly" className="flex-none rounded-none border-b-2 border-transparent px-5 py-3 text-stone-500 shadow-none data-[state=active]:border-[#c75a3a] data-[state=active]:bg-transparent data-[state=active]:text-[#b84d2f] data-[state=active]:shadow-none">周跟进日志</TabsTrigger>
        </TabsList>

        <TabsContent value="timeline" className="mt-1">
          <CustomerTimeline
            events={visibleTimeline}
            onOpenEvidence={setEvidenceId}
            onChatMeeting={openMeetingChat}
            onMoveMeetingToPending={resolvedDetail.data_mode === 'fixture' ? moveMeetingToPending : undefined}
            onReassignMeeting={resolvedDetail.data_mode === 'fixture' ? reassignMeeting : undefined}
            customerOptions={customerOptions}
          />
        </TabsContent>

        <TabsContent value="weekly" className="mt-4">
          {isActive ? (
            <CustomerWeeklyFollowUpPanel customerUid={customer.customer_uid} />
          ) : (
            <Card className="border-stone-200"><CardContent className="p-6 text-sm text-stone-500">该客户不在服务期，不进入本周跟进，也不能新增周计划。</CardContent></Card>
          )}
        </TabsContent>
      </Tabs>

      <Sheet open={Boolean(evidenceId)} onOpenChange={(open) => !open && setEvidenceId(undefined)}>
        <SheetContent className="w-full overflow-y-auto sm:w-[680px] sm:max-w-[680px]">
          <SheetHeader>
            <SheetTitle>来源证据</SheetTitle>
            <SheetDescription>只读展示原始内容、发生时间和数据来源。</SheetDescription>
          </SheetHeader>
          <div className="px-4 py-6">
            {previewEvidence ? (
              <div className="space-y-4">
                <div className="grid gap-3 text-sm sm:grid-cols-2">
                  <p><span className="text-muted-foreground">数据来源：</span>{previewEvidence.source_system}</p>
                  <p><span className="text-muted-foreground">发生时间：</span>{formatTimestamp(previewEvidence.occurred_at)}</p>
                </div>
                <p className="whitespace-pre-wrap rounded-lg border bg-muted/40 p-4 text-sm leading-7">{previewEvidence.content || previewEvidence.summary || '正文尚未入库'}</p>
                <p className="text-xs text-amber-700">模拟数据，仅用于本地界面验收。</p>
              </div>
            ) : evidence.isLoading ? (
              <div className="space-y-3"><Skeleton className="h-8 w-full" /><Skeleton className="h-52 w-full" /></div>
            ) : evidence.isError ? (
              <CustomerErrorState error={evidence.error} onRetry={() => evidence.refetch()} />
            ) : evidence.data ? (
              <div className="space-y-4">
                <div className="grid gap-3 text-sm sm:grid-cols-2">
                  <p><span className="text-muted-foreground">数据来源：</span>{evidence.data.source_system}</p>
                  <p><span className="text-muted-foreground">发生时间：</span>{formatTimestamp(evidence.data.captured_at)}</p>
                </div>
                <p className="whitespace-pre-wrap rounded-lg border bg-muted/40 p-4 text-sm leading-7">{evidence.data.content}</p>
              </div>
            ) : null}
          </div>
        </SheetContent>
      </Sheet>

      <CustomerAIChatSheet
        open={aiOpen}
        onOpenChange={setAiOpen}
        customerUid={customer.customer_uid}
        customerName={customer.display_name}
        event={aiEvent}
        dataMode={resolvedDetail.data_mode}
      />

      <CustomerIdentityEditor
        open={identityEditorOpen}
        value={identityValue}
        managerNames={managerNames}
        onOpenChange={setIdentityEditorOpen}
        onSave={(value) => {
          setIdentityOverride(value)
          toast.success('客户身份信息已更新', { description: value.rosterStatus === 'refunded' ? '服务结束日期已按退费规则更新，并会留下修改记录。' : '本地预览已回显。' })
        }}
      />
    </div>
  )
}

export default CustomerDetailPage
