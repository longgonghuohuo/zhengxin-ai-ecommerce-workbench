import { useState, useEffect } from 'react'
import { format, startOfDay, subDays } from 'date-fns'
import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router-dom'
import { Activity, AlertCircle, ChevronRight, RefreshCw } from 'lucide-react'
import { Area, AreaChart, Bar, BarChart, CartesianGrid, XAxis } from 'recharts'
import { Button } from '@/components/ui/button'
import { NuwaDatePicker } from '@/components/ui/nuwa-date-picker'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from '@/components/ui/chart'
import { Skeleton } from '@/components/ui/skeleton'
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
import { getKnowledgeActivityList, getKnowledgeActivitySummary, getKnowledgeBase } from '../api'
import { KnowledgeLogDetailSheet } from '../components'
import type { KnowledgeActivityLog, KnowledgeActivitySummary } from '../types'
import { useQueryStore } from '../store/query-store'

const actionOptions = [
  { value: 'all', label: '全部动作' },
  { value: 'knowledge_base_created', label: '创建知识库' },
  { value: 'knowledge_base_updated', label: '更新知识库' },
  { value: 'knowledge_base_deleted', label: '删除知识库' },
  { value: 'document_uploaded', label: '上传文档' },
  { value: 'document_reprocessed', label: '重新处理文档' },
  { value: 'document_deleted', label: '删除文档' },
  { value: 'document_process_completed', label: '文档处理完成' },
  { value: 'document_process_failed', label: '文档处理失败' },
  { value: 'chunk_created', label: '新增知识块' },
  { value: 'chunk_updated', label: '更新知识块' },
  { value: 'chunk_deleted', label: '删除知识块' },
  { value: 'qa_item_created', label: '新增QA问答' },
  { value: 'qa_item_updated', label: '更新QA问答' },
  { value: 'qa_item_deleted', label: '删除QA问答' },
  { value: 'qa_item_imported', label: '导入QA问答' },
  { value: 'qa_item_import_failed', label: 'QA导入失败' },
]

const resourceOptions = [
  { value: 'all', label: '全部对象' },
  { value: 'knowledge_base', label: '知识库' },
  { value: 'document', label: '文档' },
  { value: 'chunk', label: '知识块' },
  { value: 'qa_item', label: 'QA问答' },
]

const sourceOptions = [
  { value: 'all', label: '全部来源' },
  { value: 'user', label: '用户操作' },
  { value: 'system', label: '系统处理' },
]

const chartConfig = {
  activityCount: { label: '活动次数', color: 'var(--chart-1)' },
  documentCount: { label: '文档存量', color: 'var(--chart-2)' },
  chunkCount: { label: '分块存量', color: 'var(--chart-3)' },
} satisfies ChartConfig

const actionLabelMap: Record<string, string> = {
  knowledge_base_created: '创建知识库',
  knowledge_base_updated: '更新知识库',
  knowledge_base_deleted: '删除知识库',
  document_uploaded: '上传文档',
  document_reprocessed: '重新处理文档',
  document_deleted: '删除文档',
  document_process_completed: '文档处理完成',
  document_process_failed: '文档处理失败',
  chunk_created: '新增知识块',
  chunk_updated: '更新知识块',
  chunk_deleted: '删除知识块',
  qa_item_created: '新增QA问答',
  qa_item_updated: '更新QA问答',
  qa_item_deleted: '删除QA问答',
  qa_item_imported: '导入QA问答',
  qa_item_import_failed: 'QA导入失败',
}

const resourceLabelMap: Record<string, string> = {
  knowledge_base: '知识库',
  document: '文档',
  chunk: '知识块',
  qa_item: 'QA问答',
}

const sourceLabelMap: Record<string, string> = {
  user: '用户操作',
  system: '系统处理',
}

const formatDateParam = (date: Date | null) => (date ? format(date, 'yyyy-MM-dd') : '')

const formatDateTime = (value?: string) => {
  if (!value) return '-'
  return format(new Date(value), 'yyyy-MM-dd HH:mm')
}

const getActionLabel = (action?: string) => {
  if (!action) return '-'
  return actionLabelMap[action] || action
}

