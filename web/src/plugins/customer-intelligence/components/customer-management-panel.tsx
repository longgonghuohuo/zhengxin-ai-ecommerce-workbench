import { useEffect, useMemo, useState } from 'react'
import { History, Save, ShieldCheck, UserPlus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import {
  useCreateCustomerManager,
  useCustomerManagement,
  useUpdateCustomerManagement,
} from '../hooks'
import { CustomerErrorState } from './customer-error-state'
import { formatTimestamp } from './format'

const businessDate = (value?: string | null) => value?.slice(0, 10) || ''
const apiDate = (value: string) => (value ? `${value}T00:00:00Z` : null)

export const CustomerManagementPanel = ({ customerUid }: { customerUid: string }) => {
  const management = useCustomerManagement(customerUid)
  const update = useUpdateCustomerManagement(customerUid)
  const createManager = useCreateCustomerManager(customerUid)
  const [startedAt, setStartedAt] = useState('')
  const [endsAt, setEndsAt] = useState('')
  const [managerUid, setManagerUid] = useState('')
  const [newManagerName, setNewManagerName] = useState('')

  useEffect(() => {
    if (!management.data) return
    setStartedAt(businessDate(management.data.profile.service_started_at))
    setEndsAt(businessDate(management.data.profile.service_ends_at))
    setManagerUid(management.data.profile.manager_uid || '')
  }, [management.data])

  const selectedManager = useMemo(
    () => management.data?.managers.find((item) => item.manager_uid === managerUid),
    [management.data?.managers, managerUid]
  )

  if (management.isLoading) {
    return <Skeleton className="h-80 w-full" />
  }
  if (management.isError || !management.data) {
    return <CustomerErrorState error={management.error} onRetry={() => management.refetch()} />
  }

  const save = () =>
    update.mutate({
      customer_uid: customerUid,
      service_started_at: apiDate(startedAt),
      service_ends_at: apiDate(endsAt),
      manager_uid: selectedManager?.manager_uid || null,
      manager_name: selectedManager?.manager_name || null,
      expected_version: management.data.profile.version,
    })

  const addManager = () => {
    const managerName = newManagerName.trim()
    if (!managerName) return
    createManager.mutate(
      { customer_uid: customerUid, manager_name: managerName },
      {
        onSuccess: (manager) => {
          setManagerUid(manager.manager_uid)
          setNewManagerName('')
        },
      }
    )
  }

  return (
    <div className="space-y-4">
      <div className="grid gap-4 xl:grid-cols-[minmax(0,2fr)_minmax(300px,1fr)]">
        <Card>
          <CardHeader className="flex-row items-start justify-between gap-4">
            <div>
              <CardTitle className="text-base">客户服务设置</CardTitle>
              <p className="mt-1 text-sm text-muted-foreground">
                这里的人工确认优先于下一次自动清洗，不会被增量同步覆盖。
              </p>
            </div>
            <div className="flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs text-emerald-700">
              <ShieldCheck className="h-3.5 w-3.5" />
              正式保存
            </div>
          </CardHeader>
          <CardContent className="space-y-5">
            <div className="grid gap-4 md:grid-cols-2">
              <label className="space-y-2 text-sm">
                <span className="font-medium">服务开始时间</span>
                <Input type="date" value={startedAt} onChange={(event) => setStartedAt(event.target.value)} />
              </label>
              <label className="space-y-2 text-sm">
                <span className="font-medium">服务结束时间</span>
                <Input type="date" value={endsAt} onChange={(event) => setEndsAt(event.target.value)} />
              </label>
            </div>
            <label className="block space-y-2 text-sm">
              <span className="font-medium">对应客户经理</span>
              <select
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm outline-none focus:ring-2 focus:ring-ring"
                value={managerUid}
                onChange={(event) => setManagerUid(event.target.value)}
              >
                <option value="">暂不分配</option>
                {management.data.managers.map((manager) => (
                  <option key={manager.manager_uid} value={manager.manager_uid}>
                    {manager.manager_name}{manager.source === 'manual' ? '（人工新增）' : ''}
                  </option>
                ))}
              </select>
            </label>
            <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
              <p className="text-xs text-muted-foreground">
                上次修改：{management.data.profile.updated_by_name || '—'} ·{' '}
                {formatTimestamp(management.data.profile.updated_at)} · 版本 {management.data.profile.version}
              </p>
              <Button onClick={save} disabled={update.isPending}>
                <Save className="mr-2 h-4 w-4" />
                {update.isPending ? '保存中…' : '保存修改'}
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">新增客户经理</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <p className="text-sm leading-relaxed text-muted-foreground">
              只新增明确的人选；系统不会根据客户姓名、聊天内容或相似度猜客户经理。
            </p>
            <Input
              value={newManagerName}
              onChange={(event) => setNewManagerName(event.target.value)}
              placeholder="输入客户经理姓名"
              maxLength={128}
            />
            <Button
              className="w-full"
              variant="outline"
              onClick={addManager}
              disabled={!newManagerName.trim() || createManager.isPending}
            >
              <UserPlus className="mr-2 h-4 w-4" />
              {createManager.isPending ? '添加中…' : '加入客户经理名单'}
            </Button>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader className="flex-row items-center gap-2">
          <History className="h-4 w-4 text-muted-foreground" />
          <CardTitle className="text-base">修改记录</CardTitle>
        </CardHeader>
        <CardContent>
          {management.data.audit_logs.length ? (
            <div className="divide-y rounded-lg border">
              {management.data.audit_logs.map((record) => (
                <div key={record.audit_id} className="grid gap-2 p-4 md:grid-cols-[180px_minmax(0,1fr)_180px]">
                  <p className="text-sm font-medium">{record.changed_by_name || record.changed_by_user_id}</p>
                  <div>
                    <p className="text-sm">{record.change_summary}</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {record.changed_fields.join('、') || '客户经理名单'}
                    </p>
                  </div>
                  <p className="text-xs text-muted-foreground md:text-right">
                    {formatTimestamp(record.changed_at)}
                  </p>
                </div>
              ))}
            </div>
          ) : (
            <div className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
              暂无人工修改记录；当前值来自客户数据清洗流程。
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
