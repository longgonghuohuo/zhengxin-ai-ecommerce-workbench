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
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { toast } from 'sonner'
import { prototypeMemberName, prototypeStages } from '../prototype-data'
import type { PrototypeCandidate, PrototypeJob, PrototypeStage } from '../prototype-types'
import { FunnelStrip } from './funnel-strip'

interface CandidateBoardProps {
  job: PrototypeJob
  candidates: PrototypeCandidate[]
  onBack: () => void
  onOpenCandidate: (candidateId: string) => void
  onImportCandidate: () => void
  onOpenSettings: () => void
  onRequestTransition: (candidateId: string, toStage: PrototypeStage) => void
}

const stageIndex = (stage: PrototypeStage) => prototypeStages.findIndex((item) => item.id === stage)

interface CandidateCardProps {
  candidate: PrototypeCandidate
  onOpen: () => void
}

const CandidateCard = ({ candidate, onOpen }: CandidateCardProps) => {
  const draggable = useDraggable({
    id: `candidate:${candidate.id}`,
    disabled: candidate.stage === 'hired',
  })
  const style = {
    transform: CSS.Translate.toString(draggable.transform),
    zIndex: draggable.isDragging ? 30 : undefined,
  }

  return (
    <Card
      ref={draggable.setNodeRef}
      style={style}
      className={`group relative shadow-none transition-shadow hover:shadow-sm ${draggable.isDragging ? 'opacity-70 shadow-lg' : ''}`}
    >
      <CardContent className="p-3">
        <div className="flex items-start gap-2">
          <button type="button" className="min-w-0 flex-1 text-left" onClick={onOpen}>
            <div className="flex items-center gap-2">
              <span className="font-medium">{candidate.name}</span>
              {candidate.stage === 'resume' && candidate.aiScreening ? (
                <Badge variant="secondary" className="px-1.5 font-normal">
                  建议 {candidate.aiScreening.overallScore.toFixed(1)} 分
                </Badge>
              ) : candidate.stage === 'resume' ? (
                <Badge variant="secondary" className="px-1.5 font-normal">
                  待初筛
                </Badge>
              ) : candidate.score > 0 ? (
                <Badge variant="secondary" className="px-1.5 font-normal">
                  {candidate.score.toFixed(1)} 分
                </Badge>
              ) : (
                <Badge variant="outline" className="px-1.5 font-normal">
                  待评分
                </Badge>
              )}
            </div>
            <p className="mt-1 truncate text-xs text-muted-foreground">
              {candidate.currentCompany} · {candidate.currentTitle}
            </p>
          </button>
          {candidate.stage !== 'hired' && (
            <button
              type="button"
              ref={draggable.setActivatorNodeRef}
              {...draggable.listeners}
              {...draggable.attributes}
              className="cursor-grab rounded-md p-1 text-muted-foreground opacity-50 hover:bg-muted hover:opacity-100 active:cursor-grabbing"
              aria-label={`拖动 ${candidate.name}`}
            >
              <GripVertical className="size-4" />
            </button>
          )}
        </div>

        {candidate.risk && (
          <p className="mt-3 rounded-md bg-muted px-2 py-1.5 text-xs leading-5">
            待核验：{candidate.risk}
          </p>
        )}

        {candidate.stage === 'resume' && candidate.aiScreening && (
          <p className="mt-3 flex items-center gap-1.5 text-xs text-muted-foreground">
            <Sparkles className="size-3.5" />
            AI 已初筛 · 待 HR 确认
          </p>
        )}

        <div className="mt-3 space-y-1.5 border-t pt-2.5 text-xs text-muted-foreground">
          <p className="flex items-center gap-1.5">
            <UserRound className="size-3.5" />
            {prototypeMemberName(candidate.ownerId)}
          </p>
          <p className="flex items-center gap-1.5">
            <CalendarDays className="size-3.5" />
            {candidate.dueAt}
          </p>
          <p className="flex items-center gap-1.5">
            <FileText className="size-3.5" />
            {candidate.stage === 'resume'
              ? '简历已解析'
              : candidate.recordingName
                ? '已补充本轮录音'
                : '本轮材料可选补充'}
          </p>
        </div>
      </CardContent>
    </Card>
  )
}

interface StageColumnProps {
  stage: PrototypeStage
  ownerId: string
  candidates: PrototypeCandidate[]
  onOpenCandidate: (candidateId: string) => void
  onAddResume?: () => void
}

