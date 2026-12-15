import { FormEvent, KeyboardEvent, useEffect, useMemo, useState } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Inbox,
  Plus,
  RotateCcw,
  Search,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type {
  ServiceCustomerRecord,
  CustomerRosterStatus,
  SourceStatus,
  SourceHealthItem,
  WeeklyFollowUp,
} from '../types'
import {
  getPreviewPoolCustomerUIDs,
  movePreviewCustomerToPool,
  restorePreviewCustomer,
} from '../fixtures'
import { DataBoundaryBanner } from './data-boundary-banner'
import { CustomerDataSourcePanel } from './customer-data-source-panel'

interface ServiceCustomerDashboardProps {
  records: ServiceCustomerRecord[]
  onOpenCustomer: (customerUid: string) => void
  dataMode?: 'remote' | 'fixture'
  unclassifiedCount?: number
  sourceStatus?: SourceStatus
  dataAsOf?: string
  sourceHealth?: SourceHealthItem[]
  weeklyFollowUps?: WeeklyFollowUp[]
  weekStart?: string
  onCreateCustomer?: () => void
}

const pageSize = 20

const applyPreviewPool = (items: ServiceCustomerRecord[], dataMode: 'remote' | 'fixture') => {
  if (dataMode !== 'fixture') return items
  const pool = new Set(getPreviewPoolCustomerUIDs())
  return items.map((record) => pool.has(record.customer_uid)
    ? { ...record, roster_status: 'unassigned' as const, service_status: null, needs_follow_up: false }
    : record)
}

const exactDateTime = new Intl.DateTimeFormat('zh-CN', {
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})

const exactTime = (value: string | null): string =>
  value ? exactDateTime.format(new Date(value)) : '—'

const serviceEnd = (value: string | null): string =>
  value ? new Intl.DateTimeFormat('zh-CN').format(new Date(value)) : '—'

const weeklyOutcomeLabel: Record<string, string> = {
  pending: '待填写结果',
  landed: '已落地',
  partially_landed: '部分落地',
  not_landed: '未落地',
  cancelled: '已取消',
}

