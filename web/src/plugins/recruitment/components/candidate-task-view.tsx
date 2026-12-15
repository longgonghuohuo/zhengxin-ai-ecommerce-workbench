import { FormEvent, useEffect, useMemo, useState } from 'react'
import {
  AlertCircle,
  ArrowRight,
  CheckCircle2,
  Clock3,
  ExternalLink,
  FileAudio,
  FileText,
  History,
  Upload,
  XCircle,
} from 'lucide-react'
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type {
  ApplicationStage,
  CandidateTask,
  CriterionAssessment,
  DecisionType,
  EvidenceStatus,
  SubmitDecisionInput,
} from '../types'

interface CandidateTaskViewProps {
  task: CandidateTask
  submitting: boolean
  onSubmitDecision: (input: SubmitDecisionInput) => void
  onUploadContext: () => void
  onEditEvidence: (assessment: CriterionAssessment) => void
}

const stageLabels: Record<ApplicationStage, string> = {
  resume_screening: '简历初筛',
  hr_interview: 'HR 一面',
  business_interview: '业务二面',
  final_interview: '终面',
  final_decision: '最终决定',
  ended: '已结束',
}

const evidenceLabels: Record<EvidenceStatus, string> = {
  verified: '已验证',
  unknown: '仍需验证',
  mismatch: '不符合',
}

const evidenceStyles: Record<EvidenceStatus, string> = {
  verified:
    'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300',
  unknown:
    'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-300',
  mismatch:
    'border-red-200 bg-red-50 text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300',
}

const decisionLabels: Record<DecisionType, string> = {
  advance: '进入下一阶段',
  hold: '暂缓，保留当前任务',
  reject: '不通过',
  no_show: '未到场',
  candidate_withdrew: '候选人放弃',
  offer_intent: '拟录用',
  terminate: '终止招聘流程',
}

const formatTimecode = (seconds?: number) => {
  if (seconds === undefined) return ''
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  return `${String(minutes).padStart(2, '0')}:${String(rest).padStart(2, '0')}`
}