const StageColumn = ({
  stage,
  ownerId,
  candidates,
  onOpenCandidate,
  onAddResume,
}: StageColumnProps) => {
  const droppable = useDroppable({ id: `stage:${stage}` })
  const stageMeta = prototypeStages.find((item) => item.id === stage)!

  return (
    <section
      ref={droppable.setNodeRef}
      className={`flex min-h-[430px] min-w-[238px] flex-1 flex-col rounded-xl border bg-muted/30 p-2.5 transition-colors ${
        droppable.isOver ? 'bg-muted ring-2 ring-ring/30' : ''
      }`}
      aria-label={stageMeta.label}
    >
      <header className="mb-3 border-b px-1 pb-3 pt-1">
        <div className="flex items-center gap-2">
          <h3 className="text-sm font-semibold">{stageMeta.label}</h3>
          <span className="ml-auto rounded-full bg-background px-2 py-0.5 text-xs text-muted-foreground">
            {candidates.length}
          </span>
          {stage === 'resume' && onAddResume && (
            <Button
              variant="ghost"
              size="icon"
              className="size-7"
              aria-label="添加简历"
              title="添加简历"
              onClick={onAddResume}
            >
              <Plus className="size-4" />
            </Button>
          )}
        </div>
        <p className="mt-2 flex items-center gap-1.5 text-xs text-muted-foreground">
          <UserRound className="size-3.5" />
          <span>负责人：{prototypeMemberName(ownerId)}</span>
        </p>
      </header>
      <div className="space-y-2">
        {candidates.map((candidate) => (
          <CandidateCard
            key={candidate.id}
            candidate={candidate}
            onOpen={() => onOpenCandidate(candidate.id)}
          />
        ))}
        {candidates.length === 0 && (
          <div className="rounded-lg border border-dashed px-3 py-8 text-center text-xs text-muted-foreground">
            可拖入下一位候选人
          </div>
        )}
      </div>
    </section>
  )
}

export const CandidateBoard = ({
  job,
  candidates,
  onBack,
  onOpenCandidate,
  onImportCandidate,
  onOpenSettings,
  onRequestTransition,
}: CandidateBoardProps) => {
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 8 } }))

  const handleDragEnd = (event: DragEndEvent) => {
    const candidateId = String(event.active.id).replace('candidate:', '')
    const targetStage = event.over
      ? (String(event.over.id).replace('stage:', '') as PrototypeStage)
      : null
    const candidate = candidates.find((item) => item.id === candidateId)
    if (!candidate || !targetStage || targetStage === candidate.stage) return
    if (stageIndex(targetStage) !== stageIndex(candidate.stage) + 1) {
      toast.error('一次只能推进到相邻的下一阶段')
      return
    }
    onRequestTransition(candidate.id, targetStage)
  }

  return (
    <div className="w-full space-y-4">
      <Button variant="ghost" className="-ml-2" onClick={onBack}>
        <ArrowLeft className="mr-2 size-4" />
        返回岗位列表
      </Button>

      <header className="flex flex-wrap items-start gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="font-serif text-3xl font-semibold tracking-tight">{job.title}</h1>
            <Badge variant="outline">招聘中</Badge>
            <Badge variant="secondary" className="font-normal">
              岗位标准 v{job.criteriaVersion}
            </Badge>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">
            {job.department} · 目标 {job.targetHeadcount} 人 · 负责人{' '}
            {prototypeMemberName(job.ownerId)}
          </p>
        </div>
        <div className="ml-auto flex gap-2">
          <Button variant="outline" onClick={onOpenSettings}>
            <Settings2 className="mr-2 size-4" />
            完善岗位
          </Button>
          <Button onClick={onImportCandidate}>
            <Upload className="mr-2 size-4" />
            导入简历
          </Button>
        </div>
      </header>

      <Card className="shadow-none">
        <CardContent className="p-4">
          <FunnelStrip funnel={job.funnel} compact />
        </CardContent>
      </Card>

      <div className="flex flex-wrap items-center gap-2">
        <h2 className="font-semibold">候选人阶段看板</h2>
        <span className="text-sm text-muted-foreground">
          拖动到相邻下一阶段，可按需补充本轮材料
        </span>
      </div>

      <DndContext sensors={sensors} onDragEnd={handleDragEnd}>
        <div className="flex min-h-[460px] gap-3 overflow-x-auto pb-3">
          {prototypeStages.map((stage) => (
            <StageColumn
              key={stage.id}
              stage={stage.id}
              ownerId={stage.id === 'resume' ? job.ownerId : job.stageOwners[stage.id]}
              candidates={candidates.filter((candidate) => candidate.stage === stage.id)}
              onOpenCandidate={onOpenCandidate}
              onAddResume={stage.id === 'resume' ? onImportCandidate : undefined}
            />
          ))}
        </div>
      </DndContext>
    </div>
  )
}
