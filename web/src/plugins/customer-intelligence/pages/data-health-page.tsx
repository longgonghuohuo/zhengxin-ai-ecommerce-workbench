import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { PageHeader } from '@/components/ui/page-header'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  CustomerErrorState,
  DataBoundaryBanner,
  SourceStatusBadge,
  formatTimestamp,
} from '../components'
import { useCleaningSummary, useSourceHealth } from '../hooks'

export const DataHealthPage = () => {
  const health = useSourceHealth()
  const cleaning = useCleaningSummary(1, 20)
  const dataMode = health.data?.data_mode ?? cleaning.data?.data_mode

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="数据健康"
        description="分别查看来源新鲜度、清洗运行和待复核摘要；一路成功不代表全量成功。"
      />

      {dataMode ? <DataBoundaryBanner dataMode={dataMode} /> : null}

      <Card>
        <CardHeader>
          <CardTitle className="text-base">来源健康度</CardTitle>
        </CardHeader>
        <CardContent>
          {health.isLoading ? (
            <div className="grid gap-3 md:grid-cols-3">
              {Array.from({ length: 3 }, (_, index) => (
                <Skeleton key={index} className="h-32 w-full" />
              ))}
            </div>
          ) : health.isError ? (
            <CustomerErrorState error={health.error} onRetry={() => health.refetch()} />
          ) : (
            <div className="grid gap-3 md:grid-cols-3">
              {(health.data?.items ?? []).map((source) => (
                <div key={source.source_type} className="rounded-lg border p-4">
                  <div className="flex items-center justify-between gap-3">
                    <p className="font-medium">{source.source_type}</p>
                    <SourceStatusBadge status={source.status} />
                  </div>
                  <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                    {source.message || '—'}
                  </p>
                  <div className="mt-4 space-y-1 text-xs text-muted-foreground">
                    <p>最近成功：{formatTimestamp(source.last_success_at)}</p>
                    <p>数据截止：{formatTimestamp(source.data_as_of)}</p>
                    <p>
                      待确认 {source.pending_count} · 失败 {source.failed_item_count}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <div className="grid gap-4 lg:grid-cols-[1fr_320px]">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">最近清洗运行</CardTitle>
          </CardHeader>
          <CardContent>
            {cleaning.isLoading ? (
              <div className="space-y-3">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
              </div>
            ) : cleaning.isError ? (
              <CustomerErrorState error={cleaning.error} onRetry={() => cleaning.refetch()} />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>run_id</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead>规则</TableHead>
                    <TableHead>输入</TableHead>
                    <TableHead>已确认</TableHead>
                    <TableHead>待复核</TableHead>
                    <TableHead>失败</TableHead>
                    <TableHead>结束时间</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {(cleaning.data?.runs ?? []).map((run) => (
                    <TableRow key={run.run_id}>
                      <TableCell className="font-mono text-xs">{run.run_id}</TableCell>
                      <TableCell>{run.status}</TableCell>
                      <TableCell>{run.rule_version}</TableCell>
                      <TableCell>{run.input_count}</TableCell>
                      <TableCell>{run.confirmed_count}</TableCell>
                      <TableCell>{run.pending_count}</TableCell>
                      <TableCell>{run.failed_count}</TableCell>
                      <TableCell className="whitespace-nowrap">
                        {formatTimestamp(run.finished_at)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">待人工复核</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="font-serif text-4xl tracking-tight">
              {cleaning.data?.pending_reviews.total ?? 0}
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              只读摘要，第一阶段不能在此确认或改写结论。
            </p>
            <div className="mt-5 space-y-2">
              {Object.entries(cleaning.data?.pending_reviews.by_type ?? {}).map(([type, count]) => (
                <div
                  key={type}
                  className="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
                >
                  <span>{type}</span>
                  <span>{count}</span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

export default DataHealthPage
