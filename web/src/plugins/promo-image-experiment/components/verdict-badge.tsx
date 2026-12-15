import { Badge } from '@/components/ui/badge'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'
import type { PromoVerdict } from '../types'
import { VERDICT_LABELS, VERDICT_TONES } from '../utils/promo-image-experiment'

interface VerdictBadgeProps {
  verdict: PromoVerdict
  reason?: string
  className?: string
}

/**
 * 判定徽章。理由挂在 tooltip 里而不是省略——
 * 「为什么是这个结论」比结论本身更重要，尤其是 no_conclusion。
 */
export function VerdictBadge({ verdict, reason, className }: VerdictBadgeProps) {
  const badge = (
    <Badge variant="secondary" className={cn(VERDICT_TONES[verdict], 'font-medium', className)}>
      {VERDICT_LABELS[verdict]}
    </Badge>
  )

  if (!reason) return badge

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="inline-flex cursor-help">{badge}</span>
      </TooltipTrigger>
      <TooltipContent className="max-w-sm">
        <p className="text-xs leading-relaxed">{reason}</p>
      </TooltipContent>
    </Tooltip>
  )
}
