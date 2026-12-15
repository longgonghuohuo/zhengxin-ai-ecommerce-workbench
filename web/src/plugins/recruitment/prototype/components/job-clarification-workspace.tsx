import { useEffect, useMemo, useState } from 'react'
import {
  ArrowLeft,
  ArrowRight,
  Bot,
  Check,
  MessageSquareText,
  PencilLine,
  Save,
  Send,
  Settings2,
  Sparkles,
  UserRound,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'sonner'
import type {
  PrototypeClarificationMessage,
  PrototypeClarificationPhase,
  PrototypeCriterion,
  PrototypeJdDraft,
  PrototypeJob,
  PrototypeMember,
} from '../prototype-types'
import { MemberSelect } from './member-select'

interface JobClarificationWorkspaceProps {
  job: PrototypeJob | null
  members: PrototypeMember[]
  onBack: () => void
  onSaveDraft: (job: PrototypeJob) => void
  onCreate: (job: PrototypeJob) => void
}

const defaultPrompt = `你是一名招聘需求萃取顾问。先理解业务结果、工作场景和必须解决的问题，再形成岗位 JD。不要虚构用户未提供的信息，缺少关键条件时用一个简短问题追问。JD 得到用户确认后，再把它转成可观察、可追问、有评分锚点的评判标准。所有输出都是建议，最终由招聘负责人确认。`

const emptyJd: PrototypeJdDraft = {
  title: '待明确岗位',
  department: '待明确',
  mission: '等待输入招聘需求',
  responsibilities: [],
  requirements: [],
  preferred: [],
}

const buildJd = (input: string): PrototypeJdDraft => {
  const productRole = /产品/.test(input)
  return productRole
    ? {
        title: 'AI 产品经理',
        department: '产品中心',
        mission: '把真实业务问题转成可验证的 AI 产品方案，并推动产品被用户持续采用。',
        responsibilities: [
          '深入业务现场澄清需求，定义结果、标准和验收证据',
          '组织原型验证、模型评测、上线回读和迭代复盘',
          '协调产品、研发和业务团队，推动关键决策落地',
        ],
        requirements: [
          '有企业软件或 AI 产品的完整交付经历',
          '能区分功能上线、用户采用和业务结果',
          '能清晰管理模型风险与人工确认边界',
        ],
        preferred: ['做过复杂 B 端场景', '能独立完成用户研究与方案验证'],
      }
    : {
        title: 'FDE 工程师',
        department: '解决方案部',
        mission: '深入客户现场，把模糊业务问题拆成可验证的 AI 方案，并对端到端交付结果负责。',
        responsibilities: [
          '与客户澄清真实目标、约束和验收标准',
          '完成方案设计、原型验证、工程落地与上线回读',
          '在客户、产品和研发之间推动问题闭环',
        ],
        requirements: [
          '具备扎实的软件工程能力和复杂问题拆解能力',
          '有从需求到上线结果回读的完整项目经历',
          '愿意在必要时驻场，并能直接与客户协作',
        ],
        preferred: ['有 LLM 应用或企业 AI 项目经验', '有售前、解决方案或客户成功经验'],
      }
}

const buildCriteria = (productRole: boolean): PrototypeCriterion[] =>
  productRole
    ? [
        {
          id: 'criterion-new-outcome',
          label: '结果定义能力',
          type: 'required',
          weight: 35,
          description: '能把模糊需求转成可验证的用户和业务结果。',
          verificationQuestion: '请说明一个你如何定义结果并改变项目方向的案例。',
          anchors: {
            low: '只描述功能交付',
            medium: '有使用指标但缺少回读',
            high: '结果、证据、决策与复盘完整',
          },
        },
        {
          id: 'criterion-new-research',
          label: '用户研究与判断',
          type: 'required',
          weight: 35,
          description: '能用真实行为和证据校准产品判断。',
          verificationQuestion: '哪次用户证据推翻了你的原方案？你如何处理？',
          anchors: {
            low: '主要依赖个人感觉',
            medium: '有访谈或数据',
            high: '证据改变决策并完成回测',
          },
        },
        {
          id: 'criterion-new-ai-boundary',
          label: 'AI 边界设计',
          type: 'preferred',
          weight: 30,
          description: '能设计模型、证据与人工确认的协作闭环。',
          verificationQuestion: '请举例说明一个 AI 不能自动替人决定的环节。',
          anchors: {
            low: '把 AI 当自动按钮',
            medium: '保留人工确认',
            high: '有证据分层、纠错和回读闭环',
          },
        },
      ]
    : [
        {
          id: 'criterion-new-problem',
          label: '复杂问题拆解',
          type: 'required',
          weight: 30,
          description: '能把客户的模糊问题拆成可验证路径，并说明关键取舍。',
          verificationQuestion: '请还原一次问题、假设、验证和取舍完整的项目。',
          anchors: {
            low: '只描述结果',
            medium: '能说明步骤但缺少验证',
            high: '问题、假设、验证、取舍和复盘完整',
          },
        },
        {
          id: 'criterion-new-delivery',
          label: '端到端交付',
          type: 'required',
          weight: 30,
          description: '能从需求澄清推进到上线、回读和结果复盘。',
          verificationQuestion: '最近一次完整交付中，你如何确认上线后的真实结果？',
          anchors: {
            low: '只负责局部实现',
            medium: '完成上线但没有回读',
            high: '上线、回读、业务结果和复盘闭环',
          },
        },
        {
          id: 'criterion-new-customer',
          label: '客户协作',
          type: 'required',
          weight: 25,
          description: '能把技术判断翻译成客户可理解的选择，并推动一致行动。',
          verificationQuestion: '客户坚持高风险方案时，你如何沟通和推进？',
          anchors: {
            low: '迎合或直接否定',
            medium: '解释风险但缺少替代',
            high: '有证据、替代路径和决策边界',
          },
        },
        {
          id: 'criterion-new-learning',
          label: '学习与复盘',
          type: 'trainable',
          weight: 15,
          description: '能在陌生领域快速学习，并把经验沉淀给团队。',
          verificationQuestion: '一次失败如何被你变成团队可复用的方法？',
          anchors: {
            low: '停留在以后注意',
            medium: '形成个人经验',
            high: '落成规则或工具并被团队采用',
          },
        },
      ]

const jobToJd = (job: PrototypeJob): PrototypeJdDraft => ({
  title: job.title,
  department: job.department,
  mission: job.rawJd,
  responsibilities: [
    '澄清真实目标、约束和验收标准',
    '推动方案从验证、落地到结果回读',
    '协调相关成员完成关键问题闭环',
  ],
  requirements: job.criteria
    .filter((criterion) => criterion.type === 'required')
    .map((criterion) => criterion.description),
  preferred: job.criteria
    .filter((criterion) => criterion.type !== 'required')
    .map((criterion) => criterion.description),
})

const phaseSteps: Array<{ id: PrototypeClarificationPhase; label: string }> = [
  { id: 'intake', label: '需求输入' },
  { id: 'jd', label: 'JD 成稿' },
  { id: 'criteria', label: '评判标准' },
  { id: 'ready', label: '创建岗位' },
]

const phaseLabel: Record<PrototypeClarificationPhase, string> = {
  intake: '等待需求',
  jd: '正在完善 JD',
  criteria: '正在沉淀标准',
  ready: '可以创建',
}

const toRawJd = (jd: PrototypeJdDraft) =>
  [
    jd.mission,
    `岗位职责：${jd.responsibilities.join('；')}`,
    `任职要求：${jd.requirements.join('；')}`,
    jd.preferred.length ? `加分项：${jd.preferred.join('；')}` : '',
  ]
    .filter(Boolean)
    .join('\n')

export const JobClarificationWorkspace = ({
  job,
  members,
  onBack,
  onSaveDraft,
  onCreate,
}: JobClarificationWorkspaceProps) => {
  const [phase, setPhase] = useState<PrototypeClarificationPhase>('intake')
  const [messages, setMessages] = useState<PrototypeClarificationMessage[]>([])
  const [input, setInput] = useState('')
  const [jd, setJd] = useState<PrototypeJdDraft>(emptyJd)
  const [criteria, setCriteria] = useState<PrototypeCriterion[]>([])
  const [stageOwners, setStageOwners] = useState<PrototypeJob['stageOwners']>({
    hr: 'member-chuanxin',
    business: 'member-linran',
    final: 'member-zhoujia',
    hired: 'member-xuting',
  })
  const [previewTab, setPreviewTab] = useState('jd')
  const [promptOpen, setPromptOpen] = useState(false)
  const [prompt, setPrompt] = useState(defaultPrompt)
  const [promptDraft, setPromptDraft] = useState(defaultPrompt)
  const [promptVersion, setPromptVersion] = useState(7)

  useEffect(() => {
    if (job) {
      setPhase(job.status === 'draft' ? (job.criteria.length ? 'criteria' : 'jd') : 'ready')
      setJd(jobToJd(job))
      setCriteria(job.criteria)
      setStageOwners(job.stageOwners)
      setMessages([
        {
          id: `assistant-${job.id}`,
          role: 'assistant',
          content: `我已载入「${job.title}」当前的 JD 和评判标准。你可以直接告诉我哪里需要调整。`,
        },
      ])
      setPreviewTab(job.criteria.length ? 'criteria' : 'jd')
    } else {
      setPhase('intake')
      setJd(emptyJd)
      setCriteria([])
      setStageOwners({
        hr: 'member-chuanxin',
        business: 'member-linran',
        final: 'member-zhoujia',
        hired: 'member-xuting',
      })
      setMessages([
        {
          id: 'assistant-welcome',
          role: 'assistant',
          content:
            '先告诉我你想招什么人。可以只说一句模糊需求，也可以直接粘贴现有 JD，我会先帮你把岗位讲清楚。',
        },
      ])
      setPreviewTab('jd')
    }
    setInput('')
  }, [job])

  const phaseIndex = phaseSteps.findIndex((step) => step.id === phase)
  const ownerName = useMemo(
    () => members.find((member) => member.id === (job?.ownerId ?? 'member-panrui'))?.name ?? '潘瑞',
    [job, members]
  )

  const addMessage = (role: PrototypeClarificationMessage['role'], content: string) =>
    setMessages((current) => [
      ...current,
      { id: `${role}-${Date.now()}-${current.length}`, role, content },
    ])

  const startJd = (need: string) => {
    const nextJd = buildJd(need)
    setJd(nextJd)
    setCriteria([])
    setPhase('jd')
    setPreviewTab('jd')
    addMessage(
      'assistant',
      `我先整理出一版「${nextJd.title}」JD。右侧可以看到完整稿。现在最值得确认的是：这个人要对什么结果负责，以及是否需要长期驻场？`
    )
  }

  const sendMessage = () => {
    const message = input.trim()
    if (!message) return
    addMessage('user', message)
    setInput('')

    if (phase === 'intake') {
      startJd(message)
      return
    }

    if (phase === 'jd') {
      const mentionsOnsite = /驻场/.test(message)
      const mentionsOutcome = /结果|上线|交付/.test(message)
      setJd((current) => ({
        ...current,
        mission: mentionsOutcome
          ? '深入客户现场，把模糊业务问题转成可验证、可上线并能回读结果的 AI 方案。'
          : current.mission,
        requirements:
          mentionsOnsite && !current.requirements.some((item) => item.includes('驻场'))
            ? [...current.requirements, '可接受阶段性驻场，与客户团队共同推进交付']
            : current.requirements,
      }))
      addMessage(
        'assistant',
        '已把这条要求写进 JD，并保留为可核验的工作条件。你可以继续改，或确认 JD 后进入评判标准。'
      )
      return
    }

    if (phase === 'criteria') {
      addMessage(
        'assistant',
        '我已按你的补充重新校准标准。正式评分时，每一项都需要事实证据，AI 只提供建议。'
      )
      return
    }

    addMessage('assistant', '这条补充已记录。岗位卡创建前仍可以回到 JD 或评判标准继续调整。')
  }

  const confirmJd = () => {
    const nextCriteria = job?.criteria.length
      ? job.criteria
      : buildCriteria(jd.title.includes('产品'))
    setCriteria(nextCriteria)
    setPhase('criteria')
    setPreviewTab('criteria')
    addMessage(
      'assistant',
      `JD 已确认。我把它拆成 ${nextCriteria.length} 条评判标准，每条都包含验证问题和 1 / 3 / 5 分锚点。请确认这些标准是否真的能区分合适的人。`
    )
  }

  const confirmCriteria = () => {
    setPhase('ready')
    setPreviewTab('criteria')
    addMessage('assistant', '评判标准已采用。现在可以保存草稿，或创建正式的岗位招聘卡。')
  }

  const buildJob = (status: PrototypeJob['status']): PrototypeJob => ({
    id: job?.id ?? `job-${Date.now()}`,
    code: job?.code ?? `JOB-DEMO-${String(Date.now()).slice(-6)}`,
    title: jd.title,
    department: jd.department,
    targetHeadcount: job?.targetHeadcount ?? 1,
    status,
    ownerId: job?.ownerId ?? 'member-panrui',
    rawJd: toRawJd(jd),
    criteriaVersion: criteria.length ? (job?.criteriaVersion ?? 0) + (job ? 1 : 1) : 0,
    criteria,
    stageOwners,
    funnel:
      job?.funnel ??
      ({
        resumes: 0,
        hrScheduled: 0,
        hrPassed: 0,
        secondEntered: 0,
        secondPassed: 0,
        finalEntered: 0,
        hired: 0,
      } as const),
  })

  const savePrompt = () => {
    if (!promptDraft.trim()) return
    setPrompt(promptDraft.trim())
    setPromptVersion((current) => current + 1)
    setPromptOpen(false)
    toast.success('当前原型会话已使用新的提示词快照')
  }

  return (
    <div className="w-full space-y-4 md:grid md:h-[calc(100dvh-96px)] md:grid-rows-[auto_auto_auto_minmax(0,1fr)] md:gap-4 md:space-y-0 md:overflow-hidden lg:h-[calc(100dvh-112px)]">
      <div className="flex flex-wrap items-center gap-3">
        <Button variant="ghost" className="-ml-2" onClick={onBack}>
          <ArrowLeft className="mr-2 size-4" />
          返回岗位列表
        </Button>
        <Badge variant="outline">{phaseLabel[phase]}</Badge>
        <div className="ml-auto flex gap-2">
          <Button
            variant="outline"
            onClick={() => {
              setPromptDraft(prompt)
              setPromptOpen(true)
            }}
          >
            <Settings2 className="mr-2 size-4" />
            编辑提示词 · v{promptVersion}
          </Button>
          <Button
            variant="outline"
            disabled={phase === 'intake'}
            onClick={() => onSaveDraft(buildJob('draft'))}
          >
            <Save className="mr-2 size-4" />
            保存草稿
          </Button>
          <Button disabled={phase !== 'ready'} onClick={() => onCreate(buildJob('recruiting'))}>
            {job?.status === 'recruiting' ? '更新岗位卡' : '创建岗位卡'}
            <ArrowRight className="ml-2 size-4" />
          </Button>
        </div>
      </div>

      <header>
        <h1 className="font-serif text-3xl font-semibold tracking-tight">岗位需求澄清</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          和招聘需求萃取机器人一起，把一句话需求变成可执行的 JD 与评判标准。
        </p>
      </header>

      <ol className="grid grid-cols-4 rounded-xl border bg-card p-3" aria-label="岗位澄清进度">
        {phaseSteps.map((step, index) => {
          const completed = index < phaseIndex
          const current = index === phaseIndex
          return (
            <li key={step.id} className="flex items-center gap-2 px-2">
              <span
                className={`flex size-7 shrink-0 items-center justify-center rounded-full border text-xs ${
                  completed
                    ? 'bg-foreground text-background'
                    : current
                      ? 'border-foreground bg-muted font-semibold'
                      : 'text-muted-foreground'
                }`}
              >
                {completed ? <Check className="size-4" /> : index + 1}
              </span>
              <span className={current ? 'text-sm font-medium' : 'text-sm text-muted-foreground'}>
                {step.label}
              </span>
              {index < phaseSteps.length - 1 && <span className="ml-auto h-px flex-1 bg-border" />}
            </li>
          )
        })}
      </ol>

      <div className="grid min-h-[480px] items-stretch gap-4 md:min-h-0 md:grid-rows-1 md:grid-cols-[minmax(300px,0.78fr)_minmax(420px,1.22fr)]">
        <Card className="flex min-h-0 flex-col !gap-0 overflow-hidden !py-0 shadow-none md:h-full">
          <CardHeader className="border-b !p-4">
            <div className="flex items-center gap-3">
              <span className="flex size-9 items-center justify-center rounded-xl bg-foreground text-background">
                <Bot className="size-4" />
              </span>
              <div>
                <CardTitle className="whitespace-nowrap text-base">招聘需求萃取机器人</CardTitle>
                <p className="text-xs text-muted-foreground">提示词快照 v{promptVersion}</p>
              </div>
            </div>
          </CardHeader>
          <CardContent className="flex min-h-0 flex-1 flex-col p-0">
            <div
              role="log"
              aria-label="岗位澄清对话记录"
              className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4"
            >
              {messages.map((message) => (
                <div
                  key={message.id}
                  className={`flex gap-2 ${message.role === 'user' ? 'justify-end' : 'justify-start'}`}
                >
                  {message.role === 'assistant' && (
                    <span className="mt-1 flex size-7 shrink-0 items-center justify-center rounded-lg bg-muted">
                      <Sparkles className="size-3.5" />
                    </span>
                  )}
                  <div
                    className={`max-w-[84%] rounded-xl px-3.5 py-2.5 text-sm leading-6 ${
                      message.role === 'user'
                        ? 'bg-foreground text-background'
                        : 'border bg-muted/40'
                    }`}
                  >
                    {message.content}
                  </div>
                </div>
              ))}
            </div>
            <div className="shrink-0 border-t bg-card p-4">
              <div className="relative">
                <Textarea
                  aria-label="描述招聘需求"
                  className="min-h-20 resize-none pr-24 pb-11"
                  value={input}
                  onChange={(event) => setInput(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' && !event.shiftKey) {
                      event.preventDefault()
                      sendMessage()
                    }
                  }}
                  rows={2}
                  placeholder="直接说你想招什么人，或粘贴一段已有 JD……"
                />
                <Button
                  size="sm"
                  className="absolute right-2 bottom-2"
                  disabled={!input.trim()}
                  onClick={sendMessage}
                >
                  发送
                  <Send className="ml-2 size-4" />
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card className="min-h-0 !gap-0 overflow-hidden !py-0 shadow-none md:h-full">
          <Tabs
            value={previewTab}
            onValueChange={setPreviewTab}
            className="md:grid md:h-full md:min-h-0 md:grid-rows-[auto_minmax(0,1fr)]"
          >
            <CardHeader className="border-b !p-4">
              <div className="flex flex-wrap items-center gap-3">
                <div>
                  <CardTitle className="text-base">岗位成果稿</CardTitle>
                  <p className="mt-1 text-xs text-muted-foreground">右侧内容随对话同步更新</p>
                </div>
                <TabsList className="ml-auto">
                  <TabsTrigger value="jd">岗位 JD</TabsTrigger>
                  <TabsTrigger value="criteria" disabled={!criteria.length}>
                    评判标准 {criteria.length ? `(${criteria.length})` : ''}
                  </TabsTrigger>
                </TabsList>
              </div>
            </CardHeader>

            <TabsContent value="jd" className="m-0 md:min-h-0 md:overflow-y-auto">
              <div className="space-y-6 p-6">
                {phase === 'intake' ? (
                  <div className="flex min-h-[350px] flex-col items-center justify-center text-center">
                    <span className="flex size-12 items-center justify-center rounded-2xl bg-muted">
                      <MessageSquareText className="size-5" />
                    </span>
                    <p className="mt-4 font-medium">从一句话开始</p>
                    <p className="mt-1 max-w-sm text-sm leading-6 text-muted-foreground">
                      说清想解决的问题即可，机器人会追问并整理成完整 JD。
                    </p>
                  </div>
                ) : (
                  <>
                    <div className="flex flex-wrap items-start gap-3 border-b pb-5">
                      <div>
                        <div className="flex items-center gap-2">
                          <h2 className="font-serif text-3xl font-semibold">{jd.title}</h2>
                          <Badge variant="secondary">AI 草稿</Badge>
                        </div>
                        <p className="mt-1 text-sm text-muted-foreground">
                          {jd.department} · 招聘负责人 {ownerName}
                        </p>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="ml-auto"
                        onClick={() => setInput('请把岗位使命写得更具体：')}
                      >
                        <PencilLine className="mr-2 size-4" />
                        通过对话修改
                      </Button>
                    </div>
                    <section>
                      <h3 className="text-sm font-semibold">岗位使命</h3>
                      <p className="mt-2 text-sm leading-7">{jd.mission}</p>
                    </section>
                    <div className="grid gap-6 md:grid-cols-2">
                      <section>
                        <h3 className="text-sm font-semibold">你要负责</h3>
                        <ul className="mt-2 space-y-2 text-sm leading-6 text-muted-foreground">
                          {jd.responsibilities.map((item) => (
                            <li key={item} className="flex gap-2">
                              <span>·</span>
                              <span>{item}</span>
                            </li>
                          ))}
                        </ul>
                      </section>
                      <section>
                        <h3 className="text-sm font-semibold">我们需要</h3>
                        <ul className="mt-2 space-y-2 text-sm leading-6 text-muted-foreground">
                          {jd.requirements.map((item) => (
                            <li key={item} className="flex gap-2">
                              <span>·</span>
                              <span>{item}</span>
                            </li>
                          ))}
                        </ul>
                      </section>
                    </div>
                    {jd.preferred.length > 0 && (
                      <section className="rounded-xl bg-muted/50 p-4">
                        <h3 className="text-sm font-semibold">加分项</h3>
                        <p className="mt-2 text-sm leading-6 text-muted-foreground">
                          {jd.preferred.join('；')}
                        </p>
                      </section>
                    )}
                    {phase === 'jd' && (
                      <div className="flex justify-end border-t pt-5">
                        <Button onClick={confirmJd}>
                          确认 JD，生成评判标准
                          <ArrowRight className="ml-2 size-4" />
                        </Button>
                      </div>
                    )}
                  </>
                )}
              </div>
            </TabsContent>

            <TabsContent value="criteria" className="m-0 md:min-h-0 md:overflow-y-auto">
              <div className="space-y-3 p-6">
                <div className="mb-5 flex items-start gap-3">
                  <div>
                    <h2 className="text-lg font-semibold">候选人评判标准</h2>
                    <p className="mt-1 text-sm text-muted-foreground">
                      每项都来自 JD，并包含面试追问和评分锚点。
                    </p>
                  </div>
                  <Badge variant="secondary" className="ml-auto">
                    AI 建议
                  </Badge>
                </div>
                {criteria.map((criterion) => (
                  <section key={criterion.id} className="rounded-xl border p-4">
                    <div className="flex flex-wrap items-center gap-2">
                      <h3 className="font-medium">{criterion.label}</h3>
                      <Badge variant="outline" className="font-normal">
                        权重 {criterion.weight}%
                      </Badge>
                    </div>
                    <p className="mt-2 text-sm leading-6 text-muted-foreground">
                      {criterion.description}
                    </p>
                    <div className="mt-3 rounded-lg bg-muted/50 p-3 text-sm">
                      <p className="font-medium">面试追问</p>
                      <p className="mt-1 leading-6 text-muted-foreground">
                        {criterion.verificationQuestion}
                      </p>
                    </div>
                    <div className="mt-3 grid gap-2 text-xs md:grid-cols-3">
                      <p className="rounded-lg border p-2.5">
                        <span className="font-medium">1 分</span>
                        <span className="mt-1 block leading-5 text-muted-foreground">
                          {criterion.anchors.low}
                        </span>
                      </p>
                      <p className="rounded-lg border p-2.5">
                        <span className="font-medium">3 分</span>
                        <span className="mt-1 block leading-5 text-muted-foreground">
                          {criterion.anchors.medium}
                        </span>
                      </p>
                      <p className="rounded-lg border p-2.5">
                        <span className="font-medium">5 分</span>
                        <span className="mt-1 block leading-5 text-muted-foreground">
                          {criterion.anchors.high}
                        </span>
                      </p>
                    </div>
                  </section>
                ))}
                {phase === 'ready' && (
                  <section className="rounded-xl border p-4">
                    <div>
                      <h3 className="font-medium">招聘流程负责人</h3>
                      <p className="mt-1 text-sm text-muted-foreground">
                        从组织成员中选择，候选人通过后任务会自动流转。
                      </p>
                    </div>
                    <div className="mt-4 grid gap-4 sm:grid-cols-2">
                      {(
                        [
                          ['hr', 'HR 一面'],
                          ['business', '业务二面'],
                          ['final', '终面'],
                          ['hired', '录用跟进'],
                        ] as const
                      ).map(([stage, label]) => (
                        <div key={stage} className="space-y-2">
                          <Label htmlFor={`clarification-owner-${stage}`}>{label}</Label>
                          <MemberSelect
                            id={`clarification-owner-${stage}`}
                            members={members}
                            value={stageOwners[stage]}
                            onValueChange={(memberId) =>
                              setStageOwners((current) => ({ ...current, [stage]: memberId }))
                            }
                          />
                        </div>
                      ))}
                    </div>
                  </section>
                )}
                {phase === 'criteria' && (
                  <div className="flex justify-end border-t pt-5">
                    <Button onClick={confirmCriteria}>
                      <Check className="mr-2 size-4" />
                      采用这套评判标准
                    </Button>
                  </div>
                )}
              </div>
            </TabsContent>
          </Tabs>
        </Card>
      </div>

      <Sheet open={promptOpen} onOpenChange={setPromptOpen}>
        <SheetContent className="w-full overflow-y-auto sm:w-[620px] sm:max-w-[620px]">
          <SheetHeader className="border-b">
            <SheetTitle>编辑萃取机器人提示词</SheetTitle>
            <SheetDescription>
              当前为原型会话快照 v{promptVersion}，不会修改正式智能体。
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-4 px-4 pb-5">
            <div className="rounded-xl border bg-muted/40 p-4 text-sm leading-6">
              <div className="flex items-center gap-2 font-medium">
                <UserRound className="size-4" />
                提示词负责什么
              </div>
              <p className="mt-2 text-muted-foreground">
                约束机器人如何追问、何时形成 JD、怎样把 JD 转成可核验的评判标准。
              </p>
            </div>
            <Textarea
              aria-label="萃取机器人提示词"
              value={promptDraft}
              onChange={(event) => setPromptDraft(event.target.value)}
              rows={18}
            />
          </div>
          <SheetFooter className="border-t sm:flex-row sm:justify-end">
            <Button variant="outline" onClick={() => setPromptOpen(false)}>
              取消
            </Button>
            <Button disabled={!promptDraft.trim()} onClick={savePrompt}>
              保存为 v{promptVersion + 1}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  )
}
