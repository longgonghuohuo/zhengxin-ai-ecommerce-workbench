import type { FunnelSummary } from '../types'

const funnelFields: Array<{ key: keyof FunnelSummary; label: string }> = [
  { key: 'resumes', label: '简历' },
  { key: 'hrScheduled', label: '约到一面' },
  { key: 'hrPassed', label: '一面通过' },
  { key: 'businessEntered', label: '进入二面' },
  { key: 'businessPassed', label: '二面通过' },
  { key: 'finalEntered', label: '进入终面' },
  { key: 'hired', label: '录取' },
]

export const FunnelStrip = ({ funnel }: { funnel: FunnelSummary }) => (
  <div className="grid min-w-[760px] grid-cols-7 divide-x rounded-xl border bg-background">
    {funnelFields.map((field) => (
      <div key={field.key} className="px-3 py-3 text-center">
        <p className="text-xl font-semibold tabular-nums">
          {field.key === 'finalEntered' && funnel.finalEntered === null
            ? '—'
            : (funnel[field.key] ?? 0)}
        </p>
        <p className="mt-1 text-xs text-muted-foreground">{field.label}</p>
      </div>
    ))}
  </div>
)
