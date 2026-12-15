import { useMemo, useState } from 'react'
import { RefreshCw, Trash2, Search, AlertTriangle } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { CustomPagination } from '@/components/ui/custom-pagination'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import {
  QueueOverviewCards,
  ServerStatusPanel,
  TaskTable,
  TaskDetailSheet,
  TASK_STATE_LABELS,
  TASK_STATES,
  QUEUE_NAMES,
  batchActionsForState,
} from '../components'
import {
  useQueues,
  useTasks,
  useTaskActions,
  useServers,
  usePauseQueue,
  useUnpauseQueue,
} from '../hooks'
import type { QueueName, TaskState, TaskItem, TaskDetailParams, BatchAction } from '../types'

export const TaskMonitorPage = () => {
  const { confirm, ConfirmDialog } = useConfirmDialog()

  // --- 队列总览 ---
  const { data: queues = [], isLoading: queuesLoading, refetch: refetchQueues } = useQueues()

  // --- Worker 服务进程 ---
  const { data: servers = [], isLoading: serversLoading, refetch: refetchServers } = useServers()

  // --- 队列暂停/恢复 ---
  const pauseMutation = usePauseQueue()
  const unpauseMutation = useUnpauseQueue()
  const busyQueue = pauseMutation.isPending
    ? pauseMutation.variables?.queue
    : unpauseMutation.isPending
      ? unpauseMutation.variables?.queue
      : undefined

  // 当前 Tab（用于 archived 提示跳转）
  const [activeTab, setActiveTab] = useState('overview')

  // 全局待处理的失败/死信数量（archived 即 asynq 死信队列）
  const archivedTotal = useMemo(
    () => queues.reduce((sum, q) => sum + (q.archived || 0), 0),
    [queues]
  )

  // 队列下拉用「真实存在的队列」（来自总览），而非写死 —— 否则会漏掉插件自建的业务队列
  const queueOptions = useMemo(() => {
    const names = queues.map((q) => q.queue)
    return names.length > 0 ? names : [...QUEUE_NAMES]
  }, [queues])

  // --- 任务列表过滤/分页 ---
  const [queue, setQueue] = useState<QueueName>('default')
  const [state, setState] = useState<TaskState>('active')
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [keyword, setKeyword] = useState('')

  const listParams = useMemo(
    () => ({ queue, state, page, pageSize }),
    [queue, state, page, pageSize]
  )
  const { data: taskData, isLoading: tasksLoading, refetch: refetchTasks } = useTasks(listParams)

  const tasks = useMemo(() => taskData?.list ?? [], [taskData])
  const total = taskData?.total ?? 0

  // 客户端按 task id / type 过滤「当前页」结果（不影响后端分页 total）
  const filteredTasks = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    if (!kw) return tasks
    return tasks.filter((t) =>
      `${t.id} ${t.type} ${t.typeName}`.toLowerCase().includes(kw)
    )
  }, [tasks, keyword])

  // --- 详情 Sheet ---
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailTarget, setDetailTarget] = useState<TaskDetailParams | null>(null)

  // --- 操作 ---
  const { runMutation, deleteMutation, archiveMutation, cancelMutation, batchMutation } =
    useTaskActions()

  const handleView = (task: TaskItem) => {
    setDetailTarget({ queue: task.queue, taskId: task.id })
    setDetailOpen(true)
  }

  const handleRun = (task: TaskItem) =>
    runMutation.mutate({ queue: task.queue, taskId: task.id })

  const handleArchive = (task: TaskItem) =>
    archiveMutation.mutate({ queue: task.queue, taskId: task.id })

  const handleDelete = async (task: TaskItem) => {
    const ok = await confirm({
      title: '确认删除任务',
      description: `任务 ${task.id} 删除后不可恢复，确定继续？`,
      variant: 'destructive',
    })
    if (ok) deleteMutation.mutate({ queue: task.queue, taskId: task.id })
  }

  const handleCancel = async (task: TaskItem) => {
    const ok = await confirm({
      title: '确认取消运行',
      description: `将向运行中的任务 ${task.id} 发送取消信号，确定继续？`,
      variant: 'destructive',
    })
    if (ok) cancelMutation.mutate({ taskId: task.id })
  }

  const handleBatch = async (action: BatchAction, actionLabel: string) => {
    const ok = await confirm({
      title: `确认批量操作`,
      description: `将对队列 ${queue} 下「${TASK_STATE_LABELS[state]}」状态的任务执行「${actionLabel}」，确定继续？`,
      variant: action === 'delete-all' ? 'destructive' : 'default',
    })
    if (ok) batchMutation.mutate({ queue, state, action })
  }

  const handlePause = async (q: string) => {
    const ok = await confirm({
      title: '确认暂停队列',
      description: `暂停队列「${q}」后，worker 将停止从该队列取任务（已入队任务保留）。确定继续？`,
      variant: 'destructive',
    })
    if (ok) pauseMutation.mutate({ queue: q })
  }

  const handleResume = (q: string) => unpauseMutation.mutate({ queue: q })

  // 跳转到 archived（死信）筛选
  const handleViewArchived = () => {
    setState('archived')
    setPage(1)
    setActiveTab('tasks')
  }

  const batchActions = batchActionsForState(state)

  return (
    <div className="space-y-4">
      <PageHeader title="任务监控" description="基于 asynq Inspector 的队列与任务实时监控">
        <Button
          variant="outline"
          onClick={() => {
            refetchQueues()
            refetchTasks()
            refetchServers()
          }}
        >
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新
        </Button>
      </PageHeader>

      {/* 失败/死信全局提示 */}
      {archivedTotal > 0 && (
        <button
          type="button"
          onClick={handleViewArchived}
          className="flex w-full items-center gap-3 rounded-md border border-red-300 bg-red-50/70 px-4 py-3 text-left text-sm transition-colors hover:bg-red-100/70 dark:bg-red-950/20 dark:hover:bg-red-950/40"
        >
          <AlertTriangle className="h-5 w-5 shrink-0 text-red-600" />
          <span className="font-medium text-red-700 dark:text-red-400">
            {archivedTotal} 个失败死信待处理
          </span>
          <span className="text-muted-foreground">点击查看已归档任务</span>
        </button>
      )}

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="overview">队列总览</TabsTrigger>
          <TabsTrigger value="tasks">任务列表</TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="mt-4 space-y-4">
          <ServerStatusPanel data={servers} loading={serversLoading} />
          <QueueOverviewCards
            data={queues}
            loading={queuesLoading}
            onPause={handlePause}
            onResume={handleResume}
            busyQueue={busyQueue}
          />
        </TabsContent>

        <TabsContent value="tasks" className="mt-4">
          <Card>
            <CardContent className="space-y-4 pt-6">
              {/* 过滤区 */}
              <div className="flex flex-wrap items-center gap-3">
                <div className="flex items-center gap-2">
                  <span className="text-sm text-muted-foreground">队列</span>
                  <Select
                    value={queue}
                    onValueChange={(v) => {
                      setQueue(v as QueueName)
                      setPage(1)
                    }}
                  >
                    <SelectTrigger className="w-[140px]">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {queueOptions.map((q) => (
                        <SelectItem key={q} value={q}>
                          {q}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className="flex items-center gap-2">
                  <span className="text-sm text-muted-foreground">状态</span>
                  <Select
                    value={state}
                    onValueChange={(v) => {
                      setState(v as TaskState)
                      setPage(1)
                    }}
                  >
                    <SelectTrigger className="w-[140px]">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {TASK_STATES.map((s) => (
                        <SelectItem key={s} value={s}>
                          {TASK_STATE_LABELS[s]}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className="relative w-full max-w-xs">
                  <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                  <Input
                    className="pl-8"
                    placeholder="按任务 ID / 类型过滤当前页"
                    value={keyword}
                    onChange={(e) => setKeyword(e.target.value)}
                  />
                </div>

                <span className="text-sm text-muted-foreground">
                  {keyword.trim()
                    ? `当前页匹配 ${filteredTasks.length} / 共 ${total} 个`
                    : `共 ${total} 个`}
                </span>

                <div className="ml-auto">
                  {batchActions.length > 0 && (
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="outline" disabled={total === 0}>
                          <Trash2 className="mr-2 h-4 w-4" />
                          批量操作
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        {batchActions.map((a) => (
                          <DropdownMenuItem
                            key={a.value}
                            onClick={() => handleBatch(a.value, a.label)}
                            className={
                              a.value === 'delete-all'
                                ? 'text-destructive focus:text-destructive'
                                : undefined
                            }
                          >
                            {a.label}
                          </DropdownMenuItem>
                        ))}
                      </DropdownMenuContent>
                    </DropdownMenu>
                  )}
                </div>
              </div>

              <TaskTable
                data={filteredTasks}
                loading={tasksLoading}
                state={state}
                onView={handleView}
                onRun={handleRun}
                onDelete={handleDelete}
                onArchive={handleArchive}
                onCancel={handleCancel}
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
        </TabsContent>
      </Tabs>

      <TaskDetailSheet open={detailOpen} onOpenChange={setDetailOpen} target={detailTarget} />
      <ConfirmDialog />
    </div>
  )
}

export default TaskMonitorPage
