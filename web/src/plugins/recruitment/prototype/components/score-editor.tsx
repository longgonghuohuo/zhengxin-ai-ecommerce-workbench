import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { criterionTypeLabels } from '../prototype-data'
import type { PrototypeCriterion, PrototypeScore } from '../prototype-types'

interface ScoreEditorProps {
  criteria: PrototypeCriterion[]
  scores: Record<string, PrototypeScore>
  onChange: (criterionId: string, score: PrototypeScore) => void
  compact?: boolean
}

export const ScoreEditor = ({ criteria, scores, onChange, compact = false }: ScoreEditorProps) => (
  <div className="space-y-4 font-sans" aria-label="岗位评分项">
    {criteria.map((criterion, index) => {
      const current = scores[criterion.id] ?? { score: 0, note: '' }
      return (
        <article key={criterion.id} className="overflow-hidden rounded-xl border bg-card shadow-xs">
          <header className="border-b bg-muted/30 p-4">
            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-start">
              <div className="flex min-w-0 items-start gap-3">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full border bg-background font-mono text-xs font-semibold">
                  {String(index + 1).padStart(2, '0')}
                </span>
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="text-base font-semibold leading-6">{criterion.label}</h3>
                    <Badge variant="outline" className="font-sans font-normal">
                      {criterionTypeLabels[criterion.type]}
                    </Badge>
                    <span className="text-xs text-muted-foreground">权重 {criterion.weight}%</span>
                  </div>
                  {!compact && (
                    <p className="mt-2 text-sm leading-6 text-muted-foreground">
                      {criterion.description}
                    </p>
                  )}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-3 lg:justify-end">
                <span
                  className={`min-w-16 text-right text-xs font-medium ${
                    current.score > 0 ? 'text-foreground' : 'text-muted-foreground'
                  }`}
                >
                  {current.score > 0 ? `已选 ${current.score} 分` : '请评分'}
                </span>
                <div
                  className="flex items-center gap-1.5 rounded-xl border bg-background p-1.5"
                  aria-label={`${criterion.label}评分`}
                >
                  {[1, 2, 3, 4, 5].map((value) => {
                    const selected = current.score === value
                    return (
                      <Button
                        key={value}
                        type="button"
                        size="sm"
                        variant="ghost"
                        className={`size-9 rounded-lg border p-0 text-sm font-semibold transition-all ${
                          selected
                            ? 'bg-foreground text-background shadow-sm ring-2 ring-foreground/20 ring-offset-2 hover:bg-foreground hover:text-background'
                            : 'border-transparent bg-muted/45 text-foreground hover:border-border hover:bg-muted'
                        }`}
                        onClick={() => onChange(criterion.id, { ...current, score: value })}
                        aria-label={`${criterion.label} ${value} 分`}
                        aria-pressed={selected}
                      >
                        {value}
                      </Button>
                    )
                  })}
                </div>
              </div>
            </div>
          </header>

          <div className="space-y-4 p-4">
            <section className="rounded-lg border-l-4 border-foreground bg-muted/45 px-4 py-3.5">
              <p className="text-xs font-semibold text-muted-foreground">面试问题</p>
              <p className="mt-1.5 text-sm font-medium leading-6">
                {criterion.verificationQuestion}
              </p>
            </section>

            {!compact && (
              <div className="grid gap-2 text-xs leading-5 text-muted-foreground sm:grid-cols-3">
                <p className="rounded-lg border bg-background p-3">
                  <strong className="text-foreground">1 分</strong>
                  <br />
                  {criterion.anchors.low}
                </p>
                <p className="rounded-lg border bg-background p-3">
                  <strong className="text-foreground">3 分</strong>
                  <br />
                  {criterion.anchors.medium}
                </p>
                <p className="rounded-lg border bg-background p-3">
                  <strong className="text-foreground">5 分</strong>
                  <br />
                  {criterion.anchors.high}
                </p>
              </div>
            )}

            <div className="space-y-2 border-t pt-4">
              <div className="flex items-center gap-2">
                <Label htmlFor={`${criterion.id}-score-note`} className="text-sm font-semibold">
                  面试官评价（选填）
                </Label>
                <span className="ml-auto text-xs text-muted-foreground">
                  {current.note.trim() ? '已填写' : '未填写'}
                </span>
              </div>
              <Textarea
                id={`${criterion.id}-score-note`}
                aria-label={`${criterion.label}的面试官评价`}
                value={current.note}
                onChange={(event) =>
                  onChange(criterion.id, { ...current, note: event.target.value })
                }
                placeholder="记录候选人回答中的事实证据和你的判断"
                rows={compact ? 3 : 4}
                className="bg-background text-sm leading-6"
              />
            </div>
          </div>
        </article>
      )
    })}
  </div>
)
