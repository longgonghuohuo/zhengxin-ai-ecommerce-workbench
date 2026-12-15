import { useState } from 'react'
import { ArrowLeft, ArrowRight, ChevronDown, Code2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import type {
  CriterionType,
  InterviewStage,
  JobCardDraft,
  JobDefinitionCriterion,
} from './job-definition-contract'

const criterionTypeLabels: Record<CriterionType, string> = {
  required: '必须项',
  preferred: '加分项',
  trainable: '可培养',
  disqualifier: '淘汰项',
}

const stageLabels: Record<InterviewStage, string> = {
  hr: 'HR 一面',
  business: '业务二面',
  final: '终面',
}

const ownerStages: Array<{ key: InterviewStage; label: string }> = [
  { key: 'hr', label: 'HR 一面' },
  { key: 'business', label: '业务二面' },
  { key: 'final', label: '终面' },
]

const criterionAnchor = (item: JobDefinitionCriterion) => `criterion-${item.id}`

interface JobCardViewProps {
  card: JobCardDraft
  onBack: () => void
  onPublish?: () => void
  publishing?: boolean
}

export const JobCardView = ({ card, onBack, onPublish, publishing = false }: JobCardViewProps) => {
  const [expandedCriteria, setExpandedCriteria] = useState<Set<string>>(() => new Set())
  const [showJSON, setShowJSON] = useState(false)
  const weightTotal = card.criteria
    .filter((item) => item.type !== 'disqualifier')
    .reduce((total, item) => total + item.weight, 0)

  const toggleCriterion = (id: string) => {
    setExpandedCriteria((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <main className="mt-4 overflow-hidden rounded-2xl border bg-background shadow-sm sm:mt-6">
      <header className="border-b px-5 py-6 sm:px-8 sm:py-8">
        <div className="flex items-start gap-3">
          <Button
            aria-label="返回招聘需求澄清"
            variant="ghost"
            size="icon"
            className="-ml-2 shrink-0"
            onClick={onBack}
          >
            <ArrowLeft className="size-4" />
          </Button>
          <div className="min-w-0 flex-1">
            <p className="text-sm text-muted-foreground">{card.department}</p>
            <h2 className="mt-1 font-sans text-2xl font-semibold tracking-tight sm:text-3xl">
              {card.title}
            </h2>
            <p className="mt-3 text-sm text-muted-foreground">
              {card.criteria.length} 项评价标准 · 权重 {weightTotal}% ·{' '}
              {card.modelName ? `模型 ${card.modelName} · ` : ''}提示词 v{card.promptVersion}
            </p>
          </div>
          <div className="flex shrink-0 flex-wrap justify-end gap-2">
            <Button variant="outline" size="sm" onClick={() => setShowJSON((value) => !value)}>
              <Code2 className="mr-1.5 size-4" />
              {showJSON ? '收起 JSON' : '查看 JSON'}
            </Button>
            {onPublish ? (
              <Button size="sm" disabled={publishing} onClick={onPublish}>
                {publishing ? '正在创建' : '创建岗位卡'}
                {!publishing && <ArrowRight className="ml-1.5 size-4" />}
              </Button>
            ) : (
              <Button asChild size="sm">
                <a href="/recruitment-hifi.html?from=job-card">
                  进入招聘工作台
                  <ArrowRight className="ml-1.5 size-4" />
                </a>
              </Button>
            )}
          </div>
        </div>

        <section className="mt-6 grid overflow-hidden rounded-xl bg-muted/55 sm:grid-cols-3">
          {ownerStages.map(({ key, label }) => (
            <div
              key={key}
              className="border-b border-border/80 px-4 py-4 last:border-b-0 sm:border-r sm:border-b-0 sm:last:border-r-0"
            >
              <p className="text-xs font-medium text-muted-foreground">{label}</p>
              <p className="mt-1.5 text-sm font-semibold">{card.owners[key]?.name ?? '未选择'}</p>
            </div>
          ))}
        </section>

        {card.analysisSummary && (
          <section className="mt-6 border-l-2 border-foreground pl-4">
            <p className="text-xs font-semibold text-muted-foreground">AI 分析结论</p>
            <p className="mt-1.5 max-w-4xl text-sm leading-6 sm:text-base sm:leading-7">
              {card.analysisSummary}
            </p>
          </section>
        )}

        {card.needsConfirmation && card.needsConfirmation.length > 0 && (
          <section className="mt-5 rounded-xl bg-muted/55 px-4 py-4">
            <p className="text-sm font-semibold">生成岗位卡前仍需确认</p>
            <ul className="mt-2 space-y-2 text-sm leading-6 text-muted-foreground">
              {card.needsConfirmation.map((item) => (
                <li key={`${item.question}-${item.reason}`}>
                  <span className="font-medium text-foreground">{item.question}</span>
                  <span> — {item.reason}</span>
                </li>
              ))}
            </ul>
          </section>
        )}

        {showJSON && (
          <pre className="mt-6 max-h-[480px] overflow-auto rounded-xl bg-foreground p-4 font-mono text-xs leading-5 text-background">
            {JSON.stringify(card, null, 2)}
          </pre>
        )}
      </header>

      <div className="grid lg:grid-cols-[220px_minmax(0,1fr)]">
        <nav
          aria-label="评价标准目录"
          className="border-b bg-muted/25 px-5 py-5 lg:border-r lg:border-b-0 lg:px-6 lg:py-8"
        >
          <p className="text-xs font-semibold text-muted-foreground">评价标准</p>
          <ol className="mt-3 grid gap-1 sm:grid-cols-2 lg:grid-cols-1">
            {card.criteria.map((item, index) => (
              <li key={item.id}>
                <a
                  href={`#${criterionAnchor(item)}`}
                  className="group flex items-start gap-3 rounded-lg px-2 py-2.5 text-sm transition-colors hover:bg-muted"
                >
                  <span className="w-5 shrink-0 font-mono text-xs leading-5 text-muted-foreground">
                    {String(index + 1).padStart(2, '0')}
                  </span>
                  <span className="min-w-0 font-medium leading-5 group-hover:text-foreground">
                    {item.label}
                  </span>
                </a>
              </li>
            ))}
          </ol>
        </nav>

        <section className="min-w-0 px-5 py-6 sm:px-8 sm:py-8">
          {card.roleAnalysis && (
            <section className="mb-8 overflow-hidden rounded-2xl border bg-card shadow-sm">
              <div className="border-b bg-muted/45 px-5 py-4 sm:px-6">
                <h3 className="font-sans text-xl font-semibold">岗位分析</h3>
              </div>
              <dl className="divide-y">
                <div className="px-5 py-5 sm:px-6">
                  <dt className="text-xs font-semibold text-muted-foreground">核心使命</dt>
                  <dd className="mt-2 text-sm leading-6 sm:text-base sm:leading-7">
                    {card.roleAnalysis.mission}
                  </dd>
                </div>
                <div className="px-5 py-5 sm:px-6">
                  <dt className="text-xs font-semibold text-muted-foreground">90 天结果</dt>
                  <dd className="mt-2 text-sm leading-6 sm:text-base sm:leading-7">
                    {card.roleAnalysis.ninetyDayOutcome}
                  </dd>
                </div>
                <div className="px-5 py-5 sm:px-6">
                  <dt className="text-xs font-semibold text-muted-foreground">关键成功条件</dt>
                  <dd className="mt-2">
                    <ul className="space-y-2 text-sm leading-6 sm:text-base">
                      {card.roleAnalysis.keySuccessConditions.map((condition) => (
                        <li key={condition} className="flex gap-3">
                          <span aria-hidden="true" className="text-muted-foreground">
                            ·
                          </span>
                          <span>{condition}</span>
                        </li>
                      ))}
                    </ul>
                  </dd>
                </div>
                <div className="px-5 py-5 sm:px-6">
                  <dt className="text-xs font-semibold text-muted-foreground">主要失败风险</dt>
                  <dd className="mt-2">
                    <ul className="space-y-2 text-sm leading-6 sm:text-base">
                      {card.roleAnalysis.mainFailureRisks.map((risk) => (
                        <li key={risk} className="flex gap-3">
                          <span aria-hidden="true" className="text-muted-foreground">
                            ·
                          </span>
                          <span>{risk}</span>
                        </li>
                      ))}
                    </ul>
                  </dd>
                </div>
                <div className="px-5 py-5 sm:px-6">
                  <dt className="text-xs font-semibold text-muted-foreground">标准设计逻辑</dt>
                  <dd className="mt-2 text-sm leading-6 text-muted-foreground sm:text-base sm:leading-7">
                    {card.roleAnalysis.criteriaDesignLogic}
                  </dd>
                </div>
              </dl>
            </section>
          )}

          <div className="mb-7 border-b pb-6">
            <h3 className="font-sans text-xl font-semibold">如何判断这个人合适</h3>
            <p className="mt-2 max-w-3xl text-sm leading-6 text-muted-foreground">
              面试时按以下顺序逐项判断。先问统一主问题，需要核实时再展开评分依据。
            </p>
          </div>

          <div className="space-y-5">
            {card.criteria.map((item, index) => {
              const expanded = expandedCriteria.has(item.id)
              return (
                <article
                  id={criterionAnchor(item)}
                  key={item.id}
                  className="scroll-mt-6 overflow-hidden rounded-2xl border bg-card shadow-sm"
                >
                  <div className="grid grid-cols-[52px_minmax(0,1fr)]">
                    <div className="border-r bg-muted/45 px-3 py-5 text-center font-mono text-sm text-muted-foreground sm:py-6">
                      {String(index + 1).padStart(2, '0')}
                    </div>
                    <div className="min-w-0 px-4 py-5 sm:px-6 sm:py-6">
                      <div className="flex flex-wrap items-center gap-2">
                        <h4 className="font-sans text-lg font-semibold sm:text-xl">{item.label}</h4>
                        <span className="rounded-full bg-muted px-2.5 py-1 text-xs font-medium">
                          {criterionTypeLabels[item.type]}
                        </span>
                        {item.type !== 'disqualifier' && (
                          <span className="text-sm text-muted-foreground">权重 {item.weight}%</span>
                        )}
                        <span className="ml-auto rounded-full border px-2.5 py-1 text-xs font-medium">
                          {stageLabels[item.primaryStage]}
                        </span>
                      </div>

                      <p className="mt-3 max-w-3xl text-sm leading-6 text-muted-foreground sm:text-base sm:leading-7">
                        {item.description}
                      </p>

                      <div className="mt-5 border-l-2 border-foreground bg-muted/45 px-4 py-3.5">
                        <p className="text-xs font-semibold text-muted-foreground">统一主问题</p>
                        <p className="mt-1.5 text-sm font-medium leading-6 sm:text-base sm:leading-7">
                          {item.verificationQuestion}
                        </p>
                      </div>

                      <button
                        type="button"
                        aria-expanded={expanded}
                        aria-controls={`${criterionAnchor(item)}-details`}
                        aria-label={`${expanded ? '收起' : '展开'}${item.label}的评估详情`}
                        className="mt-4 flex w-full items-center justify-between border-t pt-4 text-left text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
                        onClick={() => toggleCriterion(item.id)}
                      >
                        <span>{expanded ? '收起评估详情' : '查看追问、评分与依据'}</span>
                        <ChevronDown
                          className={`size-4 transition-transform ${expanded ? 'rotate-180' : ''}`}
                        />
                      </button>

                      {expanded && (
                        <div id={`${criterionAnchor(item)}-details`} className="mt-5 space-y-7">
                          <section>
                            <h5 className="text-sm font-semibold">建议追问</h5>
                            <ol className="mt-3 space-y-2 text-sm leading-6 sm:text-base">
                              {item.followUpQuestions.map((question, questionIndex) => (
                                <li key={question} className="flex gap-3">
                                  <span className="font-mono text-xs leading-6 text-muted-foreground">
                                    {questionIndex + 1}
                                  </span>
                                  <span>{question}</span>
                                </li>
                              ))}
                            </ol>
                          </section>

                          {item.evidenceToCapture && item.evidenceToCapture.length > 0 && (
                            <section>
                              <h5 className="text-sm font-semibold">面试时需要记录</h5>
                              <ul className="mt-3 space-y-2 text-sm leading-6 sm:text-base">
                                {item.evidenceToCapture.map((evidence) => (
                                  <li key={evidence} className="flex gap-3">
                                    <span aria-hidden="true" className="text-muted-foreground">
                                      ·
                                    </span>
                                    <span>{evidence}</span>
                                  </li>
                                ))}
                              </ul>
                            </section>
                          )}

                          <section>
                            <h5 className="text-sm font-semibold">评分锚点</h5>
                            <ol aria-label="评分锚点" className="mt-3 divide-y border-y">
                              {[
                                ['1 分', item.anchors.low],
                                ['3 分', item.anchors.medium],
                                ['5 分', item.anchors.high],
                              ].map(([score, anchor]) => (
                                <li
                                  key={score}
                                  className="grid gap-1 py-3 sm:grid-cols-[64px_1fr] sm:gap-4"
                                >
                                  <span className="font-semibold">{score}</span>
                                  <span className="text-sm leading-6 text-muted-foreground sm:text-base">
                                    {anchor}
                                  </span>
                                </li>
                              ))}
                            </ol>
                          </section>

                          <section className="space-y-5 border-t pt-5">
                            <div>
                              <h5 className="text-sm font-semibold">输入依据</h5>
                              <div className="mt-2 space-y-3 text-sm leading-6 text-muted-foreground sm:text-base">
                                {item.supportingJdEvidence &&
                                  item.supportingJdEvidence.length > 0 && (
                                    <div>
                                      <span className="font-medium text-foreground">JD：</span>
                                      {item.supportingJdEvidence.join('；')}
                                    </div>
                                  )}
                                {item.supportingClarificationEvidence &&
                                  item.supportingClarificationEvidence.length > 0 && (
                                    <div>
                                      <span className="font-medium text-foreground">
                                        需求澄清：
                                      </span>
                                      {item.supportingClarificationEvidence.join('；')}
                                    </div>
                                  )}
                                {(!item.supportingJdEvidence ||
                                  item.supportingJdEvidence.length === 0) &&
                                  (!item.supportingClarificationEvidence ||
                                    item.supportingClarificationEvidence.length === 0) && (
                                    <p>{item.jdEvidence}</p>
                                  )}
                              </div>
                            </div>
                            <div>
                              <h5 className="text-sm font-semibold">偏差提醒</h5>
                              <p className="mt-2 text-sm leading-6 text-muted-foreground sm:text-base">
                                {item.biasWarning}
                              </p>
                            </div>
                          </section>
                        </div>
                      )}
                    </div>
                  </div>
                </article>
              )
            })}
          </div>

          <details className="mt-6 border-t pt-5">
            <summary className="cursor-pointer text-sm font-medium text-muted-foreground">
              查看原始 JD
            </summary>
            <pre className="mt-4 max-h-80 overflow-auto whitespace-pre-wrap font-sans text-sm leading-6 text-muted-foreground">
              {card.jdText}
            </pre>
          </details>
        </section>
      </div>
    </main>
  )
}
