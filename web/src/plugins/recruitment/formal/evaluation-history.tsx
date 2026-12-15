import { Bot, UserCheck } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type {
  AIStageAssessment,
  ApplicationStage,
  CriterionAssessment,
  DecisionType,
  MemberOption,
  StageAssessment,
} from '../types'

const stageLabels: Record<ApplicationStage, string> = {
  resume_screening: '简历初筛',
  hr_interview: 'HR 一面',
  business_interview: '业务二面',
  final_interview: '终面',
  final_decision: '录取决定',
  ended: '已结束',
}

const stageOrder: ApplicationStage[] = [
  'resume_screening',
  'hr_interview',
  'business_interview',
  'final_interview',
  'final_decision',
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

interface EvaluationHistoryProps {
  criteria: CriterionAssessment[]
  aiAssessments: AIStageAssessment[]
  humanAssessments: StageAssessment[]
  members: MemberOption[]
}

export const EvaluationHistory = ({
  criteria,
  aiAssessments,
  humanAssessments,
  members,
}: EvaluationHistoryProps) => {
  const criterionLabel = (criterionId: number) =>
    criteria.find(({ criterion }) => criterion.ID === criterionId)?.criterion.label ?? '岗位标准'
  const usedStages = stageOrder.filter(
    (stage) =>
      aiAssessments.some((assessment) => assessment.stage === stage) ||
      humanAssessments.some((assessment) => assessment.stage === stage)
  )

  if (usedStages.length === 0) {
    return <p className="py-3 text-sm text-muted-foreground">尚无面试评价</p>
  }

  return (
    <div className="space-y-4">
      {usedStages.map((stage) => {
        const aiRecords = aiAssessments.filter((assessment) => assessment.stage === stage)
        const humanRecords = humanAssessments.filter((assessment) => assessment.stage === stage)
        return (
          <section key={stage} className="overflow-hidden rounded-xl border bg-background">
            <h3 className="border-b bg-muted/35 px-3.5 py-2.5 text-sm font-semibold">
              {stageLabels[stage]}
            </h3>
            <div className="grid gap-3 p-3 md:grid-cols-2">
              <div className="space-y-2">
                <div className="flex items-center gap-2 text-xs font-semibold text-violet-800">
                  <Bot className="size-4" />
                  AI 评价
                </div>
                {aiRecords.map((assessment) => (
                  <article
                    key={assessment.ID}
                    className="rounded-xl border border-violet-200 bg-violet-50/50 p-3"
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge className="bg-violet-700 text-white hover:bg-violet-700">AI</Badge>
                      <span className="font-semibold">
                        {(assessment.criterionScores ?? []).length > 0
                          ? `${assessment.totalScore.toFixed(1)} 分`
                          : '未评分'}
                      </span>
                      <span className="text-xs text-muted-foreground">{assessment.modelName}</span>
                      <time className="ml-auto text-xs text-muted-foreground">
                        {new Date(assessment.generatedAt).toLocaleString('zh-CN')}
                      </time>
                    </div>
                    <p className="mt-2 text-sm leading-6">{assessment.summary}</p>
                    <div className="mt-2 space-y-1.5">
                      {(assessment.criterionScores ?? []).map((score) => (
                        <div
                          key={score.criterionId}
                          className="rounded-lg border bg-white/80 px-2.5 py-2 text-xs"
                        >
                          <div className="flex gap-2 font-medium">
                            <span>{criterionLabel(score.criterionId)}</span>
                            <span className="ml-auto tabular-nums">AI {score.score} 分</span>
                          </div>
                          <p className="mt-1 text-muted-foreground">{score.note}</p>
                        </div>
                      ))}
                    </div>
                    <div className="mt-2 flex flex-wrap items-center gap-2">
                      <Badge variant="secondary">
                        AI 建议：{decisionLabels[assessment.suggestedDecision]}
                      </Badge>
                      <span className="text-xs text-muted-foreground">
                        提示词 v{assessment.promptVersion}
                      </span>
                    </div>
                  </article>
                ))}
                {aiRecords.length === 0 && (
                  <div className="rounded-lg border border-dashed px-3 py-4 text-xs text-muted-foreground">
                    本轮未生成 AI 评价
                  </div>
                )}
              </div>

              <div className="space-y-2">
                <div className="flex items-center gap-2 text-xs font-semibold text-emerald-800">
                  <UserCheck className="size-4" />
                  人工评价
                </div>
                {humanRecords.map((assessment) => (
                  <article
                    key={assessment.ID}
                    className="rounded-xl border border-emerald-200 bg-emerald-50/45 p-3"
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge className="bg-emerald-700 text-white hover:bg-emerald-700">人工</Badge>
                      <span className="font-semibold">
                        {(assessment.scoreCount ?? assessment.scores.length) > 0
                          ? `${assessment.totalScore.toFixed(1)} 分`
                          : '未评分'}
                      </span>
                      <span className="text-xs font-medium">
                        评分人：
                        {assessment.evaluatorName ||
                          members.find((member) => member.ID === assessment.evaluatorId)?.name ||
                          `成员 ID ${assessment.evaluatorId}`}
                      </span>
                      <time className="ml-auto text-xs text-muted-foreground">
                        {new Date(assessment.submittedAt).toLocaleString('zh-CN')}
                      </time>
                    </div>
                    <p className="mt-2 text-sm leading-6 text-muted-foreground">
                      {assessment.overallNote || '未填写综合评价'}
                    </p>
                    {assessment.scores.length > 0 && (
                      <div className="mt-2 space-y-1.5">
                        {assessment.scores.map((score) => (
                          <div
                            key={score.criterionId}
                            className="rounded-lg border bg-white/80 px-2.5 py-2 text-xs"
                          >
                            <div className="flex gap-2 font-medium">
                              <span>{criterionLabel(score.criterionId)}</span>
                              <span className="ml-auto tabular-nums">人工 {score.score} 分</span>
                            </div>
                            {score.note && (
                              <p className="mt-1 text-muted-foreground">{score.note}</p>
                            )}
                          </div>
                        ))}
                      </div>
                    )}
                    {assessment.decision && (
                      <Badge variant="secondary" className="mt-2">
                        人工决定：{decisionLabels[assessment.decision]}
                      </Badge>
                    )}
                  </article>
                ))}
                {humanRecords.length === 0 && (
                  <div className="rounded-lg border border-dashed px-3 py-4 text-xs text-muted-foreground">
                    本轮未提交人工评价
                  </div>
                )}
              </div>
            </div>
          </section>
        )
      })}
    </div>
  )
}
