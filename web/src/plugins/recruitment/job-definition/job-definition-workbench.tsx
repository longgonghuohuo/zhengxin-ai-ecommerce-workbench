import { useEffect, useRef, useState } from 'react'
import {
  ArrowLeft,
  BriefcaseBusiness,
  Check,
  LoaderCircle,
  RotateCcw,
  Settings2,
  Sparkles,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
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
import { Textarea } from '@/components/ui/textarea'
import type {
  InterviewOwners,
  AIModelOption,
  JobDefinitionDraft,
  JobDefinitionRuntime,
  MemberOption,
  PromptSnapshot,
  RecruitmentClarificationAnswers,
} from './job-definition-contract'
import { createEmptyJobDefinitionDraft } from './job-definition-contract'
import { JobCardView } from './job-card-view'
import { inferJobIdentity } from './job-definition-utils'

const sampleJD = `岗位名称：FDE 工程师
所属部门：解决方案部

岗位目标
负责企业 AI 项目的需求澄清、方案设计和落地交付，对最终业务结果负责。

主要职责
1. 与客户和内部团队澄清业务目标、使用场景和验收标准。
2. 将模糊需求拆成可交付方案，协调资源并推动上线。
3. 识别模型、数据和流程风险，建立人工兜底与持续优化机制。
4. 复盘项目并沉淀可复用方法。

任职要求
1. 有复杂 B 端项目或 AI 项目交付经验。
2. 能独立沟通、判断优先级并推动跨团队协作。
3. 能理解 AI 能力边界，不把模型演示当作业务交付。`

const steps = [
  { id: 'jd', label: '粘贴 JD' },
  { id: 'clarification', label: '澄清' },
  { id: 'card', label: '岗位卡' },
] as const

const questions: Array<{
  key: keyof RecruitmentClarificationAnswers
  label: string
  placeholder: string
  required: boolean
}> = [
  {
    key: 'hiringReason',
    label: '为什么现在要招这个岗位？它要解决什么问题？',
    placeholder: '例如：现有团队缺少能独立完成客户 AI 项目交付的人',
    required: true,
  },
  {
    key: 'ninetyDayOutcome',
    label: '入职 90 天必须交付什么具体结果？',
    placeholder: '例如：独立主导 1 个客户项目上线，并完成验收回读',
    required: true,
  },
  {
    key: 'keyScenario',
    label: '最能区分候选人水平的真实工作场景是什么？',
    placeholder: '例如：客户需求模糊、时间紧，且多方目标不一致',
    required: true,
  },
  {
    key: 'mustHave',
    label: '哪些能力或经历缺一不可？',
    placeholder: '例如：复杂 B 端交付、需求澄清、跨团队推进',
    required: true,
  },
  {
    key: 'trainableAndBonus',
    label: '哪些能力可以培养，哪些只是加分项？',
    placeholder: '没有可填“无”',
    required: false,
  },
  {
    key: 'disqualifiers',
    label: '哪些情况可以直接判断不合适？',
    placeholder: '没有可填“无”',
    required: false,
  },
]

const ownerFields: Array<{ key: keyof InterviewOwners; label: string }> = [
  { key: 'hr', label: 'HR 一面' },
  { key: 'business', label: '业务二面' },
  { key: 'final', label: '终面' },
]

const errorText = (error: unknown, fallback: string) =>
  error instanceof Error && error.message ? error.message : fallback

const formatElapsedTime = (seconds: number) =>
  `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`

const generationProgressSteps = [
  '读取 JD 与澄清答案',
  '提炼岗位使命与成功条件',
  '生成 5–7 项评判标准',
  '校验权重、问题与评分锚点',
] as const

const generationProgressIndex = (seconds: number) => {
  if (seconds < 12) return 0
  if (seconds < 35) return 1
  if (seconds < 85) return 2
  return 3
}

const preferredModel = (models: AIModelOption[]) =>
  models.find((item) => item.recommended) ?? models[0]

interface JobDefinitionWorkbenchProps {
  runtime: JobDefinitionRuntime
  onExit?: () => void
  onPublished?: (jobId: number) => void
}

export const JobDefinitionWorkbench = ({
  runtime,
  onExit,
  onPublished,
}: JobDefinitionWorkbenchProps) => {
  const [draft, setDraft] = useState<JobDefinitionDraft>(createEmptyJobDefinitionDraft)
  const [prompt, setPrompt] = useState<PromptSnapshot | null>(null)
  const [clarificationPrompt, setClarificationPrompt] = useState<PromptSnapshot | null>(null)
  const [promptDraft, setPromptDraft] = useState('')
  const [promptOpen, setPromptOpen] = useState(false)
  const [settingsScene, setSettingsScene] = useState<'clarification' | 'card'>('card')
  const [models, setModels] = useState<AIModelOption[]>([])
  const [members, setMembers] = useState<MemberOption[]>([])
  const [hydrated, setHydrated] = useState(false)
  const [busy, setBusy] = useState(false)
  const [prefilling, setPrefilling] = useState(false)
  const [generationStartedAt, setGenerationStartedAt] = useState<number | null>(null)
  const [generationElapsedSeconds, setGenerationElapsedSeconds] = useState(0)
  const [error, setError] = useState('')
  const skipNextPersistRef = useRef(false)

  useEffect(() => {
    let active = true
    const load = async () => {
      try {
        const [savedDraft, savedPrompt, savedClarificationPrompt, memberOptions, modelOptions] =
          await Promise.all([
            runtime.loadDraft(),
            runtime.loadPrompt(),
            runtime.loadClarificationPrompt(),
            runtime.listMembers(),
            runtime.listAIModels(),
          ])
        if (!active) return
        const restored = savedDraft ?? createEmptyJobDefinitionDraft()
        const selectedModel =
          modelOptions.find((item) => item.modelId === restored.aiModelId) ??
          preferredModel(modelOptions)
        const safeDraft =
          restored.step === 'card' && !restored.card
            ? {
                ...restored,
                step: 'clarification' as const,
                aiModelId: selectedModel?.modelId ?? null,
                uncertainties: restored.uncertainties ?? [],
              }
            : {
                ...restored,
                aiModelId: selectedModel?.modelId ?? null,
                uncertainties: restored.uncertainties ?? [],
              }
        setDraft(safeDraft)
        setPrompt(savedPrompt)
        setClarificationPrompt(savedClarificationPrompt)
        setPromptDraft(savedPrompt.content)
        setMembers(memberOptions)
        setModels(modelOptions)
      } catch (loadError) {
        if (active) setError(errorText(loadError, '无法读取当前草稿'))
      } finally {
        if (active) setHydrated(true)
      }
    }
    void load()
    return () => {
      active = false
    }
  }, [runtime])

  useEffect(() => {
    if (!hydrated) return
    if (skipNextPersistRef.current) {
      skipNextPersistRef.current = false
      return
    }
    const timer = window.setTimeout(() => {
      void runtime.saveDraft(draft).catch((saveError) => {
        setError(errorText(saveError, '草稿保存失败'))
      })
    }, 120)
    return () => window.clearTimeout(timer)
  }, [draft, hydrated, runtime])

  useEffect(() => {
    if (generationStartedAt === null) {
      setGenerationElapsedSeconds(0)
      return
    }
    const updateElapsed = () => {
      setGenerationElapsedSeconds(Math.max(0, Math.floor((Date.now() - generationStartedAt) / 1000)))
    }
    updateElapsed()
    const timer = window.setInterval(updateElapsed, 1000)
    return () => window.clearInterval(timer)
  }, [generationStartedAt])

  const activeStep = steps.findIndex((step) => step.id === draft.step)
  const ownersComplete = ownerFields.every(({ key }) => Boolean(draft.owners[key]))
  const canGenerate =
    Boolean(draft.title.trim()) &&
    Boolean(draft.department.trim()) &&
    Boolean(draft.jdText.trim()) &&
    ownersComplete &&
    Boolean(prompt) &&
    Boolean(draft.aiModelId)
  const hasDraftContent =
    Boolean(draft.jdText.trim()) ||
    draft.step !== 'jd' ||
    Object.values(draft.clarification).some((value) => value.trim())
  const selectedModel = models.find((item) => item.modelId === draft.aiModelId)
  const activeGenerationProgress = generationProgressIndex(generationElapsedSeconds)

  const runClarificationPrefill = async (jdText: string) => {
    if (!draft.aiModelId || !clarificationPrompt || prefilling) {
      if (!draft.aiModelId) setError('当前没有可用的 AI 模型，请先在 AI 设置中选择')
      return
    }
    setPrefilling(true)
    setError('')
    try {
      const result = await runtime.prefillClarification({
        modelId: draft.aiModelId!,
        jdText,
        prompt: clarificationPrompt,
      })
      setDraft((current) => ({
        ...current,
        step: 'clarification',
        title: result.title,
        department: result.department,
        clarification: result.clarification,
        uncertainties: result.uncertainties,
        aiModelId: result.modelId,
        card: null,
      }))
    } catch (prefillError) {
      setError(errorText(prefillError, 'AI 生成澄清初稿失败，你仍可以手动填写后继续'))
    } finally {
      setPrefilling(false)
    }
  }

  const goToClarification = () => {
    const identity = inferJobIdentity(draft.jdText)
    setError('')
    setDraft((current) => ({
      ...current,
      step: 'clarification',
      title: current.title.trim() || identity.title,
      department: current.department.trim() || identity.department,
      card: null,
    }))
    void runClarificationPrefill(draft.jdText.trim())
  }

  const updateAnswer = (key: keyof RecruitmentClarificationAnswers, value: string) => {
    setError('')
    setDraft((current) => ({
      ...current,
      clarification: { ...current.clarification, [key]: value },
      card: null,
    }))
  }

  const updateOwner = (key: keyof InterviewOwners, id: string) => {
    const member = members.find((item) => item.id === id) ?? null
    setError('')
    setDraft((current) => ({
      ...current,
      owners: { ...current.owners, [key]: member },
      card: null,
    }))
  }

  const generate = async () => {
    if (!canGenerate || !prompt || busy) return
    setBusy(true)
    setGenerationStartedAt(Date.now())
    setError('')
    try {
      const card = await runtime.generateJobCard({
        title: draft.title.trim(),
        modelId: draft.aiModelId!,
        department: draft.department.trim(),
        jdText: draft.jdText.trim(),
        clarification: { ...draft.clarification },
        owners: { ...draft.owners },
        prompt,
      })
      const next = { ...draft, step: 'card' as const, card }
      await runtime.saveDraft(next)
      setDraft(next)
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (generateError) {
      setError(errorText(generateError, '岗位卡生成失败，请重试'))
    } finally {
      setGenerationStartedAt(null)
      setBusy(false)
    }
  }

  const savePrompt = async () => {
    if (!promptDraft.trim() || busy) return
    setBusy(true)
    setError('')
    try {
      const saved =
        settingsScene === 'clarification'
          ? await runtime.saveClarificationPrompt(promptDraft.trim())
          : await runtime.savePrompt(promptDraft.trim())
      if (settingsScene === 'clarification') setClarificationPrompt(saved)
      else setPrompt(saved)
      setPromptDraft(saved.content)
      setPromptOpen(false)
      setDraft((current) => ({
        ...current,
        card: null,
        step: current.step === 'card' ? 'clarification' : current.step,
      }))
    } catch (promptError) {
      setError(errorText(promptError, '提示词保存失败'))
    } finally {
      setBusy(false)
    }
  }

  const publish = async () => {
    if (!draft.card || !runtime.publishJobCard || busy) return
    setBusy(true)
    setError('')
    try {
      const result = await runtime.publishJobCard(draft.card)
      onPublished?.(result.jobId)
    } catch (publishError) {
      setError(errorText(publishError, '岗位卡创建失败，请重试'))
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } finally {
      setBusy(false)
    }
  }

  const clearDraft = async () => {
    setBusy(true)
    setError('')
    try {
      await runtime.clearDraft()
      skipNextPersistRef.current = true
      setDraft({
        ...createEmptyJobDefinitionDraft(),
        aiModelId: preferredModel(models)?.modelId ?? null,
      })
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (clearError) {
      setError(errorText(clearError, '当前草稿清空失败'))
    } finally {
      setBusy(false)
    }
  }

  if (!hydrated) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-muted/30 text-sm text-muted-foreground">
        <LoaderCircle className="mr-2 size-4 animate-spin" />
        正在读取草稿
      </div>
    )
  }

  return (
    <div className="min-h-dvh bg-muted/30 font-sans text-foreground">
      <header className="border-b bg-background">
        <div className="mx-auto flex h-16 max-w-6xl items-center gap-3 px-4 sm:px-6">
          {onExit && (
            <Button aria-label="返回招聘工作台" variant="ghost" size="icon" onClick={onExit}>
              <ArrowLeft className="size-4" />
            </Button>
          )}
          <span className="flex size-9 items-center justify-center rounded-lg bg-foreground text-background">
            <BriefcaseBusiness className="size-4" />
          </span>
          <h1 className="font-sans text-base font-semibold sm:text-lg">招聘岗位定义</h1>
          <div className="ml-auto flex items-center gap-1 sm:gap-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setSettingsScene('card')
                setPromptDraft(prompt?.content ?? '')
                setPromptOpen(true)
              }}
            >
              <Settings2 className="mr-1.5 size-4" />
              <span>AI 设置</span>
            </Button>
            {hasDraftContent && (
              <Button variant="ghost" size="sm" disabled={busy} onClick={() => void clearDraft()}>
                <RotateCcw className="mr-1.5 size-4" />
                清空
              </Button>
            )}
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-6xl px-4 py-4 sm:px-6 sm:py-6">
        <ol
          className="grid grid-cols-3 overflow-hidden rounded-xl border bg-background"
          aria-label="岗位定义进度"
        >
          {steps.map((step, index) => (
            <li
              key={step.id}
              className={`flex items-center justify-center gap-2 border-r px-2 py-3 text-sm last:border-r-0 sm:py-4 ${
                index === activeStep
                  ? 'bg-muted/70 font-medium'
                  : index < activeStep
                    ? 'text-foreground'
                    : 'text-muted-foreground'
              }`}
            >
              <span
                className={`flex size-6 items-center justify-center rounded-full border text-xs ${
                  index < activeStep ? 'border-foreground bg-foreground text-background' : ''
                }`}
              >
                {index < activeStep ? <Check className="size-3.5" /> : index + 1}
              </span>
              <span>{step.label}</span>
            </li>
          ))}
        </ol>

        {error && (
          <p
            role="alert"
            className="mt-4 rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive"
          >
            {error}
          </p>
        )}

        {draft.step === 'jd' && (
          <main className="mt-4 overflow-hidden rounded-2xl border bg-background sm:mt-6">
            <div className="p-5 sm:p-8">
              <div className="mx-auto max-w-4xl">
                <h2 className="font-sans text-xl font-semibold sm:text-2xl">粘贴 JD</h2>
                <Textarea
                  aria-label="JD 原文"
                  value={draft.jdText}
                  onChange={(event) => {
                    setError('')
                    setDraft((current) => ({ ...current, jdText: event.target.value, card: null }))
                  }}
                  placeholder="把完整 JD 粘贴到这里"
                  className="mt-5 h-[min(52dvh,520px)] min-h-72 resize-none overflow-y-auto text-sm leading-6 sm:text-base"
                />
              </div>
            </div>
            <div className="sticky bottom-0 border-t bg-background/95 px-5 py-4 backdrop-blur sm:px-8">
              <div className="mx-auto flex max-w-4xl items-center justify-between gap-3">
                <Button
                  variant="ghost"
                  onClick={() => setDraft((current) => ({ ...current, jdText: sampleJD }))}
                >
                  填入示例
                </Button>
                <Button disabled={!draft.jdText.trim()} onClick={goToClarification}>
                  去澄清需求
                </Button>
              </div>
            </div>
          </main>
        )}

        {draft.step === 'clarification' && (
          <main className="mt-4 flex h-[calc(100dvh-176px)] min-h-[520px] flex-col overflow-hidden rounded-2xl border bg-background sm:mt-6">
            <div className="min-h-0 flex-1 overflow-y-auto p-5 sm:p-8">
              <div className="mx-auto max-w-4xl">
                <div className="flex items-center gap-3">
                  <Button
                    aria-label="返回粘贴 JD"
                    variant="ghost"
                    size="icon"
                    className="-ml-2 shrink-0"
                    onClick={() => setDraft((current) => ({ ...current, step: 'jd' }))}
                  >
                    <ArrowLeft className="size-4" />
                  </Button>
                  <h2 className="font-sans text-xl font-semibold sm:text-2xl">招聘需求澄清</h2>
                  {prefilling && (
                    <span className="ml-auto flex items-center text-sm text-muted-foreground">
                      <LoaderCircle className="mr-1.5 size-4 animate-spin" />
                      AI 正在分析 JD
                    </span>
                  )}
                </div>

                <section className="mt-6 rounded-xl border bg-muted/20 p-4">
                  <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
                    <div className="flex-1">
                      <Label htmlFor="job-definition-model">AI 模型</Label>
                      <Select
                        value={draft.aiModelId ? String(draft.aiModelId) : ''}
                        onValueChange={(value) =>
                          setDraft((current) => ({
                            ...current,
                            aiModelId: Number(value),
                            card: null,
                          }))
                        }
                      >
                        <SelectTrigger id="job-definition-model" className="mt-2 w-full">
                          <SelectValue placeholder="选择可用模型" />
                        </SelectTrigger>
                        <SelectContent>
                          {models.map((item) => (
                            <SelectItem key={item.modelId} value={String(item.modelId)}>
                              {item.displayName || item.name}
                              {item.name === 'qwen3.8-max' ? ' · 深度' : ''}
                              {item.name === 'qwen3.7-plus' ? ' · 较快' : ''}
                              {item.recommended ? ' · 推荐' : ''}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <Button
                      variant="outline"
                      disabled={prefilling || !draft.aiModelId}
                      onClick={() => void runClarificationPrefill(draft.jdText.trim())}
                    >
                      <Sparkles className="mr-2 size-4" />
                      重新生成澄清初稿
                    </Button>
                  </div>
                </section>

                <section className="mt-7 border-t pt-6">
                  <h3 className="font-sans text-sm font-semibold">岗位信息</h3>
                  <div className="mt-3 grid gap-4 sm:grid-cols-2">
                    <div>
                      <Label htmlFor="job-definition-title">岗位名称</Label>
                      <Input
                        id="job-definition-title"
                        className="mt-2"
                        value={draft.title}
                        onChange={(event) =>
                          setDraft((current) => ({
                            ...current,
                            title: event.target.value,
                            card: null,
                          }))
                        }
                      />
                    </div>
                    <div>
                      <Label htmlFor="job-definition-department">部门</Label>
                      <Input
                        id="job-definition-department"
                        className="mt-2"
                        value={draft.department}
                        onChange={(event) =>
                          setDraft((current) => ({
                            ...current,
                            department: event.target.value,
                            card: null,
                          }))
                        }
                      />
                    </div>
                  </div>
                </section>

                <section className="mt-7 border-t pt-6">
                  <h3 className="font-sans text-sm font-semibold">面试负责人</h3>
                  <div className="mt-3 grid gap-4 md:grid-cols-3">
                    {ownerFields.map(({ key, label }) => (
                      <div key={key}>
                        <Label htmlFor={`job-owner-${key}`}>{label}</Label>
                        <Select
                          value={draft.owners[key]?.id ?? ''}
                          onValueChange={(value) => updateOwner(key, value)}
                        >
                          <SelectTrigger id={`job-owner-${key}`} className="mt-2 w-full">
                            <SelectValue placeholder="选择组织成员" />
                          </SelectTrigger>
                          <SelectContent>
                            {members.map((member) => (
                              <SelectItem key={member.id} value={member.id}>
                                {member.name}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>
                    ))}
                  </div>
                </section>

                <section className="mt-7 border-t pt-6">
                  <div className="flex items-center justify-between gap-3">
                    <h3 className="font-sans text-sm font-semibold">需求澄清</h3>
                    <span className="text-xs text-muted-foreground">AI 初稿 · 可修改</span>
                  </div>
                  <div className="mt-4 space-y-6">
                    {questions.map((question, index) => (
                      <div key={question.key}>
                        <Label htmlFor={`clarification-${question.key}`} className="leading-6">
                          {index + 1}. {question.label}
                        </Label>
                        <Textarea
                          id={`clarification-${question.key}`}
                          value={draft.clarification[question.key]}
                          onChange={(event) => updateAnswer(question.key, event.target.value)}
                          placeholder={question.placeholder}
                          className="mt-2 min-h-24 resize-y leading-6"
                        />
                      </div>
                    ))}
                  </div>
                </section>
              </div>
            </div>

            <div className="shrink-0 border-t bg-background px-5 py-4 sm:px-8">
              <div className="mx-auto flex max-w-4xl flex-col gap-3 sm:flex-row sm:items-center sm:justify-end">
                <Button disabled={!canGenerate || busy} onClick={() => void generate()}>
                  {busy ? (
                    <>
                      <LoaderCircle className="mr-2 size-4 animate-spin" />
                      正在生成
                    </>
                  ) : (
                    '生成岗位卡'
                  )}
                </Button>
              </div>
            </div>
          </main>
        )}

        {draft.step === 'card' && draft.card && (
          <JobCardView
            card={draft.card}
            onBack={() => setDraft((current) => ({ ...current, step: 'clarification' }))}
            onPublish={runtime.publishJobCard ? () => void publish() : undefined}
            publishing={busy}
          />
        )}
      </div>

      <Dialog open={generationStartedAt !== null}>
        <DialogContent
          className="max-w-[calc(100vw-2rem)] gap-0 overflow-hidden p-0 sm:max-w-xl"
          showCloseButton={false}
          onEscapeKeyDown={(event) => event.preventDefault()}
          onInteractOutside={(event) => event.preventDefault()}
        >
          <DialogHeader className="border-b px-6 py-5 text-left">
            <DialogTitle>正在生成岗位卡</DialogTitle>
            <DialogDescription>
              使用 {selectedModel?.displayName || selectedModel?.name || 'AI'}
              {selectedModel?.name === 'qwen3.8-max' ? '（深度）' : '（较快）'}
            </DialogDescription>
          </DialogHeader>
          <div role="status" aria-live="polite" className="px-6 py-6">
            <div className="flex items-center justify-between gap-4">
              <p className="text-sm font-medium">
                正在用 {selectedModel?.displayName || selectedModel?.name || 'AI'} 处理
              </p>
              <span className="shrink-0 rounded-full bg-muted px-3 py-1 font-mono text-xs text-muted-foreground">
                已等待 {formatElapsedTime(generationElapsedSeconds)}
              </span>
            </div>
            <ol aria-label="岗位卡生成进度" className="mt-6 space-y-4">
              {generationProgressSteps.map((label, index) => {
                const finished = index < activeGenerationProgress
                const active = index === activeGenerationProgress
                return (
                  <li key={label} className="flex items-center gap-3">
                    <span
                      className={`flex size-7 shrink-0 items-center justify-center rounded-full border ${
                        finished
                          ? 'border-foreground bg-foreground text-background'
                          : active
                            ? 'border-foreground bg-background'
                            : 'border-border text-muted-foreground'
                      }`}
                    >
                      {finished ? (
                        <Check className="size-3.5" />
                      ) : active ? (
                        <LoaderCircle className="size-3.5 animate-spin" />
                      ) : (
                        <span className="size-1.5 rounded-full bg-current" />
                      )}
                    </span>
                    <span className={active ? 'text-sm font-medium' : 'text-sm text-muted-foreground'}>
                      {label}
                    </span>
                  </li>
                )
              })}
            </ol>
            <p className="mt-6 border-t pt-4 text-xs leading-5 text-muted-foreground">
              较快模型也可能需要 1–3 分钟；超过 4 分钟会自动停止，已填内容不会丢失。
            </p>
          </div>
        </DialogContent>
      </Dialog>

      <Sheet open={promptOpen} onOpenChange={setPromptOpen}>
        <SheetContent className="flex !w-[620px] !max-w-[calc(100vw-24px)] flex-col font-sans">
          <SheetHeader className="border-b">
            <SheetTitle className="font-sans">AI 设置</SheetTitle>
          </SheetHeader>
          <div className="flex gap-2 px-4">
            <Button
              size="sm"
              variant={settingsScene === 'clarification' ? 'default' : 'outline'}
              onClick={() => {
                setSettingsScene('clarification')
                setPromptDraft(clarificationPrompt?.content ?? '')
              }}
            >
              澄清预填 · v{clarificationPrompt?.version ?? '—'}
            </Button>
            <Button
              size="sm"
              variant={settingsScene === 'card' ? 'default' : 'outline'}
              onClick={() => {
                setSettingsScene('card')
                setPromptDraft(prompt?.content ?? '')
              }}
            >
              岗位卡生成 · v{prompt?.version ?? '—'}
            </Button>
          </div>
          <div className="min-h-0 flex-1 px-4">
            <Textarea
              aria-label={settingsScene === 'clarification' ? '澄清预填提示词' : '岗位卡生成提示词'}
              value={promptDraft}
              onChange={(event) => setPromptDraft(event.target.value)}
              className="h-full min-h-80 resize-none overflow-y-auto font-mono text-xs leading-5"
            />
          </div>
          <SheetFooter className="border-t sm:flex-row sm:justify-end">
            <Button variant="outline" onClick={() => setPromptOpen(false)}>
              取消
            </Button>
            <Button disabled={busy || !promptDraft.trim()} onClick={() => void savePrompt()}>
              保存新版本
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  )
}
