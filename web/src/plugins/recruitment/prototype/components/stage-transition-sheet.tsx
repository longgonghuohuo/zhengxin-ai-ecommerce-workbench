import { useEffect, useRef, useState, type ChangeEvent } from 'react'
import {
  ArrowRight,
  CheckCircle2,
  FileAudio,
  FileText,
  ListChecks,
  LoaderCircle,
  Speech,
  Upload,
  UserRound,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { toast } from 'sonner'
import { transcribeRecruitmentRecording } from '../../api'
import { TranscriptionModelPicker } from '../../components/transcription-model-picker'
import { prototypeMemberName, prototypeStages } from '../prototype-data'
import type {
  PrototypeCandidate,
  PrototypeJob,
  PrototypeMember,
  PrototypeScore,
  PrototypeStage,
  PrototypeStageRecord,
} from '../prototype-types'
import { availableWeightedScore, scoreProgress } from '../score-utils'
import { MemberSelect } from './member-select'
import { ScoreEditor } from './score-editor'

interface StageTransitionSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  candidate: PrototypeCandidate | null
  toStage: PrototypeStage | null
  job: PrototypeJob | null
  members: PrototypeMember[]
  onConfirm: (candidate: PrototypeCandidate) => void
}

const stageLabel = (stage?: PrototypeStage | null) =>
  prototypeStages.find((item) => item.id === stage)?.label ?? ''

