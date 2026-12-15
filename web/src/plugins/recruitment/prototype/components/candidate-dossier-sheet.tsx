import { useEffect, useMemo, useRef, useState, type ChangeEvent } from 'react'
import {
  ArrowRight,
  CalendarDays,
  Check,
  CheckCircle2,
  Circle,
  FileAudio,
  FileCheck2,
  FileText,
  MessageSquareText,
  LoaderCircle,
  Pause,
  Play,
  Sparkles,
  Speech,
  Upload,
  UserRound,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'sonner'
import { transcribeRecruitmentRecording } from '../../api'
import { TranscriptionModelPicker } from '../../components/transcription-model-picker'
import { nextPrototypeStage, prototypeMemberName, prototypeStages } from '../prototype-data'
import type {
  PrototypeCandidate,
  PrototypeJob,
  PrototypeMember,
  PrototypeScore,
  PrototypeStageRecord,
} from '../prototype-types'
import { availableWeightedScore, scoreProgress } from '../score-utils'
import { MemberSelect } from './member-select'
import { ResumeViewer } from './resume-viewer'
import { ScoreEditor } from './score-editor'

type CandidateDecision = 'advance' | 'hold' | 'reject'

interface CandidateDossierSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  job: PrototypeJob | null
  candidate: PrototypeCandidate | null
  members: PrototypeMember[]
  onSubmit: (candidate: PrototypeCandidate, decision: CandidateDecision) => void
}

const stageLabel = (stage: PrototypeCandidate['stage']) =>
  prototypeStages.find((item) => item.id === stage)?.label ?? ''

const materialIcon = (type: PrototypeStageRecord['materials'][number]['type']) => {
  if (type === 'recording') return FileAudio
  if (type === 'resume') return FileText
  if (type === 'score') return FileCheck2
  return CheckCircle2
}

