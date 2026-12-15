/**
 * 成员账单 Sheet:按 operatorId 过滤团队台账,查看某成员的消耗/充值明细
 */

import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { format } from 'date-fns'
import { Loader2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { getPointTransactionList } from '../api'
import { formatMoney, fenToYuan } from '@/lib/money'

interface MemberPointsHistorySheetProps {
  orgId: number
  userId?: number
  memberName?: string
  open: boolean
  onOpenChange: (open: boolean) => void
}

const PAGE_SIZE = 20

const TYPE_LABELS: Record<string, { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }> = {
  recharge: { label: '充值', variant: 'default' },
  deduction: { label: '扣除', variant: 'destructive' },
  initial: { label: '初始', variant: 'secondary' },
  correction_add: { label: '校正增加', variant: 'outline' },
  correction_deduct: { label: '校正扣除', variant: 'outline' },
}

export const MemberPointsHistorySheet = ({
  orgId,
  userId,
  memberName,
  open,
  onOpenChange,
}: MemberPointsHistorySheetProps) => {
  const [page, setPage] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['pointTransactions', orgId, 'member', userId, page],
    queryFn: () =>
      getPointTransactionList({
        page,
        pageSize: PAGE_SIZE,
        orgNodeId: orgId,
        operatorId: String(userId),
      }),
    enabled: open && !!orgId && !!userId,
  })

  const transactions = data?.list ?? []
  const total = data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  const handleOpenChange = (next: boolean) => {
    onOpenChange(next)
    if (!next) setPage(1)
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetContent className="flex w-full flex-col sm:max-w-2xl">
        <SheetHeader className="px-4">
          <SheetTitle>{memberName ? `「${memberName}」的账单` : '成员账单'}</SheetTitle>
          <SheetDescription>
            该成员在本团队发起的金额变动明细(消耗为负、充值为正)。
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 overflow-y-auto px-4 pb-6">
          {isLoading ? (
            <div className="py-12 text-center">
              <Loader2 className="mx-auto h-6 w-6 animate-spin" />
            </div>
          ) : transactions.length === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              该成员暂无账单记录
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>时间</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>金额</TableHead>
                  <TableHead>变动后余额</TableHead>
                  <TableHead>来源</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transactions.map((transaction) => {
                  const typeConfig = TYPE_LABELS[transaction.transactionType] || {
                    label: transaction.transactionType,
                    variant: 'default' as const,
                  }
                  return (
                    <TableRow key={transaction.ID}>
                      <TableCell className="whitespace-nowrap text-xs">
                        {format(new Date(transaction.CreatedAt), 'yyyy-MM-dd HH:mm')}
                      </TableCell>
                      <TableCell>
                        <Badge variant={typeConfig.variant}>{typeConfig.label}</Badge>
                      </TableCell>
                      <TableCell>
                        <span
                          className={
                            transaction.pointsChanged > 0 ? 'text-green-600' : 'text-red-600'
                          }
                        >
                          {transaction.pointsChanged >= 0 ? '+' : '-'}¥
                          {fenToYuan(Math.abs(transaction.pointsChanged))}
                        </span>
                      </TableCell>
                      <TableCell>{formatMoney(transaction.balanceAfterTransaction)}</TableCell>
                      <TableCell
                        className="max-w-[180px] truncate text-xs text-muted-foreground"
                        title={transaction.source}
                      >
                        {transaction.source || '-'}
                      </TableCell>
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          )}

          {total > PAGE_SIZE && (
            <div className="mt-4 flex items-center justify-between">
              <span className="text-sm text-muted-foreground">共 {total} 条</span>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => p - 1)}
                >
                  上一页
                </Button>
                <span className="flex items-center px-2 text-sm">
                  {page} / {totalPages}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= totalPages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}

export default MemberPointsHistorySheet
