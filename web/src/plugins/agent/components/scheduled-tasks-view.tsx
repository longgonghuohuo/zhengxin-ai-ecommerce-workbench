import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  BarChart3,
  CalendarCheck,
  ChevronDown,
  Clock,
  Eye,
  Lightbulb,
  MessageSquareText,
  Newspaper,
  Play,
  Plus,
  Search,
  Settings,
  TrendingUp,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  listScheduledTasks,
  markScheduledTaskRead,
  runScheduledTaskNow,
} from '../api/scheduled-task'
import type { ScheduledTask, SaveScheduledTaskRequest } from '../types/scheduled-task'
import {
  ScheduledTaskSheet,
  emptyScheduledTaskForm,
  taskToForm,
} from './scheduled-task-section'
import { ScheduledTaskDetail } from './scheduled-task-detail'

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function scheduleBadge(t: Pick<ScheduledTask, 'scheduleType' | 'hour' | 'minute' | 'weekday'>) {
  const hm = `${String(t.hour).padStart(2, '0')}:${String(t.minute).padStart(2, '0')}`
  return t.scheduleType === 'weekly' ? `每${WEEKDAYS[t.weekday] ?? '周一'} ${hm}` : `每天 ${hm}`
}

// 模板库(类 Claude 的 Meeting prep / Daily briefing…，贴本产品的内容/电商场景)。
// agentUUID 留空让用户自选。
const TEMPLATES: {
  icon: typeof Newspaper
  name: string
  desc: string
  form: Omit<SaveScheduledTaskRequest, 'agentUUID'>
}[] = [
  {
    icon: Newspaper,
    name: '每日资讯简报',
    desc: '每天早上生成你关注领域的新闻要点简报。',
    form: {
      name: '每日资讯简报',
      prompt:
        '联网搜索并总结今天科技/AI/电商领域的重要新闻，输出一份简报：每条一句话要点+为什么值得关注，按重要性排序，8 条以内。',
      scheduleType: 'daily',
      hour: 9,
      minute: 0,
      weekday: 1,
      enabled: true,
    },
  },
  {
    icon: Lightbulb,
    name: '内容选题灵感',
    desc: '每周一从行业热点挖掘几个值得做的内容选题。',
    form: {
      name: '内容选题灵感',
      prompt:
        '联网搜索本行业近一周的热点与讨论，产出 5 个值得做的内容选题：每个给标题方向、切入角度、目标人群，并说明为什么现在做。',
      scheduleType: 'weekly',
      hour: 9,
      minute: 0,
      weekday: 1,
      enabled: true,
    },
  },
  {
    icon: CalendarCheck,
    name: '每日工作梳理',
    desc: '每个工作日早上梳理今天需要关注的重点。',
    form: {
      name: '每日工作梳理',
      prompt:
        '结合我们之前对话里的项目与待办上下文，梳理今天建议优先处理的 3-5 件事，每件说明原因与建议动作。',
      scheduleType: 'daily',
      hour: 8,
      minute: 30,
      weekday: 1,
      enabled: true,
    },
  },
  {
    icon: BarChart3,
    name: '每周复盘',
    desc: '每周五下午总结本周的进展与下周建议。',
    form: {
      name: '每周复盘',
      prompt:
        '基于本会话历史(之前每周的记录)，总结本周进展、问题与经验，并给出下周的 3 条建议。保持结构一致便于逐周对比。',
      scheduleType: 'weekly',
      hour: 16,
      minute: 0,
      weekday: 5,
      enabled: true,
    },
  },
  {
    icon: Eye,
    name: '竞品动态监控',
    desc: '每天关注指定竞品/话题的新动态并汇总。',
    form: {
      name: '竞品动态监控',
      prompt:
        '联网搜索以下竞品/话题的最新动态：<把竞品或关键词填在这里>。汇总有变化的部分(新品/营销动作/舆情)，无重要变化就说明"今日无重要动态"。',
      scheduleType: 'daily',
      hour: 9,
      minute: 30,
      weekday: 1,
      enabled: true,
    },
  },
  {
    icon: TrendingUp,
    name: '爆款趋势雷达',
    desc: '每周六挖掘内容平台近期的爆款趋势。',
    form: {
      name: '爆款趋势雷达',
      prompt:
        '联网搜索并总结本行业近一周的热点动态：热门话题、代表事件、趋势变化，各举例说明，并给出 3 条可借鉴的做法。',
      scheduleType: 'weekly',
      hour: 12,
      minute: 0,
      weekday: 6,
      enabled: true,
    },
  },
]

/**
 * 定时任务全页(类 Claude Scheduled tasks)：我的任务卡片 + 搜索 + 模板库。
 * 点任务卡进专属会话；模板卡/新建按钮打开预填的创建 Sheet。
 */
