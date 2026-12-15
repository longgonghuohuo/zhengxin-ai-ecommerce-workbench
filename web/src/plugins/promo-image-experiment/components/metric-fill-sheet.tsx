import { useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { useFillPromoMetrics } from '../hooks'
import type { PromoVariant } from '../types'

interface MetricFillSheetProps {
  variant: PromoVariant | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

const toNumber = (value: string): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

/**
 * 回填平台真实数据。
 *
 * 这是唯一能让一个版本脱离「待定」的入口——AI 生成的候选图自己走不到这一步。
 * 守门指标可以留空，但留空的后果会明确写在界面上：这一版最高只能判到「无结论」。
 */
export function MetricFillSheet({ variant, open, onOpenChange }: MetricFillSheetProps) {
  const [impressionUv, setImpressionUv] = useState('')
  const [clickUv, setClickUv] = useState('')
  const [impressionPv, setImpressionPv] = useState('')
  const [clickPv, setClickPv] = useState('')
  const [addToCartRate, setAddToCartRate] = useState('')
  const [conversionRate, setConversionRate] = useState('')
  const [gmv, setGmv] = useState('')

  const fillMetrics = useFillPromoMetrics()

  useEffect(() => {
    if (!variant) return
    setImpressionUv(variant.impressionUv ? String(variant.impressionUv) : '')
    setClickUv(variant.clickUv ? String(variant.clickUv) : '')
    setImpressionPv(variant.impressionPv ? String(variant.impressionPv) : '')
    setClickPv(variant.clickPv ? String(variant.clickPv) : '')
    setAddToCartRate(variant.addToCartRate ? String(variant.addToCartRate) : '')
    setConversionRate(variant.conversionRate ? String(variant.conversionRate) : '')
    setGmv(variant.gmv ? String(variant.gmv) : '')
  }, [variant])

  const guardrailEmpty = !addToCartRate && !conversionRate && !gmv

  const handleSubmit = () => {
    if (!variant) return
    fillMetrics.mutate(
      {
        id: variant.ID,
        impressionUv: toNumber(impressionUv),
        clickUv: toNumber(clickUv),
        impressionPv: toNumber(impressionPv),
        clickPv: toNumber(clickPv),
        addToCartRate: toNumber(addToCartRate),
        conversionRate: toNumber(conversionRate),
        gmv: toNumber(gmv),
      },
      { onSuccess: () => onOpenChange(false) }
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full sm:max-w-lg">
        <SheetHeader>
          <SheetTitle>回填真实数据 · {variant?.label ?? ''}</SheetTitle>
          <SheetDescription>
            只填平台后台导出的真实数字。这是唯一能让这一版脱离「待定」的入口。
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-4 overflow-y-auto px-4 pb-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="metric-impression-uv">曝光 UV（必填）</Label>
              <Input
                id="metric-impression-uv"
                value={impressionUv}
                onChange={(event) => setImpressionUv(event.target.value)}
                inputMode="decimal"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="metric-click-uv">点击 UV</Label>
              <Input
                id="metric-click-uv"
                value={clickUv}
                onChange={(event) => setClickUv(event.target.value)}
                inputMode="decimal"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="metric-impression-pv">曝光 PV</Label>
              <Input
                id="metric-impression-pv"
                value={impressionPv}
                onChange={(event) => setImpressionPv(event.target.value)}
                inputMode="decimal"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="metric-click-pv">点击 PV</Label>
              <Input
                id="metric-click-pv"
                value={clickPv}
                onChange={(event) => setClickPv(event.target.value)}
                inputMode="decimal"
              />
            </div>
          </div>

          <div className="space-y-2">
            <p className="text-sm font-medium">守门指标</p>
            <p className="text-muted-foreground text-xs">
              留空的话，这一版即使点击率显著提升也只能判到「无结论」——
              因为无法确认它没有吸引来错误人群。
            </p>
            <div className="grid gap-4 sm:grid-cols-3">
              <div className="space-y-1.5">
                <Label htmlFor="metric-cart">加购率</Label>
                <Input
                  id="metric-cart"
                  value={addToCartRate}
                  onChange={(event) => setAddToCartRate(event.target.value)}
                  inputMode="decimal"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="metric-conversion">成交转化率</Label>
                <Input
                  id="metric-conversion"
                  value={conversionRate}
                  onChange={(event) => setConversionRate(event.target.value)}
                  inputMode="decimal"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="metric-gmv">GMV</Label>
                <Input
                  id="metric-gmv"
                  value={gmv}
                  onChange={(event) => setGmv(event.target.value)}
                  inputMode="decimal"
                />
              </div>
            </div>
            {guardrailEmpty ? (
              <p className="text-amber-600 dark:text-amber-400 text-xs">
                当前守门指标为空，结单时这一版最高只能判到「无结论」。
              </p>
            ) : null}
          </div>
        </div>

        <SheetFooter>
          <Button onClick={handleSubmit} disabled={fillMetrics.isPending || !impressionUv}>
            {fillMetrics.isPending ? '保存中…' : '保存'}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
