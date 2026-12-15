import { useEffect, useMemo, useRef, useState } from 'react'
import {
  CalendarDays,
  Download,
  FileAudio,
  FileText,
  LoaderCircle,
  Speech,
  Sparkles,
  Settings2,
  Upload,
  UserRound,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import {
  downloadRecruitmentAsset,
  createRecruitmentPromptVersion,
  getRecruitmentAIModels,
  getRecruitmentPromptVersion,
  suggestRecruitmentStageAssessment,
  submitRecruitmentStageAssessment,
  transcribeRecruitmentRecording,
  uploadCandidateContext,
} from '../api'
import type {
  ApplicationStage,
  CandidateDossier,
  ContextAsset,
  DecisionType,
  MemberOption,
  RecruitmentAIModelOption,
  RecruitmentPromptVersion,
  StageAssessmentSuggestion,
  TranscriptSegment,
} from '../types'
import { TranscriptionModelPicker } from '../components/transcription-model-picker'
import { EvaluationHistory } from './evaluation-history'

const stageLabels: Record<ApplicationStage, string> = {
  resume_screening: '简历初筛',
  hr_interview: 'HR 一面',
  business_interview: '业务二面',
  final_interview: '终面',
  final_decision: '录取决定',
  ended: '已结束',
}

const interviewStages: ApplicationStage[] = [
  'hr_interview',
  'business_interview',
  'final_interview',
]

const decisionLabels: Partial<Record<DecisionType, string>> = {
  advance: '进入下一阶段',
  hold: '暂缓',
  reject: '淘汰',
  no_show: '未到场',
  candidate_withdrew: '候选人退出',
  offer_intent: '拟录用',
  terminate: '终止招聘流程',
}

const outcomeLabels: Record<string, string> = {
  rejected: '已淘汰',
  no_show: '未到场',
  candidate_withdrew: '候选人退出',
  offer_intent: '拟录用',
  terminated: '已终止',
}

const formatTimecode = (milliseconds: number) => {
  const seconds = Math.max(0, Math.floor(milliseconds / 1000))
  return `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`
}

const TranscriptBlock = ({
  transcript,
  segments,
}: {
  transcript?: string
  segments?: TranscriptSegment[] | null
}) => {
  const usableSegments = (segments ?? []).filter((item) => item.text.trim())
  const hasSpeakers = usableSegments.some((item) => item.speakerId !== undefined)
  const speakerNumbers = new Map<number, number>()
  usableSegments.forEach((item) => {
    if (item.speakerId !== undefined && !speakerNumbers.has(item.speakerId)) {
      speakerNumbers.set(item.speakerId, speakerNumbers.size + 1)
    }
  })
  if (!transcript && usableSegments.length === 0) return null
  if (!hasSpeakers) {
    return (
      <div className="space-y-2">
        <Badge variant="outline">当前转写未返回发言人区分</Badge>
        <p className="whitespace-pre-wrap text-sm leading-6">{transcript}</p>
      </div>
    )
  }
  return (
    <div className="space-y-2">
      {usableSegments.map((segment, index) => (
        <div
          key={`${segment.startMs}-${segment.endMs}-${index}`}
          className={`rounded-lg border px-3 py-2.5 ${
            segment.speakerId === undefined
              ? 'bg-muted/20'
              : (speakerNumbers.get(segment.speakerId) ?? 1) % 2 === 1
                ? 'bg-blue-50/60'
                : 'bg-amber-50/60'
          }`}
        >
          <div className="mb-1.5 flex items-center gap-2 text-xs font-medium">
            <Badge variant="secondary">
              {segment.speakerId === undefined
                ? '发言人未识别'
                : `发言人 ${speakerNumbers.get(segment.speakerId)}`}
            </Badge>
            <span className="text-muted-foreground">{formatTimecode(segment.startMs)}</span>
          </div>
          <p className="whitespace-pre-wrap text-sm leading-6">{segment.text}</p>
        </div>
      ))}
    </div>
  )
}

interface CandidateDossierSheetProps {
  open: boolean
  dossier: CandidateDossier | null
  members: MemberOption[]
  loading: boolean
  intendedStage?: ApplicationStage
  onOpenChange: (open: boolean) => void
  onSubmitted: (dossier: CandidateDossier) => void
}

export const CandidateDossierSheet = ({
  open,
  dossier,
  members,
  loading,
  intendedStage,
  onOpenChange,
  onSubmitted,
}: CandidateDossierSheetProps) => {
  const recordingRef = useRef<HTMLInputElement>(null)
  const [tab, setTab] = useState('archive')
  const [scores, setScores] = useState<Record<number, { score: number; note: string }>>({})
  const [decision, setDecision] = useState<DecisionType>('advance')
  const [overallNote, setOverallNote] = useState('')
  const [nextOwnerId, setNextOwnerId] = useState('')
  const [nextDueAt, setNextDueAt] = useState('')
  const [recording, setRecording] = useState<File | null>(null)
  const [recordingAuthorized, setRecordingAuthorized] = useState(false)
  const [transcriptionModelId, setTranscriptionModelId] = useState('')
  const [billingConfirmed, setBillingConfirmed] = useState(false)
  const [uploadedRecording, setUploadedRecording] = useState<ContextAsset | null>(null)
  const [transcript, setTranscript] = useState('')
  const [transcribing, setTranscribing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [assetURL, setAssetURL] = useState('')
  const [assessmentModels, setAssessmentModels] = useState<RecruitmentAIModelOption[]>([])
  const [assessmentModelId, setAssessmentModelId] = useState('')
  const [assessmentPrompt, setAssessmentPrompt] = useState<RecruitmentPromptVersion | null>(null)
  const [assessmentPromptDraft, setAssessmentPromptDraft] = useState('')
  const [assessmentPromptOpen, setAssessmentPromptOpen] = useState(false)
  const [assessmentAnalyzing, setAssessmentAnalyzing] = useState(false)
  const [aiSuggestion, setAISuggestion] = useState<StageAssessmentSuggestion | null>(null)

  useEffect(() => {
    if (!open || !dossier) return
    setScores(
      Object.fromEntries(
        dossier.criteria.map(({ criterion }) => [criterion.ID, { score: 0, note: '' }])
      )
    )
    setDecision(dossier.application.stage === 'final_decision' ? 'offer_intent' : 'advance')
    setOverallNote('')
    setNextOwnerId('')
    const tomorrow = new Date(Date.now() + 24 * 60 * 60 * 1000)
    setNextDueAt(tomorrow.toISOString().slice(0, 16))
    setRecording(null)
    setRecordingAuthorized(false)
    setTranscriptionModelId('')
    setBillingConfirmed(false)
    setUploadedRecording(null)
    setTranscript('')
    setTranscribing(false)
    setAssetURL('')
    setAISuggestion(null)
    setTab(intendedStage ? 'assessment' : 'archive')
  }, [dossier, intendedStage, open])

  useEffect(() => {
    if (!open) return
    let active = true
    void Promise.all([
      getRecruitmentAIModels('interview_assessment'),
      getRecruitmentPromptVersion('interview_assessment'),
    ]).then(([models, prompt]) => {
      if (!active) return
      setAssessmentModels(models)
      const preferred = models.find((item) => item.recommended) ?? models[0]
      setAssessmentModelId(preferred ? String(preferred.modelId) : '')
      setAssessmentPrompt(prompt)
      setAssessmentPromptDraft(prompt.content)
    })
    return () => {
      active = false
    }
  }, [open])

  useEffect(
    () => () => {
      if (assetURL) URL.revokeObjectURL(assetURL)
    },
    [assetURL]
  )

  const totalScore = useMemo(() => {
    if (!dossier) return 0
    let weight = 0
    let sum = 0
    for (const { criterion } of dossier.criteria) {
      const score = scores[criterion.ID]?.score ?? 0
      if (!score) continue
      const itemWeight = criterion.weight ?? 0
      weight += itemWeight
      sum += score * itemWeight
    }
    if (weight > 0) return sum / weight
    const values = Object.values(scores)
      .map((item) => item.score)
      .filter(Boolean)
    return values.length ? values.reduce((a, b) => a + b, 0) / values.length : 0
  }, [dossier, scores])

  if (!dossier) {
    return (
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent overlayClassName="bg-black/15" className="!w-[52vw] !max-w-[780px] font-sans">
          {loading && (
            <div className="flex h-full items-center justify-center">
              <LoaderCircle className="size-6 animate-spin" />
            </div>
          )}
        </SheetContent>
      </Sheet>
    )
  }

  const { application, candidate, job } = dossier
  const needsRecording = interviewStages.includes(application.stage)
  const existingRecording = dossier.assets.find(
    (asset) =>
      asset.type === 'recording' &&
      (asset.stage === application.stage || asset.round === application.stage)
  )
  const openAsset = async (id: number, type: 'resume' | 'recording' | 'other', name: string) => {
    setBusy(true)
    try {
      const blob = await downloadRecruitmentAsset('context', id)
      if (assetURL) URL.revokeObjectURL(assetURL)
      const url = URL.createObjectURL(blob)
      setAssetURL(url)
      if (type !== 'recording') {
        const anchor = document.createElement('a')
        anchor.href = url
        anchor.download = name
        anchor.click()
      }
    } finally {
      setBusy(false)
    }
  }

  const submit = async () => {
    setBusy(true)
    try {
      if (recording && !uploadedRecording && recordingAuthorized) {
        const asset = await uploadCandidateContext({
          applicationId: application.ID,
          type: 'recording',
          round: application.stage,
          authorized: true,
          file: recording,
        })
        setUploadedRecording(asset)
      }
      const updated = await submitRecruitmentStageAssessment({
        applicationId: application.ID,
        expectedStage: application.stage,
        expectedVersion: application.version,
        overallNote: overallNote.trim(),
        scores: dossier.criteria.flatMap(({ criterion }) => {
          const current = scores[criterion.ID]
          return current?.score
            ? [{ criterionId: criterion.ID, score: current.score, note: current.note.trim() }]
            : []
        }),
        decision,
        nextOwnerId: nextOwnerId ? Number(nextOwnerId) : undefined,
        nextDueAt: decision === 'advance' && nextDueAt ? new Date(nextDueAt).toISOString() : null,
      })
      toast.success(`已保存人工评价，候选人状态：${decisionLabels[decision] ?? decision}`)
      onSubmitted(updated)
      onOpenChange(false)
    } finally {
      setBusy(false)
    }
  }

  const transcribe = async () => {
    if (!recording || !recordingAuthorized || !billingConfirmed || !transcriptionModelId) return
    setTranscribing(true)
    try {
      const result = await transcribeRecruitmentRecording({
        file: recording,
        authorized: true,
        billingConfirmed: true,
        modelId: Number(transcriptionModelId),
        applicationId: application.ID,
        round: application.stage,
      })
      setTranscript(result.transcript)
      setUploadedRecording(result.asset ?? null)
      toast.success('录音已转为文字并归档')
    } finally {
      setTranscribing(false)
    }
  }

  const analyzeInterview = async () => {
    if (!assessmentModelId || !assessmentPrompt) return
    setAssessmentAnalyzing(true)
    try {
      const result = await suggestRecruitmentStageAssessment({
        applicationId: application.ID,
        expectedStage: application.stage,
        modelId: Number(assessmentModelId),
        prompt: { version: assessmentPrompt.version, content: assessmentPrompt.content },
      })
      setAISuggestion(result)
      toast.success('AI 评价已独立保存，人工评价不会被覆盖')
    } finally {
      setAssessmentAnalyzing(false)
    }
  }

  const saveAssessmentPrompt = async () => {
    if (!assessmentPromptDraft.trim()) return
    setBusy(true)
    try {
      const saved = await createRecruitmentPromptVersion({
        scene: 'interview_assessment',
        content: assessmentPromptDraft.trim(),
      })
      setAssessmentPrompt(saved)
      setAssessmentPromptDraft(saved.content)
      setAssessmentPromptOpen(false)
      toast.success(`面试分析提示词已保存为 v${saved.version}`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        overlayClassName="bg-black/15"
        className="!inset-y-3 !right-3 !h-[calc(100%_-_24px)] !w-[calc(100vw_-_32px)] !max-w-[calc(100vw_-_32px)] overflow-hidden rounded-2xl border font-sans sm:!w-[52vw] sm:!max-w-[780px]"
      >
        <SheetHeader className="border-b px-5 py-4">
          <div className="flex flex-wrap items-start gap-3 pr-8">
            <div>
              <div className="flex items-center gap-2">
                <SheetTitle className="text-xl">{candidate.name}</SheetTitle>
                <Badge variant="outline">{stageLabels[application.stage]}</Badge>
                {application.stage === 'ended' && application.finalOutcome && (
                  <Badge variant="secondary">
                    {outcomeLabels[application.finalOutcome] ?? application.finalOutcome}
                  </Badge>
                )}
                {dossier.resumeAnalysis?.aiOverallScore !== null &&
                  dossier.resumeAnalysis?.aiOverallScore !== undefined && (
                    <Badge variant="secondary">
                      AI 建议 {dossier.resumeAnalysis.aiOverallScore.toFixed(1)} 分
                    </Badge>
                  )}
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {[candidate.currentCompany, candidate.currentTitle, job.title]
                  .filter(Boolean)
                  .join(' · ')}
              </p>
            </div>
            <div className="ml-auto space-y-1 text-xs text-muted-foreground">
              <p className="flex items-center gap-1.5">
                <UserRound className="size-3.5" />
                {application.ownerName || '待分配'}
              </p>
              <p className="flex items-center gap-1.5">
                <CalendarDays className="size-3.5" />
                {application.dueAt
                  ? new Date(application.dueAt).toLocaleString('zh-CN')
                  : '未设截止'}
              </p>
            </div>
          </div>
        </SheetHeader>

        <Tabs value={tab} onValueChange={setTab} className="min-h-0 flex-1 px-5">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="archive">完整档案</TabsTrigger>
            <TabsTrigger value="assessment" disabled={application.stage === 'ended'}>
              {application.stage === 'ended' ? '流程已结束' : '本轮评价与流转'}
            </TabsTrigger>
          </TabsList>
          <TabsContent
            value="archive"
            className="h-[calc(100dvh-166px)] space-y-4 overflow-y-auto pb-6 pt-4"
          >
            <section className="rounded-xl border bg-card">
              <div className="flex items-center gap-2 border-b px-4 py-3">
                <Sparkles className="size-4" />
                <h2 className="font-semibold">AI 简历初筛</h2>
                {dossier.resumeAnalysis && (
                  <Badge variant="secondary" className="ml-auto">
                    {dossier.resumeAnalysis.aiOverallScore?.toFixed(1) ?? '—'} / 5
                  </Badge>
                )}
              </div>
              {dossier.resumeAnalysis ? (
                <div className="space-y-3 px-4 py-3 text-sm leading-6">
                  <p>{dossier.resumeAnalysis.aiSummary || '待初筛'}</p>
                  {dossier.resumeAnalysis.greeting && (
                    <p className="rounded-lg border bg-muted/20 p-3">
                      <span className="font-medium">打招呼话术：</span>
                      {dossier.resumeAnalysis.greeting}
                    </p>
                  )}
                  {dossier.resumeAnalysis.parsedText && (
                    <details className="rounded-lg border bg-muted/20 p-3">
                      <summary className="cursor-pointer font-medium">简历文字解析</summary>
                      <p className="mt-3 max-h-64 overflow-y-auto whitespace-pre-wrap">
                        {dossier.resumeAnalysis.parsedText}
                      </p>
                    </details>
                  )}
                </div>
              ) : (
                <p className="px-4 py-5 text-sm text-muted-foreground">尚无 AI 简历初筛记录</p>
              )}
            </section>
            <section className="rounded-xl border bg-card">
              <div className="flex items-center gap-2 border-b px-4 py-3">
                <h2 className="font-semibold">面试评价记录</h2>
                <Badge variant="outline">AI 与人工分开保存</Badge>
              </div>
              <div className="space-y-3 p-4">
                <EvaluationHistory
                  criteria={dossier.criteria}
                  aiAssessments={dossier.aiAssessments ?? []}
                  humanAssessments={dossier.assessments}
                  members={members}
                />
              </div>
            </section>
            <section className="rounded-xl border bg-card">
              <h2 className="border-b px-4 py-3 font-semibold">交接材料</h2>
              <div className="divide-y">
                {dossier.assets.map((asset) => (
                  <div key={asset.ID} className="space-y-3 px-4 py-3">
                    <div className="flex items-center gap-3">
                      {asset.type === 'recording' ? (
                        <FileAudio className="size-5" />
                      ) : (
                        <FileText className="size-5" />
                      )}
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-medium">{asset.name}</p>
                        <p className="text-xs text-muted-foreground">
                          {asset.stage ? stageLabels[asset.stage] : asset.round}
                        </p>
                      </div>
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={busy}
                        onClick={() =>
                          openAsset(
                            asset.ID,
                            asset.type === 'recording'
                              ? 'recording'
                              : asset.type === 'resume'
                                ? 'resume'
                                : 'other',
                            asset.name
                          )
                        }
                      >
                        <Download className="mr-2 size-4" />
                        打开
                      </Button>
                    </div>
                    {asset.transcript && (
                      <details className="rounded-lg border bg-muted/20 p-3">
                        <summary className="cursor-pointer text-sm font-medium">
                          查看按发言人区分的转写
                        </summary>
                        <div className="mt-3">
                          <TranscriptBlock
                            transcript={asset.transcript}
                            segments={asset.transcriptSegments}
                          />
                        </div>
                      </details>
                    )}
                  </div>
                ))}
                {dossier.assets.length === 0 && (
                  <p className="px-4 py-6 text-sm text-muted-foreground">尚无交接材料</p>
                )}
              </div>
              {assetURL && (
                <audio controls src={assetURL} className="mx-4 mb-4 w-[calc(100%-32px)]" />
              )}
            </section>
          </TabsContent>

          <TabsContent
            value="assessment"
            className="h-[calc(100dvh-166px)] space-y-4 overflow-y-auto pb-28 pt-4"
          >
            {intendedStage && (
              <div className="rounded-xl border bg-muted/30 px-4 py-3 text-sm">
                拖动目标：{stageLabels[intendedStage]}。可补充录音和评价，也可直接提交流转。
              </div>
            )}
            <section className="space-y-3 rounded-xl border-2 border-slate-300 bg-card p-4">
              <div>
                <h2 className="font-semibold">本轮状态与流转</h2>
                <p className="mt-1 text-xs text-muted-foreground">
                  当前：{stageLabels[application.stage]}。评分、评价和录音都是选填，不会阻塞流转。
                </p>
              </div>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                {[
                  {
                    value: application.stage === 'final_decision' ? 'offer_intent' : 'advance',
                    label: application.stage === 'final_decision' ? '拟录用' : '进入下一阶段',
                  },
                  { value: 'hold', label: '暂缓' },
                  { value: 'reject', label: '淘汰' },
                  { value: 'terminate', label: '终止招聘流程' },
                  { value: 'no_show', label: '未到场' },
                  { value: 'candidate_withdrew', label: '候选人退出' },
                ].map((option) => (
                  <Button
                    key={option.value}
                    type="button"
                    variant={decision === option.value ? 'default' : 'outline'}
                    className="h-auto min-h-10 whitespace-normal"
                    aria-pressed={decision === option.value}
                    onClick={() => setDecision(option.value as DecisionType)}
                  >
                    {option.label}
                  </Button>
                ))}
              </div>
            </section>
            {needsRecording && (
              <section className="space-y-3 rounded-xl border bg-card p-4">
                <div className="flex items-center gap-2">
                  <FileAudio className="size-5" />
                  <h2 className="font-semibold">本轮录音（选填）</h2>
                  {(existingRecording || uploadedRecording) && (
                    <Badge variant="secondary">已归档</Badge>
                  )}
                </div>
                {!existingRecording && !uploadedRecording && (
                  <>
                    <input
                      ref={recordingRef}
                      type="file"
                      accept=".mp3,.mp4,.mpeg,.mpga,.m4a,.wav,.webm,audio/*,video/*"
                      className="hidden"
                      onChange={(event) => {
                        setRecording(event.target.files?.[0] ?? null)
                        setRecordingAuthorized(false)
                        setTranscriptionModelId('')
                        setBillingConfirmed(false)
                      }}
                    />
                    <Button
                      variant="outline"
                      className="w-full"
                      onClick={() => recordingRef.current?.click()}
                    >
                      <Upload className="mr-2 size-4" />
                      {recording?.name ?? '选择面试录音'}
                    </Button>
                    {recording && (
                      <>
                        <TranscriptionModelPicker
                          selectedModelId={transcriptionModelId}
                          recordingAuthorized={recordingAuthorized}
                          billingConfirmed={billingConfirmed}
                          onModelChange={setTranscriptionModelId}
                          onRecordingAuthorizedChange={setRecordingAuthorized}
                          onBillingConfirmedChange={setBillingConfirmed}
                        />
                        <Button
                          type="button"
                          variant="secondary"
                          disabled={
                            !recordingAuthorized ||
                            !billingConfirmed ||
                            !transcriptionModelId ||
                            transcribing
                          }
                          onClick={() => void transcribe()}
                        >
                          {transcribing ? (
                            <LoaderCircle className="mr-2 size-4 animate-spin" />
                          ) : (
                            <Speech className="mr-2 size-4" />
                          )}
                          {transcribing ? '正在转文字…' : '一键转文字'}
                        </Button>
                      </>
                    )}
                  </>
                )}
                {(transcript || existingRecording?.transcript || uploadedRecording?.transcript) && (
                  <div className="rounded-lg border bg-muted/20 p-3">
                    <p className="mb-2 text-sm font-medium">按发言人区分的转写</p>
                    <TranscriptBlock
                      transcript={
                        transcript || uploadedRecording?.transcript || existingRecording?.transcript
                      }
                      segments={
                        uploadedRecording?.transcriptSegments ||
                        existingRecording?.transcriptSegments
                      }
                    />
                  </div>
                )}
              </section>
            )}

            <section className="space-y-3 rounded-xl border bg-card p-4">
              <div className="flex flex-wrap items-center gap-2">
                <div className="mr-auto">
                  <h2 className="font-semibold">AI 面试分析</h2>
                  <p className="mt-1 text-xs text-muted-foreground">
                    读取岗位标准、简历和已转写录音，生成可修改草稿
                  </p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setAssessmentPromptOpen(true)}
                >
                  <Settings2 className="mr-1.5 size-4" />
                  提示词 · v{assessmentPrompt?.version ?? '—'}
                </Button>
              </div>
              <Select value={assessmentModelId} onValueChange={setAssessmentModelId}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="选择分析模型" />
                </SelectTrigger>
                <SelectContent>
                  {assessmentModels.map((item) => (
                    <SelectItem key={item.modelId} value={String(item.modelId)}>
                      {item.displayName || item.name}
                      {item.recommended ? ' · 推荐' : ''}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button
                type="button"
                className="w-full"
                variant="secondary"
                disabled={!assessmentModelId || !assessmentPrompt || assessmentAnalyzing}
                onClick={() => void analyzeInterview()}
              >
                {assessmentAnalyzing ? (
                  <LoaderCircle className="mr-2 size-4 animate-spin" />
                ) : (
                  <Sparkles className="mr-2 size-4" />
                )}
                {assessmentAnalyzing ? '正在分析本轮材料…' : 'AI 分析本轮材料'}
              </Button>
              {aiSuggestion && (
                <div className="space-y-3 rounded-xl border border-violet-200 bg-violet-50/50 p-3.5 text-sm">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge className="bg-violet-700 text-white hover:bg-violet-700">AI 评价</Badge>
                    <span className="font-semibold tabular-nums">
                      {aiSuggestion.totalScore.toFixed(1)} 分
                    </span>
                    <Badge variant="secondary">
                      AI 建议：{decisionLabels[aiSuggestion.decision]}
                    </Badge>
                    <span className="ml-auto text-xs text-muted-foreground">
                      {aiSuggestion.modelName}
                    </span>
                  </div>
                  <p className="leading-6">{aiSuggestion.summary}</p>
                  <div className="space-y-2">
                    {aiSuggestion.criterionScores.map((item) => (
                      <div
                        key={item.criterionId}
                        className="rounded-lg border bg-background/80 px-3 py-2"
                      >
                        <div className="flex gap-2 font-medium">
                          <span>
                            {dossier.criteria.find(
                              ({ criterion }) => criterion.ID === item.criterionId
                            )?.criterion.label ?? '岗位标准'}
                          </span>
                          <span className="ml-auto">AI {item.score} 分</span>
                        </div>
                        <p className="mt-1 text-muted-foreground">{item.note}</p>
                      </div>
                    ))}
                  </div>
                  {aiSuggestion.followUpQuestions.length > 0 && (
                    <div>
                      <p className="font-medium">建议补问</p>
                      <ul className="mt-1 list-disc space-y-1 pl-5 text-muted-foreground">
                        {aiSuggestion.followUpQuestions.map((question) => (
                          <li key={question}>{question}</li>
                        ))}
                      </ul>
                    </div>
                  )}
                  <p className="text-xs text-muted-foreground">
                    AI 结果已独立归档，下方人工评分保持独立。
                  </p>
                </div>
              )}
            </section>

            <section className="rounded-xl border bg-card">
              <div className="flex items-center border-b px-4 py-3">
                <div>
                  <h2 className="font-semibold">人工面试评价（选填）</h2>
                  <p className="mt-1 text-xs text-muted-foreground">
                    由当前面试官填写，与 AI 评价分开保存
                  </p>
                </div>
                <span className="ml-auto text-lg font-semibold tabular-nums">
                  {totalScore ? totalScore.toFixed(1) : '—'} / 5
                </span>
              </div>
              <div className="divide-y">
                {dossier.criteria.map(({ criterion }) => {
                  const current = scores[criterion.ID] ?? { score: 0, note: '' }
                  return (
                    <article key={criterion.ID} className="space-y-3 p-4">
                      <div className="flex flex-wrap items-center gap-2">
                        <h3 className="font-semibold">{criterion.label}</h3>
                        <Badge variant="outline">{criterion.weight ?? 0}%</Badge>
                        <div className="ml-auto flex gap-1">
                          {[1, 2, 3, 4, 5].map((score) => (
                            <Button
                              key={score}
                              type="button"
                              size="icon"
                              variant={current.score === score ? 'default' : 'outline'}
                              className="size-9"
                              onClick={() =>
                                setScores((all) => ({
                                  ...all,
                                  [criterion.ID]: { ...current, score },
                                }))
                              }
                            >
                              {score}
                            </Button>
                          ))}
                        </div>
                      </div>
                      <p className="text-sm text-muted-foreground">{criterion.description}</p>
                      <div className="grid grid-cols-3 divide-x rounded-lg border bg-muted/20 text-xs">
                        <div className="p-2">
                          <strong>1 分</strong>
                          <p className="mt-1 text-muted-foreground">{criterion.anchorLow}</p>
                        </div>
                        <div className="p-2">
                          <strong>3 分</strong>
                          <p className="mt-1 text-muted-foreground">{criterion.anchorMedium}</p>
                        </div>
                        <div className="p-2">
                          <strong>5 分</strong>
                          <p className="mt-1 text-muted-foreground">{criterion.anchorHigh}</p>
                        </div>
                      </div>
                      <Textarea
                        value={current.note}
                        placeholder="写下支撑这个分数的事实"
                        onChange={(event) =>
                          setScores((all) => ({
                            ...all,
                            [criterion.ID]: { ...current, note: event.target.value },
                          }))
                        }
                      />
                    </article>
                  )
                })}
              </div>
              <div className="border-t p-4">
                <Label htmlFor="overall-note">面试官综合评价（选填）</Label>
                <Textarea
                  id="overall-note"
                  className="mt-1.5 min-h-24"
                  value={overallNote}
                  onChange={(event) => setOverallNote(event.target.value)}
                />
              </div>
            </section>

            {decision === 'advance' && (
              <section className="space-y-3 rounded-xl border bg-card p-4">
                <h2 className="font-semibold">下一阶段交接</h2>
                <div className="grid gap-3 sm:grid-cols-2">
                  <div>
                    <Label>下一负责人</Label>
                    <Select value={nextOwnerId} onValueChange={setNextOwnerId}>
                      <SelectTrigger className="mt-1.5 w-full">
                        <SelectValue placeholder="默认使用岗位看板配置" />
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
                  <div>
                    <Label htmlFor="next-due">下一任务截止</Label>
                    <Input
                      id="next-due"
                      className="mt-1.5"
                      type="datetime-local"
                      value={nextDueAt}
                      onChange={(event) => setNextDueAt(event.target.value)}
                    />
                  </div>
                </div>
              </section>
            )}
          </TabsContent>
        </Tabs>

        {tab === 'assessment' && application.stage !== 'ended' && (
          <SheetFooter className="absolute inset-x-0 bottom-0 border-t bg-background/95 px-5 py-4 backdrop-blur sm:flex-row sm:justify-end">
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button disabled={busy || transcribing} onClick={submit}>
              {busy && <LoaderCircle className="mr-2 size-4 animate-spin" />}
              {decision === 'advance'
                ? '确认进入下一阶段'
                : decision === 'offer_intent'
                  ? '确认拟录用'
                  : `确认${decisionLabels[decision] ?? '并保存'}`}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
      <Dialog open={assessmentPromptOpen} onOpenChange={setAssessmentPromptOpen}>
        <DialogContent className="max-w-2xl font-sans">
          <DialogHeader>
            <DialogTitle>面试分析提示词 · v{assessmentPrompt?.version ?? '—'}</DialogTitle>
          </DialogHeader>
          <Textarea
            className="min-h-[360px] font-mono text-sm"
            value={assessmentPromptDraft}
            onChange={(event) => setAssessmentPromptDraft(event.target.value)}
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setAssessmentPromptOpen(false)}>
              取消
            </Button>
            <Button
              disabled={busy || !assessmentPromptDraft.trim()}
              onClick={() => void saveAssessmentPrompt()}
            >
              保存新版本
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </Sheet>
  )
}
