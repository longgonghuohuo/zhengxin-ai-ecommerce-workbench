import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Clock, Plus, Play, Pencil, Trash2, ChevronLeft, ChevronRight, Loader2 } from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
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
  listScheduledTasks,
  saveScheduledTask,
  deleteScheduledTask,
  runScheduledTaskNow,
  markScheduledTaskRead,
} from '../api/scheduled-task'
import { getAgentList } from '../api/agent'
import type { ScheduledTask, SaveScheduledTaskRequest } from '../types/scheduled-task'

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function scheduleSummary(t: ScheduledTask): string {
  const hm = `${String(t.hour).padStart(2, '0')}:${String(t.minute).padStart(2, '0')}`
  return t.scheduleType === 'weekly' ? `每${WEEKDAYS[t.weekday] ?? '周一'} ${hm}` : `每天 ${hm}`
}

/**
 * 侧栏「定时任务」区(类 Claude Scheduled)：列出周期任务 + 未读角标，
 * 点任务进其专属会话(并清未读)；「+」/编辑走右侧 Sheet 管理。自包含(自己拉数据、自己导航)。
 */
export function ScheduledTaskSection() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [sheetOpen, setSheetOpen] = useState(false)
  // 折叠状态(记忆)：点标题切换
  const [collapsed, setCollapsed] = useState(
    () => localStorage.getItem('agent-sidebar-scheduled-collapsed') === '1'
  )
  const toggleCollapsed = () => {
    setCollapsed((v) => {
      localStorage.setItem('agent-sidebar-scheduled-collapsed', v ? '0' : '1')
      return !v
    })
  }

  const { data: tasks = [] } = useQuery({
    queryKey: ['agentScheduledTasks'],
    queryFn: listScheduledTasks,
    refetchInterval: 60_000, // 定时刷新未读角标
  })

  const markReadMutation = useMutation({
    mutationFn: markScheduledTaskRead,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['agentScheduledTasks'] }),
  })

  const openTask = (t: ScheduledTask) => {
    if (t.unreadCount > 0) markReadMutation.mutate(t.ID)
    if (t.sessionID) {
      navigate(`/agent/conversations?sessionId=${t.sessionID}`)
    } else {
      // 还没运行过(无会话)：打开管理面板便于「立即运行」验证
      setSheetOpen(true)
    }
  }

  return (
    <div className="mb-2">
      <div className="group/head flex items-center justify-between px-2 py-1">
        <button
          type="button"
          className="flex flex-1 items-center gap-1 text-left text-xs font-medium text-muted-foreground hover:text-foreground"
          onClick={toggleCollapsed}
        >
          <span>Scheduled</span>
          <ChevronRight
            className={cn(
              'h-3 w-3 opacity-0 transition-transform group-hover/head:opacity-100',
              !collapsed && 'rotate-90'
            )}
          />
          {collapsed && tasks.length > 0 && (
            <span className="text-[10px] text-muted-foreground/60">{tasks.length}</span>
          )}
        </button>
        <Button
          variant="ghost"
          size="icon"
          className="h-5 w-5 text-muted-foreground hover:text-foreground"
          title="管理定时任务"
          onClick={() => setSheetOpen(true)}
        >
          <Plus className="h-3.5 w-3.5" />
        </Button>
      </div>
      {!collapsed && tasks.length > 0 && (
        <div className="space-y-0.5">
          {tasks.map((t) => (
            <button
              key={t.ID}
              type="button"
              className={cn(
                'group flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm',
                'hover:bg-muted text-foreground/90'
              )}
              title={`${scheduleSummary(t)}${t.lastError ? ` · 上次失败: ${t.lastError}` : ''}`}
              onClick={() => openTask(t)}
            >
              <span
                className={cn(
                  'h-2 w-2 shrink-0 rounded-full',
                  t.unreadCount > 0
                    ? 'bg-primary'
                    : t.enabled
                      ? 'border border-muted-foreground/40'
                      : 'border border-muted-foreground/20 bg-muted'
                )}
              />
              <span className={cn('flex-1 truncate', !t.enabled && 'text-muted-foreground')}>
                {t.name}
              </span>
              {t.unreadCount > 0 ? (
                <span className="shrink-0 rounded-md bg-foreground/[0.07] px-1.5 py-0.5 text-xs font-medium text-foreground/80">
                  {t.unreadCount} new
                </span>
              ) : (
                <span className="shrink-0 text-xs text-muted-foreground/70 opacity-0 group-hover:opacity-100">
                  {t.scheduleType === 'weekly' ? 'Weekly' : 'Daily'}
                </span>
              )}
            </button>
          ))}
        </div>
      )}

      <ScheduledTaskSheet open={sheetOpen} onOpenChange={setSheetOpen} tasks={tasks} />
    </div>
  )
}

// —— 管理 Sheet：任务列表 + 新建/编辑表单 ——

export const emptyScheduledTaskForm = (): SaveScheduledTaskRequest => ({
  name: '',
  description: '',
  agentUUID: '',
  prompt: '',
  scheduleType: 'daily',
  hour: 9,
  minute: 0,
  weekday: 1,
  enabled: true,
  workDir: '',
})