/** AI 引导创建的开场指令：模型用提问卡片逐步问，确认后调 create_scheduled_task 创建 */
const AI_CREATE_KICKOFF = `我想创建一个定时任务(周期任务)。请你作为配置向导帮我完成：
1. 先简单一句话说明定时任务是怎么运行的(到点自动执行、结果进任务专属对话、产出文件存工作文件夹)；
2. 然后用提问卡片(ask_question)逐步问我，一次只问一个问题：任务要做什么(给几类常见方向如 信息简报/数据处理/提醒待办/监控检查)、多久跑一次(每天/每周几)、几点跑、还有哪些需要澄清的细节；
3. 信息齐了先把你拟好的「任务名称 / 一句话描述 / 每次运行的完整指令 / 频率」发给我确认；
4. 我确认后调用 create_scheduled_task 工具创建，并告诉我去侧栏「定时任务」页查看。
注意：每次运行都是独立执行，任务指令必须写成完整、独立、能单独看懂的说明。`

const aiKickoffForTemplate = (tpl: (typeof TEMPLATES)[number]) =>
  `我想基于模板「${tpl.name}」创建一个定时任务。模板说明：${tpl.desc}
模板默认指令：${tpl.form.prompt}
默认频率：${tpl.form.scheduleType === 'weekly' ? '每周' : '每天'} ${String(tpl.form.hour).padStart(2, '0')}:${String(tpl.form.minute).padStart(2, '0')}
请用提问卡片(ask_question)问我 1-2 个关键问题把它个性化(比如我关注的领域/竞品、运行时间是否要调整)，
然后把拟好的「任务名称 / 描述 / 完整指令 / 频率」给我确认，确认后调用 create_scheduled_task 工具创建。
注意：每次运行都是独立执行，任务指令必须完整、独立、能单独看懂。`

