import { ArrowRight, Users } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { CustomerSummary } from '../types'
import { formatTimestamp } from './format'
import { ManagerStatusBadge, SourceStatusBadge } from './status-badges'

interface CustomerTableProps {
  items: CustomerSummary[]
  onOpenCustomer: (customerUid: string) => void
}

export const CustomerTable = ({ items, onOpenCustomer }: CustomerTableProps) => {
  if (items.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center gap-3 py-16 text-center">
        <Users className="h-9 w-9 text-muted-foreground/50" />
        <div>
          <p className="text-sm font-medium">没有符合条件的客户</p>
          <p className="mt-1 text-sm text-muted-foreground">
            请放宽搜索或筛选条件；待确认数据不会被伪装成已确认客户。
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>客户</TableHead>
            <TableHead>客户经理</TableHead>
            <TableHead>近况</TableHead>
            <TableHead>最近活动</TableHead>
            <TableHead>数据状态</TableHead>
            <TableHead className="w-20" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.map((customer) => (
            <TableRow key={customer.customer_uid}>
              <TableCell>
                <p className="font-medium">{customer.display_name}</p>
                <p className="mt-1 font-mono text-xs text-muted-foreground">
                  {customer.customer_uid}
                </p>
              </TableCell>
              <TableCell>
                <div className="space-y-1.5">
                  <ManagerStatusBadge status={customer.manager.status} />
                  <p className="text-xs text-muted-foreground">
                    {customer.manager.manager_name || '—'}
                  </p>
                </div>
              </TableCell>
              <TableCell className="max-w-md">
                <p className="line-clamp-2 text-sm">{customer.state_summary || '—'}</p>
              </TableCell>
              <TableCell className="whitespace-nowrap text-sm text-muted-foreground">
                {formatTimestamp(customer.last_activity_at)}
              </TableCell>
              <TableCell>
                <div className="space-y-1.5">
                  <SourceStatusBadge status={customer.source_status} />
                  <p className="whitespace-nowrap text-xs text-muted-foreground">
                    截止 {formatTimestamp(customer.data_as_of)}
                  </p>
                </div>
              </TableCell>
              <TableCell>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`查看 ${customer.display_name}`}
                  onClick={() => onOpenCustomer(customer.customer_uid)}
                >
                  <ArrowRight className="h-4 w-4" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