/** 任务 → 完整保存表单(Save 是整体覆盖：任何局部更新都必须带全字段，否则清空) */
export const taskToForm = (t: ScheduledTask): SaveScheduledTaskRequest => ({
  id: t.ID,
  name: t.name,
  description: t.description ?? '',
  agentUUID: t.agentUUID ?? '',
  prompt: t.prompt,
  scheduleType: t.scheduleType,
  hour: t.hour,
  minute: t.minute,
  weekday: t.weekday,
  enabled: t.enabled,
  workDir: t.workDir ?? '',
})

export function ScheduledTaskSheet({
  open,
  onOpenChange,
  tasks,
  initialForm,
}: {
  open: boolean
  onOpenChange: (v: boolean) => void
  tasks: ScheduledTask[]
  /** 打开时直接进入表单视图并预填(模板/新建入口用)；null/undefined = 列表视图 */
  initialForm?: SaveScheduledTaskRequest | null
}) {
  const queryClient = useQueryClient()
  // form=null → 列表视图；否则表单视图(新建/编辑)
  const [form, setForm] = useState<SaveScheduledTaskRequest | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<ScheduledTask | null>(null)

  // 打开且带预填 → 直接进表单视图(模板卡点击/「新建任务」)
  useEffect(() => {
    if (open && initialForm) setForm({ ...initialForm })
  }, [open, initialForm])

  const { data: agentsData } = useQuery({
    queryKey: ['agents', { page: 1, pageSize: 100 }],
    queryFn: () => getAgentList({ page: 1, pageSize: 100 }),
    staleTime: 1000 * 60 * 5,
    enabled: open,
  })
  const agents = agentsData?.list ?? []

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['agentScheduledTasks'] })

  const saveMutation = useMutation({
    mutationFn: saveScheduledTask,
    onSuccess: () => {
      invalidate()
      toast.success('已保存')
      setForm(null)
    },
    onError: (e: Error) => toast.error(e.message || '保存失败'),
  })
  const deleteMutation = useMutation({
    mutationFn: deleteScheduledTask,
    onSuccess: () => {
      invalidate()
      toast.success('已删除')
      setDeleteTarget(null)
    },
    onError: (e: Error) => toast.error(e.message || '删除失败'),
  })
  const runMutation = useMutation({
    mutationFn: runScheduledTaskNow,
    onSuccess: () => {
      toast.success('已触发运行，稍后点任务查看结果')
      // 运行是异步的，延迟刷新一次未读
      setTimeout(invalidate, 15_000)
    },
    onError: (e: Error) => toast.error(e.message || '触发失败'),
  })
  const toggleMutation = useMutation({
    mutationFn: (t: ScheduledTask) => saveScheduledTask({ ...taskToForm(t), enabled: !t.enabled }),
    onSuccess: invalidate,
    onError: (e: Error) => toast.error(e.message || '操作失败'),
  })

  const startEdit = (t: ScheduledTask) => setForm(taskToForm(t))

  const submit = () => {
    if (!form) return
    if (!form.name.trim()) return void toast.error('请填写任务名称')
    if (!form.agentUUID) return void toast.error('请选择执行的智能体')
    if (!form.prompt.trim()) return void toast.error('请填写任务指令')
    saveMutation.mutate(form)
  }

  return (
    <Sheet
      open={open}
      onOpenChange={(v) => {
        onOpenChange(v)
        if (!v) setForm(null)
      }}
    >
      <SheetContent side="right" className="flex w-full flex-col sm:max-w-md">
        <SheetHeader className="px-4 pt-4">
          <SheetTitle className="flex items-center gap-2">
            {form ? (
              <>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-7 w-7 -ml-1"
                  onClick={() => setForm(null)}
                >
                  <ChevronLeft className="h-4 w-4" />
                </Button>
                {form.id ? '编辑定时任务' : '新建定时任务'}
              </>
            ) : (
              <>
                <Clock className="h-4 w-4" /> 定时任务
              </>
            )}
          </SheetTitle>
          <SheetDescription>
            {form
              ? '到点自动让智能体执行指令，结果进入任务专属对话'
              : '定时让智能体自动执行任务(如每日资讯简报)，有新结果侧栏会提示'}
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 overflow-y-auto px-4 pb-4">
          {form ? (
            /* —— 表单视图 —— */
            <div className="space-y-4 pt-2">
              <div className="space-y-1.5">
                <label className="text-sm font-medium">任务名称</label>
                <Input
                  value={form.name}
                  placeholder="如：每日 AI 资讯简报"
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                />
              </div>
              <div className="space-y-1.5">
                <label className="text-sm font-medium">任务描述(可选)</label>
                <Input
                  value={form.description ?? ''}
                  placeholder="一句话说明任务用途，显示在详情页标题下"
                  onChange={(e) => setForm({ ...form, description: e.target.value })}
                />
              </div>
              <div className="space-y-1.5">
                <label className="text-sm font-medium">执行智能体</label>
                <Select
                  value={form.agentUUID || undefined}
                  onValueChange={(v) => setForm({ ...form, agentUUID: v })}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="选择一个智能体" />
                  </SelectTrigger>
                  <SelectContent>
                    {agents.map((a) =>
                      a.uuid ? (
                        <SelectItem key={a.uuid} value={a.uuid}>
                          {a.name}
                        </SelectItem>
                      ) : null
                    )}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <label className="text-sm font-medium">任务指令</label>
                <Textarea
                  value={form.prompt}
                  rows={5}
                  placeholder="每次运行时发给智能体的指令，如：搜索并总结今天 AI 领域的重要新闻，输出简报"
                  onChange={(e) => setForm({ ...form, prompt: e.target.value })}
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <label className="text-sm font-medium">频率</label>
                  <Select
                    value={form.scheduleType}
                    onValueChange={(v) =>
                      setForm({ ...form, scheduleType: v as 'daily' | 'weekly' })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="daily">每天</SelectItem>
                      <SelectItem value="weekly">每周</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                {form.scheduleType === 'weekly' ? (
                  <div className="space-y-1.5">
                    <label className="text-sm font-medium">星期</label>
                    <Select
                      value={String(form.weekday)}
                      onValueChange={(v) => setForm({ ...form, weekday: Number(v) })}
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {WEEKDAYS.map((w, i) => (
                          <SelectItem key={i} value={String(i)}>
                            {w}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                ) : (
                  <div />
                )}
              </div>
              <div className="space-y-1.5">
                <label className="text-sm font-medium">运行时间</label>
                <Input
                  type="time"
                  value={`${String(form.hour).padStart(2, '0')}:${String(form.minute).padStart(2, '0')}`}
                  onChange={(e) => {
                    const [h, m] = e.target.value.split(':').map(Number)
                    if (!Number.isNaN(h) && !Number.isNaN(m))
                      setForm({ ...form, hour: h, minute: m })
                  }}
                />
              </div>
              <div className="space-y-1.5">
                <label className="text-sm font-medium">工作文件夹(可选)</label>
                <Input
                  value={form.workDir ?? ''}
                  placeholder="留空自动分配；多个任务填同一路径可共享"
                  className="font-mono text-xs"
                  onChange={(e) => setForm({ ...form, workDir: e.target.value })}
                />
                <p className="text-xs text-muted-foreground">
                  沙箱内目录，任务产出文件(报告/HTML/数据)保存在这里，详情页可预览下载。
                </p>
              </div>
              <div className="flex gap-2 pt-2">
                <Button className="flex-1" disabled={saveMutation.isPending} onClick={submit}>
                  {saveMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  保存
                </Button>
              </div>
            </div>
          ) : (
            /* —— 列表视图 —— */
            <div className="space-y-2 pt-2">
              <Button
                variant="outline"
                className="w-full justify-start gap-2"
                onClick={() => setForm(emptyScheduledTaskForm())}
              >
                <Plus className="h-4 w-4" /> 新建定时任务
              </Button>
              {tasks.length === 0 && (
                <p className="pt-6 text-center text-sm text-muted-foreground">
                  还没有定时任务
                  <br />
                  例如「每天 9 点生成 AI 资讯简报」
                </p>
              )}
              {tasks.map((t) => (
                <div key={t.ID} className="rounded-lg border p-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-sm font-medium">{t.name}</div>
                      <div className="mt-0.5 text-xs text-muted-foreground">
                        {scheduleSummary(t)}
                        {t.lastRunAt &&
                          ` · 上次 ${new Date(t.lastRunAt).toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })}`}
                      </div>
                      {t.lastError && (
                        <div className="mt-0.5 truncate text-xs text-destructive" title={t.lastError}>
                          上次失败：{t.lastError}
                        </div>
                      )}
                    </div>
                    <Switch
                      checked={t.enabled}
                      disabled={toggleMutation.isPending}
                      onCheckedChange={() => toggleMutation.mutate(t)}
                    />
                  </div>
                  <div className="mt-2 flex items-center gap-1">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-7 gap-1 px-2 text-xs"
                      disabled={runMutation.isPending}
                      onClick={() => runMutation.mutate(t.ID)}
                    >
                      <Play className="h-3 w-3" /> 立即运行
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-7 gap-1 px-2 text-xs"
                      onClick={() => startEdit(t)}
                    >
                      <Pencil className="h-3 w-3" /> 编辑
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-7 gap-1 px-2 text-xs text-destructive hover:text-destructive"
                      onClick={() => setDeleteTarget(t)}
                    >
                      <Trash2 className="h-3 w-3" /> 删除
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </SheetContent>

      {/* 删除确认(AlertDialog，不用原生 confirm) */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(v) => !v && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除定时任务「{deleteTarget?.name}」？</AlertDialogTitle>
            <AlertDialogDescription>
              任务将停止运行；已生成的对话记录会保留在会话列表里。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.ID)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Sheet>
  )
}
