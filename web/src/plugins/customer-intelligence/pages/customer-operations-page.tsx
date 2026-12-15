import { FormEvent, useMemo, useState } from 'react'
import { ExternalLink, Link2, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { formatTimestamp } from '../components'
import {
  useCustomerList,
  useGlobalEvidenceSearch,
  usePendingMeetingReviews,
  useResolvePendingMeeting,
} from '../hooks'
import type { PendingMeetingReview } from '../types'
import { getPreviewPendingMeetings, removePreviewPendingMeeting } from '../fixtures'

export const CustomerOperationsPage = () => {
  const pending = usePendingMeetingReviews()
  const resolve = useResolvePendingMeeting()
  const search = useGlobalEvidenceSearch()
  const [meeting, setMeeting] = useState<PendingMeetingReview>()
  const [customerKeyword, setCustomerKeyword] = useState('')
  const [selectedCustomer, setSelectedCustomer] = useState('')
  const customers = useCustomerList({ page: 1, pageSize: 50, keyword: customerKeyword || undefined })
  const [keyword, setKeyword] = useState('')
  const [previewPending, setPreviewPending] = useState(() => getPreviewPendingMeetings())
  const pendingItems = useMemo(() => {
    const remoteItems = pending.data?.items ?? []
    if (customers.data?.data_mode !== 'fixture') return remoteItems
    const ids = new Set(previewPending.map((item) => item.source_record_id))
    return [...previewPending, ...remoteItems.filter((item) => !ids.has(item.source_record_id))]
  }, [customers.data?.data_mode, pending.data?.items, previewPending])

  const runSearch = (event: FormEvent) => {
    event.preventDefault()
    if (keyword.trim()) search.mutate({ query: keyword.trim(), page: 1, page_size: 50 })
  }

  return (
    <div className="w-full space-y-4">
      <PageHeader title="资料检索与待匹配会议" description="人工确认会议归属；跨全部客户检索微信聊天和飞书会议原文。" />
      <Tabs defaultValue="search">
        <TabsList>
          <TabsTrigger value="search">原文关键词检索</TabsTrigger>
          <TabsTrigger value="pending">待匹配会议（{pendingItems.length}）</TabsTrigger>
        </TabsList>
        <TabsContent value="search" className="mt-4 space-y-4">
          <Card><CardContent className="pt-6">
            <form onSubmit={runSearch} className="flex gap-2">
              <Input value={keyword} onChange={(e) => setKeyword(e.target.value)} placeholder="输入产品、问题、承诺或任意关键词" />
              <Button type="submit" disabled={!keyword.trim() || search.isPending}><Search className="mr-2 h-4 w-4" />检索原文</Button>
            </form>
          </CardContent></Card>
          <div className="space-y-3">
            {search.data?.items.map((item) => (
              <Card key={item.event_id}><CardContent className="p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="font-medium">{item.customer_name} · {item.title || (item.source_type === 'wechat_chat' ? '微信聊天' : '飞书会议')}</p>
                  <p className="text-xs text-muted-foreground">{formatTimestamp(item.occurred_at)} · {item.manager_name || '未分配经理'}</p>
                </div>
                <p className="mt-3 whitespace-pre-wrap text-sm leading-6">{item.excerpt}</p>
              </CardContent></Card>
            ))}
            {search.data && !search.data.items.length ? <p className="text-sm text-muted-foreground">没有找到含该关键词的已确认微信聊天或飞书会议原文。</p> : null}
          </div>
        </TabsContent>
        <TabsContent value="pending" className="mt-4 grid gap-3 lg:grid-cols-2">
          {pendingItems.map((item) => (
            <Card key={item.review_id}><CardHeader><CardTitle className="text-base">{item.title || '未命名飞书会议'}</CardTitle></CardHeader><CardContent className="space-y-3 text-sm">
              <p className="text-muted-foreground">{formatTimestamp(item.occurred_at)} · {item.source_type}</p>
              <p>{item.reason}</p>
              <div className="flex flex-wrap gap-2">
                {item.source_url ? <Button asChild variant="outline"><a href={item.source_url} target="_blank" rel="noreferrer"><ExternalLink className="mr-2 h-4 w-4" />查看回放原文</a></Button> : <span className="self-center text-xs text-muted-foreground">原文链接暂不可用</span>}
                <Button onClick={() => { setMeeting(item); setSelectedCustomer('') }}><Link2 className="mr-2 h-4 w-4" />选择客户并匹配</Button>
              </div>
            </CardContent></Card>
          ))}
        </TabsContent>
      </Tabs>

      <Sheet open={Boolean(meeting)} onOpenChange={(open) => !open && setMeeting(undefined)}>
        <SheetContent className="w-full overflow-y-auto sm:max-w-xl">
          <SheetHeader><SheetTitle>把会议匹配给哪个客户？</SheetTitle><SheetDescription>只会按你的明确选择绑定，系统不会猜。</SheetDescription></SheetHeader>
          <div className="space-y-4 px-4 py-6">
            <Card><CardContent className="p-4"><p className="font-medium">{meeting?.title}</p><p className="mt-1 text-xs text-muted-foreground">{formatTimestamp(meeting?.occurred_at)}</p></CardContent></Card>
            <Input value={customerKeyword} onChange={(e) => setCustomerKeyword(e.target.value)} placeholder="搜索客户名称或 customer_uid" />
            <div className="max-h-[420px] space-y-2 overflow-y-auto">
              {customers.data?.items.map((customer) => (
                <button key={customer.customer_uid} type="button" onClick={() => setSelectedCustomer(customer.customer_uid)} className={`w-full rounded-lg border p-3 text-left ${selectedCustomer === customer.customer_uid ? 'border-primary bg-primary/5' : ''}`}>
                  <p className="font-medium">{customer.display_name}</p><p className="text-xs text-muted-foreground">{customer.customer_uid} · {customer.manager.manager_name || '未分配'}</p>
                </button>
              ))}
            </div>
            <Button className="w-full" disabled={!meeting || !selectedCustomer || resolve.isPending} onClick={() => {
              if (!meeting) return
              if (meeting.review_id.startsWith('preview-return-')) {
                removePreviewPendingMeeting(meeting.review_id)
                setPreviewPending((current) => current.filter((item) => item.review_id !== meeting.review_id))
                setMeeting(undefined)
                return
              }
              resolve.mutate({ review_id: meeting.review_id, customer_uid: selectedCustomer }, { onSuccess: () => setMeeting(undefined) })
            }}>确认绑定所选客户</Button>
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}

export default CustomerOperationsPage
