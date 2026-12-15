import { CSS } from '@dnd-kit/utilities'
import {
  DndContext,
  PointerSensor,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core'
import {
  ArrowLeft,
  CalendarDays,
  FileText,
  GripVertical,
  Plus,
  Settings2,
  Sparkles,
  Upload,
  UserRound,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { ApplicationStage, CandidateBoardItem, JobBoard } from '../types'
import { FunnelStrip } from './funnel-strip'

const baseStages: Array<{ id: ApplicationStage; label: string }> = [
  { id: 'resume_screening', label: '简历初筛' },
  { id: 'hr_interview', label: 'HR 一面' },
  { id: 'business_interview', label: '业务二面' },
  { id: 'final_interview', label: '终面' },
  { id: 'final_decision', label: '录取决定' },
  { id: 'ended', label: '已结束' },
]

const outcomeLabels = {
  rejected: '已淘汰',
  no_show: '未到场',
  candidate_withdrew: '候选人退出',
  offer_intent: '拟录用',
  terminated: '已终止',
} as const

const formatDue = (value: string | null) =>
  value ? new Date(value).toLocaleDateString('zh-CN') : '未设截止'

const CandidateCard = ({
  candidate,
  onOpen,
}: {
  candidate: CandidateBoardItem
  onOpen: () => void
}) => {
  const draggable = useDraggable({
    id: `candidate:${candidate.applicationId}`,
    disabled: candidate.stage === 'ended',
  })
  return (
    <article
      ref={draggable.setNodeRef}
      style={{ transform: CSS.Translate.toString(draggable.transform) }}
      className={`rounded-xl border bg-background p-3 shadow-sm transition-shadow hover:shadow-md ${draggable.isDragging ? 'z-30 opacity-70 shadow-lg' : ''}`}
    >
      <div className="flex items-start gap-2">
        <button type="button" className="min-w-0 flex-1 text-left" onClick={onOpen}>
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-medium">{candidate.candidateName}</span>
            {candidate.stage === 'ended' && candidate.finalOutcome && (
              <Badge variant="outline">
                {outcomeLabels[candidate.finalOutcome as keyof typeof outcomeLabels] ?? '已结束'}
              </Badge>
            )}
            {candidate.aiScore !== null && (
              <Badge variant="secondary" className="font-normal">
                建议 {candidate.aiScore.toFixed(1)} 分
              </Badge>
            )}
          </div>
          <p className="mt-1 truncate text-xs text-muted-foreground">
            {[candidate.currentCompany, candidate.currentTitle].filter(Boolean).join(' · ') ||
              '候选人信息待补充'}
          </p>
        </button>
        {candidate.stage !== 'ended' && (
          <button
            type="button"
            ref={draggable.setActivatorNodeRef}
            {...draggable.listeners}
            {...draggable.attributes}
            className="cursor-grab rounded-md p-1 text-muted-foreground hover:bg-muted active:cursor-grabbing"
            aria-label={`拖动 ${candidate.candidateName}`}
          >
            <GripVertical className="size-4" />
          </button>
        )}
      </div>
      {candidate.aiStatus === 'ready' && (
        <p className="mt-3 flex items-center gap-1.5 rounded-md bg-muted/50 px-2 py-1.5 text-xs">
          <Sparkles className="size-3.5" />
          AI 已初筛，待 HR 确认
        </p>
      )}
      <div className="mt-3 space-y-1.5 border-t pt-2.5 text-xs text-muted-foreground">
        <p className="flex items-center gap-1.5">
          <UserRound className="size-3.5" />
          {candidate.ownerName || '待分配'}
        </p>
        <p className="flex items-center gap-1.5">
          <CalendarDays className="size-3.5" />
          {formatDue(candidate.dueAt)}
        </p>
        <p className="flex items-center gap-1.5">
          <FileText className="size-3.5" />
          {candidate.source || '来源未填'}
        </p>
      </div>
    </article>
  )
}

interface StageColumnProps {
  stage: { id: ApplicationStage; label: string }
  ownerName: string
  candidates: CandidateBoardItem[]
  onOpen: (applicationId: number) => void
  onImport?: () => void
}

const StageColumn = ({ stage, ownerName, candidates, onOpen, onImport }: StageColumnProps) => {
  const drop = useDroppable({ id: `stage:${stage.id}` })
  return (
    <section
      ref={drop.setNodeRef}
      className={`flex min-h-[500px] min-w-[240px] flex-1 flex-col rounded-2xl border bg-muted/25 p-2.5 ${drop.isOver ? 'ring-2 ring-primary/30' : ''}`}
    >
      <header className="mb-3 border-b bg-background/70 px-2 pb-3 pt-1">
        <div className="flex items-center gap-2">
          <h2 className="text-sm font-semibold">{stage.label}</h2>
          <span className="ml-auto rounded-full border bg-background px-2 py-0.5 text-xs tabular-nums">
            {candidates.length}
          </span>
          {onImport && (
            <Button
              variant="ghost"
              size="icon"
              className="size-7"
              onClick={onImport}
              aria-label="添加简历"
            >
              <Plus className="size-4" />
            </Button>
          )}
        </div>
        <p className="mt-2 flex items-center gap-1.5 text-xs text-muted-foreground">
          <UserRound className="size-3.5" />
          负责人：{ownerName || '待分配'}
        </p>
      </header>
      <div className="space-y-2">
        {candidates.map((candidate) => (
          <CandidateCard
            key={candidate.applicationId}
            candidate={candidate}
            onOpen={() => onOpen(candidate.applicationId)}
          />
        ))}
        {candidates.length === 0 && (
          <div className="rounded-xl border border-dashed bg-background/40 px-3 py-8 text-center text-xs text-muted-foreground">
            可拖入下一位候选人
          </div>
        )}
      </div>
    </section>
  )
}

interface CandidateBoardProps {
  board: JobBoard
  onBack: () => void
  onEdit: () => void
  onImport: () => void
  onOpenCandidate: (applicationId: number, targetStage?: ApplicationStage) => void
}

export const CandidateBoard = ({
  board,
  onBack,
  onEdit,
  onImport,
  onOpenCandidate,
}: CandidateBoardProps) => {
  const isRecruiting = board.job.status === 'recruiting'
  const stages = board.job.hasFinalInterview
    ? baseStages
    : baseStages.filter((stage) => stage.id !== 'final_interview')
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 8 } }))
  const stageIndex = (stage: ApplicationStage) => stages.findIndex((item) => item.id === stage)
  const ownerName = (stage: ApplicationStage) => {
    const ownerStage = stage === 'ended' ? 'final_decision' : stage
    return (
      (board.stageOwners ?? []).find((owner) => owner.stage === ownerStage)?.userName ?? '待分配'
    )
  }

  const dragEnd = (event: DragEndEvent) => {
    const applicationId = Number(String(event.active.id).replace('candidate:', ''))
    const targetStage = event.over
      ? (String(event.over.id).replace('stage:', '') as ApplicationStage)
      : null
    const candidate = board.candidates.find((item) => item.applicationId === applicationId)
    if (!candidate || !targetStage || targetStage === candidate.stage) return
    if (stageIndex(targetStage) !== stageIndex(candidate.stage) + 1) {
      toast.error('一次只能推进到相邻的下一阶段')
      return
    }
    onOpenCandidate(applicationId, targetStage)
  }

  return (
    <div className="space-y-4 font-sans">
      <Button variant="ghost" className="-ml-2" onClick={onBack}>
        <ArrowLeft className="mr-2 size-4" />
        返回岗位列表
      </Button>
      <header className="flex flex-wrap items-center gap-4 border-b pb-4">
        <div>
          <div className="flex items-center gap-2">
            <h1 className="text-2xl font-semibold">{board.job.title}</h1>
            <Badge variant={isRecruiting ? 'outline' : 'secondary'}>
              {isRecruiting ? '招聘中' : '已暂停'}
            </Badge>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">
            {board.job.department || '部门未填'} · 目标 {board.job.targetHeadcount} 人
          </p>
        </div>
        <div className="ml-auto flex gap-2">
          <Button variant="outline" onClick={onEdit}>
            <Settings2 className="mr-2 size-4" />
            岗位设置
          </Button>
          {isRecruiting && (
            <Button onClick={onImport}>
              <Upload className="mr-2 size-4" />
              导入简历
            </Button>
          )}
        </div>
      </header>
      <div className="overflow-x-auto rounded-2xl border bg-card p-4">
        <FunnelStrip funnel={board.summary.funnel} />
      </div>
      <DndContext sensors={sensors} onDragEnd={dragEnd}>
        <div className="flex gap-3 overflow-x-auto pb-3">
          {stages.map((stage) => (
            <StageColumn
              key={stage.id}
              stage={stage}
              ownerName={ownerName(stage.id)}
              candidates={board.candidates.filter((candidate) => candidate.stage === stage.id)}
              onOpen={onOpenCandidate}
              onImport={isRecruiting && stage.id === 'resume_screening' ? onImport : undefined}
            />
          ))}
        </div>
      </DndContext>
    </div>
  )
}
