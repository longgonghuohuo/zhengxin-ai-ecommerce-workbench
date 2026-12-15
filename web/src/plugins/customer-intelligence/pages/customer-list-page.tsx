import { FormEvent, useMemo, useState } from 'react'
import { RotateCcw, Search } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  CustomerErrorState,
  CustomerTable,
  CustomerCreateSheet,
  DataBoundaryBanner,
  ServiceCustomerDashboard,
} from '../components'
import { previewWeeklyFollowUps, serviceCustomerPreviewRecords } from '../fixtures'
import { useCompanyWeeklyFollowUps, useCustomerList, useSourceHealth } from '../hooks'
import { projectServiceCustomerDashboard } from '../api'
import type { CustomerListQuery, ManagerStatus, SourceStatus } from '../types'

const initialQuery: CustomerListQuery = { page: 1, pageSize: 20 }

const currentMonday = (): string => {
  const value = new Date()
  const day = value.getDay() || 7
  value.setDate(value.getDate() - day + 1)
  const year = value.getFullYear()
  const month = String(value.getMonth() + 1).padStart(2, '0')
  const date = String(value.getDate()).padStart(2, '0')
  return `${year}-${month}-${date}`
}

export const CustomerListPage = () => {
  const navigate = useNavigate()
  const [query, setQuery] = useState<CustomerListQuery>(initialQuery)
  const [keyword, setKeyword] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const result = useCustomerList(query)
  const weekStart = useMemo(currentMonday, [])
  const weeklyResult = useCompanyWeeklyFollowUps(weekStart)
  const sourceHealth = useSourceHealth()
  const serviceDashboard = useMemo(
    () => projectServiceCustomerDashboard(result.data?.items ?? []),
    [result.data?.items]
  )
  const hasFilters = Boolean(
    query.keyword || query.managerStatus || query.managerName || query.sourceStatus
  )
  const totalPages = Math.max(1, Math.ceil((result.data?.total ?? 0) / query.pageSize))

  if (result.data?.data_mode === 'fixture') {
    return (
      <>
      <ServiceCustomerDashboard
        records={serviceCustomerPreviewRecords}
        weeklyFollowUps={previewWeeklyFollowUps}
        weekStart={weekStart}
        onOpenCustomer={(customerUid) =>
          navigate(`/customerIntelligence/detail?customerUid=${encodeURIComponent(customerUid)}`)
        }
        onCreateCustomer={() => setCreateOpen(true)}
      />
      <CustomerCreateSheet open={createOpen} onOpenChange={setCreateOpen} onCreated={(customerUid) => navigate(`/customerIntelligence/detail?customerUid=${encodeURIComponent(customerUid)}`)} />
      </>
    )
  }

  if (result.data?.data_mode === 'remote' && serviceDashboard.hasDashboardContract) {
    return (
      <>
      <ServiceCustomerDashboard
        records={serviceDashboard.records}
        weeklyFollowUps={weeklyResult.data ?? []}
        weekStart={weekStart}
        dataMode="remote"
        unclassifiedCount={serviceDashboard.unclassifiedCount}
        sourceStatus={result.data.source_status}
        dataAsOf={result.data.data_as_of}
        sourceHealth={sourceHealth.data?.items ?? []}
        onOpenCustomer={(customerUid) =>
          navigate(`/customerIntelligence/detail?customerUid=${encodeURIComponent(customerUid)}`)
        }
        onCreateCustomer={() => setCreateOpen(true)}
      />
      <CustomerCreateSheet open={createOpen} onOpenChange={setCreateOpen} onCreated={(customerUid) => navigate(`/customerIntelligence/detail?customerUid=${encodeURIComponent(customerUid)}`)} />
      </>
    )
  }

  const handleSearch = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setQuery((current) => ({
      ...current,
      page: 1,
      keyword: keyword.trim() || undefined,
    }))
  }

  const resetFilters = () => {
    setKeyword('')
    setQuery(initialQuery)
  }

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="客户情报台"
        description="按证据查看客户归属、近况、聊天与会议，不把待确认内容当成事实。"
      />

      {result.data ? (
        <DataBoundaryBanner
          dataMode={result.data.data_mode}
          sourceStatus={result.data.source_status}
          dataAsOf={result.data.data_as_of}
        />
      ) : null}

      <Card>
        <CardContent className="pt-6">
          <form
            onSubmit={handleSearch}
            className="grid gap-3 lg:grid-cols-[minmax(220px,1fr)_180px_180px_180px_auto]"
          >
            <Input
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
              placeholder="搜索客户名、别名或 customer_uid"
              aria-label="搜索客户"
            />
            <Select
              value={query.managerStatus ?? 'all'}
              onValueChange={(value) =>
                setQuery((current) => ({
                  ...current,
                  page: 1,
                  managerStatus: value === 'all' ? undefined : (value as ManagerStatus),
                }))
              }
            >
              <SelectTrigger aria-label="客户经理归属状态">
                <SelectValue placeholder="全部归属状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部归属状态</SelectItem>
                <SelectItem value="confirmed">已确认</SelectItem>
                <SelectItem value="no_owner">确认未分配</SelectItem>
                <SelectItem value="pending">待人工确认</SelectItem>
                <SelectItem value="historical">历史归属</SelectItem>
              </SelectContent>
            </Select>
            <Input
              value={query.managerName ?? ''}
              onChange={(event) =>
                setQuery((current) => ({
                  ...current,
                  page: 1,
                  managerName: event.target.value || undefined,
                }))
              }
              placeholder="客户经理（可空）"
              aria-label="客户经理"
            />
            <Select
              value={query.sourceStatus ?? 'all'}
              onValueChange={(value) =>
                setQuery((current) => ({
                  ...current,
                  page: 1,
                  sourceStatus: value === 'all' ? undefined : (value as SourceStatus),
                }))
              }
            >
              <SelectTrigger aria-label="来源健康状态">
                <SelectValue placeholder="全部数据状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部数据状态</SelectItem>
                <SelectItem value="healthy">健康</SelectItem>
                <SelectItem value="stale">数据过期</SelectItem>
                <SelectItem value="missing">来源缺失</SelectItem>
                <SelectItem value="error">来源异常</SelectItem>
              </SelectContent>
            </Select>
            <div className="flex gap-2">
              <Button type="submit">
                <Search className="mr-2 h-4 w-4" />
                搜索
              </Button>
              {hasFilters ? (
                <Button type="button" variant="outline" onClick={resetFilters}>
                  <RotateCcw className="mr-2 h-4 w-4" />
                  清空
                </Button>
              ) : null}
            </div>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="pt-6">
          {result.isLoading ? (
            <div className="space-y-3">
              {Array.from({ length: 6 }, (_, index) => (
                <Skeleton key={index} className="h-16 w-full" />
              ))}
            </div>
          ) : result.isError ? (
            <CustomerErrorState error={result.error} onRetry={() => result.refetch()} />
          ) : (
            <>
              <CustomerTable
                items={result.data?.items ?? []}
                onOpenCustomer={(customerUid) =>
                  navigate(
                    `/customerIntelligence/detail?customerUid=${encodeURIComponent(customerUid)}`
                  )
                }
              />
              <div className="mt-4 flex items-center justify-between border-t pt-4">
                <p className="text-sm text-muted-foreground">
                  共 {result.data?.total ?? 0} 位客户 · 第 {query.page}/{totalPages} 页
                </p>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={query.page <= 1}
                    onClick={() => setQuery((current) => ({ ...current, page: current.page - 1 }))}
                  >
                    上一页
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={query.page >= totalPages}
                    onClick={() => setQuery((current) => ({ ...current, page: current.page + 1 }))}
                  >
                    下一页
                  </Button>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

export default CustomerListPage
