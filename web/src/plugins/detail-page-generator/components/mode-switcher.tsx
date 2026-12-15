import { Layers, Images } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { DetailPageTaskMode } from '../types'

const MODES: { value: DetailPageTaskMode; label: string; hint: string; icon: typeof Images }[] = [
  {
    value: 'reference',
    label: '参考复刻',
    hint: '上传爆款详情页，逐张复刻成你的产品版',
    icon: Images,
  },
  {
    value: 'module',
    label: '模块编排',
    hint: '不用参考图，勾选模块直接生成整组详情图',
    icon: Layers,
  },
]

interface ModeSwitcherProps {
  value: DetailPageTaskMode
  onChange: (mode: DetailPageTaskMode) => void
  disabled?: boolean
}

export const ModeSwitcher = ({ value, onChange, disabled }: ModeSwitcherProps) => (
  <div className="grid gap-3 sm:grid-cols-2">
    {MODES.map((mode) => {
      const Icon = mode.icon
      const active = mode.value === value
      return (
        <button
          key={mode.value}
          type="button"
          disabled={disabled}
          aria-pressed={active}
          onClick={() => onChange(mode.value)}
          className={cn(
            'flex items-start gap-3 rounded-2xl border p-4 text-left transition',
            'disabled:cursor-not-allowed disabled:opacity-60',
            active
              ? 'border-[var(--dpg-teal)] bg-[var(--dpg-teal)]/10 shadow-sm'
              : 'border-border bg-background/60 hover:border-[var(--dpg-teal)]/50'
          )}
        >
          <Icon
            className={cn(
              'mt-0.5 h-5 w-5 shrink-0',
              active ? 'text-[var(--dpg-teal)]' : 'text-muted-foreground'
            )}
          />
          <span className="min-w-0">
            <span className="block text-sm font-semibold">{mode.label}</span>
            <span className="mt-1 block text-xs leading-5 text-muted-foreground">{mode.hint}</span>
          </span>
        </button>
      )
    })}
  </div>
)
