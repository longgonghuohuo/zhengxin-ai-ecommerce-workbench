import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { FissionCopyOptions, RulePack } from '../types'

interface CopyOptionsFormProps {
  pack: RulePack
  value: FissionCopyOptions
  disabled?: boolean
  onChange: (value: FissionCopyOptions) => void
}

const toggle = (items: string[], item: string, checked: boolean) =>
  checked ? [...new Set([...items, item])] : items.filter((current) => current !== item)

export const CopyOptionsForm = ({ pack, value, disabled, onChange }: CopyOptionsFormProps) => {
  const options = pack.optionMenus
  const hasOptions =
    options.titles.length > 0 ||
    options.benefits.length > 0 ||
    options.prices.length > 0 ||
    options.layouts.length > 0

  if (!hasOptions) return null

  return (
    <section className="bg-card rounded-2xl border p-4">
      <h2 className="font-semibold">BUV 文案选项</h2>
      <p className="text-muted-foreground mt-1 text-sm">选中内容会优先用于方案；留空则参考原图的构图、场景和卖点拟定。</p>
      <div className="mt-5 grid gap-5 xl:grid-cols-2">
        {options.titles.length > 0 && (
          <div className="space-y-2">
            <Label>主标题</Label>
            <Select
              value={value.title || 'automatic'}
              disabled={disabled}
              onValueChange={(title) => onChange({ ...value, title: title === 'automatic' ? '' : title })}
            >
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="automatic">由模型拟定</SelectItem>
                {options.titles.map((title) => <SelectItem key={title} value={title}>{title}</SelectItem>)}
              </SelectContent>
            </Select>
          </div>
        )}
        {options.layouts.length > 0 && (
          <div className="space-y-2">
            <Label>版式</Label>
            <Select
              value={value.layout || 'automatic'}
              disabled={disabled}
              onValueChange={(layout) => onChange({ ...value, layout: layout === 'automatic' ? '' : layout })}
            >
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="automatic">按参考图自动匹配</SelectItem>
                {options.layouts.map((layout) => <SelectItem key={layout} value={layout}>{layout}</SelectItem>)}
              </SelectContent>
            </Select>
          </div>
        )}
        <div className="space-y-2 xl:col-span-2">
          <Label htmlFor="fission-background-color">背景颜色</Label>
          <Input
            id="fission-background-color"
            value={value.backgroundColor}
            disabled={disabled}
            maxLength={30}
            placeholder="留空沿用参考图色系，例如：墨绿色、冰蓝色"
            onChange={(event) => onChange({ ...value, backgroundColor: event.target.value })}
          />
        </div>
        {options.benefits.length > 0 && (
          <div className="space-y-3 xl:col-span-2">
            <Label>利益点（可多选）</Label>
            <div className="grid gap-2 lg:grid-cols-2">
              {options.benefits.map((benefit) => (
                <label key={benefit.code} className="flex cursor-pointer items-start gap-3 rounded-xl border p-3">
                  <Checkbox
                    checked={value.benefitCodes.includes(benefit.code)}
                    disabled={disabled}
                    onCheckedChange={(checked) =>
                      onChange({ ...value, benefitCodes: toggle(value.benefitCodes, benefit.code, checked === true) })
                    }
                  />
                  <span className="min-w-0 text-sm">
                    <span className="font-medium">{benefit.code} · {benefit.bottom}</span>
                    <span className="text-muted-foreground mt-1 block text-xs leading-5">{benefit.combo}</span>
                  </span>
                </label>
              ))}
            </div>
          </div>
        )}
        {options.prices.length > 0 && (
          <div className="space-y-3 xl:col-span-2">
            <Label>价格 / 促销（可多选，位置参考原图）</Label>
            <div className="flex flex-wrap gap-3">
              {options.prices.map((price) => (
                <label key={price} className="flex cursor-pointer items-center gap-2 rounded-xl border px-3 py-2 text-sm">
                  <Checkbox
                    checked={value.prices.includes(price)}
                    disabled={disabled}
                    onCheckedChange={(checked) =>
                      onChange({ ...value, prices: toggle(value.prices, price, checked === true) })
                    }
                  />
                  {price}
                </label>
              ))}
            </div>
          </div>
        )}
      </div>
    </section>
  )
}
