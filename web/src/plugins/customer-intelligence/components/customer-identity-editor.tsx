import { useEffect, useState } from 'react'
import { AlertTriangle } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import type { CustomerRosterStatus } from '../types'

export interface CustomerIdentityDraft {
  rosterStatus: CustomerRosterStatus
  managerName: string
  serviceStartedAt: string
  serviceEndsAt: string
}

interface CustomerIdentityEditorProps {
  open: boolean
  value: CustomerIdentityDraft
  onOpenChange: (open: boolean) => void
  onSave: (value: CustomerIdentityDraft) => void
  managerNames?: string[]
}

const todayInShanghai = () => new Intl.DateTimeFormat('en-CA', {
  timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit',
}).format(new Date())

export const CustomerIdentityEditor = ({
  open,
  value,
  onOpenChange,
  onSave,
  managerNames = [],
}: CustomerIdentityEditorProps) => {
  const [draft, setDraft] = useState(value)
  const [refundRulePending, setRefundRulePending] = useState(false)

  useEffect(() => {
    if (open) {
      setDraft(value)
      setRefundRulePending(false)
    }
  }, [open, value])

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[520px] sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle>修改客户身份信息</SheetTitle>
          <SheetDescription>客户状态、客户经理和服务周期都可在这里调整。</SheetDescription>
        </SheetHeader>

        <div className="space-y-5 px-4 py-6">
          <div className="space-y-2">
            <Label htmlFor="customer-roster-status">客户状态</Label>
            <Select
              value={draft.rosterStatus}
              onValueChange={(rosterStatus) => {
                const nextStatus = rosterStatus as CustomerRosterStatus
                setDraft((current) => ({
                  ...current,
                  rosterStatus: nextStatus,
                  serviceEndsAt: nextStatus === 'refunded' ? todayInShanghai() : current.serviceEndsAt,
                }))
                setRefundRulePending(nextStatus === 'refunded' && value.rosterStatus !== 'refunded')
              }}
            >
              <SelectTrigger id="customer-roster-status"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="active">正在服务期</SelectItem>
                <SelectItem value="expired">已过期</SelectItem>
                <SelectItem value="refunded">已退费</SelectItem>
                <SelectItem value="unassigned">待分配</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {refundRulePending ? (
            <Alert className="border-amber-300 bg-amber-50 text-amber-900">
              <AlertTriangle className="h-4 w-4" />
              <AlertDescription>服务结束日期将自动设为今天，并记录修改。</AlertDescription>
            </Alert>
          ) : null}

          <div className="space-y-2">
            <Label htmlFor="customer-manager-name">客户经理</Label>
            <Select
              value={draft.managerName || '__unassigned'}
              onValueChange={(managerName) => setDraft((current) => ({
                ...current,
                managerName: managerName === '__unassigned' ? '' : managerName,
                rosterStatus: managerName === '__unassigned' ? 'unassigned' : current.rosterStatus,
              }))}
            >
              <SelectTrigger id="customer-manager-name"><SelectValue placeholder="选择客户经理" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__unassigned">移入待分配客户池</SelectItem>
                {Array.from(new Set([draft.managerName, ...managerNames].filter(Boolean))).map((managerName) => (
                  <SelectItem key={managerName} value={managerName}>{managerName}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="service-started-at">服务开始日期</Label>
              <Input
                id="service-started-at"
                type="date"
                value={draft.serviceStartedAt}
                onChange={(event) => setDraft((current) => ({ ...current, serviceStartedAt: event.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="service-ends-at">服务结束日期</Label>
              <Input
                id="service-ends-at"
                type="date"
                value={draft.serviceEndsAt}
                onChange={(event) => setDraft((current) => ({ ...current, serviceEndsAt: event.target.value }))}
              />
            </div>
          </div>

          <p className="rounded-lg border bg-muted/40 p-3 text-xs leading-5 text-muted-foreground">
            保存后会记录修改时间、修改人和变更内容。选择“待分配客户池”即可移出当前客户经理名下。
          </p>
        </div>

        <SheetFooter className="px-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
          <Button
            onClick={() => {
              onSave(draft)
              onOpenChange(false)
            }}
          >
            保存修改
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
