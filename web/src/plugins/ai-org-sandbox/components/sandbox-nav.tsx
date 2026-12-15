import { Gauge, GitCompareArrows, Orbit, Route, Users } from 'lucide-react'
import { cn } from '@/lib/utils'
import { COMPANY, HUMAN_ONLY_SCENES, SILICON_SCENE_COUNT, TOTAL_SCENE_COUNT } from '../data'
import type { SandboxView } from '../types'

const VIEWS: { key: SandboxView; label: string; hint: string; icon: typeof Orbit }[] = [
  { key: 'galaxy', label: '开场', hint: '待机与开场', icon: Orbit },
  { key: 'flow', label: '业务流', hint: `${TOTAL_SCENE_COUNT} 棒接力，可播放`, icon: Route },
  { key: 'contrast', label: '前后对比', hint: '部门制 ⇄ 业务流', icon: GitCompareArrows },
  { key: 'org', label: '硅碳花名册', hint: '智能体与人各管哪几棒', icon: Users },
  { key: 'tenx', label: '十倍从哪来', hint: '四个乘数与首战图', icon: Gauge },
]

interface SandboxNavProps {
  view: SandboxView
  onChange: (view: SandboxView) => void
}

/** 顶部视图切换条。沙盘没有固定顺序，五个视图随便跳。 */
export function SandboxNav({ view, onChange }: SandboxNavProps) {
  return (
    <header className="relative z-20 flex shrink-0 flex-wrap items-center gap-x-6 gap-y-3 border-b border-[var(--sbx-line)] bg-[color-mix(in_srgb,var(--sbx-panel)_70%,transparent)] px-5 py-3 backdrop-blur-xl">
      <div className="flex items-baseline gap-3">
        <span className="text-sm font-semibold tracking-tight text-[var(--sbx-text)]">
          {COMPANY.name}
        </span>
        <span className="text-[11px] text-[var(--sbx-text-faint)]">AI 组织沙盘</span>
      </div>

      <nav className="flex flex-wrap items-center gap-1">
        {VIEWS.map((item) => {
          const Icon = item.icon
          const active = view === item.key
          return (
            <button
              key={item.key}
              type="button"
              onClick={() => onChange(item.key)}
              aria-current={active ? 'page' : undefined}
              title={item.hint}
              className={cn(
                'flex items-center gap-2 rounded-md px-3 py-1.5 text-xs font-medium transition-colors duration-200',
                active
                  ? 'bg-[color-mix(in_srgb,var(--sbx-accent)_16%,transparent)] text-[var(--sbx-accent)]'
                  : 'text-[var(--sbx-text-dim)] hover:bg-[var(--sbx-panel-hi)] hover:text-[var(--sbx-text)]'
              )}
            >
              <Icon className="h-3.5 w-3.5" />
              {item.label}
            </button>
          )
        })}
      </nav>

      <div className="ml-auto flex items-center gap-4 text-[11px] text-[var(--sbx-text-faint)]">
        <span>
          硅基接手{' '}
          <span className="font-semibold tabular-nums text-[var(--sbx-tier-solo)]">
            {SILICON_SCENE_COUNT}
          </span>
          {' / '}
          只能人做{' '}
          <span className="font-semibold tabular-nums text-[var(--sbx-tier-human)]">
            {HUMAN_ONLY_SCENES.length}
          </span>
        </span>
        <span className="rounded border border-[var(--sbx-line)] px-1.5 py-0.5">
          {COMPANY.disclaimer}
        </span>
      </div>
    </header>
  )
}

export default SandboxNav
