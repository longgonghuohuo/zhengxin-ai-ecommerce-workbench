import { useDeferredValue, useState } from 'react'
import { ClipboardCopy, Download, FileSpreadsheet, Pencil, Plus, Trash2 } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { CustomPagination } from '@/components/ui/custom-pagination'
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
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { ClientPlanFormSheet } from '../components'
import { useClientPlans, useDeleteClientPlan, useUpdateClientPlan } from '../hooks'
import { downloadTextFile, exportClientPlanCSV, exportClientPlanMarkdown } from '../lib'
import type { ClientPlan, ClientPlanInput, ClientPlanSearch } from '../types'

const safeName = (name: string) => name.replace(/[\\/:*?"<>|]/g, '-').trim() || '客户方案'

export function ClientPlanPage() {
  const navigate = useNavigate()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [search, setSearch] = useState<ClientPlanSearch>({ page: 1, pageSize: 12, keyword: '' })
  const deferredKeyword = useDeferredValue(search.keyword ?? '')
  const query = useClientPlans({ ...search, keyword: deferredKeyword })
  const updateMutation = useUpdateClientPlan()
  const deleteMutation = useDeleteClientPlan()
  const [editingPlan, setEditingPlan] = useState<ClientPlan | null>(null)
  const list = query.data?.list ?? []
  const total = query.data?.total ?? 0

  const copyMarkdown = async (plan: ClientPlan) => {
    try {
      await navigator.clipboard.writeText(exportClientPlanMarkdown(plan))
      toast.success('客户方案 Markdown 已复制')
    } catch (error) {
      console.warn('[capability-library] 复制客户方案失败:', error)
      toast.error('复制失败')
    }
  }

  const downloadPlan = (plan: ClientPlan, format: 'md' | 'csv') => {
    try {
      const filename = safeName(plan.customerName)
      if (format === 'md')
        downloadTextFile(
          `${filename}.md`,
          exportClientPlanMarkdown(plan),
          'text/markdown;charset=utf-8'
        )
      else downloadTextFile(`${filename}.csv`, exportClientPlanCSV(plan), 'text/csv;charset=utf-8')
      toast.success(format === 'md' ? 'Markdown 已下载' : 'CSV 已下载')
    } catch (error) {
      console.warn('[capability-library] 下载客户方案失败:', error)
      toast.error('下载失败')
    }
  }

  const deletePlan = async (plan: ClientPlan) => {
    const approved = await confirm({
      title: '确认删除客户方案',
      description: `删除「${plan.customerName}」及其客户适配稿后不可恢复。`,
      variant: 'destructive',
    })
    if (approved) deleteMutation.mutate(plan.ID)
  }

  const savePlan = (data: ClientPlanInput) => {
    if (!editingPlan) return
    updateMutation.mutate(
      { ...data, id: editingPlan.ID },
      { onSuccess: () => setEditingPlan(null) }
    )
  }

  return (
    <div className="w-full space-y-5">
      <PageHeader
        title="客户方案"
        description="保存诊断结论、能力处方和客户适配稿，交给陪跑同学直接执行。"
      >
        <Button onClick={() => navigate('/capabilityLibrary/library')}>
          <Plus className="mr-1 size-4" />
          返回能力库开方
        </Button>
      </PageHeader>
      <div className="grid gap-2 rounded-lg border bg-card p-3 sm:grid-cols-[1fr_180px]">
        <Input
          value={search.keyword ?? ''}
          onChange={(e) =>
            setSearch((current) => ({ ...current, keyword: e.target.value, page: 1 }))
          }
          placeholder="搜索客户、背景或诊断"
        />
        <Select
          value={search.status ?? 'all'}
          onValueChange={(value) =>
            setSearch((current) => ({
              ...current,
              status: value === 'all' ? undefined : (value as 'draft' | 'ready'),
              page: 1,
            }))
          }
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部状态</SelectItem>
            <SelectItem value="draft">草稿</SelectItem>
            <SelectItem value="ready">可交付</SelectItem>
          </SelectContent>
        </Select>
      </div>
      {query.isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="h-64 rounded-lg" />
          ))}
        </div>
      ) : query.isError ? (
        <div className="rounded-lg border py-16 text-center">
          <p className="font-medium">客户方案加载失败</p>
          <Button variant="outline" size="sm" className="mt-4" onClick={() => void query.refetch()}>
            重试
          </Button>
        </div>
      ) : total === 0 ? (
        <div className="rounded-lg border border-dashed py-20 text-center">
          <p className="font-medium">还没有客户方案</p>
          <p className="mt-1 text-sm text-muted-foreground">
            先从能力库选择 Agent/Skill，再生成第一份方案。
          </p>
          <Button className="mt-4" onClick={() => navigate('/capabilityLibrary/library')}>
            去能力库开方
          </Button>
        </div>
      ) : (
        <>
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {list.map((plan) => (
              <Card key={plan.ID}>
                <CardContent className="flex h-full flex-col gap-4 p-4">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <h3 className="font-medium">{plan.customerName}</h3>
                      <p className="mt-1 text-sm text-muted-foreground">
                        {plan.customerContext || '尚未填写客户情况'}
                      </p>
                    </div>
                    <Badge variant={plan.status === 'ready' ? 'default' : 'secondary'}>
                      {plan.status === 'ready' ? '可交付' : '草稿'}
                    </Badge>
                  </div>
                  <p className="line-clamp-3 text-sm leading-relaxed">
                    {plan.diagnosis || '尚未填写专家诊断'}
                  </p>
                  {(plan.matchContext.primaryScene || plan.matchContext.products.length > 0) && (
                    <div className="rounded-lg border bg-muted/30 p-2.5 text-xs">
                      <p>
                        <span className="text-muted-foreground">S 级首战：</span>
                        {plan.matchContext.primaryScene || '待确认'}
                      </p>
                      {plan.matchContext.products.length > 0 && (
                        <p className="mt-1">
                          <span className="text-muted-foreground">产品对象：</span>
                          {plan.matchContext.products.join('、')}
                        </p>
                      )}
                    </div>
                  )}
                  <div className="flex flex-wrap gap-1">
                    {plan.items.slice(0, 5).map((item) => (
                      <Badge key={item.ID} variant="outline" className="font-normal">
                        {item.assetName}
                      </Badge>
                    ))}
                    {plan.items.length > 5 && (
                      <Badge variant="outline">+{plan.items.length - 5}</Badge>
                    )}
                  </div>
                  <div className="mt-auto flex flex-wrap gap-1 border-t pt-3">
                    <Button size="sm" variant="ghost" onClick={() => setEditingPlan(plan)}>
                      <Pencil className="mr-1 size-4" />
                      编辑
                    </Button>
                    <Button size="sm" variant="ghost" onClick={() => void copyMarkdown(plan)}>
                      <ClipboardCopy className="mr-1 size-4" />
                      复制
                    </Button>
                    <Button size="sm" variant="ghost" onClick={() => downloadPlan(plan, 'md')}>
                      <Download className="mr-1 size-4" />
                      MD
                    </Button>
                    <Button size="sm" variant="ghost" onClick={() => downloadPlan(plan, 'csv')}>
                      <FileSpreadsheet className="mr-1 size-4" />
                      CSV
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      className="ml-auto text-destructive hover:text-destructive"
                      onClick={() => void deletePlan(plan)}
                    >
                      <Trash2 className="size-4" />
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
          <CustomPagination
            current={search.page}
            pageSize={search.pageSize}
            total={total}
            pageSizeOptions={[12, 24, 48]}
            onChange={(page, pageSize) => setSearch((current) => ({ ...current, page, pageSize }))}
          />
        </>
      )}
      <ClientPlanFormSheet
        open={Boolean(editingPlan)}
        onOpenChange={(open) => !open && setEditingPlan(null)}
        plan={editingPlan}
        isSaving={updateMutation.isPending}
        onSave={savePlan}
      />
      <ConfirmDialog />
    </div>
  )
}

export default ClientPlanPage
