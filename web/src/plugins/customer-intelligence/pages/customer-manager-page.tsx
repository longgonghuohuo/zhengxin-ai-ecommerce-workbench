import { useMemo, useState } from 'react'
import { Plus, UserRoundCog } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from '@/components/ui/select'
import {
  useAssignCustomerManager,
  useCreateManagerDirectory,
  useCustomerManagement,
  useCustomerManagers,
  useDeactivateCustomerManager,
  useManagerPortfolio,
} from '../hooks'

export const CustomerManagerPage = () => {
  const managers = useCustomerManagers(true)
  const create = useCreateManagerDirectory()
  const deactivate = useDeactivateCustomerManager()
  const assign = useAssignCustomerManager()
  const [newName, setNewName] = useState('')
  const [managerUid, setManagerUid] = useState('')
  const portfolio = useManagerPortfolio(managerUid || undefined)
  const [customerUid, setCustomerUid] = useState('')
  const management = useCustomerManagement(customerUid || undefined)
  const [targetUid, setTargetUid] = useState('')
  const activeManagers = useMemo(() => managers.data?.filter((item) => item.active) ?? [], [managers.data])

  return <div className="w-full space-y-4">
    <PageHeader title="客户经理管理" description="新增或停用客户经理，并把客户安全转移给唯一的新负责人；所有调整保留历史。" />
    <Card><CardHeader><CardTitle className="text-base">新增客户经理</CardTitle></CardHeader><CardContent className="flex gap-2">
      <Input value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="输入客户经理姓名" />
      <Button disabled={!newName.trim() || create.isPending} onClick={() => create.mutate(newName.trim(), { onSuccess: () => setNewName('') })}><Plus className="mr-2 h-4 w-4" />新增</Button>
    </CardContent></Card>
    <div className="grid gap-4 lg:grid-cols-[360px_1fr]">
      <Card><CardHeader><CardTitle className="text-base">客户经理名单</CardTitle></CardHeader><CardContent className="space-y-2">
        {managers.data?.map((manager) => <button type="button" key={manager.manager_uid} onClick={() => { setManagerUid(manager.manager_uid); setCustomerUid('') }} className={`w-full rounded-lg border p-3 text-left ${managerUid === manager.manager_uid ? 'border-primary bg-primary/5' : ''}`}>
          <div className="flex items-center justify-between"><p className="font-medium">{manager.manager_name}</p><span className="text-xs text-muted-foreground">{manager.active ? '在职' : '已停用'}</span></div>
          <p className="mt-1 text-xs text-muted-foreground">当前负责 {manager.current_customer_count ?? 0} 位客户</p>
        </button>)}
      </CardContent></Card>
      <Card><CardHeader><CardTitle className="flex items-center gap-2 text-base"><UserRoundCog className="h-4 w-4" />客户分配</CardTitle></CardHeader><CardContent className="space-y-4">
        {!managerUid ? <p className="text-sm text-muted-foreground">先在左侧选择一位客户经理。</p> : <>
          <div className="flex items-center justify-between"><p className="text-sm">{portfolio.data?.manager.manager_name} 当前负责的客户</p><Button variant="outline" size="sm" disabled={(portfolio.data?.items.length ?? 0) > 0 || deactivate.isPending} onClick={() => deactivate.mutate(managerUid)}>停用该经理</Button></div>
          <div className="grid gap-2 sm:grid-cols-2">
            {portfolio.data?.items.map((customer) => <button type="button" key={customer.customer_uid} onClick={() => { setCustomerUid(customer.customer_uid); setTargetUid('') }} className={`rounded-lg border p-3 text-left ${customerUid === customer.customer_uid ? 'border-primary bg-primary/5' : ''}`}><p className="font-medium">{customer.display_name}</p><p className="text-xs text-muted-foreground">{customer.customer_uid}</p></button>)}
          </div>
          {customerUid && management.data ? <div className="rounded-lg border bg-muted/20 p-4 space-y-3">
            <p className="font-medium">将 {customerUid} 转交给：</p>
            <Select value={targetUid} onValueChange={setTargetUid}><SelectTrigger><SelectValue placeholder="搜索并选择目标客户经理" /></SelectTrigger><SelectContent>{activeManagers.filter((item) => item.manager_uid !== managerUid).map((item) => <SelectItem key={item.manager_uid} value={item.manager_uid}>{item.manager_name}</SelectItem>)}</SelectContent></Select>
            <Button disabled={!targetUid || assign.isPending} onClick={() => assign.mutate({ customer_uid: customerUid, manager_uid: targetUid, expected_version: management.data!.profile.version }, { onSuccess: () => { setCustomerUid(''); void portfolio.refetch() } })}>确认转移负责人</Button>
          </div> : null}
        </>}
      </CardContent></Card>
    </div>
  </div>
}

export default CustomerManagerPage
