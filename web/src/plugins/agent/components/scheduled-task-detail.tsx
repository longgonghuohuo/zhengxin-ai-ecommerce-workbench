import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  AlertTriangle,
  ChevronRight,
  Clock,
  ExternalLink,
  FileText,
  Folder,
  Loader2,
  MessageSquareText,
  Pencil,
  Play,
  SkipForward,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  deleteScheduledTask,
  getScheduledTaskDetail,
  getScheduledTaskWorkFileURL,
  listScheduledTaskWorkFiles,
  runScheduledTaskNow,
  saveScheduledTask,
} from '../api/scheduled-task'
import type { ScheduledTask, ScheduledTaskRun } from '../types/scheduled-task'

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function repeatText(t: ScheduledTask): string {
  const hm = `${String(t.hour).padStart(2, '0')}:${String(t.minute).padStart(2, '0')}`
  return t.scheduleType === 'weekly'
    ? `每${WEEKDAYS[t.weekday] ?? '周一'} ${hm}`
    : `每天 ${hm}`
}

/** 运行时间的人性化展示：今天/昨天 at HH:mm，更早显示 M月D日 */
function runTimeText(iso: string): string {
  const d = new Date(iso)
  const now = new Date()
  const hm = d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
  const dayStart = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const diffDays = Math.round((dayStart(now) - dayStart(d)) / 86400_000)
  if (diffDays === 0) return `今天 ${hm}`
  if (diffDays === 1) return `昨天 ${hm}`
  return `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`
}


function fileSizeText(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

/** 单条运行记录行(类 Claude History)：时间 + 状态(成功点/失败⚠/Skipped) */
function RunRow({ run, onOpen }: { run: ScheduledTaskRun; onOpen?: () => void }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="group flex w-full items-center justify-between gap-3 border-b border-border/50 px-1 py-3 text-left transition-colors last:border-0 hover:bg-muted/40"
    >
      <span className="flex items-center gap-2 text-sm">
        {runTimeText(run.startedAt)}
        {run.triggerType === 'manual' && (
          <span className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
            手动
          </span>
        )}
      </span>
      <span className="flex items-center gap-2">
        {run.status === 'success' && <span className="h-1.5 w-1.5 rounded-full bg-primary" />}
        {run.status === 'running' && (
          <Loader2 className="h-3.5 w-3.5 animate-spin text-muted-foreground" />
        )}
        {run.status === 'failed' && (
          <span title={run.error}>
            <AlertTriangle className="h-3.5 w-3.5 text-amber-500" />
          </span>
        )}
        {run.status === 'skipped' && (
          <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
            <SkipForward className="h-3 w-3" /> Skipped
          </span>
        )}
      </span>
    </button>
  )
}

/**
 * 定时任务详情整页(类 Claude Scheduled task 详情)：
 * 面包屑 + 大标题/描述 + Active 开关/下次运行 + Run now，
 * 左 History(运行记录) / 右 Instructions + Repeats + 工作文件夹(产出文件)。
 */
