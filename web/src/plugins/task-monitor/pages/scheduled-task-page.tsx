import { useMemo, useState } from 'react'
import { Plus, Search } from 'lucide-react'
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
import { CustomPagination } from '@/components/ui/custom-pagination'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { SchedulerEntriesTable, ScheduledTaskFormSheet } from '../components'
import type { UnifiedScheduleRow } from '../components'
import {
  useScheduledTasks,
  useSchedulerEntries,
  useTaskTypes,
  useCreateScheduledTask,
  useUpdateScheduledTask,
  useDeleteScheduledTask,
  useToggleScheduledTask,
  useEnqueueNow,
  useClearTaskError,
} from '../hooks'
import type { ScheduledTask, CreateScheduledTaskRequest } from '../types'

type SourceFilter = 'all' | 'managed' | 'code'

export const ScheduledTaskPage = () => {
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const { data: entries = [], isLoading: entriesLoading } = useSchedulerEntries()
  const { data: tasks = [], isLoading: tasksLoading } = useScheduledTasks()
  const { data: taskTypes = [] } = useTaskTypes()

  const createMutation = useCreateScheduledTask()
  const updateMutation = useUpdateScheduledTask()
  const deleteMutation = useDeleteScheduledTask()
  const toggleMutation = useToggleScheduledTask()
  const enqueueMutation = useEnqueueNow()
  const clearErrorMutation = useClearTaskError()

  const [sheetOpen, setSheetOpen] = useState(false)
  const [editing, setEditing] = useState<ScheduledTask | undefined>()

  // 筛选 + 分页
  const [source, setSource] = useState<SourceFilter>('all')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)

  // task type -> 元数据，用于给「已停用(不在调度器里)」的页面任务补中文名/插件
  const typeMeta = useMemo(() => {
    const m = new Map<string, { name: string; plugin: string }>()
    taskTypes.forEach((t) => m.set(t.type, { name: t.name, plugin: t.plugin }))
    return m
  }, [taskTypes])

  // 合并：调度器实时条目 + 页面创建但已停用(不在调度器)的任务
  const rows = useMemo<UnifiedScheduleRow[]>(() => {
    const dbByEntry = new Map<string, ScheduledTask>()
    tasks.forEach((t) => {
      if (t.entryId) dbByEntry.set(t.entryId, t)
    })
    const liveEntryIds = new Set(entries.map((e) => e.entryId))

    const liveRows: UnifiedScheduleRow[] = entries.map((e) => {
      const dbTask = e.managed ? dbByEntry.get(e.entryId) : undefined
      return {
        key: e.entryId,
        type: e.type,
        typeName: e.typeName || e.type,
        plugin: e.plugin || '-',
        cron: e.spec,
        payload: e.payload,
        nextAt: e.nextAt,
        prevAt: e.prevAt,
        source: e.managed ? 'managed' : 'code',
        enabled: true,
        lastError: e.lastError,
        lastErrorAt: e.lastErrorAt,
        failCount: e.failCount,
        dbTask,
      }
    })

    // 页面创建但未在调度器里运行的（已停用 / entry 尚未注册）
    const offlineRows: UnifiedScheduleRow[] = tasks
      .filter((t) => !t.entryId || !liveEntryIds.has(t.entryId))
      .map((t) => {
        const meta = typeMeta.get(t.taskType)
        return {
          key: `db-${t.ID}`,
          type: t.taskType,
          typeName: meta?.name || t.taskType,
          plugin: meta?.plugin || '-',
          cron: t.cron,
          payload: t.payload,
          nextAt: 0,
          prevAt: 0,
          source: 'managed',
          enabled: t.enabled,
          lastError: '',
          lastErrorAt: 0,
          failCount: 0,
          dbTask: t,
        }
      })

    return [...liveRows, ...offlineRows]
  }, [entries, tasks, typeMeta])

  const filtered = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return rows.filter((r) => {
      if (source !== 'all' && r.source !== source) return false
      if (kw && !`${r.type} ${r.typeName} ${r.plugin} ${r.cron}`.toLowerCase().includes(kw)) {
        return false
      }
      return true
    })
  }, [rows, source, keyword])

  const total = filtered.length
  const paged = useMemo(
    () => filtered.slice((page - 1) * pageSize, page * pageSize),
    [filtered, page, pageSize]
  )

  const handleCreate = () => {
    setEditing(undefined)
    setSheetOpen(true)
  }

  const handleEdit = (task: ScheduledTask) => {
    setEditing(task)
    setSheetOpen(true)
  }

  const handleSubmit = async (values: CreateScheduledTaskRequest) => {
    if (editing) {
      await updateMutation.mutateAsync({ ...values, id: editing.ID })
    } else {
      await createMutation.mutateAsync(values)
    }
  }

  const handleDelete = async (task: ScheduledTask) => {
    const ok = await confirm({
      title: '确认删除定时任务',
      description: `删除「${task.name}」后将从调度器注销，不可恢复，确定继续？`,
      variant: 'destructive',
    })
    if (ok) deleteMutation.mutate({ id: task.ID })
  }

  const handleToggle = (task: ScheduledTask, enabled: boolean) => {
    toggleMutation.mutate({ id: task.ID, enabled })
  }

  const handleEnqueueNow = (row: UnifiedScheduleRow) => {
    enqueueMutation.mutate({
      type: row.type,
      payload: row.payload,
      queue: row.dbTask?.queue || 'default',
    })
  }

  const handleClearError = (row: UnifiedScheduleRow) => {
    clearErrorMutation.mutate(row.type)
  }

  return (
    <div className="space-y-4">
      <PageHeader
        title="定时任务"
        description="调度器里实际在跑的全部定时任务：来源「插件代码」为各插件内置（只读），「页面创建」可在此编辑/启停/删除"
      >
        <Button onClick={handleCreate}>
          <Plus className="mr-2 h-4 w-4" />
          新建定时任务
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="space-y-4 pt-6">
          {/* 工具栏：搜索 + 来源筛选 */}
          <div className="flex flex-wrap items-center gap-3">
            <div className="relative w-full max-w-xs">
              <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
              <Input
                className="pl-8"
                placeholder="搜索任务类型 / 插件 / cron"
                value={keyword}
                onChange={(e) => {
                  setKeyword(e.target.value)
                  setPage(1)
                }}
              />
            </div>
            <Select
              value={source}
              onValueChange={(v) => {
                setSource(v as SourceFilter)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[160px]">
                <SelectValue placeholder="来源" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部来源</SelectItem>
                <SelectItem value="code">插件代码</SelectItem>
                <SelectItem value="managed">页面创建</SelectItem>
              </SelectContent>
            </Select>
            <span className="text-sm text-muted-foreground">共 {total} 个</span>
          </div>

          <SchedulerEntriesTable
            data={paged}
            loading={entriesLoading || tasksLoading}
            togglingId={toggleMutation.isPending ? toggleMutation.variables?.id : null}
            enqueuingKey={
              enqueueMutation.isPending
                ? paged.find((r) => r.type === enqueueMutation.variables?.type)?.key
                : null
            }
            onEdit={handleEdit}
            onDelete={handleDelete}
            onToggle={handleToggle}
            onEnqueueNow={handleEnqueueNow}
            onClearError={handleClearError}
          />

          <CustomPagination
            current={page}
            pageSize={pageSize}
            total={total}
            onChange={(p, ps) => {
              setPage(p)
              setPageSize(ps)
            }}
          />
        </CardContent>
      </Card>

      <ScheduledTaskFormSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        initialData={editing}
        taskTypes={taskTypes}
        submitting={createMutation.isPending || updateMutation.isPending}
        onSubmit={handleSubmit}
      />
      <ConfirmDialog />
    </div>
  )
}

export default ScheduledTaskPage
