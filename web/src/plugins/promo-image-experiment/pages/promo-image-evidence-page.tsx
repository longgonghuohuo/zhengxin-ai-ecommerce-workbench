import { useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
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
import { PaginationWrapper } from '@/components/common/PaginationWrapper'
import { VerdictBadge } from '../components'
import { usePromoExperiments } from '../hooks'
import type { PromoVerdict } from '../types'
import { VERDICT_LABELS } from '../utils/promo-image-experiment'

const VERDICT_FILTERS: Array<{ value: PromoVerdict | 'all'; label: string }> = [
  { value: 'all', label: '全部' },
  { value: 'winner', label: '赢家' },
  { value: 'loser', label: '反例' },
  { value: 'no_conclusion', label: '无结论' },
  { value: 'invalid_test', label: '实验无效' },
  { value: 'pending', label: '待定' },
]

/**
 * 证据库。
 *
 * 默认展示全部，包含 loser 与 no_conclusion——失败和无结论同样是资产：
 * 反例能挡住下一轮重复踩坑，无结论能提醒这一轮的样本量本来就不够。
 */
export function PromoImageEvidencePage() {
  const [page, setPage] = useState(1)
  const pageSize = 20
  const [verdict, setVerdict] = useState<PromoVerdict | 'all'>('all')

  const experiments = usePromoExperiments({
    page,
    pageSize,
    verdict: verdict === 'all' ? undefined : verdict,
  })

  const list = experiments.data?.list ?? []
  const total = experiments.data?.total ?? 0

  return (
    <div className="w-full space-y-6">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold">证据库</h1>
        <p className="text-muted-foreground text-sm">
          只追加不删除。赢家只属于那一次实验，跨 SKU 复现之前不升级为可复用规律。
        </p>
      </div>

      <Card className="w-full">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle className="text-base">实验记录</CardTitle>
              <CardDescription>共 {total} 轮实验</CardDescription>
            </div>
            <Select
              value={verdict}
              onValueChange={(value) => {
                setVerdict(value as PromoVerdict | 'all')
                setPage(1)
              }}
            >
              <SelectTrigger className="w-40">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {VERDICT_FILTERS.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          <div className="w-full overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>实验</TableHead>
                  <TableHead>主假设</TableHead>
                  <TableHead>时间窗</TableHead>
                  <TableHead className="text-right">比较次数</TableHead>
                  <TableHead>状态</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.map((experiment) => (
                  <TableRow key={experiment.ID}>
                    <TableCell className="max-w-64">
                      <span className="line-clamp-1">{experiment.name}</span>
                    </TableCell>
                    <TableCell className="max-w-80">
                      <span className="text-muted-foreground line-clamp-2 text-xs">
                        {experiment.hypothesis || '—'}
                      </span>
                    </TableCell>
                    <TableCell className="text-xs">
                      {experiment.windowStart
                        ? new Date(experiment.windowStart).toLocaleDateString()
                        : '—'}
                      {' → '}
                      {experiment.windowEnd
                        ? new Date(experiment.windowEnd).toLocaleDateString()
                        : '—'}
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {experiment.comparisonCount || '—'}
                    </TableCell>
                    <TableCell>
                      {experiment.status === 'settled' ? (
                        <Badge variant="outline">已结单</Badge>
                      ) : (
                        <VerdictBadge verdict="pending" reason="尚未结单" />
                      )}
                    </TableCell>
                  </TableRow>
                ))}
                {list.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} className="text-muted-foreground py-8 text-center">
                      还没有记录。{verdict !== 'all' ? `当前筛选：${VERDICT_LABELS[verdict]}` : ''}
                    </TableCell>
                  </TableRow>
                ) : null}
              </TableBody>
            </Table>
          </div>

          <PaginationWrapper page={page} pageSize={pageSize} total={total} onPageChange={setPage} />
        </CardContent>
      </Card>
    </div>
  )
}

export default PromoImageEvidencePage
