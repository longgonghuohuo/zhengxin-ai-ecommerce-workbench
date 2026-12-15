import { AlertTriangle, CheckCircle2, Loader2 } from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useConfirmPromoIntake } from '../hooks'
import type { PromoIntake } from '../types'
import { ISSUE_LABELS, formatPercent } from '../utils/promo-image-experiment'

interface IntakeConfirmTableProps {
  intake: PromoIntake
  productId?: number
}

/**
 * 解析结果确认页。
 *
 * 这一步是「能拿来当证据」和「AI 瞎猜」的分界线：
 * 图片和文字可以让模型直接理解，唯独数字要过一遍人眼，确认之前不写入任何实验记录。
 */
export function IntakeConfirmTable({ intake, productId }: IntakeConfirmTableProps) {
  const confirmIntake = useConfirmPromoIntake()
  const result = intake.parsedResult
  const issues = intake.issues ?? []

  if (intake.status === 'parsing') {
    return (
      <Card className="w-full">
        <CardContent className="text-muted-foreground flex items-center gap-2 py-8 text-sm">
          <Loader2 className="size-4 animate-spin" />
          正在整理成表，请稍候…
        </CardContent>
      </Card>
    )
  }

  if (intake.status === 'failed') {
    return (
      <Alert variant="destructive">
        <AlertTriangle className="size-4" />
        <AlertTitle>解析失败</AlertTitle>
        <AlertDescription>{intake.errorMessage || '未知原因，请重新提交'}</AlertDescription>
      </Alert>
    )
  }

  const grouped = issues.reduce<Record<string, number>>((accumulator, issue) => {
    accumulator[issue.kind] = (accumulator[issue.kind] ?? 0) + 1
    return accumulator
  }, {})

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle className="text-base">确认一下数字</CardTitle>
        <CardDescription>
          读到 {result.experimentCount} 组实验、{result.analysisRows} 条记录、
          {result.uniqueImages} 张图
          {result.duplicateRows > 0 ? `，已丢弃 ${result.duplicateRows} 条重复快照` : ''}。
          确认之前不会写入任何实验记录。
        </CardDescription>
      </CardHeader>

      <CardContent className="space-y-4">
        {issues.length > 0 ? (
          <Alert>
            <AlertTriangle className="size-4" />
            <AlertTitle>有 {issues.length} 处需要你留意</AlertTitle>
            <AlertDescription className="space-y-2">
              <div className="flex flex-wrap gap-1.5">
                {Object.entries(grouped).map(([kind, count]) => (
                  <Badge key={kind} variant="outline">
                    {ISSUE_LABELS[kind as keyof typeof ISSUE_LABELS] ?? kind} × {count}
                  </Badge>
                ))}
              </div>
              <ul className="text-muted-foreground max-h-40 space-y-1 overflow-y-auto text-xs">
                {issues.slice(0, 30).map((issue, index) => (
                  <li key={`${issue.kind}-${issue.row}-${index}`}>
                    {issue.row > 0 ? `第 ${issue.row} 行：` : ''}
                    {issue.detail}
                  </li>
                ))}
              </ul>
              {issues.length > 30 ? (
                <p className="text-muted-foreground text-xs">另有 {issues.length - 30} 处未展开</p>
              ) : null}
            </AlertDescription>
          </Alert>
        ) : (
          <Alert>
            <CheckCircle2 className="size-4" />
            <AlertTitle>没有发现数据口径问题</AlertTitle>
            <AlertDescription>点击率复算结果与表内数值一致。</AlertDescription>
          </Alert>
        )}

        <div className="w-full overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>实验</TableHead>
                <TableHead>版本</TableHead>
                <TableHead className="text-right">曝光 UV</TableHead>
                <TableHead className="text-right">点击 UV</TableHead>
                <TableHead className="text-right">复算 UCTR</TableHead>
                <TableHead className="text-right">表内 UCTR</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {(result.experiments ?? []).slice(0, 8).flatMap((experiment) =>
                (experiment.variants ?? []).map((variant) => {
                  const recomputed =
                    variant.impressionUv > 0 ? variant.clickUv / variant.impressionUv : 0
                  const mismatch =
                    variant.sheetUctr > 0 && Math.abs(recomputed - variant.sheetUctr) > 0.0005
                  return (
                    <TableRow key={`${experiment.name}-${variant.row}`}>
                      <TableCell className="max-w-56">
                        <span className="line-clamp-1">{experiment.name}</span>
                      </TableCell>
                      <TableCell>{variant.label}</TableCell>
                      <TableCell className="text-right tabular-nums">
                        {variant.impressionUv.toLocaleString()}
                      </TableCell>
                      <TableCell className="text-right tabular-nums">
                        {variant.clickUv.toLocaleString()}
                      </TableCell>
                      <TableCell className="text-right tabular-nums">
                        {formatPercent(recomputed)}
                      </TableCell>
                      <TableCell
                        className={`text-right tabular-nums ${mismatch ? 'text-destructive font-medium' : ''}`}
                      >
                        {formatPercent(variant.sheetUctr)}
                      </TableCell>
                    </TableRow>
                  )
                })
              )}
            </TableBody>
          </Table>
        </div>
        {(result.experiments?.length ?? 0) > 8 ? (
          <p className="text-muted-foreground text-xs">
            表格只预览前 8 组实验，确认后全部 {result.experimentCount} 组都会入库。
          </p>
        ) : null}

        <Button
          disabled={!productId || confirmIntake.isPending || intake.status !== 'awaiting_confirm'}
          onClick={() => {
            if (!productId) return
            confirmIntake.mutate({ id: intake.ID, productId })
          }}
        >
          {confirmIntake.isPending ? '入库中…' : '数字没问题，确认入库'}
        </Button>
        {!productId ? (
          <p className="text-muted-foreground text-xs">请先选择这批数据属于哪个 SKU 的产品事实。</p>
        ) : null}
      </CardContent>
    </Card>
  )
}