export function ScheduledTaskDetail({
  taskId,
  onBack,
  onEdit,
}: {
  taskId: number
  onBack: () => void
  /** 打开编辑表单(复用管理 Sheet) */
  onEdit: (task: ScheduledTask) => void
}) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [loadingFile, setLoadingFile] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['agentScheduledTaskDetail', taskId],
    queryFn: () => getScheduledTaskDetail(taskId),
    refetchInterval: 30_000, // 运行中状态/新记录自动刷新
  })
  const task = data?.task
  const runs = data?.runs ?? []

  const { data: workFiles = [] } = useQuery({
    queryKey: ['agentScheduledTaskWorkFiles', taskId],
    queryFn: () => listScheduledTaskWorkFiles(taskId),
    staleTime: 30_000,
  })

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['agentScheduledTaskDetail', taskId] })
    queryClient.invalidateQueries({ queryKey: ['agentScheduledTasks'] })
  }

  const runMutation = useMutation({
    mutationFn: runScheduledTaskNow,
    onSuccess: () => {
      toast.success('已触发运行')
      setTimeout(invalidate, 2_000)
      setTimeout(invalidate, 20_000)
    },
    onError: (e: Error) => toast.error(e.message || '触发失败'),
  })
  const toggleMutation = useMutation({
    mutationFn: (t: ScheduledTask) =>
      saveScheduledTask({
        id: t.ID,
        name: t.name,
        description: t.description ?? '',
        agentUUID: t.agentUUID ?? '',
        prompt: t.prompt,
        scheduleType: t.scheduleType,
        hour: t.hour,
        minute: t.minute,
        weekday: t.weekday,
        enabled: !t.enabled,
        workDir: t.workDir ?? '',
      }),
    onSuccess: invalidate,
    onError: (e: Error) => toast.error(e.message || '操作失败'),
  })
  const deleteMutation = useMutation({
    mutationFn: deleteScheduledTask,
    onSuccess: () => {
      toast.success('已删除')
      invalidate()
      onBack()
    },
    onError: (e: Error) => toast.error(e.message || '删除失败'),
  })

  const openWorkFile = async (name: string) => {
    setLoadingFile(name)
    try {
      const url = await getScheduledTaskWorkFileURL(taskId, name)
      window.open(url, '_blank', 'noopener')
    } catch {
      /* 全局错误提示已覆盖 */
    } finally {
      setLoadingFile('')
    }
  }

  const openConversation = () => {
    if (task?.sessionID) navigate(`/agent/conversations?sessionId=${task.sessionID}`)
    else toast.info('任务还没运行过，先点「立即运行」')
  }

  if (isLoading || !task) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        {isLoading ? <Loader2 className="h-5 w-5 animate-spin" /> : '任务不存在'}
      </div>
    )
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      <div className="flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-5xl px-6 py-6">
          {/* 面包屑 */}
          <nav className="flex items-center gap-1 text-sm text-muted-foreground">
            <button type="button" className="hover:text-foreground" onClick={onBack}>
              定时任务
            </button>
            <ChevronRight className="h-3.5 w-3.5" />
            <span className="text-foreground">{task.name}</span>
          </nav>

          {/* 标题区 */}
          <div className="mt-6 flex items-start justify-between gap-4">
            <div className="min-w-0">
              <h1 className="text-[28px] font-semibold leading-tight tracking-tight">
                {task.name}
              </h1>
              {task.description && (
                <p className="mt-1.5 text-sm text-muted-foreground">{task.description}</p>
              )}
            </div>
            <div className="flex shrink-0 items-center gap-1">
              <Button
                variant="ghost"
                size="icon"
                title="编辑"
                onClick={() => onEdit(task)}
              >
                <Pencil className="h-4 w-4" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                title="打开任务对话"
                onClick={openConversation}
              >
                <MessageSquareText className="h-4 w-4" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:text-destructive"
                title="删除"
                onClick={() => setDeleteOpen(true)}
              >
                <Trash2 className="h-4 w-4" />
              </Button>
              <Button
                className="ml-1 gap-1.5"
                disabled={runMutation.isPending || runs[0]?.status === 'running'}
                onClick={() => runMutation.mutate(task.ID)}
              >
                {runMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Play className="h-4 w-4" />
                )}
                立即运行
              </Button>
            </div>
          </div>

          {/* Active + 下次运行 */}
          <div className="mt-4 flex items-center gap-3">
            <Switch
              checked={task.enabled}
              disabled={toggleMutation.isPending}
              onCheckedChange={() => toggleMutation.mutate(task)}
            />
            <span
              className={cn(
                'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium',
                task.enabled
                  ? 'border-emerald-600/30 bg-emerald-600/10 text-emerald-700 dark:text-emerald-400'
                  : 'border-border bg-muted text-muted-foreground'
              )}
            >
              <Clock className="h-3 w-3" />
              {task.enabled ? 'Active' : 'Paused'}
            </span>
            <span className="text-sm text-muted-foreground">
              {task.enabled && task.nextRunAt
                ? `下次运行：${runTimeText(task.nextRunAt)}`
                : '已暂停，到点不会自动运行'}
            </span>
          </div>

          <div className="mt-8 border-t border-border/60" />

          {/* 双栏：History / Instructions+Repeats+工作文件夹 */}
          <div className="mt-6 grid gap-10 lg:grid-cols-[1fr_1.2fr]">
            {/* History */}
            <section>
              <h2 className="text-sm font-medium text-muted-foreground">运行历史</h2>
              <div className="mt-2">
                {runs.length === 0 ? (
                  <p className="py-6 text-sm text-muted-foreground">
                    还没有运行记录，点右上角「立即运行」试试。
                  </p>
                ) : (
                  runs.map((r) => <RunRow key={r.ID} run={r} onOpen={openConversation} />)
                )}
              </div>
            </section>

            {/* 右列 */}
            <section className="space-y-8">
              <div>
                <h2 className="text-sm font-medium text-muted-foreground">任务指令</h2>
                <p className="mt-2 max-h-72 overflow-y-auto whitespace-pre-wrap text-sm leading-relaxed">
                  {task.prompt}
                </p>
              </div>
              <div>
                <h2 className="text-sm font-medium text-muted-foreground">重复</h2>
                <p className="mt-2 text-sm">{repeatText(task)}</p>
              </div>
              <div>
                <h2 className="flex items-center gap-1.5 text-sm font-medium text-muted-foreground">
                  <Folder className="h-3.5 w-3.5" /> 工作文件夹
                </h2>
                <p className="mt-2 font-mono text-xs text-muted-foreground">{task.workDir || '—'}</p>
                {workFiles.length > 0 ? (
                  <div className="mt-3 space-y-1">
                    {workFiles.map((f) => (
                      <button
                        key={f.name}
                        type="button"
                        className="flex w-full items-center gap-2.5 rounded-lg border border-border/60 px-3 py-2 text-left transition-colors hover:bg-muted/50"
                        onClick={() => openWorkFile(f.name)}
                      >
                        <FileText className="h-4 w-4 shrink-0 text-muted-foreground" />
                        <span className="min-w-0 flex-1 truncate text-sm">{f.name}</span>
                        <span className="shrink-0 text-xs text-muted-foreground">
                          {fileSizeText(f.size)}
                        </span>
                        {loadingFile === f.name ? (
                          <Loader2 className="h-3.5 w-3.5 animate-spin text-muted-foreground" />
                        ) : (
                          <ExternalLink className="h-3.5 w-3.5 text-muted-foreground/60" />
                        )}
                      </button>
                    ))}
                  </div>
                ) : (
                  <p className="mt-3 text-xs text-muted-foreground">
                    暂无产出文件。任务运行时会提示智能体把报告/网页等产出保存到这里。
                  </p>
                )}
              </div>
            </section>
          </div>
        </div>
      </div>

      {/* 删除确认 */}
      <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除定时任务「{task.name}」？</AlertDialogTitle>
            <AlertDialogDescription>
              任务将停止运行；已生成的对话记录会保留在会话列表里。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => deleteMutation.mutate(task.ID)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
