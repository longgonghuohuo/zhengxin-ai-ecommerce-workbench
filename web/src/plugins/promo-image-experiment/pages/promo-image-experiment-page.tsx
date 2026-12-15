import { useState } from 'react'
import { Gavel, Import } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import {
  FissionImportSheet,
  IntakeChat,
  IntakeConfirmTable,
  MetricFillSheet,
  PowerCheckCard,
  VariantBoard,
} from '../components'
import {
  usePromoExperiments,
  usePromoIntake,
  usePromoProducts,
  usePromoVariants,
  useSettlePromoExperiment,
} from '../hooks'
import type { PromoVariant } from '../types'

/**
 * 六步闭环看板，对齐陪跑手册的「单 SKU 两周最小闭环」：
 * 建产品事实 → 进料 → 拆 → 改 → 测前预检 → 回填与判定。
 */
export function PromoImageExperimentPage() {
  const [productId, setProductId] = useState<number | null>(null)
  const [intakeId, setIntakeId] = useState<number | null>(null)
  const [experimentId, setExperimentId] = useState<number | null>(null)
  const [metricVariant, setMetricVariant] = useState<PromoVariant | null>(null)
  const [metricSheetOpen, setMetricSheetOpen] = useState(false)
  const [importSheetOpen, setImportSheetOpen] = useState(false)

  const products = usePromoProducts({ page: 1, pageSize: 100 })
  const experiments = usePromoExperiments({
    page: 1,
    pageSize: 50,
    productId: productId ?? undefined,
  })
  const variants = usePromoVariants(experimentId)
  const intake = usePromoIntake(intakeId)
  const settleExperiment = useSettlePromoExperiment()

  const productList = products.data?.list ?? []
  const experimentList = experiments.data?.list ?? []
  const variantList = variants.data ?? []

  // 只是一次数组查找，用 useMemo 反而要为不稳定的 list 引用再包一层，得不偿失。
  const selectedProduct = productList.find((item) => item.ID === productId) ?? null
  const selectedExperiment = experimentList.find((item) => item.ID === experimentId) ?? null

  return (
    <div className="w-full space-y-6">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold">推广图实验</h1>
        <p className="text-muted-foreground text-sm">
          找 → 拆改（爆款主图裂变）→ 测 → 留。导入的候选图一律记为待定，胜负只由平台真实数据决定。
        </p>
      </div>

      <Card className="w-full">
        <CardHeader>
          <CardTitle className="text-base">① 选一个 SKU</CardTitle>
          <CardDescription>
            产品事实决定改图时什么能改、什么绝对不能改，是整轮实验的红线来源。
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <Label>产品事实</Label>
            <Select
              value={productId ? String(productId) : undefined}
              onValueChange={(value) => {
                setProductId(Number(value))
                setExperimentId(null)
              }}
            >
              <SelectTrigger>
                <SelectValue placeholder="选择一个已建档的 SKU" />
              </SelectTrigger>
              <SelectContent>
                {productList.map((product) => (
                  <SelectItem key={product.ID} value={String(product.ID)}>
                    {product.name}（{product.sku}）
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {selectedProduct ? (
            <div className="space-y-1 text-xs">
              <p className="text-muted-foreground">禁用表达</p>
              <div className="flex flex-wrap gap-1.5">
                {(selectedProduct.facts?.forbiddenClaims ?? []).map((claim) => (
                  <Badge key={claim} variant="outline">
                    {claim}
                  </Badge>
                ))}
                {(selectedProduct.facts?.forbiddenClaims ?? []).length === 0 ? (
                  <span className="text-muted-foreground">未填写</span>
                ) : null}
              </div>
            </div>
          ) : null}
        </CardContent>
      </Card>

      <div className="grid gap-4 lg:grid-cols-2">
        <div className="space-y-4">
          <p className="text-sm font-medium">② 找：把历史数据交给系统</p>
          <IntakeChat
            productId={productId ?? undefined}
            onSubmitted={(created) => setIntakeId(created.ID)}
          />
        </div>
        <div className="space-y-4">
          <p className="text-sm font-medium">确认数字</p>
          {intake.data ? (
            <IntakeConfirmTable intake={intake.data} productId={productId ?? undefined} />
          ) : (
            <Card className="w-full">
              <CardContent className="text-muted-foreground py-8 text-sm">
                提交之后，解析结果会显示在这里等你确认。
              </CardContent>
            </Card>
          )}
        </div>
      </div>

      <Separator />

      <Card className="w-full">
        <CardHeader>
          <CardTitle className="text-base">③ 选一轮实验</CardTitle>
          <CardDescription>判定只在同一轮实验内做，不跨实验比较。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <Select
            value={experimentId ? String(experimentId) : undefined}
            onValueChange={(value) => setExperimentId(Number(value))}
          >
            <SelectTrigger className="sm:max-w-md">
              <SelectValue placeholder="选择一轮实验" />
            </SelectTrigger>
            <SelectContent>
              {experimentList.map((experiment) => (
                <SelectItem key={experiment.ID} value={String(experiment.ID)}>
                  {experiment.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          {selectedExperiment ? (
            <div className="text-muted-foreground grid gap-2 text-xs sm:grid-cols-2">
              <span>主假设：{selectedExperiment.hypothesis || '未记录'}</span>
              <span>
                最短观察期：{selectedExperiment.minDays} 天 · 状态：{selectedExperiment.status}
              </span>
            </div>
          ) : null}
        </CardContent>
      </Card>

      {experimentId ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-sm font-medium">④ 改与测：版本对比</p>
            <Button variant="outline" size="sm" onClick={() => setImportSheetOpen(true)}>
              <Import className="size-4" />
              从爆款主图裂变导入
            </Button>
          </div>
          <p className="text-muted-foreground text-xs">
            候选图在「爆款主图裂变」里生成，这里只负责把它拉上测试台。
            导入时必须说清这一版测的是哪一项，否则日后无论输赢都无法归因。
          </p>
          <VariantBoard
            variants={variantList}
            onFillMetrics={(variant) => {
              setMetricVariant(variant)
              setMetricSheetOpen(true)
            }}
          />
        </div>
      ) : null}

      <div className="space-y-3">
        <p className="text-sm font-medium">⑤ 测前预检</p>
        <PowerCheckCard defaultBaselineUctr={selectedProduct?.baselineUctr} />
      </div>

      {experimentId ? (
        <Card className="w-full">
          <CardHeader>
            <CardTitle className="text-base">⑥ 留：结单并写入证据库</CardTitle>
            <CardDescription>
              未跑满最短观察期会被拒绝。守门指标缺失时，即使点击率提升也只判到「无结论」。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              disabled={settleExperiment.isPending || selectedExperiment?.status === 'settled'}
              onClick={() => settleExperiment.mutate(experimentId)}
            >
              <Gavel className="size-4" />
              {selectedExperiment?.status === 'settled' ? '已结单' : '结单判定'}
            </Button>
          </CardContent>
        </Card>
      ) : null}

      <MetricFillSheet
        variant={metricVariant}
        open={metricSheetOpen}
        onOpenChange={setMetricSheetOpen}
      />

      {experimentId ? (
        <FissionImportSheet
          experimentId={experimentId}
          open={importSheetOpen}
          onOpenChange={setImportSheetOpen}
        />
      ) : null}
    </div>
  )
}

export default PromoImageExperimentPage
