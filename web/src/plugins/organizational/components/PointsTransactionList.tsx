import React, { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { RefreshCw } from 'lucide-react'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { toast } from 'sonner'
import { getPointTransactionList } from '../api'
import type { PointTransaction } from '../types'
import { formatMoney, fenToYuan } from '@/lib/money'

interface PointsTransactionListProps {
  organizationId: number
}

const PAGE_SIZE = 10

export const PointsTransactionList: React.FC<PointsTransactionListProps> = ({
  organizationId,
}) => {
  const [page, setPage] = useState(1)
  const [transactionType, setTransactionType] = useState<string | undefined>()

  // 切组织/换筛选回到第一页,避免停在越界页码看到空列表
  useEffect(() => {
    setPage(1)
  }, [organizationId, transactionType])

  const { data, isLoading, isFetching, refetch, isError, error } = useQuery({
    // key 含 organizationId,切组织不会吃旧缓存;含 page/type 让翻页与筛选各自缓存
    queryKey: ['pointTransactions', organizationId, page, transactionType],
    queryFn: () =>
      getPointTransactionList({
        orgNodeId: organizationId,
        page,
        pageSize: PAGE_SIZE,
        transactionType,
      }),
    enabled: !!organizationId,
    placeholderData: (prev) => prev, // 翻页时保留上一页数据,避免整表闪烁
  })

  useEffect(() => {
    if (isError) {
      toast.error(error instanceof Error ? error.message : '获取账单记录失败')
    }
  }, [isError, error])

  const transactions = data?.list ?? []
  const total = data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  const getTransactionTypeBadge = (type: string) => {
    const typeMap: Record<
      string,
      { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
    > = {
      recharge: { label: '充值', variant: 'default' },
      deduction: { label: '扣除', variant: 'destructive' },
      initial: { label: '初始', variant: 'secondary' },
      correction_add: { label: '校正增加', variant: 'outline' },
      correction_deduct: { label: '校正扣除', variant: 'outline' },
    }
    const config = typeMap[type] || { label: type, variant: 'default' }
    return <Badge variant={config.variant}>{config.label}</Badge>
  }

  const formatPointsChange = (cents: number) => {
    if (cents > 0) {
      return <span className="text-primary">+¥{fenToYuan(cents)}</span>
    } else if (cents < 0) {
      return <span className="text-destructive">-¥{fenToYuan(Math.abs(cents))}</span>
    }
    return <span>¥0.00</span>
  }

  // 明细：模型消费用量描述
  const formatDetail = (t: PointTransaction) => {
    const parts: string[] = []
    if (t.modelName) parts.push(t.modelName)
    if (t.inputTokens != null || t.outputTokens != null) {
      parts.push(`输入${t.inputTokens ?? 0}/输出${t.outputTokens ?? 0} token`)
      if (t.cachedTokens) parts.push(`缓存命中${t.cachedTokens}`)
    } else if (t.quantity != null && t.unit) {
      parts.push(`${t.quantity} ${t.unit}`)
    }
    return parts.length > 0 ? parts.join(' · ') : '-'
  }

  return (
    <Card className="h-full w-full flex flex-1 flex-col border-none bg-transparent shadow-none">
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>消费/充值记录</CardTitle>
          {/* 团队池充值/扣除入口统一收敛到「成员管理」头部;此处为只读流水 */}
          <Button variant="outline" size="sm" onClick={() => refetch()} disabled={isFetching}>
            <RefreshCw className={`h-4 w-4 mr-2 ${isFetching ? 'animate-spin' : ''}`} />
            刷新
          </Button>
        </div>
      </CardHeader>

      <CardContent className="flex-1 overflow-hidden flex flex-col">
        {/* 搜索栏 */}
        <div className="flex gap-4 mb-4">
          <Select
            value={transactionType || 'all'}
            onValueChange={(value) => setTransactionType(value === 'all' ? undefined : value)}
          >
            <SelectTrigger className="w-[180px]">
              <SelectValue placeholder="交易类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部类型</SelectItem>
              <SelectItem value="recharge">充值</SelectItem>
              <SelectItem value="deduction">扣除</SelectItem>
              <SelectItem value="initial">初始</SelectItem>
              <SelectItem value="correction_add">校正增加</SelectItem>
              <SelectItem value="correction_deduct">校正扣除</SelectItem>
            </SelectContent>
          </Select>
        </div>

        {/* 表格 */}
        <div className="flex-1 overflow-auto">
          {isLoading ? (
            <div className="space-y-2 py-2">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-10 w-full" />
              ))}
            </div>
          ) : transactions.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              {transactionType ? '该类型暂无交易记录' : '暂无交易记录'}
            </div>
          ) : (
            <>
              {/* 桌面端表格视图 */}
              <div className="hidden md:block">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>时间</TableHead>
                      <TableHead>交易类型</TableHead>
                      <TableHead>金额</TableHead>
                      <TableHead>明细</TableHead>
                      <TableHead>交易前余额</TableHead>
                      <TableHead>交易后余额</TableHead>
                      <TableHead>来源</TableHead>
                      <TableHead>备注</TableHead>
                      <TableHead>操作者</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {transactions.map((transaction: PointTransaction) => (
                      <TableRow key={transaction.ID}>
                        <TableCell className="whitespace-nowrap">
                          {format(new Date(transaction.CreatedAt), 'yyyy-MM-dd HH:mm:ss', {
                            locale: zhCN,
                          })}
                        </TableCell>
                        <TableCell>{getTransactionTypeBadge(transaction.transactionType)}</TableCell>
                        <TableCell>{formatPointsChange(transaction.pointsChanged)}</TableCell>
                        <TableCell className="max-w-[220px] truncate" title={formatDetail(transaction)}>
                          {formatDetail(transaction)}
                        </TableCell>
                        <TableCell>{formatMoney(transaction.balanceBeforeTransaction)}</TableCell>
                        <TableCell className="font-medium">
                          {formatMoney(transaction.balanceAfterTransaction)}
                        </TableCell>
                        <TableCell>{transaction.source || '-'}</TableCell>
                        <TableCell className="max-w-[200px] truncate" title={transaction.remarks}>
                          {transaction.remarks || '-'}
                        </TableCell>
                        <TableCell>{transaction.operatorId || '-'}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>

              {/* 移动端卡片视图 */}
              <div className="md:hidden space-y-4">
                {transactions.map((transaction: PointTransaction) => (
                  <div key={transaction.ID} className="rounded-lg border bg-card p-4 space-y-3">
                    <div className="flex items-start justify-between">
                      <div className="space-y-1">
                        <div className="flex items-center gap-2">
                          {getTransactionTypeBadge(transaction.transactionType)}
                          <span className="text-lg font-semibold">
                            {formatPointsChange(transaction.pointsChanged)}
                          </span>
                        </div>
                        <p className="text-xs text-muted-foreground">
                          {format(new Date(transaction.CreatedAt), 'yyyy-MM-dd HH:mm:ss', {
                            locale: zhCN,
                          })}
                        </p>
                      </div>
                    </div>

                    <div className="grid grid-cols-2 gap-2 text-sm">
                      <div>
                        <span className="text-muted-foreground">交易前:</span>
                        <span className="ml-2 font-medium">
                          {formatMoney(transaction.balanceBeforeTransaction)}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground">交易后:</span>
                        <span className="ml-2 font-medium">
                          {formatMoney(transaction.balanceAfterTransaction)}
                        </span>
                      </div>
                      {formatDetail(transaction) !== '-' && (
                        <div className="col-span-2">
                          <span className="text-muted-foreground">明细:</span>
                          <span className="ml-2">{formatDetail(transaction)}</span>
                        </div>
                      )}
                      {transaction.source && (
                        <div className="col-span-2">
                          <span className="text-muted-foreground">来源:</span>
                          <span className="ml-2">{transaction.source}</span>
                        </div>
                      )}
                      {transaction.operatorId && (
                        <div className="col-span-2">
                          <span className="text-muted-foreground">操作者:</span>
                          <span className="ml-2">{transaction.operatorId}</span>
                        </div>
                      )}
                    </div>

                    {transaction.remarks && (
                      <div className="pt-2 border-t">
                        <p className="text-xs text-muted-foreground">备注:</p>
                        <p className="text-sm mt-1">{transaction.remarks}</p>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </>
          )}
        </div>

        {/* 分页 */}
        {total > 0 && (
          <div className="flex flex-col sm:flex-row items-center justify-between gap-2 mt-4">
            <div className="text-sm text-muted-foreground">共 {total} 条记录</div>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page === 1 || isFetching}
              >
                上一页
              </Button>
              <div className="flex items-center px-3 text-sm">
                第 {page} / {totalPages} 页
              </div>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                disabled={page >= totalPages || isFetching}
              >
                下一页
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

// 添加默认导出
export default PointsTransactionList