const getResourceLabel = (resourceType?: string) => {
  if (!resourceType) return '-'
  return resourceLabelMap[resourceType] || resourceType
}

const getSourceLabel = (source?: string) => {
  if (!source) return '-'
  return sourceLabelMap[source] || source
}

const getOperatorName = (log: KnowledgeActivityLog) => {
  return (
    log.operator?.nickName || log.operator?.userName || (log.source === 'system' ? '系统' : '-')
  )
}

const renderDelta = (log: KnowledgeActivityLog) => {
  const parts: string[] = []
  if (log.documentDelta) {
    parts.push(`文档 ${log.documentDelta > 0 ? '+' : ''}${log.documentDelta}`)
  }
  if (log.chunkDelta) {
    parts.push(`分块 ${log.chunkDelta > 0 ? '+' : ''}${log.chunkDelta}`)
  }
  return parts.length > 0 ? parts.join(' / ') : '-'
}

const renderEmptyState = (title: string, description: string) => (
  <div className="flex h-[240px] flex-col items-center justify-center text-center">
    <Activity className="h-6 w-6 text-muted-foreground/50" strokeWidth={1.5} />
    <h3 className="mt-3 text-sm font-medium text-foreground">{title}</h3>
    <p className="mt-1 max-w-md text-sm text-muted-foreground">{description}</p>
  </div>
)

