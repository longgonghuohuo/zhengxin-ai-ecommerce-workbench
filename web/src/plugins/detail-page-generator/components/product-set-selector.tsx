import { Minus, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { cn } from '@/lib/utils'
import type { DetailPageModule, ProductSetItem, ProductSetRole } from '../types'

interface ProductSetSelectorProps {
  roles: DetailPageModule[]
  items: ProductSetItem[]
  maxTotal: number
  maxPerRole: number
  readOnly?: boolean
  onChange: (items: ProductSetItem[]) => void
}
export const ProductSetSelector = ({
  roles,
  items,
  maxTotal,
  maxPerRole,
  readOnly,
  onChange,
}: ProductSetSelectorProps) => {
  const total = items.reduce((sum, item) => sum + item.count, 0)
  const change = (code: ProductSetRole, count: number) => {
    if (readOnly) return
    const others = items.filter((item) => item.code !== code)
    if (count <= 0) {
      onChange(others)
      return
    }
    if (count > maxPerRole || others.reduce((sum, item) => sum + item.count, 0) + count > maxTotal)
      return
    onChange([...others, { code, count }])
  }
  return (
    <section className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm font-semibold">套图内容</span>
        <Badge variant="outline">
          已选 {total} / {maxTotal} 张
        </Badge>
      </div>
      <p className="text-sm text-muted-foreground">选择需要的图片类型，每类 1–{maxPerRole} 张。</p>
      <div className="grid gap-3 sm:grid-cols-2">
        {roles.map((role) => {
          const count = items.find((item) => item.code === role.code)?.count ?? 0
          return (
            <div
              key={role.code}
              className={cn('space-y-3 rounded-xl border p-4', count > 0 && 'bg-muted')}
            >
              <label className="flex items-center gap-3">
                <Checkbox
                  checked={count > 0}
                  disabled={readOnly || (count === 0 && total >= maxTotal)}
                  onCheckedChange={(checked) =>
                    change(role.code as ProductSetRole, checked === true ? 1 : 0)
                  }
                />
                <span className="font-medium">{role.name}</span>
              </label>
              <p className="text-sm text-muted-foreground">{role.subtitle}</p>
              {count > 0 && (
                <div className="flex items-center gap-3">
                  <Button
                    type="button"
                    size="icon"
                    variant="outline"
                    disabled={readOnly || count <= 1}
                    aria-label={`${role.name}减少一张`}
                    onClick={() => change(role.code as ProductSetRole, count - 1)}
                  >
                    <Minus className="h-4 w-4" />
                  </Button>
                  <span className="text-sm">{count} 张</span>
                  <Button
                    type="button"
                    size="icon"
                    variant="outline"
                    disabled={readOnly || count >= maxPerRole || total >= maxTotal}
                    aria-label={`${role.name}增加一张`}
                    onClick={() => change(role.code as ProductSetRole, count + 1)}
                  >
                    <Plus className="h-4 w-4" />
                  </Button>
                </div>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
