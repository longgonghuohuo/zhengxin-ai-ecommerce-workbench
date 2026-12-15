import { FormEvent, useEffect, useState } from 'react'
import { UserPlus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { useCreateCustomer, useCustomerManagers } from '../hooks'
import type { CustomerRosterStatus } from '../types'

interface CustomerCreateSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated?: (customerUid: string) => void
}

const toStart = (date: string) => date ? `${date}T00:00:00+08:00` : null
const toEnd = (date: string) => date ? `${date}T23:59:59+08:00` : null

export const CustomerCreateSheet = ({ open, onOpenChange, onCreated }: CustomerCreateSheetProps) => {
  const create = useCreateCustomer()
  const managers = useCustomerManagers(false)
  const [displayName, setDisplayName] = useState('')
  const [status, setStatus] = useState<CustomerRosterStatus>('active')
  const [managerUid, setManagerUid] = useState('none')
  const [startedAt, setStartedAt] = useState('')
  const [endsAt, setEndsAt] = useState('')

  useEffect(() => {
    if (!open) return
    setDisplayName('')
    setStatus('active')
    setManagerUid('none')
    setStartedAt('')
    setEndsAt('')
  }, [open])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!displayName.trim()) return
    create.mutate({
      display_name: displayName.trim(),
      roster_status: status,
      service_started_at: toStart(startedAt),
      service_ends_at: toEnd(endsAt),
      manager_uid: managerUid === 'none' ? null : managerUid,
    }, {
      onSuccess: (customer) => {
        onOpenChange(false)
        onCreated?.(customer.customer_uid)
      },
    })
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[520px] sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle className="flex items-center gap-2"><UserPlus className="h-5 w-5" />新增客户</SheetTitle>
          <SheetDescription>客户名称由你明确填写，系统生成唯一编号，并留下创建人与修改记录。</SheetDescription>
        </SheetHeader>
        <form onSubmit={submit} className="space-y-5 px-4 py-6">
          <div className="space-y-2">
            <Label htmlFor="new-customer-name">客户名称</Label>
            <Input id="new-customer-name" value={displayName} onChange={(event) => setDisplayName(event.target.value)} placeholder="请输入客户名称" autoFocus />
          </div>
          <div className="space-y-2">
            <Label>客户状态</Label>
            <Select value={status} onValueChange={(value) => setStatus(value as CustomerRosterStatus)}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="active">正在服务期</SelectItem>
                <SelectItem value="unassigned">待分配</SelectItem>
                <SelectItem value="expired">已过期</SelectItem>
                <SelectItem value="refunded">已退费</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label>客户经理</Label>
            <Select value={managerUid} onValueChange={setManagerUid}>
              <SelectTrigger><SelectValue placeholder="暂不分配" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="none">暂不分配</SelectItem>
                {(managers.data ?? []).filter((manager) => manager.active).map((manager) => (
                  <SelectItem key={manager.manager_uid} value={manager.manager_uid}>{manager.manager_name}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-2"><Label htmlFor="new-customer-start">服务开始</Label><Input id="new-customer-start" type="date" value={startedAt} onChange={(event) => setStartedAt(event.target.value)} /></div>
            <div className="space-y-2"><Label htmlFor="new-customer-end">服务结束</Label><Input id="new-customer-end" type="date" value={endsAt} onChange={(event) => setEndsAt(event.target.value)} /></div>
          </div>
          <p className="rounded-lg bg-muted px-3 py-2 text-xs text-muted-foreground">未分配客户经理时，客户会保留为“待分配负责人”，不会自动猜测归属。</p>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={!displayName.trim() || create.isPending}>{create.isPending ? '正在保存…' : '保存客户'}</Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
