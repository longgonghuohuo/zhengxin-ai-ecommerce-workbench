import { Check } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { DetailPageModule } from '../types'

interface ModuleSelectorProps {
  modules: DetailPageModule[]
  selected: string[]
  maxModules: number
  readOnly?: boolean
  onToggle: (code: string) => void
}

export const ModuleSelector = ({
  modules,
  selected,
  maxModules,
  readOnly,
  onToggle,
}: ModuleSelectorProps) => {
  const reachedCap = selected.length >= maxModules

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm font-semibold">包含模块（多选）</span>
        <Badge variant={reachedCap ? 'default' : 'outline'} className="rounded-full">
          已选 {selected.length} / {maxModules}
        </Badge>
      </div>
      {reachedCap && !readOnly && (
        <p className="text-xs text-muted-foreground">
          单个任务最多 {maxModules} 个模块。要换模块，先取消已选的再勾新的。
        </p>
      )}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {modules.map((module) => {
          const active = selected.includes(module.code)
          // 到达上限后只锁未选中的，已选中的仍可取消，否则用户会被卡死在一套组合里。
          const disabled = readOnly || (!active && reachedCap)
          return (
            <button
              key={module.code}
              type="button"
              disabled={disabled}
              aria-pressed={active}
              onClick={() => onToggle(module.code)}
              className={cn(
                'flex items-start gap-3 rounded-xl border p-3 text-left transition',
                'disabled:cursor-not-allowed disabled:opacity-45',
                active
                  ? 'border-[var(--dpg-teal)] bg-[var(--dpg-teal)]/10'
                  : 'border-border bg-background/60 hover:border-[var(--dpg-teal)]/50'
              )}
            >
              <span
                className={cn(
                  'mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded border',
                  active
                    ? 'border-[var(--dpg-teal)] bg-[var(--dpg-teal)] text-white'
                    : 'border-muted-foreground/40'
                )}
              >
                {active && <Check className="h-3 w-3" />}
              </span>
              <span className="min-w-0">
                <span className="block text-sm font-medium">{module.name}</span>
                <span className="mt-0.5 block text-xs leading-5 text-muted-foreground">
                  {module.subtitle}
                </span>
              </span>
            </button>
          )
        })}
      </div>
    </div>
  )
}
