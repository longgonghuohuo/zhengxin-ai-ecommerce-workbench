/**
 * 组织账单历史 Sheet 组件
 * 在侧边栏中显示组织的消耗/充值历史
 */

import React, { useState, useEffect } from 'react'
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
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import { Loader2, RefreshCw } from 'lucide-react'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { getPointTransactionList } from '../api'
import { formatMoney, fenToYuan } from '@/lib/money'
import type { PointTransaction, PointTransactionSearchParams, Organization } from '../types'

interface OrganizationPointsHistorySheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  organization: Organization | null
}

export const OrganizationPointsHistorySheet: React.FC<
  OrganizationPointsHistorySheetProps
> = ({ open, onOpenChange, organization }) => {
  const [loading, setLoading] = useState(false)
  const [transactions, setTransactions] = useState<PointTransaction[]>([])
  const [total, setTotal] = useState(0)
  const [searchParams, setSearchParams] = useState<PointTransactionSearchParams>({
    page: 1,
    pageSize: 20,
    orgNodeId: organization?.ID,
  })

  // 获取交易记录
  const fetchTransactions = async () => {
    if (!organization) return

    setLoading(true)
    try {
      const res = await getPointTransactionList({
        ...searchParams,
        orgNodeId: organization.ID,
      })
      setTransactions(res.list || [])
      setTotal(res.total || 0)
    } catch (error) {
      console.error('获取账单记录失败:', error)
    } finally {
      setLoading(false)
    }
  }

  // 监听组织变化
  useEffect(() => {
    if (open && organization) {
      setSearchParams((prev) => ({ ...prev, orgNodeId: organization.ID, page: 1 }))
    }
  }, [open, organization])

  // 监听搜索参数变化
  useEffect(() => {
    if (open && organization) {
      fetchTransactions()
    }
  }, [searchParams, open, organization])

  // 重置表单
  useEffect(() => {
    if (!open) {
      setTransactions([])
      setSearchParams({
        page: 1,
        pageSize: 20,
        orgNodeId: undefined,
      })
    }
  }, [open])

  // 获取交易类型标签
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

  // 格式化金额变动(分 → ¥元)
  const formatPointsChange = (cents: number) => {
    if (cents > 0) {
      return <span className="text-green-600 font-medium">+¥{fenToYuan(cents)}</span>
    } else if (cents < 0) {
      return <span className="text-red-600 font-medium">-¥{fenToYuan(Math.abs(cents))}</span>
    }
    return <span>¥0.00</span>
  }

  if (!organization) return null

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-[800px] sm:max-w-[800px]">
        <SheetHeader>
          <SheetTitle>{organization.name} - 账单历史</SheetTitle>
          <SheetDescription>
            查看该组织的所有消耗/充值记录
            {organization.pointsBalance !== undefined && (
              <span className="ml-2 text-primary font-semibold">
                当前余额: {formatMoney(organization.pointsBalance)}
              </span>
            )}
          </SheetDescription>
        </SheetHeader>

        <div className="mt-6 space-y-4">
          {/* 筛选栏 */}
          <div className="flex items-center justify-between">
            <Select
              value={searchParams.transactionType || 'all'}
              onValueChange={(value) => {
                setSearchParams((prev) => ({
                  ...prev,
                  transactionType: value === 'all' ? undefined : value,
                  page: 1,
                }))
              }}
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

            <Button variant="outline" size="sm" onClick={fetchTransactions} disabled={loading}>
              <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
              刷新
            </Button>
          </div>

          {/* 表格 */}
          <div className="border rounded-lg">
            <div className="max-h-[calc(100vh-280px)] overflow-auto">
              <Table>
                <TableHeader className="sticky top-0 bg-background z-10">
                  <TableRow>
                    <TableHead className="w-[140px]">时间</TableHead>
                    <TableHead className="w-[100px]">类型</TableHead>
                    <TableHead className="w-[90px]">金额</TableHead>
                    <TableHead className="w-[90px]">交易前</TableHead>
                    <TableHead className="w-[90px]">交易后</TableHead>
                    <TableHead>备注</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {loading ? (
                    <TableRow>
                      <TableCell colSpan={6} className="text-center py-8">
                        <Loader2 className="h-6 w-6 animate-spin mx-auto" />
                      </TableCell>
                    </TableRow>
                  ) : transactions.length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                        暂无交易记录
                      </TableCell>
                    </TableRow>
                  ) : (
                    transactions.map((transaction) => (
                      <TableRow key={transaction.ID}>
                        <TableCell className="text-xs whitespace-nowrap">
                          {format(new Date(transaction.CreatedAt), 'MM-dd HH:mm:ss', {
                            locale: zhCN,
                          })}
                        </TableCell>
                        <TableCell>{getTransactionTypeBadge(transaction.transactionType)}</TableCell>
                        <TableCell>{formatPointsChange(transaction.pointsChanged)}</TableCell>
                        <TableCell className="text-sm">
                          {formatMoney(transaction.balanceBeforeTransaction)}
                        </TableCell>
                        <TableCell className="text-sm font-medium">
                          {formatMoney(transaction.balanceAfterTransaction)}
                        </TableCell>
                        <TableCell className="max-w-[200px] truncate text-xs" title={transaction.remarks}>
                          {transaction.remarks || '-'}
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </div>
          </div>

          {/* 分页 */}
          {total > 0 && (
            <div className="flex items-center justify-between">
              <div className="text-sm text-muted-foreground">共 {total} 条记录</div>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setSearchParams((prev) => ({ ...prev, page: prev.page! - 1 }))}
                  disabled={searchParams.page === 1}
                >
                  上一页
                </Button>
                <div className="flex items-center px-3 text-sm">
                  第 {searchParams.page} / {Math.ceil(total / searchParams.pageSize!)} 页
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setSearchParams((prev) => ({ ...prev, page: prev.page! + 1 }))}
                  disabled={searchParams.page! >= Math.ceil(total / searchParams.pageSize!)}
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