export const CandidateDossierSheet = ({
  open,
  onOpenChange,
  job,
  candidate,
  members,
  onSubmit,
}: CandidateDossierSheetProps) => {
  const recordingInputRef = useRef<HTMLInputElement>(null)
  const [tab, setTab] = useState('archive')
  const [recording, setRecording] = useState<File | null>(null)
  const [scores, setScores] = useState<Record<string, PrototypeScore>>({})
  const [decision, setDecision] = useState<CandidateDecision>('advance')
  const [reason, setReason] = useState('综合本轮材料和岗位标准，建议进入下一阶段继续核验。')
  const [nextOwnerId, setNextOwnerId] = useState('')
  const [nextDueAt, setNextDueAt] = useState('2026-08-28')
  const [playingRecording, setPlayingRecording] = useState('')
  const [recordingAuthorized, setRecordingAuthorized] = useState(false)
  const [transcriptionModelId, setTranscriptionModelId] = useState('')
  const [billingConfirmed, setBillingConfirmed] = useState(false)
  const [transcript, setTranscript] = useState('')
  const [transcribing, setTranscribing] = useState(false)

  const nextStage = candidate ? nextPrototypeStage(candidate.stage) : null
  const needsInterviewMaterial = Boolean(
    candidate && candidate.stage !== 'resume' && candidate.stage !== 'hired'
  )

  useEffect(() => {
    if (!open || !candidate || !job) return
    setTab('archive')
    setRecording(null)
    setRecordingAuthorized(false)
    setTranscriptionModelId('')
    setBillingConfirmed(false)
    setTranscript(candidate.recordingTranscript ?? '')
    setTranscribing(false)
    setScores(
      Object.fromEntries(
        job.criteria.map((criterion) => [
          criterion.id,
          { ...(candidate.scores[criterion.id] ?? { score: 0, note: '' }) },
        ])
      )
    )
    setDecision('advance')
    setReason(
      candidate.stage === 'resume'
        ? '简历经历与岗位核心要求较匹配，建议进入 HR 一面继续核验。'
        : '结合本轮面试情况，建议进入下一阶段继续核验。'
    )
    setNextOwnerId(
      nextStage && nextStage !== 'resume' ? job.stageOwners[nextStage] : candidate.ownerId
    )
    setNextDueAt('2026-08-28')
    setPlayingRecording('')
  }, [candidate, job, nextStage, open])

  const records = useMemo<PrototypeStageRecord[]>(() => {
    if (!candidate) return []
    if (candidate.stageRecords?.length) return candidate.stageRecords
    return candidate.history.map((item, index) => ({
      id: item.id,
      stage: candidate.stage,
      title: item.title,
      at: item.at,
      ownerName: prototypeMemberName(candidate.ownerId),
      score: index === 0 && candidate.score ? candidate.score : undefined,
      evaluation: item.detail,
      materials: [{ type: 'resume', label: candidate.resume.name }],
    }))
  }, [candidate])

  if (!candidate || !job) return null

  const currentIndex = prototypeStages.findIndex((stage) => stage.id === candidate.stage)
  const currentScore = availableWeightedScore(job.criteria, scores)
  const progress = scoreProgress(job.criteria, scores)

  const handleRecording = (event: ChangeEvent<HTMLInputElement>) => {
    setRecording(event.target.files?.[0] ?? null)
    setRecordingAuthorized(false)
    setTranscriptionModelId('')
    setBillingConfirmed(false)
    setTranscript('')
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
      })
      setTranscript(result.transcript)
      toast.success('录音已转为文字')
    } finally {
      setTranscribing(false)
    }
  }

  const submit = () => {
    if (candidate.stage === 'hired') return
    if (!reason.trim()) {
      toast.error('请填写本轮决定说明')
      return
    }
    if (decision === 'advance' && (!nextStage || !nextOwnerId || !nextDueAt)) {
      toast.error('请选择下一负责人和截止时间')
      return
    }

    const updatedStage = decision === 'advance' && nextStage ? nextStage : candidate.stage
    const recordScore = needsInterviewMaterial
      ? currentScore
      : (candidate.aiScreening?.overallScore ?? candidate.score)
    const nextRecord: PrototypeStageRecord = {
      id: `record-${Date.now()}`,
      stage: candidate.stage,
      title:
        decision === 'advance'
          ? `${stageLabel(candidate.stage)}完成，进入${stageLabel(updatedStage)}`
          : decision === 'hold'
            ? `${stageLabel(candidate.stage)}暂缓`
            : `${stageLabel(candidate.stage)}不通过`,
      at: '刚刚',
      ownerName: prototypeMemberName(candidate.ownerId),
      score: recordScore ?? undefined,
      evaluation: reason.trim(),
      transcript: transcript || candidate.recordingTranscript,
      materials: [
        { type: 'resume', label: candidate.resume.name },
        ...(recording || candidate.recordingName
          ? [
              {
                type: 'recording' as const,
                label: recording?.name ?? candidate.recordingName ?? '',
              },
            ]
          : []),
        ...(recordScore !== null && recordScore !== undefined
          ? [{ type: 'score' as const, label: `岗位评分 ${recordScore.toFixed(1)} 分` }]
          : []),
        {
          type: 'decision' as const,
          label:
            decision === 'advance'
              ? `进入${stageLabel(updatedStage)}`
              : decision === 'hold'
                ? '暂缓推进'
                : '本轮不通过',
        },
      ],
    }

    onSubmit(
      {
        ...candidate,
        stage: updatedStage,
        ownerId: decision === 'advance' ? nextOwnerId : candidate.ownerId,
        dueAt: decision === 'advance' ? nextDueAt : candidate.dueAt,
        recordingName:
          decision === 'advance' ? undefined : (recording?.name ?? candidate.recordingName),
        recordingTranscript:
          decision === 'advance' ? undefined : transcript || candidate.recordingTranscript,
        scores:
          decision === 'advance'
            ? Object.fromEntries(
                job.criteria.map((criterion) => [criterion.id, { score: 0, note: '' }])
              )
            : scores,
        score: recordScore ?? candidate.score,
        stageRecords: [nextRecord, ...records],
        history: [
          {
            id: `history-${Date.now()}`,
            title: nextRecord.title,
            detail: nextRecord.evaluation,
            at: '刚刚',
          },
          ...candidate.history,
        ],
      },
      decision
    )
    onOpenChange(false)
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        overlayClassName="bg-black/15"
        className="!inset-y-3 !right-3 !h-[calc(100%_-_24px)] !w-[calc(100vw_-_32px)] !max-w-[calc(100vw_-_32px)] overflow-y-auto rounded-2xl border font-sans shadow-xl sm:!w-[72vw] sm:!max-w-[720px]"
      >
        <SheetHeader className="border-b">
          <div className="flex flex-wrap items-start gap-3 pr-8">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <SheetTitle className="font-sans text-xl font-semibold">
                  {candidate.name}
                </SheetTitle>
                <Badge variant="outline">{stageLabel(candidate.stage)}</Badge>
                {candidate.aiScreening && (
                  <Badge variant="secondary">
                    AI 建议 {candidate.aiScreening.overallScore.toFixed(1)} 分
                  </Badge>
                )}
              </div>
              <SheetDescription className="mt-1">
                {candidate.currentCompany} · {candidate.currentTitle} · {job.title}
              </SheetDescription>
            </div>
            <div className="ml-auto grid gap-1 text-xs text-muted-foreground sm:text-right">
              <span className="flex items-center gap-1.5 sm:justify-end">
                <UserRound className="size-3.5" />
                当前负责人：{prototypeMemberName(candidate.ownerId)}
              </span>
              <span className="flex items-center gap-1.5 sm:justify-end">
                <CalendarDays className="size-3.5" />
                截止：{candidate.dueAt}
              </span>
            </div>
          </div>

          <ol
            className="mt-4 flex w-full min-w-0 items-center overflow-x-auto pb-1"
            aria-label="候选人招聘进度"
          >
            {prototypeStages.map((stage, index) => {
              const completed = index < currentIndex
              const current = index === currentIndex
              return (
                <li key={stage.id} className="contents">
                  <div className="flex min-w-24 flex-col items-center gap-1 text-center">
                    <span
                      className={`flex size-7 items-center justify-center rounded-full border ${
                        completed
                          ? 'bg-foreground text-background'
                          : current
                            ? 'bg-muted font-semibold'
                            : 'text-muted-foreground'
                      }`}
                    >
                      {completed ? <Check className="size-4" /> : index + 1}
                    </span>
                    <span
                      className={`text-xs ${current ? 'font-medium text-foreground' : 'text-muted-foreground'}`}
                    >
                      {stage.shortLabel}
                    </span>
                  </div>
                  {index < prototypeStages.length - 1 && (
                    <span
                      className={`h-px min-w-8 flex-1 ${completed ? 'bg-foreground' : 'bg-border'}`}
                    />
                  )}
                </li>
              )
            })}
          </ol>
        </SheetHeader>

        <Tabs value={tab} onValueChange={setTab} className="px-4 pb-6">
          <TabsList className="mt-4">
            <TabsTrigger value="archive">完整档案</TabsTrigger>
            <TabsTrigger value="resume">简历</TabsTrigger>
            <TabsTrigger value="task">当前任务</TabsTrigger>
          </TabsList>

          <TabsContent value="archive" className="mt-4 space-y-4">
            {candidate.aiScreening && (
              <Card className="border-dashed shadow-none">
                <CardContent className="p-4">
                  <div className="flex flex-wrap items-center gap-3">
                    <span className="flex size-9 items-center justify-center rounded-xl bg-foreground text-background">
                      <Sparkles className="size-4" />
                    </span>
                    <div>
                      <p className="font-medium">AI 简历初筛</p>
                      <p className="text-xs text-muted-foreground">
                        基于岗位标准 v{job.criteriaVersion}
                      </p>
                    </div>
                    <p className="ml-auto text-2xl font-semibold tabular-nums">
                      {candidate.aiScreening.overallScore.toFixed(1)}
                      <span className="ml-1 text-xs font-normal text-muted-foreground">/ 5</span>
                    </p>
                  </div>
                  <p className="mt-3 text-sm leading-6">{candidate.aiScreening.summary}</p>
                  <div className="mt-3 rounded-lg bg-muted/60 p-3">
                    <div className="flex items-center gap-2 text-xs font-medium">
                      <MessageSquareText className="size-3.5" />
                      招呼话术
                    </div>
                    <p className="mt-1.5 text-sm leading-6 text-muted-foreground">
                      {candidate.aiScreening.greeting}
                    </p>
                  </div>
                </CardContent>
              </Card>
            )}

            <div className="flex items-center gap-2">
              <h3 className="font-semibold">阶段交接与评价</h3>
              <Badge variant="outline" className="font-normal">
                {records.length} 条记录
              </Badge>
            </div>

            <div className="space-y-0">
              {records.map((record, index) => (
                <div key={record.id} className="grid grid-cols-[24px_minmax(0,1fr)] gap-3">
                  <div className="flex flex-col items-center">
                    {index === 0 ? (
                      <CheckCircle2 className="mt-5 size-4" />
                    ) : (
                      <Circle className="mt-5 size-3 text-muted-foreground" />
                    )}
                    {index < records.length - 1 && <span className="my-1 h-full w-px bg-border" />}
                  </div>
                  <Card className="mb-3 shadow-none">
                    <CardContent className="p-4">
                      <div className="flex flex-wrap items-start gap-2">
                        <div>
                          <div className="flex items-center gap-2">
                            <Badge variant="secondary" className="font-normal">
                              {stageLabel(record.stage)}
                            </Badge>
                            <h4 className="text-sm font-medium">{record.title}</h4>
                          </div>
                          <p className="mt-1 text-xs text-muted-foreground">
                            {record.at} · {record.ownerName}
                          </p>
                        </div>
                        {record.score && (
                          <p className="ml-auto text-lg font-semibold tabular-nums">
                            {record.score.toFixed(1)} 分
                          </p>
                        )}
                      </div>
                      <p className="mt-3 text-sm leading-6">{record.evaluation}</p>
                      {record.transcript && (
                        <div className="mt-3 rounded-lg border bg-muted/30 p-3">
                          <p className="mb-1 text-xs font-medium">录音转写</p>
                          <p className="whitespace-pre-wrap text-sm leading-6">
                            {record.transcript}
                          </p>
                        </div>
                      )}
                      <div className="mt-3 flex flex-wrap gap-2 border-t pt-3">
                        {record.materials.map((material) => {
                          const Icon = materialIcon(material.type)
                          const isRecording = material.type === 'recording'
                          const playing = playingRecording === material.label
                          return (
                            <button
                              key={`${material.type}-${material.label}`}
                              type="button"
                              className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs ${
                                isRecording ? 'hover:bg-muted' : 'cursor-default'
                              }`}
                              onClick={() => {
                                if (!isRecording) return
                                setPlayingRecording(playing ? '' : material.label)
                              }}
                            >
                              {isRecording && playing ? (
                                <Pause className="size-3.5" />
                              ) : isRecording ? (
                                <Play className="size-3.5" />
                              ) : (
                                <Icon className="size-3.5" />
                              )}
                              {material.label}
                              {isRecording && <span>{playing ? '· 播放中' : '· 回放'}</span>}
                            </button>
                          )
                        })}
                      </div>
                    </CardContent>
                  </Card>
                </div>
              ))}
            </div>
          </TabsContent>

          <TabsContent value="resume" className="mt-4">
            <ResumeViewer resume={candidate.resume} />
          </TabsContent>

          <TabsContent value="task" className="mt-4 space-y-5">
            {candidate.stage === 'hired' ? (
              <Card className="shadow-none">
                <CardContent className="flex items-center gap-3 py-8">
                  <CheckCircle2 className="size-6" />
                  <div>
                    <p className="font-medium">候选人已进入录用阶段</p>
                    <p className="text-sm text-muted-foreground">档案保留全部材料、评价和决定。</p>
                  </div>
                </CardContent>
              </Card>
            ) : (
              <>
                {needsInterviewMaterial ? (
                  <>
                    <Card
                      role="region"
                      aria-labelledby="candidate-recording-heading"
                      className="gap-0 overflow-hidden py-0 shadow-sm"
                    >
                      <div className="border-b bg-muted/40 p-4">
                        <div className="flex items-center gap-3">
                          <span className="flex size-7 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-semibold">
                            1
                          </span>
                          <h3
                            id="candidate-recording-heading"
                            className="text-sm font-semibold leading-5"
                          >
                            本轮录音（选填）
                          </h3>
                        </div>
                      </div>
                      <CardContent className="p-4">
                        <div className="flex flex-wrap items-center gap-3 rounded-lg border bg-background p-3.5">
                          <FileAudio className="size-5 text-muted-foreground" />
                          <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-medium">
                              {recording?.name ?? candidate.recordingName ?? '尚未上传本轮录音'}
                            </p>
                          </div>
                          <Button
                            variant="outline"
                            onClick={() => recordingInputRef.current?.click()}
                          >
                            <Upload className="mr-2 size-4" />
                            {recording || candidate.recordingName ? '更换录音' : '选择录音'}
                          </Button>
                          <input
                            ref={recordingInputRef}
                            type="file"
                            className="hidden"
                            accept=".mp3,.mp4,.mpeg,.mpga,.m4a,.wav,.webm,audio/*,video/*"
                            onChange={handleRecording}
                          />
                        </div>
                        {recording && (
                          <div className="mt-3 space-y-3">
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
                          </div>
                        )}
                        {(transcript || candidate.recordingTranscript) && (
                          <div className="mt-3 rounded-lg border bg-muted/30 p-3">
                            <p className="mb-2 text-sm font-medium">转写文字</p>
                            <p className="whitespace-pre-wrap text-sm leading-6">
                              {transcript || candidate.recordingTranscript}
                            </p>
                          </div>
                        )}
                      </CardContent>
                    </Card>

                    <Card
                      role="region"
                      aria-labelledby="candidate-score-heading"
                      className="gap-0 overflow-hidden py-0 shadow-sm"
                    >
                      <div className="border-b bg-muted/40 p-4">
                        <div className="flex flex-wrap items-center gap-3">
                          <span className="flex size-7 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-semibold">
                            2
                          </span>
                          <div className="min-w-0">
                            <h3
                              id="candidate-score-heading"
                              className="text-sm font-semibold leading-5"
                            >
                              岗位评分（选填）
                            </h3>
                            <p className="mt-1 text-xs text-muted-foreground">
                              {job.title} · 标准 v{job.criteriaVersion}
                            </p>
                          </div>
                          <div className="ml-auto rounded-lg border bg-background px-3 py-1.5 text-sm">
                            <span className="text-xs text-muted-foreground">综合评分</span>
                            <span className="ml-2 font-semibold tabular-nums">
                              {currentScore?.toFixed(1) ?? '—'}
                            </span>
                          </div>
                        </div>
                        <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                          <span>
                            已评分 {progress.scored}/{progress.total}
                          </span>
                          <span>
                            已填评价 {progress.evaluated}/{progress.total}
                          </span>
                        </div>
                      </div>
                      <CardContent className="p-4">
                        <ScoreEditor
                          criteria={job.criteria}
                          scores={scores}
                          compact
                          onChange={(criterionId, score) =>
                            setScores((current) => ({ ...current, [criterionId]: score }))
                          }
                        />
                      </CardContent>
                    </Card>
                  </>
                ) : (
                  <Card
                    role="region"
                    aria-labelledby="candidate-screening-heading"
                    className="gap-0 overflow-hidden py-0 shadow-sm"
                  >
                    <div className="border-b bg-muted/40 p-4">
                      <div className="flex items-center gap-3">
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-semibold">
                          1
                        </span>
                        <h3
                          id="candidate-screening-heading"
                          className="text-sm font-semibold leading-5"
                        >
                          简历初筛结论
                        </h3>
                      </div>
                    </div>
                    <CardContent className="p-4">
                      <div className="flex items-center gap-3">
                        <FileCheck2 className="size-5" />
                        <div>
                          <p className="font-medium">简历和 AI 初筛已就绪</p>
                          <p className="text-sm text-muted-foreground">
                            HR 核对后决定是否进入 HR 一面。
                          </p>
                        </div>
                        <p className="ml-auto rounded-lg border bg-background px-3 py-1.5 text-sm font-semibold tabular-nums">
                          {(candidate.aiScreening?.overallScore ?? candidate.score).toFixed(1)}
                        </p>
                      </div>
                    </CardContent>
                  </Card>
                )}

                <Card
                  role="region"
                  aria-labelledby="candidate-decision-heading"
                  className="gap-0 overflow-hidden py-0 shadow-sm"
                >
                  <div className="border-b bg-muted/40 p-4">
                    <div className="flex items-center gap-3">
                      <span className="flex size-7 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-semibold">
                        {needsInterviewMaterial ? 3 : 2}
                      </span>
                      <h3
                        id="candidate-decision-heading"
                        className="text-sm font-semibold leading-5"
                      >
                        提交本轮决定
                      </h3>
                    </div>
                  </div>
                  <CardContent className="space-y-4 p-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                      <div className="space-y-2">
                        <Label htmlFor="dossier-decision">本轮结果</Label>
                        <Select
                          value={decision}
                          onValueChange={(value) => setDecision(value as CandidateDecision)}
                        >
                          <SelectTrigger id="dossier-decision">
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectItem value="advance">进入下一阶段</SelectItem>
                            <SelectItem value="hold">暂缓</SelectItem>
                            <SelectItem value="reject">不通过</SelectItem>
                          </SelectContent>
                        </Select>
                      </div>
                      {decision === 'advance' && nextStage && (
                        <div className="space-y-2">
                          <Label>流转到</Label>
                          <div className="flex h-9 items-center rounded-md border bg-muted/40 px-3 text-sm font-medium">
                            {stageLabel(nextStage)}
                          </div>
                        </div>
                      )}
                    </div>
                    <div className="space-y-2">
                      <Label htmlFor="dossier-reason">面试评价与决定说明</Label>
                      <Textarea
                        id="dossier-reason"
                        value={reason}
                        onChange={(event) => setReason(event.target.value)}
                        rows={4}
                      />
                    </div>
                    {decision === 'advance' && nextStage && (
                      <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-2">
                          <Label htmlFor="dossier-next-owner">下一负责人</Label>
                          <MemberSelect
                            id="dossier-next-owner"
                            members={members}
                            value={nextOwnerId}
                            onValueChange={setNextOwnerId}
                          />
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="dossier-next-due">下一任务截止</Label>
                          <Input
                            id="dossier-next-due"
                            type="date"
                            value={nextDueAt}
                            onChange={(event) => setNextDueAt(event.target.value)}
                          />
                        </div>
                      </div>
                    )}
                    <div className="flex justify-end">
                      <Button onClick={submit}>
                        {decision === 'advance' && nextStage
                          ? `提交并进入${stageLabel(nextStage)}`
                          : decision === 'hold'
                            ? '保存暂缓决定'
                            : '确认不通过'}
                        <ArrowRight className="ml-2 size-4" />
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              </>
            )}
          </TabsContent>
        </Tabs>
      </SheetContent>
    </Sheet>
  )
}