// 紧凑统计行（Claude 风）：小标签 + 数字，不做六张大卡
const renderSummaryStats = (summary?: KnowledgeActivitySummary, loading?: boolean) => {
  const stats = [
    { label: '当前文档', value: summary?.currentDocumentCount ?? 0 },
    { label: '当前分块', value: summary?.currentChunkCount ?? 0 },
    { label: '时间窗事件', value: summary?.activityCount ?? 0 },
    {
      label: '处理成功 / 失败',
      value: `${summary?.successCount ?? 0} / ${summary?.failureCount ?? 0}`,
    },
    {
      label: '上传 / 重处理',
      value: `${summary?.uploadCount ?? 0} / ${summary?.reprocessCount ?? 0}`,
    },
    {
      label: '删除 / 分块编辑',
      value: `${summary?.deleteCount ?? 0} / ${summary?.chunkEditCount ?? 0}`,
    },
  ]

  return (
    <div className="grid grid-cols-2 gap-px overflow-hidden rounded-xl border border-border/60 bg-border/60 sm:grid-cols-3 xl:grid-cols-6">
      {stats.map((stat) => (
        <div key={stat.label} className="bg-card px-4 py-3.5">
          <div className="text-xs text-muted-foreground">{stat.label}</div>
          {loading ? (
            <Skeleton className="mt-1.5 h-7 w-16" />
          ) : (
            <div className="mt-1 text-xl font-semibold tracking-tight text-foreground">
              {stat.value}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}

/**
 * 知识库活动日志（Claude 风）：
 * 衬线标题 + 紧凑统计行 + 一行筛选 + quiet 图表卡与表格，砍掉常驻公告。
 */
export function KBLogPage() {
  const [searchParams] = useSearchParams()
  const queriesEnabled = useQueryStore((state) => state.queriesEnabled)
  const kbIdParam = searchParams.get('kbId')
  const knowledgeBaseID = kbIdParam ? Number(kbIdParam) : undefined

  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [action, setAction] = useState('all')
  const [resourceType, setResourceType] = useState('all')
  const [source, setSource] = useState('all')
  const [startDate, setStartDate] = useState<Date | null>(() => subDays(startOfDay(new Date()), 29))
  const [endDate, setEndDate] = useState<Date | null>(() => new Date())
  const [selectedLog, setSelectedLog] = useState<KnowledgeActivityLog | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)

  const startDateText = formatDateParam(startDate)
  const endDateText = formatDateParam(endDate)
  const hasInvalidDateRange = !!(startDate && endDate && startDate > endDate)

  useEffect(() => {
    setPage(1)
  }, [knowledgeBaseID, action, resourceType, source, startDateText, endDateText])

  const {
    data: knowledgeBase,
    isLoading: isLoadingKnowledgeBase,
    error: knowledgeBaseError,
    refetch: refetchKnowledgeBase,
  } = useQuery({
    queryKey: ['knowledgeBase', knowledgeBaseID],
    queryFn: () => getKnowledgeBase(knowledgeBaseID as number),
    enabled: queriesEnabled && !!knowledgeBaseID && Number.isFinite(knowledgeBaseID),
    staleTime: 5 * 60 * 1000,
  })

  const {
    data: summary,
    isLoading: isLoadingSummary,
    error: summaryError,
    refetch: refetchSummary,
  } = useQuery({
    queryKey: ['knowledge-activity-summary', knowledgeBaseID ?? 'all', startDateText, endDateText],
    queryFn: () =>
      getKnowledgeActivitySummary({
        knowledgeBaseID,
        startDate: startDateText,
        endDate: endDateText,
      }),
    enabled: queriesEnabled && !hasInvalidDateRange,
    staleTime: 60 * 1000,
  })

  const {
    data: logResponse,
    isLoading: isLoadingLogs,
    error: logError,
    refetch: refetchLogs,
  } = useQuery({
    queryKey: [
      'knowledge-activity-list',
      knowledgeBaseID ?? 'all',
      page,
      pageSize,
      action,
      resourceType,
      source,
      startDateText,
      endDateText,
    ],
    queryFn: () =>
      getKnowledgeActivityList({
        page,
        pageSize,
        knowledgeBaseID,
        action: action === 'all' ? undefined : action,
        resourceType: resourceType === 'all' ? undefined : resourceType,
        source: source === 'all' ? undefined : source,
        startDate: startDateText,
        endDate: endDateText,
      }),
    enabled: queriesEnabled && !hasInvalidDateRange,
    staleTime: 30 * 1000,
  })

  const errorMessage =
    (summaryError as Error | undefined)?.message || (logError as Error | undefined)?.message
  const isDeletedKnowledgeBaseView =
    Boolean(knowledgeBaseID) &&
    !isLoadingKnowledgeBase &&
    Boolean(knowledgeBaseError) &&
    !summaryError &&
    !logError
  const resolvedKnowledgeBaseName =
    knowledgeBase?.name || (knowledgeBaseID ? `已删除知识库 #${knowledgeBaseID}` : undefined)

  const title = knowledgeBaseID
    ? isLoadingKnowledgeBase
      ? '活动日志'
      : `${resolvedKnowledgeBaseName || '知识库'} · 活动日志`
    : '活动日志'

  const description = knowledgeBaseID
    ? isDeletedKnowledgeBaseView
      ? '该知识库已删除，以下为保留的审计日志与存量回推结果。'
      : '该知识库的操作轨迹：上传、处理、删除与知识块编辑。'
    : '当前权限范围内所有知识库的活动日志与存量变化。'

  const trendData = summary?.trend || []
  const logs = logResponse?.list || []
  const total = logResponse?.total || 0

  const handleRefresh = () => {
    void refetchSummary()
    void refetchLogs()
    if (knowledgeBaseID) {
      void refetchKnowledgeBase()
    }
  }

  const handleOpenDetail = (log: KnowledgeActivityLog) => {
    setSelectedLog(log)
    setDetailOpen(true)
  }

  const handleDetailOpenChange = (open: boolean) => {
    setDetailOpen(open)
    if (!open) {
      setSelectedLog(null)
    }
  }

  return (
    <div className="w-full space-y-8">
      <header className="flex flex-wrap items-end justify-between gap-4 pt-6">
        <div>
          <h1 className="font-serif text-3xl font-semibold tracking-tight text-foreground">
            {title}
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">{description}</p>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="text-muted-foreground hover:text-foreground"
          title="刷新日志"
          onClick={handleRefresh}
          disabled={isLoadingSummary || isLoadingLogs}
        >
          <RefreshCw className="h-4 w-4" />
        </Button>
      </header>

      {hasInvalidDateRange && (
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertTitle>时间范围无效</AlertTitle>
          <AlertDescription>开始日期不能晚于结束日期，请调整后再查看日志。</AlertDescription>
        </Alert>
      )}

      {isDeletedKnowledgeBaseView && (
        <Alert>
          <AlertCircle className="h-4 w-4" />
          <AlertTitle>知识库已删除</AlertTitle>
          <AlertDescription>
            当前名称查询已失效，但审计日志仍然保留，可继续用于排查上传、处理、删除与知识块变更。
          </AlertDescription>
        </Alert>
      )}

      {!hasInvalidDateRange && errorMessage && (
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertTitle>加载失败</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      )}

      {renderSummaryStats(summary, isLoadingSummary)}

      {/* 筛选：一行 quiet 控件，不套卡片、不加说明文案 */}
      <div className="flex flex-wrap items-center gap-2">
        <NuwaDatePicker
          value={startDate}
          onChange={setStartDate}
          placeholder="开始日期"
          showTime={false}
        />
        <span className="text-sm text-muted-foreground">至</span>
        <NuwaDatePicker
          value={endDate}
          onChange={setEndDate}
          placeholder="结束日期"
          showTime={false}
        />
        <Select value={action} onValueChange={setAction}>
          <SelectTrigger className="w-36 border-border/60 bg-card shadow-none">
            <SelectValue placeholder="全部动作" />
          </SelectTrigger>
          <SelectContent>
            {actionOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={resourceType} onValueChange={setResourceType}>
          <SelectTrigger className="w-32 border-border/60 bg-card shadow-none">
            <SelectValue placeholder="全部对象" />
          </SelectTrigger>
          <SelectContent>
            {resourceOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={source} onValueChange={setSource}>
          <SelectTrigger className="w-32 border-border/60 bg-card shadow-none">
            <SelectValue placeholder="全部来源" />
          </SelectTrigger>
          <SelectContent>
            {sourceOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="grid grid-cols-1 gap-4 xl:grid-cols-[1.4fr_1fr]">
        <section className="rounded-xl border border-border/60 bg-card p-5">
          <h2 className="text-sm font-medium text-foreground">每日活动趋势</h2>
          <div className="mt-4">
            {isLoadingSummary ? (
              <Skeleton className="h-[240px] w-full" />
            ) : trendData.length > 0 ? (
              <ChartContainer
                config={{ activityCount: chartConfig.activityCount }}
                className="min-h-[240px] w-full"
              >
                <BarChart data={trendData} margin={{ top: 10, right: 10, left: -10, bottom: 0 }}>
                  <CartesianGrid vertical={false} />
                  <XAxis
                    dataKey="date"
                    tickLine={false}
                    axisLine={false}
                    tickMargin={8}
                    tickFormatter={(value: string) => value.slice(5)}
                  />
                  <ChartTooltip cursor={false} content={<ChartTooltipContent indicator="dot" />} />
                  <Bar dataKey="activityCount" radius={4} fill={chartConfig.activityCount.color} />
                </BarChart>
              </ChartContainer>
            ) : (
              renderEmptyState('暂无活动趋势', '这个时间窗内还没有命中的日志事件。')
            )}
          </div>
        </section>

        <section className="rounded-xl border border-border/60 bg-card p-5">
          <h2 className="text-sm font-medium text-foreground">动作分布</h2>
          <div className="mt-4 space-y-1.5">
            {isLoadingSummary ? (
              <>
                <Skeleton className="h-8 w-full" />
                <Skeleton className="h-8 w-5/6" />
                <Skeleton className="h-8 w-4/6" />
              </>
            ) : summary?.actionStats?.length ? (
              summary.actionStats.map((item) => (
                <div
                  key={item.action}
                  className="flex items-center justify-between rounded-lg px-3 py-2 transition-colors hover:bg-muted/40"
                >
                  <span className="text-sm text-muted-foreground">
                    {getActionLabel(item.action)}
                  </span>
                  <span className="text-sm font-medium text-foreground">{item.count}</span>
                </div>
              ))
            ) : (
              renderEmptyState('暂无动作分布', '当前筛选范围内没有可统计的动作。')
            )}
          </div>
        </section>
      </div>

      <section className="rounded-xl border border-border/60 bg-card p-5">
        <h2 className="text-sm font-medium text-foreground">文档 / 分块存量趋势</h2>
        <div className="mt-4">
          {isLoadingSummary ? (
            <Skeleton className="h-[260px] w-full" />
          ) : trendData.length > 0 ? (
            <ChartContainer
              config={{
                documentCount: chartConfig.documentCount,
                chunkCount: chartConfig.chunkCount,
              }}
              className="min-h-[260px] w-full"
            >
              <AreaChart data={trendData} margin={{ top: 10, right: 10, left: -10, bottom: 0 }}>
                <CartesianGrid vertical={false} />
                <XAxis
                  dataKey="date"
                  tickLine={false}
                  axisLine={false}
                  tickMargin={8}
                  tickFormatter={(value: string) => value.slice(5)}
                />
                <ChartTooltip cursor={false} content={<ChartTooltipContent indicator="dot" />} />
                <Area
                  dataKey="documentCount"
                  type="monotone"
                  stroke={chartConfig.documentCount.color}
                  fill={chartConfig.documentCount.color}
                  fillOpacity={0.15}
                />
                <Area
                  dataKey="chunkCount"
                  type="monotone"
                  stroke={chartConfig.chunkCount.color}
                  fill={chartConfig.chunkCount.color}
                  fillOpacity={0.12}
                />
              </AreaChart>
            </ChartContainer>
          ) : (
            renderEmptyState(
              '暂无存量曲线',
              '要生成存量趋势，当前时间窗内至少需要一条带增减量的日志。'
            )
          )}
        </div>
      </section>

      <section className="rounded-xl border border-border/60 bg-card">
        <div className="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead>时间</TableHead>
                <TableHead>动作</TableHead>
                <TableHead>对象</TableHead>
                <TableHead>来源</TableHead>
                <TableHead>操作人</TableHead>
                <TableHead>变化</TableHead>
                <TableHead className="min-w-[280px]">说明</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoadingLogs ? (
                Array.from({ length: 6 }).map((_, index) => (
                  <TableRow key={index}>
                    <TableCell colSpan={8}>
                      <Skeleton className="h-8 w-full" />
                    </TableCell>
                  </TableRow>
                ))
              ) : logs.length > 0 ? (
                logs.map((log) => (
                  <TableRow
                    key={log.ID}
                    className="group cursor-pointer"
                    onClick={() => handleOpenDetail(log)}
                  >
                    <TableCell className="whitespace-nowrap text-muted-foreground">
                      {formatDateTime(log.CreatedAt)}
                    </TableCell>
                    <TableCell>
                      {log.level === 'error' ? (
                        <Badge
                          variant="outline"
                          className="border-0 bg-destructive/10 text-destructive"
                        >
                          {getActionLabel(log.action)}
                        </Badge>
                      ) : (
                        <span className="text-sm text-foreground">
                          {getActionLabel(log.action)}
                        </span>
                      )}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {getResourceLabel(log.resourceType)}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {getSourceLabel(log.source)}
                    </TableCell>
                    <TableCell className="text-muted-foreground">{getOperatorName(log)}</TableCell>
                    <TableCell className="text-muted-foreground">{renderDelta(log)}</TableCell>
                    <TableCell className="whitespace-normal">
                      <div className="text-sm text-foreground">{log.message}</div>
                      {log.detail ? (
                        <div className="mt-0.5 text-xs text-muted-foreground">{log.detail}</div>
                      ) : null}
                    </TableCell>
                    <TableCell className="text-right">
                      <ChevronRight className="ml-auto h-4 w-4 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100" />
                    </TableCell>
                  </TableRow>
                ))
              ) : (
                <TableRow>
                  <TableCell colSpan={8} className="py-6">
                    {renderEmptyState('暂无日志明细', '当前筛选条件下没有匹配的日志记录。')}
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>

        <div className="border-t border-border/60 px-5 py-3">
          <CustomPagination
            current={page}
            pageSize={pageSize}
            total={total}
            onChange={(nextPage, nextPageSize) => {
              setPage(nextPage)
              setPageSize(nextPageSize)
            }}
            disabled={isLoadingLogs}
          />
        </div>
      </section>

      <KnowledgeLogDetailSheet
        open={detailOpen}
        onOpenChange={handleDetailOpenChange}
        log={selectedLog}
        knowledgeBaseName={resolvedKnowledgeBaseName}
      />
    </div>
  )
}