const formatBytes = (bytes: number) => {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

const contextAssetURL = (id: number) => {
  const baseAPI = (import.meta.env.VITE_BASE_API || '/api').replace(/\/+$/, '')
  return `${baseAPI}/recruitment/downloadContextAsset?id=${id}`
}

const availableDecisions = (stage: ApplicationStage): DecisionType[] => {
  if (stage === 'ended') return []
  if (stage === 'final_decision')
    return ['offer_intent', 'hold', 'reject', 'terminate', 'candidate_withdrew']
  return ['advance', 'hold', 'reject', 'terminate', 'no_show', 'candidate_withdrew']
}

export const CandidateTaskView = ({
  task,
  submitting,
  onSubmitDecision,
  onUploadContext,
  onEditEvidence,
}: CandidateTaskViewProps) => {
  const choices = useMemo(
    () => availableDecisions(task.application.stage),
    [task.application.stage]
  )
  const [decision, setDecision] = useState<DecisionType>(choices[0] ?? 'hold')
  const [reason, setReason] = useState('')
  const [nextOwnerName, setNextOwnerName] = useState(task.application.ownerName)
  const [nextDueAt, setNextDueAt] = useState('')

  useEffect(() => {
    setDecision(choices[0] ?? 'hold')
    setReason('')
    setNextOwnerName(task.application.ownerName)
    setNextDueAt('')
  }, [choices, task.application.ID, task.application.ownerName, task.application.stage])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!reason.trim() || task.application.stage === 'ended') return
    onSubmitDecision({
      applicationId: task.application.ID,
      expectedStage: task.application.stage,
      decision,
      reason: reason.trim(),
      nextOwnerName: nextOwnerName.trim(),
      nextDueAt: nextDueAt ? new Date(`${nextDueAt}T18:00:00+08:00`).toISOString() : null,
    })
  }

  return (
    <div className="space-y-4">
      <section className="rounded-xl border bg-card px-4 py-4 shadow-sm sm:px-5">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
          <span className="font-semibold text-foreground">{task.candidate.name}</span>
          <span className="text-muted-foreground">
            {task.candidate.currentTitle || '当前职位未填写'}
          </span>
          <span className="text-muted-foreground">·</span>
          <span>{task.job.title}</span>
          <Badge variant="outline">{stageLabels[task.application.stage]}</Badge>
          <span className="ml-auto text-muted-foreground">
            责任人：{task.application.ownerName || '待分配'}
          </span>
        </div>
        <div className="mt-5 max-w-3xl">
          <p className="mb-1 text-xs font-medium tracking-wide text-muted-foreground">
            当前要完成的任务
          </p>
          <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">{task.question}</h2>
          {task.application.dueAt && (
            <p className="mt-2 flex items-center gap-1.5 text-sm text-muted-foreground">
              <Clock3 className="h-4 w-4" />
              截止：{new Date(task.application.dueAt).toLocaleString('zh-CN')}
            </p>
          )}
        </div>
      </section>

      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1.55fr)_minmax(320px,0.75fr)]">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-base">判断依据</CardTitle>
            <p className="text-sm text-muted-foreground">
              按候选人进入流程时冻结的岗位标准逐项判断。
            </p>
          </CardHeader>
          <CardContent className="space-y-3">
            {task.criteria.map(({ criterion, evidence, status }) => (
              <article key={criterion.ID} className="rounded-lg border p-4">
                <div className="flex items-start gap-3">
                  {status === 'verified' ? (
                    <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0 text-emerald-600" />
                  ) : status === 'mismatch' ? (
                    <XCircle className="mt-0.5 h-5 w-5 shrink-0 text-red-600" />
                  ) : (
                    <AlertCircle className="mt-0.5 h-5 w-5 shrink-0 text-amber-600" />
                  )}
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <h3 className="font-medium">{criterion.label}</h3>
                      <span
                        className={`rounded-full border px-2 py-0.5 text-xs ${evidenceStyles[status]}`}
                      >
                        {evidenceLabels[status]}
                      </span>
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        className="ml-auto h-7 px-2 text-xs"
                        onClick={() => onEditEvidence({ criterion, evidence, status })}
                      >
                        {evidence ? '修正证据' : '记录证据'}
                      </Button>
                    </div>
                    {evidence?.evidenceText ? (
                      <>
                        <p className="mt-2 text-sm leading-6">{evidence.evidenceText}</p>
                        <p className="mt-1 text-xs text-muted-foreground">
                          来源：{evidence.sourceLabel || '候选人材料'}
                          {evidence.timecodeStart !== undefined &&
                            ` · ${formatTimecode(evidence.timecodeStart)}${evidence.timecodeEnd !== undefined ? `–${formatTimecode(evidence.timecodeEnd)}` : ''}`}
                          {evidence.generatedByAi ? ' · AI 整理，待人确认' : ''}
                        </p>
                      </>
                    ) : (
                      <p className="mt-2 text-sm text-muted-foreground">
                        {criterion.verificationQuestion || '当前没有足够证据，下一轮继续验证。'}
                      </p>
                    )}
                  </div>
                </div>
              </article>
            ))}
            {task.criteria.length === 0 && (
              <p className="rounded-lg border border-dashed p-5 text-sm text-muted-foreground">
                当前标准版本没有可展示的判断项，请先回到岗位主任务补充标准。
              </p>
            )}
          </CardContent>
        </Card>

        <Card className="lg:sticky lg:top-4">
          <CardHeader className="pb-2">
            <CardTitle className="text-base">你的决定</CardTitle>
            <p className="text-sm text-muted-foreground">正式流转由人确认，系统不会替你判断。</p>
          </CardHeader>
          <CardContent>
            {task.application.stage === 'ended' ? (
              <div className="rounded-lg bg-muted p-4 text-sm">
                本次应聘已结束，结果：{task.application.finalOutcome || '已结束'}。
              </div>
            ) : (
              <form className="space-y-4" onSubmit={submit}>
                <div className="space-y-2">
                  <Label htmlFor="recruitment-decision">本轮结果</Label>
                  <Select
                    value={decision}
                    onValueChange={(value) => setDecision(value as DecisionType)}
                  >
                    <SelectTrigger id="recruitment-decision">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {choices.map((choice) => (
                        <SelectItem key={choice} value={choice}>
                          {decisionLabels[choice]}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="recruitment-reason">决定理由</Label>
                  <Textarea
                    id="recruitment-reason"
                    value={reason}
                    onChange={(event) => setReason(event.target.value)}
                    placeholder="写清事实依据和仍需验证的风险"
                    rows={5}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="recruitment-next-owner">下一责任人</Label>
                  <Input
                    id="recruitment-next-owner"
                    value={nextOwnerName}
                    onChange={(event) => setNextOwnerName(event.target.value)}
                    placeholder="姓名或角色"
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="recruitment-next-due">下一任务截止</Label>
                  <Input
                    id="recruitment-next-due"
                    type="date"
                    value={nextDueAt}
                    onChange={(event) => setNextDueAt(event.target.value)}
                  />
                </div>
                <Button className="w-full" type="submit" disabled={!reason.trim() || submitting}>
                  {submitting ? '正在保存…' : '保存内部决定'}
                  {!submitting && <ArrowRight className="ml-2 h-4 w-4" />}
                </Button>
                <p className="text-xs leading-5 text-muted-foreground">
                  保存后只更新内部流程并创建下一任务，不会自动向候选人发送消息。
                </p>
              </form>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardContent className="px-4 py-0">
          <Accordion type="single" collapsible>
            <AccordionItem value="materials">
              <AccordionTrigger>支持材料（{task.assets.length}）</AccordionTrigger>
              <AccordionContent>
                <div className="mb-3 flex items-center justify-between gap-3">
                  <p className="text-sm text-muted-foreground">
                    简历、录音和回放只在需要核验时打开。
                  </p>
                  <Button type="button" size="sm" variant="outline" onClick={onUploadContext}>
                    <Upload className="mr-2 h-4 w-4" />
                    上传上下文
                  </Button>
                </div>
                <div className="space-y-2">
                  {task.assets.map((asset) => (
                    <a
                      key={asset.ID}
                      href={contextAssetURL(asset.ID)}
                      target="_blank"
                      rel="noreferrer"
                      className="flex items-center gap-3 rounded-lg border px-3 py-3 hover:bg-muted/60"
                    >
                      {asset.type === 'recording' || asset.type === 'replay' ? (
                        <FileAudio className="h-5 w-5 text-muted-foreground" />
                      ) : (
                        <FileText className="h-5 w-5 text-muted-foreground" />
                      )}
                      <span className="min-w-0 flex-1 truncate">{asset.name}</span>
                      <span className="text-xs text-muted-foreground">
                        {formatBytes(asset.fileSize)}
                      </span>
                      <ExternalLink className="h-4 w-4 text-muted-foreground" />
                    </a>
                  ))}
                  {task.assets.length === 0 && (
                    <p className="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
                      还没有上传简历、录音或回放。
                    </p>
                  )}
                </div>
              </AccordionContent>
            </AccordionItem>
            <AccordionItem value="history">
              <AccordionTrigger>过程记录（{task.events.length}）</AccordionTrigger>
              <AccordionContent>
                <div className="space-y-2">
                  {task.events.map((event) => (
                    <div key={event.ID} className="flex gap-3 rounded-lg border px-3 py-3">
                      <History className="mt-0.5 h-4 w-4 text-muted-foreground" />
                      <div>
                        <p className="text-sm font-medium">{event.eventType}</p>
                        {event.CreatedAt && (
                          <p className="text-xs text-muted-foreground">
                            {new Date(event.CreatedAt).toLocaleString('zh-CN')}
                          </p>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              </AccordionContent>
            </AccordionItem>
          </Accordion>
        </CardContent>
      </Card>
    </div>
  )
}