export const StageTransitionSheet = ({
  open,
  onOpenChange,
  candidate,
  toStage,
  job,
  members,
  onConfirm,
}: StageTransitionSheetProps) => {
  const recordingInputRef = useRef<HTMLInputElement>(null)
  const [recording, setRecording] = useState<File | null>(null)
  const [scores, setScores] = useState<Record<string, PrototypeScore>>({})
  const [reason, setReason] = useState('')
  const [ownerId, setOwnerId] = useState('')
  const [dueAt, setDueAt] = useState('2026-08-28')
  const [recordingAuthorized, setRecordingAuthorized] = useState(false)
  const [transcriptionModelId, setTranscriptionModelId] = useState('')
  const [billingConfirmed, setBillingConfirmed] = useState(false)
  const [transcript, setTranscript] = useState('')
  const [transcribing, setTranscribing] = useState(false)

  useEffect(() => {
    if (!open || !candidate || !job || !toStage) return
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
    setReason(
      candidate.stage === 'resume'
        ? '简历与岗位要求匹配，建议进入 HR 一面。'
        : '结合本轮面试情况，建议进入下一阶段继续核验。'
    )
    setOwnerId(toStage === 'resume' ? job.ownerId : job.stageOwners[toStage])
    setDueAt('2026-08-28')
  }, [candidate, job, open, toStage])

  if (!candidate || !job || !toStage) return null

  const needsInterviewMaterial = candidate.stage !== 'resume'
  const hasResume = Boolean(candidate.resume.name && candidate.resume.parsedText)
  const progress = scoreProgress(job.criteria, scores)
  const hasRecording = Boolean(recording || candidate.recordingName)
  const hasScores = progress.scored > 0
  const ready = hasResume && Boolean(reason.trim() && ownerId && dueAt)
  const missingItems = [
    ...(!hasResume ? ['简历材料'] : []),
    ...(!reason.trim() ? ['流转说明'] : []),
    ...(!ownerId ? ['下一负责人'] : []),
    ...(!dueAt ? ['下一任务截止时间'] : []),
  ]
  const readinessText = ready
    ? `信息已齐全，可以进入${stageLabel(toStage)}`
    : `还需完成 ${missingItems.join('、')}`

  const checks = needsInterviewMaterial
    ? [
        { label: '本轮录音', done: hasRecording, optional: true, icon: FileAudio },
        { label: '岗位评分', done: hasScores, optional: true, icon: ListChecks },
        { label: '流转说明', done: Boolean(reason.trim()), icon: CheckCircle2 },
        { label: '下个任务', done: Boolean(ownerId && dueAt), icon: UserRound },
      ]
    : [
        { label: '简历材料', done: hasResume, icon: FileText },
        { label: '初筛结论', done: Boolean(reason.trim()), icon: CheckCircle2 },
        { label: '下个任务', done: Boolean(ownerId && dueAt), icon: UserRound },
      ]

  const handleRecording = (event: ChangeEvent<HTMLInputElement>) => {
    setRecording(event.target.files?.[0] ?? null)
    setTranscript('')
    setRecordingAuthorized(false)
    setTranscriptionModelId('')
    setBillingConfirmed(false)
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

  const confirm = () => {
    if (!ready) {
      toast.error(readinessText)
      return
    }
    const recordScore = needsInterviewMaterial
      ? availableWeightedScore(job.criteria, scores)
      : (candidate.aiScreening?.overallScore ?? candidate.score)
    const nextRecord: PrototypeStageRecord = {
      id: `record-${Date.now()}`,
      stage: candidate.stage,
      title: `${stageLabel(candidate.stage)}完成，进入${stageLabel(toStage)}`,
      at: '刚刚',
      ownerName: prototypeMemberName(candidate.ownerId),
      score: recordScore ?? undefined,
      evaluation: reason.trim(),
      transcript: transcript || candidate.recordingTranscript,
      materials: [
        { type: 'resume', label: candidate.resume.name },
        ...(needsInterviewMaterial && (recording || candidate.recordingName)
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
        { type: 'decision', label: `进入${stageLabel(toStage)}` },
      ],
    }
    onConfirm({
      ...candidate,
      stage: toStage,
      ownerId,
      dueAt,
      recordingName: undefined,
      recordingTranscript: undefined,
      scores: Object.fromEntries(
        job.criteria.map((criterion) => [criterion.id, { score: 0, note: '' }])
      ),
      score: recordScore ?? candidate.score,
      stageRecords: [nextRecord, ...(candidate.stageRecords ?? [])],
      history: [
        {
          id: `history-${Date.now()}`,
          title: `进入${stageLabel(toStage)}`,
          detail: reason.trim(),
          at: '刚刚',
        },
        ...candidate.history,
      ],
    })
    onOpenChange(false)
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[720px] sm:max-w-[720px]">
        <SheetHeader className="border-b">
          <SheetTitle>
            推进 {candidate.name} 到{stageLabel(toStage)}
          </SheetTitle>
          <SheetDescription className="flex items-center gap-2">
            <span>{stageLabel(candidate.stage)}</span>
            <ArrowRight className="size-3.5" />
            <span>{stageLabel(toStage)}</span>
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-5 px-4 pb-5">
          <div className="space-y-2">
            <p className="text-sm font-medium">提交前检查</p>
            <div
              className={`grid gap-2 ${checks.length === 3 ? 'sm:grid-cols-3' : 'sm:grid-cols-4'}`}
            >
              {checks.map(({ label, done, optional, icon: Icon }) => (
                <div
                  key={label}
                  className="flex items-center gap-2 rounded-lg border bg-muted/30 p-3 text-sm"
                >
                  <Icon
                    className={`size-4 ${done ? 'text-foreground' : 'text-muted-foreground'}`}
                  />
                  <span>{label}</span>
                  <Badge
                    variant={done ? 'secondary' : 'outline'}
                    className="ml-auto px-1.5 font-normal"
                  >
                    {done ? '已补充' : optional ? '选填' : '待补'}
                  </Badge>
                </div>
              ))}
            </div>
          </div>

          {needsInterviewMaterial ? (
            <section className="space-y-3 rounded-xl border p-4">
              <div className="flex flex-wrap items-center gap-3">
                <div>
                  <h3 className="font-medium">本轮录音（选填）</h3>
                </div>
                <Button
                  className="ml-auto"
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
                  accept=".mp3,.m4a,.wav,.mp4,.mov,.webm,audio/*,video/*"
                  onChange={handleRecording}
                />
              </div>
              {(recording || candidate.recordingName) && (
                <div className="flex items-center gap-2 rounded-lg bg-muted p-3 text-sm">
                  <FileAudio className="size-4" />
                  <span className="min-w-0 flex-1 truncate">
                    {recording?.name ?? candidate.recordingName}
                  </span>
                  <Badge variant="outline">已就绪</Badge>
                </div>
              )}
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
              {(transcript || candidate.recordingTranscript) && (
                <div className="rounded-lg border bg-muted/30 p-3">
                  <p className="mb-2 text-sm font-medium">转写文字</p>
                  <p className="whitespace-pre-wrap text-sm leading-6">
                    {transcript || candidate.recordingTranscript}
                  </p>
                </div>
              )}
            </section>
          ) : (
            <div className="flex items-center gap-3 rounded-xl border p-4 text-sm">
              <CheckCircle2 className="size-5" />
              简历原文件与解析文字已核对，可进入 HR 一面。
            </div>
          )}

          {needsInterviewMaterial && (
            <section className="space-y-3">
              <div className="flex items-end gap-3">
                <div>
                  <h3 className="font-medium">岗位评分（选填）</h3>
                </div>
                <span className="ml-auto text-sm font-medium">
                  {availableWeightedScore(job.criteria, scores)?.toFixed(1) ?? '—'} / 5
                </span>
              </div>
              <div className="flex flex-wrap gap-x-4 gap-y-1 rounded-lg border bg-muted/30 px-3 py-2 text-xs">
                <span>
                  已评分 {progress.scored}/{progress.total}
                </span>
                <span>
                  已填评价 {progress.evaluated}/{progress.total}
                </span>
              </div>
              <ScoreEditor
                criteria={job.criteria}
                scores={scores}
                compact
                onChange={(criterionId, score) =>
                  setScores((current) => ({ ...current, [criterionId]: score }))
                }
              />
            </section>
          )}

          <section className="space-y-4 rounded-xl border p-4">
            <div className="space-y-2">
              <Label htmlFor="prototype-transition-reason">流转说明</Label>
              <Textarea
                id="prototype-transition-reason"
                value={reason}
                onChange={(event) => setReason(event.target.value)}
                rows={3}
              />
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="prototype-transition-owner">下一负责人</Label>
                <MemberSelect
                  id="prototype-transition-owner"
                  members={members}
                  value={ownerId}
                  onValueChange={setOwnerId}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="prototype-transition-due">下一任务截止</Label>
                <Input
                  id="prototype-transition-due"
                  type="date"
                  value={dueAt}
                  onChange={(event) => setDueAt(event.target.value)}
                />
              </div>
            </div>
          </section>

          <div
            role="status"
            aria-live="polite"
            className={`rounded-xl border px-4 py-3 text-sm font-medium ${
              ready ? 'bg-muted/40 text-foreground' : 'border-amber-300 bg-amber-50 text-amber-950'
            }`}
          >
            {readinessText}
          </div>
        </div>

        <SheetFooter className="border-t sm:flex-row sm:justify-end">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={confirm}>
            确认进入{stageLabel(toStage)}
            <ArrowRight className="ml-2 size-4" />
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