const CompanyWeeklyBoard = ({
  items,
  weekStart,
  onOpenCustomer,
}: {
  items: WeeklyFollowUp[]
  weekStart?: string
  onOpenCustomer: (customerUid: string) => void
}) => (
  <section aria-labelledby="company-weekly-heading" className="space-y-1.5">
    <div className="flex flex-wrap items-baseline justify-between gap-2">
      <h2 id="company-weekly-heading" className="border-l-2 border-primary pl-3 text-lg font-semibold tracking-tight">
        公司本周跟进总览
      </h2>
      <span className="text-xs text-muted-foreground">周起始：{weekStart ?? '—'} · {items.length} 位客户</span>
    </div>
    <div className="overflow-hidden rounded-xl border bg-card shadow-sm">
      <Table className="min-w-[900px] table-fixed">
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            <TableHead className="w-[18%]">客户</TableHead>
            <TableHead className="w-[14%]">客户经理</TableHead>
            <TableHead className="w-[34%]">本周计划</TableHead>
            <TableHead className="w-[14%]">落实状态</TableHead>
            <TableHead className="w-[20%]">落实说明</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.length ? items.map((item) => (
            <TableRow key={`${item.customer_uid}-${item.week_start}`} className="cursor-pointer" onClick={() => onOpenCustomer(item.customer_uid)}>
              <TableCell className="font-medium">{item.display_name || item.customer_uid}</TableCell>
              <TableCell>{item.manager_name || '待分配'}</TableCell>
              <TableCell className="whitespace-normal">{item.plan_text || '本周计划尚未填写'}</TableCell>
              <TableCell>
                <Badge variant="outline">{weeklyOutcomeLabel[item.outcome_status ?? 'pending'] ?? '待确认'}</Badge>
              </TableCell>
              <TableCell className="whitespace-normal">{item.outcome_note || '—'}</TableCell>
            </TableRow>
          )) : (
            <TableRow>
              <TableCell colSpan={5} className="h-20 text-center text-muted-foreground">
                本周还没有客户跟进记录
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  </section>
)

const matchesSearch = (record: ServiceCustomerRecord, keyword: string): boolean => {
  if (!keyword) return true
  const haystack = [
    record.customer_uid,
    record.display_name,
    record.manager_name,
    record.manager_team,
    ...record.achievements,
    ...record.landed_skills,
    record.current_step,
    record.next_step,
  ]
    .join(' ')
    .toLocaleLowerCase('zh-CN')
  return haystack.includes(keyword.toLocaleLowerCase('zh-CN'))
}

const ServiceSection = ({
  title,
  status,
  records,
  onOpenCustomer,
  onMoveToPool,
  onRestoreCustomer,
}: {
  title: string
  status: CustomerRosterStatus
  records: ServiceCustomerRecord[]
  onOpenCustomer: (customerUid: string) => void
  onMoveToPool?: (customerUid: string) => void
  onRestoreCustomer?: (customerUid: string) => void
}) => {
  const isExpired = status === 'expired'
  const isRefunded = status === 'refunded'
  const isUnassigned = status === 'unassigned'
  const [page, setPage] = useState(1)
  const totalPages = Math.max(1, Math.ceil(records.length / pageSize))
  const currentPage = Math.min(page, totalPages)
  const visibleRecords = records.slice((currentPage - 1) * pageSize, currentPage * pageSize)

  useEffect(() => setPage(1), [records.length])

  const openFromKeyboard = (event: KeyboardEvent<HTMLTableRowElement>, customerUid: string) => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      onOpenCustomer(customerUid)
    }
  }

  return (
    <section aria-labelledby={`${status}-customers-heading`} className="space-y-1.5">
      <h2
        id={`${status}-customers-heading`}
        className="border-l-2 border-primary pl-3 text-lg font-semibold tracking-tight"
      >
        {title} <span className="text-sm font-normal text-muted-foreground">（{records.length}位）</span>
      </h2>

      <div className="overflow-hidden rounded-xl border bg-card shadow-sm">
        <Table className="min-w-[1180px] table-fixed">
          <colgroup>
            <col className="w-[17%]" />
            <col className="w-[12%]" />
            <col className="w-[12%]" />
            <col className="w-[16%]" />
            <col className="w-[33%]" />
            <col className="w-[10%]" />
          </colgroup>
          <TableHeader>
            <TableRow className="hover:bg-transparent">
              {['客户', '客户经理', '最近一次会议', '客户成就', '客户情况', '操作'].map(
                (label) => (
                  <TableHead key={label} className="h-11 border-r px-4 last:border-r-0">
                    {label}
                  </TableHead>
                )
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {visibleRecords.length ? (
              visibleRecords.map((record) => (
                <TableRow
                  key={record.customer_uid}
                  tabIndex={0}
                  aria-label={`查看 ${record.display_name}`}
                  onClick={() => onOpenCustomer(record.customer_uid)}
                  onKeyDown={(event) => openFromKeyboard(event, record.customer_uid)}
                  className="cursor-pointer align-top focus-visible:bg-muted focus-visible:outline-none"
                >
                  <TableCell className="border-r px-4 py-2 align-top whitespace-normal">
                    <p className="font-semibold leading-5">{record.display_name}</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {isUnassigned ? '未进入客户名单正本' : `${isExpired || isRefunded ? '服务结束' : '服务期至'} ${serviceEnd(record.service_ends_at)}`}
                    </p>
                    <Badge variant="outline" className="mt-1.5 font-normal">
                      {isUnassigned ? '待分配' : isRefunded ? '已退费' : isExpired ? '已过期' : '服务中'}
                    </Badge>
                  </TableCell>
                  <TableCell className="border-r px-4 py-2 align-top whitespace-normal">
                    <p className="font-medium">{record.manager_name}</p>
                    {record.manager_team !== '—' ? (
                      <p className="mt-1 text-xs text-muted-foreground">团队：{record.manager_team}</p>
                    ) : null}
                  </TableCell>
                  <TableCell className="border-r px-4 py-2 align-top whitespace-normal">
                    <p className="font-medium">{exactTime(record.last_meeting_at)}</p>
                  </TableCell>
                  <TableCell className="border-r px-4 py-2 align-top whitespace-normal">
                    {record.achievements.length ? <ul className="space-y-1">
                      {record.achievements.map((achievement) => (
                        <li key={achievement} className="flex gap-2 text-[13px] leading-[18px]">
                          <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                          <span>{achievement}</span>
                        </li>
                      ))}
                    </ul> : <span className="text-muted-foreground">—</span>}
                  </TableCell>
                  <TableCell className="px-4 py-2 align-top whitespace-normal">
                    <dl className="grid grid-cols-[96px_minmax(0,1fr)] gap-x-2 gap-y-0.5 text-[13px] leading-[18px]">
                      <dt className="whitespace-nowrap font-semibold">已落地 Skill：</dt>
                      <dd className="min-w-0">{record.landed_skills.join('、') || '—'}</dd>
                      <dt className="whitespace-nowrap font-semibold">当前步骤：</dt>
                      <dd className="min-w-0">{record.current_step}</dd>
                      <dt className="whitespace-nowrap font-semibold">下一步：</dt>
                      <dd className="min-w-0">{record.next_step}</dd>
                    </dl>
                  </TableCell>
                  <TableCell className="px-4 py-2 align-top" onClick={(event) => event.stopPropagation()}>
                    {isUnassigned ? (
                      onRestoreCustomer ? <Button variant="outline" size="sm" onClick={() => onRestoreCustomer(record.customer_uid)}>恢复为服务客户</Button> : null
                    ) : onMoveToPool ? (
                      <Button variant="ghost" size="sm" onClick={() => onMoveToPool(record.customer_uid)}>
                        <Inbox className="mr-2 h-4 w-4" />移入待分配池
                      </Button>
                    ) : null}
                  </TableCell>
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                  当前筛选条件下没有客户
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>

        <div className="flex items-center justify-between border-t px-4 py-2 text-sm">
          <div className="flex items-center gap-4 text-muted-foreground">
            <span>共 {records.length} 条</span>
            <span>{pageSize} 条/页</span>
            <span>第 {currentPage}/{totalPages} 页</span>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="icon"
              className="h-8 w-8"
              disabled={currentPage <= 1}
              onClick={() => setPage((value) => Math.max(1, value - 1))}
              aria-label={`${title}上一页`}
            >
              <ChevronLeft />
            </Button>
            <Button size="icon" className="h-8 w-8" aria-label={`${title}第${currentPage}页`}>
              {currentPage}
            </Button>
            <Button
              variant="outline"
              size="icon"
              className="h-8 w-8"
              disabled={currentPage >= totalPages}
              onClick={() => setPage((value) => Math.min(totalPages, value + 1))}
              aria-label={`${title}下一页`}
            >
              <ChevronRight />
            </Button>
          </div>
        </div>
      </div>
    </section>
  )
}

export const ServiceCustomerDashboard = ({
  records,
  onOpenCustomer,
  dataMode = 'fixture',
  unclassifiedCount = 0,
  sourceStatus,
  dataAsOf,
  sourceHealth = [],
  weeklyFollowUps = [],
  weekStart,
  onCreateCustomer,
}: ServiceCustomerDashboardProps) => {
  const [draftKeyword, setDraftKeyword] = useState('')
  const [keyword, setKeyword] = useState('')
  const [managerName, setManagerName] = useState('all')
  const [workingRecords, setWorkingRecords] = useState(() => applyPreviewPool(records, dataMode))

  useEffect(() => setWorkingRecords(applyPreviewPool(records, dataMode)), [records, dataMode])

  const managerNames = useMemo(
    () => Array.from(new Set(workingRecords.map((record) => record.manager_name))).sort(),
    [workingRecords]
  )

  const filtered = useMemo(
    () =>
      workingRecords.filter((record) => {
        if (!matchesSearch(record, keyword.trim())) return false
        if (managerName !== 'all' && record.manager_name !== managerName) return false
        return true
      }),
    [keyword, managerName, workingRecords]
  )

  const activeRecords = filtered.filter((record) => record.roster_status === 'active')
  const expiredRecords = filtered.filter((record) => record.roster_status === 'expired')
  const refundedRecords = filtered.filter((record) => record.roster_status === 'refunded')
  const unassignedRecords = filtered.filter((record) => record.roster_status === 'unassigned')
  const filteredActiveCustomerUIDs = useMemo(
    () => new Set(activeRecords.map((record) => record.customer_uid)),
    [activeRecords]
  )
  const activeWeeklyFollowUps = weeklyFollowUps.filter((item) => filteredActiveCustomerUIDs.has(item.customer_uid))

  const moveToPool = (customerUid: string) => {
    movePreviewCustomerToPool(customerUid)
    setWorkingRecords((current) => current.map((record) => record.customer_uid === customerUid
      ? { ...record, roster_status: 'unassigned', service_status: null, needs_follow_up: false }
      : record))
    toast.success('已移入待分配客户池', { description: '本地预览动作，可在待分配池中手动恢复。' })
  }

  const restoreCustomer = (customerUid: string) => {
    restorePreviewCustomer(customerUid)
    const original = records.find((record) => record.customer_uid === customerUid)
    setWorkingRecords((current) => current.map((record) => record.customer_uid === customerUid && original
      ? original
      : record))
    toast.success('已恢复到正在服务客户', { description: '本地预览动作，尚未写入 MCP。' })
  }

  const submitSearch = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setKeyword(draftKeyword.trim())
  }

  const resetFilters = () => {
    setDraftKeyword('')
    setKeyword('')
    setManagerName('all')
  }

  return (
    <div className="w-full space-y-2.5">
      <PageHeader
        title="服务期客户看台"
        description={
          dataMode === 'fixture'
            ? '合成数据预览：快速掌握每位客户的跟进与交付进展，不代表真实客户现状。'
            : '服务期与客户经理来自已确认数据；没有证据的客户总结会明确标记待确认。'
        }
      >
        {onCreateCustomer ? <Button onClick={onCreateCustomer}><Plus className="mr-2 h-4 w-4" />新增客户</Button> : null}
      </PageHeader>

      {dataMode === 'remote' ? (
        <DataBoundaryBanner
          dataMode="remote"
          sourceStatus={sourceStatus}
          dataAsOf={dataAsOf}
        />
      ) : null}

      <CustomerDataSourcePanel dataMode={dataMode} dataAsOf={dataAsOf} sourceHealth={sourceHealth} />

      {Math.max(unclassifiedCount, unassignedRecords.length) > 0 ? (
        <div className="flex items-center gap-2 rounded-lg border px-3 py-2 text-sm text-muted-foreground">
          <AlertTriangle className="h-4 w-4 shrink-0" />
          {Math.max(unclassifiedCount, unassignedRecords.length)} 位名单外或被移出的客户进入待分配池，不参与本周跟进。
        </div>
      ) : null}

      <form
        onSubmit={submitSearch}
        className="grid gap-3 rounded-xl border bg-card p-3 shadow-sm lg:grid-cols-[minmax(300px,1.2fr)_minmax(200px,.7fr)_auto]"
      >
        <Input
          value={draftKeyword}
          onChange={(event) => {
            const value = event.target.value
            setDraftKeyword(value)
            setKeyword(value.trim())
          }}
          placeholder="搜索客户名称、客户经理、Skill、下一步或客户 UID"
          aria-label="搜索服务期客户"
        />
        <Select value={managerName} onValueChange={setManagerName}>
          <SelectTrigger className="w-full" aria-label="筛选客户经理">
            <SelectValue placeholder="客户经理" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部客户经理</SelectItem>
            {managerNames.map((name) => (
              <SelectItem key={name} value={name}>{name}</SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="flex gap-2">
          <Button type="submit">
            <Search className="mr-2 h-4 w-4" />
            搜索
          </Button>
          <Button type="button" variant="outline" onClick={resetFilters}>
            <RotateCcw className="mr-2 h-4 w-4" />
            重置
          </Button>
        </div>
      </form>

      {keyword || managerName !== 'all' ? (
        <p className="px-1 text-xs text-muted-foreground" role="status">
          当前共找到 {filtered.length} 位客户
          {keyword ? `，关键词“${keyword}”` : ''}
        </p>
      ) : null}

      <CompanyWeeklyBoard
        items={activeWeeklyFollowUps}
        weekStart={weekStart}
        onOpenCustomer={onOpenCustomer}
      />

      <ServiceSection
        title="正在服务期"
        status="active"
        records={activeRecords}
        onOpenCustomer={onOpenCustomer}
        onMoveToPool={dataMode === 'fixture' ? moveToPool : undefined}
      />
      <ServiceSection
        title="已过期客户"
        status="expired"
        records={expiredRecords}
        onOpenCustomer={onOpenCustomer}
        onMoveToPool={dataMode === 'fixture' ? moveToPool : undefined}
      />
      <ServiceSection
        title="已退费客户"
        status="refunded"
        records={refundedRecords}
        onOpenCustomer={onOpenCustomer}
        onMoveToPool={dataMode === 'fixture' ? moveToPool : undefined}
      />
      <ServiceSection
        title="低优先级 · 待分配客户池"
        status="unassigned"
        records={unassignedRecords}
        onOpenCustomer={onOpenCustomer}
        onRestoreCustomer={dataMode === 'fixture' ? restoreCustomer : undefined}
      />
    </div>
  )
}
