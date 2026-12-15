import { ImageOff } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { AuthImage } from '@/plugins/media-library/components'
import type { PromoVariant } from '../types'
import {
  CHANGED_ELEMENT_LABELS,
  GUARDRAIL_LABELS,
  formatLiftPt,
  formatPValue,
  formatPercent,
} from '../utils/promo-image-experiment'
import { VerdictBadge } from './verdict-badge'

interface VariantBoardProps {
  variants: PromoVariant[]
  onFillMetrics: (variant: PromoVariant) => void
}

/**
 * 版本并排对比。
 *
 * 刻意把「改了什么 / 保持不变什么」放在图的正下方：
 * 一个版本如果说不清这两件事，它日后无论输赢都无法归因，等于白测。
 */
export function VariantBoard({ variants, onFillMetrics }: VariantBoardProps) {
  const list = variants ?? []

  if (list.length === 0) {
    return (
      <Card className="w-full">
        <CardContent className="text-muted-foreground py-8 text-sm">
          还没有任何版本。先登记对照组（当前线上图），再从「爆款主图裂变」导入候选图。
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="grid w-full gap-4 sm:grid-cols-2 xl:grid-cols-3">
      {list.map((variant) => (
        <Card key={variant.ID} className="flex flex-col">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between gap-2">
              <CardTitle className="text-sm">
                {variant.label}
                {variant.role === 'control' ? (
                  <Badge variant="outline" className="ml-2">
                    比较基准
                  </Badge>
                ) : null}
              </CardTitle>
              <VerdictBadge verdict={variant.verdict} reason={variant.verdictReason} />
            </div>
          </CardHeader>

          <CardContent className="flex flex-1 flex-col gap-3">
            <div className="bg-muted flex aspect-square items-center justify-center overflow-hidden rounded-md">
              {variant.assetId ? (
                <AuthImage
                  assetId={variant.assetId}
                  alt={variant.label}
                  className="size-full object-cover"
                />
              ) : (
                <ImageOff className="text-muted-foreground size-6" />
              )}
            </div>

            {variant.role === 'challenger' ? (
              <div className="space-y-1 text-xs">
                <p>
                  <span className="text-muted-foreground">改了：</span>
                  {variant.changedElement
                    ? CHANGED_ELEMENT_LABELS[variant.changedElement]
                    : '未声明'}
                  {variant.changedDetail ? ` · ${variant.changedDetail}` : ''}
                </p>
                <p className="text-muted-foreground">
                  保持不变：{(variant.fixedElements ?? []).join('、') || '未声明'}
                </p>
                {variant.evidenceLevel === 'compound' ? (
                  <p className="text-amber-600 dark:text-amber-400">
                    复合变化：结论只能说方向，不能归因到单一元素
                  </p>
                ) : null}
                {variant.inheritedFromRef ? (
                  <p className="text-muted-foreground">
                    <span className="line-clamp-2">裂变时继承：{variant.inheritedFromRef}</span>
                  </p>
                ) : null}
              </div>
            ) : null}

            <div className="mt-auto space-y-1 text-xs">
              {variant.impressionUv > 0 ? (
                <>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">UCTR</span>
                    <span className="tabular-nums">{formatPercent(variant.uctr)}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">曝光 / 点击 UV</span>
                    <span className="tabular-nums">
                      {variant.impressionUv.toLocaleString()} / {variant.clickUv.toLocaleString()}
                    </span>
                  </div>
                  {variant.role === 'challenger' && variant.pValue > 0 ? (
                    <>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">相对对照组</span>
                        <span className="tabular-nums">{formatLiftPt(variant.liftPt)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">p 值</span>
                        <span className="tabular-nums">{formatPValue(variant.pValue)}</span>
                      </div>
                    </>
                  ) : null}
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">守门指标</span>
                    <span>{GUARDRAIL_LABELS[variant.guardrailResult]}</span>
                  </div>
                </>
              ) : (
                <p className="text-muted-foreground">尚未回填真实数据</p>
              )}
            </div>

            <Button size="sm" variant="outline" onClick={() => onFillMetrics(variant)}>
              回填数据
            </Button>
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
