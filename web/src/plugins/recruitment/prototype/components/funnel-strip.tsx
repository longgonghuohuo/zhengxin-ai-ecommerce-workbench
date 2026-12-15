import { ArrowRight } from 'lucide-react'
import type { PrototypeFunnel } from '../prototype-types'

interface FunnelStripProps {
  funnel: PrototypeFunnel
  compact?: boolean
}

const metrics: Array<{ key: keyof PrototypeFunnel; label: string }> = [
  { key: 'resumes', label: '提交简历' },
  { key: 'hrScheduled', label: '约到一面' },
  { key: 'hrPassed', label: '一面通过' },
  { key: 'secondEntered', label: '进入二面' },
  { key: 'secondPassed', label: '二面通过' },
  { key: 'finalEntered', label: '进入终面' },
  { key: 'hired', label: '录取' },
]

export const FunnelStrip = ({ funnel, compact = false }: FunnelStripProps) => (
  <div className="overflow-x-auto">
    <dl
      className={`grid min-w-[760px] grid-cols-[repeat(13,minmax(0,1fr))] items-center ${compact ? 'gap-1' : 'gap-2'}`}
    >
      {metrics.map((metric, index) => (
        <div key={metric.key} className="contents">
          <div
            className={`rounded-lg bg-muted/70 text-center ${compact ? 'px-2 py-2' : 'px-3 py-3'}`}
          >
            <dt className="text-xs text-muted-foreground">{metric.label}</dt>
            <dd
              className={`${compact ? 'mt-0.5 text-lg' : 'mt-1 text-2xl'} font-semibold tabular-nums`}
            >
              {funnel[metric.key]}
            </dd>
          </div>
          {index < metrics.length - 1 && (
            <ArrowRight className="mx-auto size-4 text-muted-foreground/60" />
          )}
        </div>
      ))}
    </dl>
  </div>
)