export function ScheduledTasksView({
  onCreateWithAI,
}: {
  /** 进入 AI 引导式创建(默认助手新对话 + 自动发送 kickoff)；未传则回落手动表单 */
  onCreateWithAI?: (kickoff: string) => void
}) {
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const [sheetOpen, setSheetOpen] = useState(false)
  const [initialForm, setInitialForm] = useState<SaveScheduledTaskRequest | null>(null)
  // 选中任务 → 详情整页(类 Claude)；null = 列表
  const [selectedTaskId, setSelectedTaskId] = useState<number | null>(null)

  const { data: tasks = [] } = useQuery({
    queryKey: ['agentScheduledTasks'],
    queryFn: listScheduledTasks,
    refetchInterval: 60_000,
  })

  const markReadMutation = useMutation({
    mutationFn: markScheduledTaskRead,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['agentScheduledTasks'] }),
  })
  const runMutation = useMutation({
    mutationFn: runScheduledTaskNow,
    onSuccess: () =>
      setTimeout(
        () => queryClient.invalidateQueries({ queryKey: ['agentScheduledTasks'] }),
        15_000
      ),
  })

  const filtered = useMemo(() => {
    const k = keyword.trim().toLowerCase()
    if (!k) return tasks
    return tasks.filter(
      (t) => t.name.toLowerCase().includes(k) || t.prompt.toLowerCase().includes(k)
    )
  }, [tasks, keyword])

  const openTask = (t: ScheduledTask) => {
    if (t.unreadCount > 0) markReadMutation.mutate(t.ID)
    setSelectedTaskId(t.ID)
  }

  const openCreate = (tpl?: (typeof TEMPLATES)[number]) => {
    setInitialForm(
      tpl ? { ...emptyScheduledTaskForm(), ...tpl.form, agentUUID: '' } : emptyScheduledTaskForm()
    )
    setSheetOpen(true)
  }

  const openManage = () => {
    setInitialForm(null)
    setSheetOpen(true)
  }

  // 详情视图(点卡片进入)：编辑复用管理 Sheet
  if (selectedTaskId !== null) {
    return (
      <>
        <ScheduledTaskDetail
          taskId={selectedTaskId}
          onBack={() => setSelectedTaskId(null)}
          onEdit={(t) => {
            setInitialForm(taskToForm(t))
            setSheetOpen(true)
          }}
        />
        <ScheduledTaskSheet
          open={sheetOpen}
          onOpenChange={(v) => {
            setSheetOpen(v)
            if (!v) {
              setInitialForm(null)
              queryClient.invalidateQueries({
                queryKey: ['agentScheduledTaskDetail', selectedTaskId],
              })
            }
          }}
          tasks={tasks}
          initialForm={initialForm}
        />
      </>
    )
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      <div className="flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-5xl px-6 py-8">
          {/* 头部 */}
          <div className="flex items-end justify-between gap-4">
            <div>
              <h1 className="text-[28px] font-semibold leading-none tracking-tight">定时任务</h1>
              <p className="mt-1.5 text-sm text-muted-foreground">
                按计划自动运行任务，或随时手动触发。结果进入任务专属对话，有新结果侧栏会提示。
              </p>
            </div>
            <div className="flex shrink-0 items-center gap-2">
              {tasks.length > 0 && (
                <Button variant="outline" onClick={openManage}>
                  管理
                </Button>
              )}
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button>
                    <Plus className="mr-1.5 h-4 w-4" />
                    新建任务
                    <ChevronDown className="ml-1.5 h-3.5 w-3.5 opacity-70" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-48">
                  {onCreateWithAI && (
                    <DropdownMenuItem className="gap-2" onSelect={() => onCreateWithAI(AI_CREATE_KICKOFF)}>
                      <MessageSquareText className="h-4 w-4 text-muted-foreground" />
                      和 AI 一起创建
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem className="gap-2" onSelect={() => openCreate()}>
                    <Settings className="h-4 w-4 text-muted-foreground" />
                    手动配置
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          {/* 搜索 */}
          {tasks.length > 3 && (
            <div className="relative mt-6">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索定时任务…"
                className="pl-9"
              />
            </div>
          )}

          {/* 我的任务卡片 */}
          {filtered.length > 0 && (
            <div className="mt-6 grid gap-4 sm:grid-cols-2">
              {filtered.map((t) => (
                <button
                  key={t.ID}
                  type="button"
                  onClick={() => openTask(t)}
                  className={cn(
                    'group relative flex flex-col rounded-xl border border-border/70 bg-card p-4 text-left transition-colors hover:border-border hover:bg-muted/40',
                    !t.enabled && 'opacity-60'
                  )}
                >
                  <div className="flex items-start justify-between gap-2">
                    <span className="font-medium leading-snug">{t.name}</span>
                    {t.unreadCount > 0 && (
                      <span className="shrink-0 rounded-full bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
                        {t.unreadCount} 新
                      </span>
                    )}
                  </div>
                  <p className="mt-1.5 line-clamp-2 flex-1 text-sm text-muted-foreground">
                    {t.prompt}
                  </p>
                  <div className="mt-3 flex items-center justify-between">
                    <span
                      className={cn(
                        'inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-xs font-medium',
                        t.enabled
                          ? 'bg-emerald-600/10 text-emerald-700 dark:text-emerald-400'
                          : 'bg-muted text-muted-foreground'
                      )}
                    >
                      <Clock className="h-3 w-3" />
                      {t.enabled ? scheduleBadge(t) : `已暂停 · ${scheduleBadge(t)}`}
                    </span>
                    {t.lastError ? (
                      <span className="truncate pl-2 text-xs text-destructive" title={t.lastError}>
                        上次失败
                      </span>
                    ) : (
                      <span
                        role="button"
                        tabIndex={0}
                        className="inline-flex items-center gap-1 rounded-md px-1.5 py-1 text-xs text-muted-foreground opacity-0 transition-opacity hover:bg-muted hover:text-foreground group-hover:opacity-100"
                        onClick={(e) => {
                          e.stopPropagation()
                          runMutation.mutate(t.ID)
                        }}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            e.stopPropagation()
                            runMutation.mutate(t.ID)
                          }
                        }}
                      >
                        <Play className="h-3 w-3" /> 立即运行
                      </span>
                    )}
                  </div>
                </button>
              ))}
            </div>
          )}

          {/* 分隔 + 模板库 */}
          <div className="mt-10 border-t border-dashed pt-8">
            {tasks.length === 0 && (
              <p className="mb-6 text-sm text-muted-foreground">
                还没有定时任务，从下面的模板开始，或点右上角「新建任务」。
              </p>
            )}
            <div className="grid gap-x-8 gap-y-6 sm:grid-cols-2">
              {TEMPLATES.map((tpl) => (
                <button
                  key={tpl.name}
                  type="button"
                  onClick={() => (onCreateWithAI ? onCreateWithAI(aiKickoffForTemplate(tpl)) : openCreate(tpl))}
                  className="group flex items-start gap-3.5 rounded-xl p-2 text-left transition-colors hover:bg-muted/50"
                >
                  <span className="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-border/70 bg-card text-muted-foreground group-hover:text-foreground">
                    <tpl.icon className="h-4 w-4" />
                  </span>
                  <span className="min-w-0">
                    <span className="block font-medium leading-snug">{tpl.name}</span>
                    <span className="mt-0.5 block text-sm text-muted-foreground">{tpl.desc}</span>
                    <span className="mt-1 inline-flex items-center gap-1 text-xs text-muted-foreground/80">
                      <Clock className="h-3 w-3" />
                      {scheduleBadge({ ...tpl.form })}
                    </span>
                  </span>
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>

      <ScheduledTaskSheet
        open={sheetOpen}
        onOpenChange={(v) => {
          setSheetOpen(v)
          if (!v) setInitialForm(null)
        }}
        tasks={tasks}
        initialForm={initialForm}
      />
    </div>
  )
}
