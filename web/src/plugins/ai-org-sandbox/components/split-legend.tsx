import { cn } from '@/lib/utils'
import type { SplitTier } from '../types'
import { SILICON_SCENE_COUNT, TIERS, TIER_COUNTS, TOTAL_SCENE_COUNT } from '../data'
import { tierClass } from '../utils'

interface SplitLegendProps {
  /** 当前被隔离的档位；null 表示全部显示 */
  isolated: SplitTier | null
  onIsolate: (tier: SplitTier | null) => void
  className?: string
}

/**
 * 硅碳四档图例。计数取自 TIER_COUNTS（从场景表算出来的），不手写数字 ——
 * 图例上的数和画面上的方块数必须永远一致。
 */
export function SplitLegend({ isolated, onIsolate, className }: SplitLegendProps) {
  return (
    <div className={className}>
      {/* 一条占满宽度的比例带：硅碳的分界线在哪，一眼就看到 */}
      <div className="flex h-1.5 w-full overflow-hidden rounded-full">
        {TIERS.map((tier) => (
          <span
            key={tier.key}
            className={cn('h-full transition-opacity duration-200', tierClass(tier.key))}
            style={{
              width: `${(TIER_COUNTS[tier.key] / TOTAL_SCENE_COUNT) * 100}%`,
              background: 'var(--sbx-c)',
              opacity: isolated && isolated !== tier.key ? 0.25 : 1,
            }}
          />
        ))}
      </div>
      <p className="mt-2 text-[11px] text-[var(--sbx-text-faint)]">
        {TOTAL_SCENE_COUNT} 个业务动作里，
        <span className="text-[var(--sbx-tier-solo)]">{SILICON_SCENE_COUNT} 个已经由硅基接手</span>
        ，其余仍由碳基主导或独占。
      </p>

      <div className="mt-3 grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
        {TIERS.map((tier) => {
          const active = isolated === tier.key
          return (
            <button
              key={tier.key}
              type="button"
              onClick={() => onIsolate(active ? null : tier.key)}
              aria-pressed={active}
              className={cn(
                'group rounded-lg border px-3 py-2.5 text-left transition-all duration-200',
                tierClass(tier.key),
                active
                  ? 'border-[var(--sbx-c)] bg-[color-mix(in_srgb,var(--sbx-c)_14%,var(--sbx-panel))]'
                  : 'border-[var(--sbx-line)] bg-[var(--sbx-panel)] hover:border-[color-mix(in_srgb,var(--sbx-c)_55%,transparent)]',
                isolated && !active && 'opacity-45'
              )}
            >
              <div className="flex items-baseline gap-2">
                <span className="text-2xl font-semibold tabular-nums text-[var(--sbx-c)]">
                  {TIER_COUNTS[tier.key]}
                </span>
                <span className="text-xs font-medium text-[var(--sbx-text)]">{tier.label}</span>
              </div>
              <p className="mt-1 text-[11px] leading-relaxed text-[var(--sbx-text-faint)]">
                {tier.desc}
              </p>
            </button>
          )
        })}
      </div>
    </div>
  )
}

export default SplitLegend
