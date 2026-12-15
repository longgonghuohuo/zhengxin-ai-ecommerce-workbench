import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'
import { DECOMPOSE_FRAMEWORK, type DimensionClass } from '../constants/framework'

/** A/B/C 三类的角标配色：让「哪些维度每版会变、哪些锁死」在表格里一眼可见。 */
const CLASS_STYLE: Record<DimensionClass, { label: string; className: string }> = {
  A: { label: 'A 版式·每版变化', className: 'bg-sky-100 text-sky-700 dark:bg-sky-950 dark:text-sky-300' },
  B: { label: 'B 风格·锁定调性', className: 'bg-violet-100 text-violet-700 dark:bg-violet-950 dark:text-violet-300' },
  C: { label: 'C 信息·照用户输入', className: 'bg-amber-100 text-amber-700 dark:bg-amber-950 dark:text-amber-300' },
}

interface DecomposeTableProps {
  /** 维度 key → 拆解短句 */
  values: Record<string, string>
  onChange: (key: string, value: string) => void
  disabled?: boolean
}

/**
 * 拆解结果表格：11 大类 60 维度，可逐条改写。
 *
 * 允许人工改写是刻意的——模型看图会有偏差，而这张表是下游出图提示词的唯一来源，
 * 改这里比改最终提示词更可控，也能顺手把改动沉淀进表格库复用。
 */
export const DecomposeTable = ({ values, onChange, disabled }: DecomposeTableProps) => (
  <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
    {DECOMPOSE_FRAMEWORK.map((category) => (
      <section key={category.name} className="rounded-lg border p-3">
        <header className="mb-2 flex items-center justify-between gap-2">
          <h3 className="text-sm font-medium">{category.name}</h3>
          <Badge variant="secondary" className={cn('text-[10px]', CLASS_STYLE[category.cls].className)}>
            {CLASS_STYLE[category.cls].label}
          </Badge>
        </header>
        <div className="space-y-2">
          {category.dims.map((dim) => {
            const cls = dim.cls ?? category.cls
            return (
              <div key={dim.key} className="space-y-1">
                <div className="flex items-center gap-1.5">
                  <label htmlFor={`dim-${dim.key}`} className="text-xs text-muted-foreground">
                    {dim.name}
                  </label>
                  {dim.cls && (
                    <Badge variant="secondary" className={cn('px-1 py-0 text-[9px]', CLASS_STYLE[cls].className)}>
                      {cls}
                    </Badge>
                  )}
                </div>
                <Input
                  id={`dim-${dim.key}`}
                  value={values[dim.key] ?? ''}
                  onChange={(e) => onChange(dim.key, e.target.value)}
                  placeholder={dim.samples?.[0] ?? dim.hint ?? ''}
                  disabled={disabled}
                  className="h-8 text-sm"
                />
              </div>
            )
          })}
        </div>
      </section>
    ))}
  </div>
)
