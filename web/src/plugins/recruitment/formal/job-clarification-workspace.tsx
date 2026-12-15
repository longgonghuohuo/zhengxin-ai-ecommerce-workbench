import { useEffect, useMemo, useRef, useState } from 'react'
import {
  ArrowLeft,
  Bot,
  Check,
  LoaderCircle,
  Plus,
  Save,
  Send,
  Settings2,
  Sparkles,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Sheet, SheetContent, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import {
  clarifyRecruitmentJob,
  createRecruitmentPromptVersion,
  getRecruitmentPromptVersion,
  publishRecruitmentJob,
  saveRecruitmentJobDraft,
} from '../api'
import type {
  ApplicationStage,
  ClarificationPhase,
  ClarificationTurn,
  CriterionInput,
  JobBoard,
  JobDraft,
  MemberOption,
  RecruitmentPromptVersion,
  StageOwnerInput,
} from '../types'

const ownerStages: Array<{ id: ApplicationStage; label: string }> = [
  { id: 'resume_screening', label: '简历初筛' },
  { id: 'hr_interview', label: 'HR 一面' },
  { id: 'business_interview', label: '业务二面' },
  { id: 'final_interview', label: '终面' },
  { id: 'final_decision', label: '录取跟进' },
]

const phaseSteps: Array<{ id: ClarificationPhase; label: string }> = [
  { id: 'intake', label: '需求输入' },
  { id: 'jd', label: 'JD 成稿' },
  { id: 'criteria', label: '评判标准' },
  { id: 'ready', label: '创建岗位' },
]

const emptyCriterion = (): CriterionInput => ({
  type: 'required',
  label: '',
  description: '',
  weight: 0,
  verificationQuestion: '',
  anchorLow: '',
  anchorMedium: '',
  anchorHigh: '',
  mustScore: true,
})

const errorMessage = (error: unknown) =>
  error instanceof Error && error.message ? error.message : 'AI 没有完成整理，请重试'

export interface JobClarificationServices {
  getPromptVersion: typeof getRecruitmentPromptVersion
  createPromptVersion: typeof createRecruitmentPromptVersion
  clarifyJob: typeof clarifyRecruitmentJob
  saveDraft: typeof saveRecruitmentJobDraft
  publishJob: typeof publishRecruitmentJob
}

const defaultJobClarificationServices: JobClarificationServices = {
  getPromptVersion: getRecruitmentPromptVersion,
  createPromptVersion: createRecruitmentPromptVersion,
  clarifyJob: clarifyRecruitmentJob,
  saveDraft: saveRecruitmentJobDraft,
  publishJob: publishRecruitmentJob,
}

interface JobClarificationWorkspaceProps {
  board: JobBoard | null
  members: MemberOption[]
  onBack: () => void
  onSaved: (draft: JobDraft) => void
  onPublished: (draft: JobDraft) => void
  services?: JobClarificationServices
}

export const JobClarificationWorkspace = ({
  board,
  members,
  onBack,
  onSaved,
  onPublished,
  services = defaultJobClarificationServices,
}: JobClarificationWorkspaceProps) => {
  const [jobId, setJobId] = useState<number | undefined>()
  const [sessionId, setSessionId] = useState<number | undefined>()
  const [phase, setPhase] = useState<ClarificationPhase>('intake')
  const [messages, setMessages] = useState<ClarificationTurn[]>([])
  const [message, setMessage] = useState('')
  const [title, setTitle] = useState('')
  const [department, setDepartment] = useState('')
  const [rawJd, setRawJd] = useState('')
  const [criteria, setCriteria] = useState<CriterionInput[]>([])
  const [stageOwners, setStageOwners] = useState<StageOwnerInput[]>([])
  const [targetHeadcount, setTargetHeadcount] = useState(1)
  const [hasFinalInterview, setHasFinalInterview] = useState(true)
  const [activeTab, setActiveTab] = useState('jd')
  const [prompt, setPrompt] = useState<RecruitmentPromptVersion | null>(null)
  const [promptDraft, setPromptDraft] = useState('')
  const [promptOpen, setPromptOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [sendError, setSendError] = useState('')
  const messagesEndRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const loadPrompt = async () => {
      try {
        const current = await services.getPromptVersion('job_clarification')
        setPrompt(current)
        setPromptDraft(current.content)
      } catch (error) {
        console.warn('[recruitment] 读取岗位澄清提示词失败:', error)
        setPrompt(null)
      }
    }
    void loadPrompt()
  }, [services])

  useEffect(() => {
    setJobId(board?.job.ID)
    setSessionId(board?.clarificationSession?.ID)
    setTitle(board?.job.title ?? '')
    setDepartment(board?.job.department ?? '')
    setRawJd(board?.job.rawJd ?? '')
    setTargetHeadcount(board?.job.targetHeadcount ?? 1)
    setHasFinalInterview(board?.job.hasFinalInterview ?? true)
    const publishedCriteria =
      board?.criteria.map((item) => ({
        type: item.type,
        label: item.label,
        description: item.description ?? '',
        weight: item.weight ?? 0,
        verificationQuestion: item.verificationQuestion,
        anchorLow: item.anchorLow ?? '',
        anchorMedium: item.anchorMedium ?? '',
        anchorHigh: item.anchorHigh ?? '',
        mustScore: item.mustScore,
      })) ?? []
    setCriteria(
      publishedCriteria.length
        ? publishedCriteria
        : (board?.clarificationSession?.criteriaDraft ?? [])
    )
    setStageOwners(
      board?.stageOwners.map((owner) => ({ stage: owner.stage, userId: owner.userId })) ?? []
    )
    setPhase(
      board?.clarificationSession?.phase ??
        (board?.criteria.length ? 'ready' : board?.job.rawJd ? 'jd' : 'intake')
    )
    setActiveTab(
      publishedCriteria.length || board?.clarificationSession?.criteriaDraft?.length
        ? 'criteria'
        : 'jd'
    )
    setMessages([
      {
        id: 0,
        role: 'assistant',
        content: board
          ? `已载入「${board.job.title}」。直接告诉我要改哪里。`
          : '先告诉我你想招什么人。一句模糊需求或直接粘贴 JD 都可以。',
        createdAt: new Date().toISOString(),
      },
    ])
    setMessage('')
    setSendError('')
  }, [board])

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ block: 'end' })
  }, [busy, messages])

  const phaseIndex = phaseSteps.findIndex((step) => step.id === phase)
  const requiredOwnerStages = useMemo(
    () => ownerStages.filter((stage) => hasFinalInterview || stage.id !== 'final_interview'),
    [hasFinalInterview]
  )
  const hasJDResult = Boolean(board || title.trim() || department.trim() || rawJd.trim())

  const setOwner = (stage: ApplicationStage, userId: string) => {
    setStageOwners((current) => [
      ...current.filter((owner) => owner.stage !== stage),
      { stage, userId: Number(userId) },
    ])
  }

  const send = async (override?: string) => {
    if (busy) return
    const content = (override ?? message).trim()
    if (!content) return
    setBusy(true)
    setSendError('')
    try {
      const result = await services.clarifyJob({ sessionId, jobId, phase, message: content })
      setSessionId(result.session.ID)
      setPhase(result.session.phase)
      setMessages(result.turns)
      setTitle(result.session.title || result.structured.title || title)
      setDepartment(result.session.department || result.structured.department || department)
      setRawJd(result.session.rawJd || result.structured.rawJd || rawJd)
      if (result.structured.criteria?.length) {
        setCriteria(result.structured.criteria)
        setActiveTab('criteria')
      } else if (result.session.rawJd) {
        setActiveTab('jd')
      }
      setPrompt(result.promptVersion)
      if (!override) setMessage('')
    } catch (error) {
      console.warn('[recruitment] 岗位澄清失败:', error)
      setSendError(errorMessage(error))
    } finally {
      setBusy(false)
    }
  }

  const payload = () => ({
    jobId,
    sessionId,
    title,
    department,
    rawJd,
    targetHeadcount,
    priority: 'normal',
    hasFinalInterview,
    criteriaSummary: `${criteria.length} 项岗位评判标准`,
    criteria,
    stageOwners,
  })

  const saveDraft = async () => {
    setBusy(true)
    try {
      const saved = await services.saveDraft(payload())
      setJobId(saved.job.ID)
      setSessionId(saved.session.ID)
      toast.success('岗位草稿已保存')
      onSaved(saved)
    } finally {
      setBusy(false)
    }
  }

  const publish = async () => {
    setBusy(true)
    try {
      let currentJobId = jobId
      let currentSessionId = sessionId
      if (!currentJobId) {
        const saved = await services.saveDraft(payload())
        currentJobId = saved.job.ID
        currentSessionId = saved.session.ID
        setJobId(currentJobId)
        setSessionId(currentSessionId)
      }
      const published = await services.publishJob({
        ...payload(),
        jobId: currentJobId,
        sessionId: currentSessionId,
      })
      toast.success('岗位招聘卡已正式创建')
      onPublished(published)
    } finally {
      setBusy(false)
    }
  }

  const savePrompt = async () => {
    if (!promptDraft.trim()) return
    setBusy(true)
    try {
      const created = await services.createPromptVersion({
        scene: 'job_clarification',
        content: promptDraft.trim(),
      })
      setPrompt(created)
      setPromptOpen(false)
      toast.success(`提示词 v${created.version} 已生效`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="grid h-[calc(100dvh-96px)] min-h-[640px] grid-rows-[auto_auto_minmax(0,1fr)] gap-4 overflow-hidden font-sans">
      <div className="flex flex-wrap items-center gap-2 border-b pb-4">
        <Button variant="ghost" className="-ml-2" onClick={onBack}>
          <ArrowLeft className="mr-2 size-4" />
          返回
        </Button>
        <Badge variant="outline">{phaseSteps[phaseIndex]?.label}</Badge>
        <div className="ml-auto flex gap-2">
          <Button
            variant="outline"
            onClick={() => {
              setPromptDraft(prompt?.content ?? '')
              setPromptOpen(true)
            }}
          >
            <Settings2 className="mr-2 size-4" />
            编辑提示词 · v{prompt?.version ?? 1}
          </Button>
          <Button
            variant="outline"
            disabled={busy || (!title.trim() && !rawJd.trim())}
            onClick={saveDraft}
          >
            <Save className="mr-2 size-4" />
            保存草稿
          </Button>
          <Button
            disabled={busy || !title.trim() || !rawJd.trim() || criteria.length === 0}
            onClick={publish}
          >
            创建岗位卡
          </Button>
        </div>
      </div>

      <ol className="grid grid-cols-4 divide-x rounded-xl border bg-card" aria-label="岗位澄清进度">
        {phaseSteps.map((step, index) => (
          <li key={step.id} className="flex items-center gap-2 px-3 py-3 text-sm">
            <span
              className={`flex size-7 items-center justify-center rounded-full border text-xs ${index < phaseIndex ? 'bg-foreground text-background' : index === phaseIndex ? 'border-foreground bg-muted font-semibold' : 'text-muted-foreground'}`}
            >
              {index < phaseIndex ? <Check className="size-4" /> : index + 1}
            </span>
            <span className={index === phaseIndex ? 'font-medium' : 'text-muted-foreground'}>
              {step.label}
            </span>
          </li>
        ))}
      </ol>

      <div className="grid min-h-0 grid-cols-[minmax(300px,0.78fr)_minmax(480px,1.22fr)] gap-4">
        <section className="flex min-h-0 flex-col overflow-hidden rounded-2xl border bg-card">
          <header className="flex items-center gap-3 border-b px-4 py-3">
            <span className="flex size-9 items-center justify-center rounded-xl bg-foreground text-background">
              <Bot className="size-4" />
            </span>
            <div>
              <h2 className="font-semibold">招聘需求萃取机器人</h2>
              <p className="text-xs text-muted-foreground">提示词快照 v{prompt?.version ?? 1}</p>
            </div>
          </header>
          <div role="log" className="min-h-0 flex-1 space-y-3 overflow-y-auto p-4">
            {messages.map((item) => (
              <div
                key={`${item.id}-${item.createdAt}`}
                className={`flex gap-2 ${item.role === 'user' ? 'justify-end' : ''}`}
              >
                {item.role === 'assistant' && (
                  <span className="mt-1 flex size-7 shrink-0 items-center justify-center rounded-lg border bg-muted">
                    <Sparkles className="size-3.5" />
                  </span>
                )}
                <p
                  className={`max-w-[86%] rounded-xl px-3.5 py-2.5 text-sm leading-6 ${item.role === 'user' ? 'bg-foreground text-background' : 'border bg-muted/25'}`}
                >
                  {item.content}
                </p>
              </div>
            ))}
            {busy && (
              <div className="flex items-center gap-2 text-sm text-muted-foreground">
                <LoaderCircle className="size-4 animate-spin" />
                正在整理…
              </div>
            )}
            <div ref={messagesEndRef} aria-hidden="true" />
          </div>
          <footer className="shrink-0 border-t bg-background p-3">
            <Textarea
              aria-label="岗位需求或 JD"
              disabled={busy}
              value={message}
              onChange={(event) => {
                setMessage(event.target.value)
                if (sendError) setSendError('')
              }}
              placeholder="比如：我要招一个能驻场、懂业务、能独立交付 AI 项目的人……"
              className="field-sizing-fixed h-28 min-h-28 max-h-40 resize-none overflow-y-auto"
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !event.shiftKey) {
                  event.preventDefault()
                  void send()
                }
              }}
            />
            {sendError && (
              <p role="alert" className="mt-2 text-sm text-destructive">
                {sendError}
              </p>
            )}
            <div className="mt-2 flex justify-end">
              <Button size="sm" disabled={busy || !message.trim()} onClick={() => void send()}>
                {busy ? '正在整理' : sendError ? '重试' : '发送'}
                {busy ? (
                  <LoaderCircle className="ml-2 size-4 animate-spin" />
                ) : (
                  <Send className="ml-2 size-4" />
                )}
              </Button>
            </div>
          </footer>
        </section>

        <section className="min-h-0 overflow-hidden rounded-2xl border bg-card">
          <Tabs
            value={activeTab}
            onValueChange={setActiveTab}
            className="flex h-full min-h-0 flex-col"
          >
            <TabsList className="mx-4 mt-4 grid grid-cols-3">
              <TabsTrigger value="jd">岗位 JD</TabsTrigger>
              <TabsTrigger value="criteria">评判标准</TabsTrigger>
              <TabsTrigger value="owners">流程负责人</TabsTrigger>
            </TabsList>
            <TabsContent value="jd" className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4 pt-3">
              {hasJDResult ? (
                <>
                  <div className="grid gap-3 sm:grid-cols-2">
                    <div>
                      <Label>岗位名称</Label>
                      <Input
                        className="mt-1.5"
                        value={title}
                        onChange={(event) => setTitle(event.target.value)}
                      />
                    </div>
                    <div>
                      <Label>部门</Label>
                      <Input
                        className="mt-1.5"
                        value={department}
                        onChange={(event) => setDepartment(event.target.value)}
                      />
                    </div>
                  </div>
                  <div>
                    <Label>JD</Label>
                    <Textarea
                      className="mt-1.5 min-h-80 leading-6"
                      value={rawJd}
                      onChange={(event) => setRawJd(event.target.value)}
                    />
                  </div>
                  <div className="flex justify-end">
                    <Button
                      variant="outline"
                      disabled={busy || !rawJd.trim()}
                      onClick={() =>
                        void send(
                          'JD 已确认，请基于这版 JD 生成可观察、可追问、含 1/3/5 分锚点的评判标准，权重合计 100%。'
                        )
                      }
                    >
                      生成评判标准
                    </Button>
                  </div>
                </>
              ) : (
                <div className="flex min-h-80 items-center justify-center rounded-xl border border-dashed text-sm text-muted-foreground">
                  AI 整理后的 JD 会显示在这里
                </div>
              )}
            </TabsContent>
            <TabsContent
              value="criteria"
              className="min-h-0 flex-1 space-y-3 overflow-y-auto p-4 pt-3"
            >
              <div className="flex items-center border-b pb-3">
                <div>
                  <h2 className="font-semibold">岗位评判标准</h2>
                  <p className="text-xs text-muted-foreground">
                    权重合计 {criteria.reduce((sum, item) => sum + (item.weight ?? 0), 0)}%
                  </p>
                </div>
                <Button
                  className="ml-auto"
                  variant="outline"
                  size="sm"
                  onClick={() => setCriteria((items) => [...items, emptyCriterion()])}
                >
                  <Plus className="mr-2 size-4" />
                  添加一项
                </Button>
              </div>
              {criteria.map((criterion, index) => (
                <article key={index} className="space-y-3 rounded-xl border bg-background p-4">
                  <div className="grid gap-3 sm:grid-cols-[1fr_120px_100px_auto]">
                    <Input
                      value={criterion.label}
                      placeholder="评分项"
                      onChange={(event) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index ? { ...item, label: event.target.value } : item
                          )
                        )
                      }
                    />
                    <Select
                      value={criterion.type}
                      onValueChange={(value) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, type: value as CriterionInput['type'] }
                              : item
                          )
                        )
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="required">必须项</SelectItem>
                        <SelectItem value="preferred">加分项</SelectItem>
                        <SelectItem value="trainable">可培养</SelectItem>
                        <SelectItem value="disqualifier">淘汰项</SelectItem>
                      </SelectContent>
                    </Select>
                    <Input
                      type="number"
                      min={0}
                      max={100}
                      value={criterion.weight ?? 0}
                      onChange={(event) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, weight: Number(event.target.value) }
                              : item
                          )
                        )
                      }
                    />
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() =>
                        setCriteria((items) => items.filter((_, itemIndex) => itemIndex !== index))
                      }
                    >
                      <Trash2 className="size-4" />
                    </Button>
                  </div>
                  <Textarea
                    value={criterion.description ?? ''}
                    placeholder="这项标准评判什么"
                    onChange={(event) =>
                      setCriteria((items) =>
                        items.map((item, itemIndex) =>
                          itemIndex === index ? { ...item, description: event.target.value } : item
                        )
                      )
                    }
                  />
                  <Input
                    value={criterion.verificationQuestion}
                    placeholder="面试追问"
                    onChange={(event) =>
                      setCriteria((items) =>
                        items.map((item, itemIndex) =>
                          itemIndex === index
                            ? { ...item, verificationQuestion: event.target.value }
                            : item
                        )
                      )
                    }
                  />
                  <div className="grid grid-cols-3 gap-2">
                    <Textarea
                      value={criterion.anchorLow ?? ''}
                      placeholder="1 分锚点"
                      onChange={(event) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index ? { ...item, anchorLow: event.target.value } : item
                          )
                        )
                      }
                    />
                    <Textarea
                      value={criterion.anchorMedium ?? ''}
                      placeholder="3 分锚点"
                      onChange={(event) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, anchorMedium: event.target.value }
                              : item
                          )
                        )
                      }
                    />
                    <Textarea
                      value={criterion.anchorHigh ?? ''}
                      placeholder="5 分锚点"
                      onChange={(event) =>
                        setCriteria((items) =>
                          items.map((item, itemIndex) =>
                            itemIndex === index ? { ...item, anchorHigh: event.target.value } : item
                          )
                        )
                      }
                    />
                  </div>
                </article>
              ))}
            </TabsContent>
            <TabsContent
              value="owners"
              className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4 pt-3"
            >
              <div className="grid gap-4 sm:grid-cols-2">
                <div>
                  <Label>招聘人数</Label>
                  <Input
                    className="mt-1.5"
                    type="number"
                    min={1}
                    value={targetHeadcount}
                    onChange={(event) => setTargetHeadcount(Number(event.target.value))}
                  />
                </div>
                <div>
                  <Label>是否有终面</Label>
                  <Select
                    value={hasFinalInterview ? 'yes' : 'no'}
                    onValueChange={(value) => setHasFinalInterview(value === 'yes')}
                  >
                    <SelectTrigger className="mt-1.5 w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="yes">有终面</SelectItem>
                      <SelectItem value="no">二面后直接录取决定</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <div className="grid gap-3 sm:grid-cols-2">
                {requiredOwnerStages.map((stage) => (
                  <div key={stage.id} className="rounded-xl border bg-background p-4">
                    <Label>{stage.label}</Label>
                    <Select
                      value={String(
                        stageOwners.find((owner) => owner.stage === stage.id)?.userId ?? ''
                      )}
                      onValueChange={(value) => setOwner(stage.id, value)}
                    >
                      <SelectTrigger className="mt-2 w-full">
                        <SelectValue placeholder="从企业成员中选择" />
                      </SelectTrigger>
                      <SelectContent>
                        {members.map((member) => (
                          <SelectItem key={member.ID} value={String(member.ID)}>
                            {member.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                ))}
              </div>
            </TabsContent>
          </Tabs>
        </section>
      </div>

      <Sheet open={promptOpen} onOpenChange={setPromptOpen}>
        <SheetContent
          overlayClassName="bg-black/15"
          className="!w-[560px] !max-w-[calc(100vw-32px)] font-sans"
        >
          <SheetHeader className="border-b">
            <SheetTitle>编辑岗位澄清提示词</SheetTitle>
          </SheetHeader>
          <div className="flex-1 px-4">
            <Textarea
              className="h-full min-h-96 leading-6"
              value={promptDraft}
              onChange={(event) => setPromptDraft(event.target.value)}
            />
          </div>
          <SheetFooter className="border-t sm:flex-row sm:justify-end">
            <Button variant="outline" onClick={() => setPromptOpen(false)}>
              取消
            </Button>
            <Button disabled={busy || !promptDraft.trim()} onClick={savePrompt}>
              保存为新版本
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  )
}
