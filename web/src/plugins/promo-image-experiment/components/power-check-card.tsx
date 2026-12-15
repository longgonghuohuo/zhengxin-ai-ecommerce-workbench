import { useState } from 'react'
import { AlertTriangle, CheckCircle2, Calculator } from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useCheckPromoPower } from '../hooks'
import type { PromoPowerCheck } from '../types'

interface PowerCheckCardProps {
  defaultBaselineUctr?: number
}

/**
 * 功效预检。
 *
 * 提前检查样本量，避免投放后才发现无法检出目标差异。
 */
export function PowerCheckCard({ defaultBaselineUctr }: PowerCheckCardProps) {
  const [baselineUctr, setBaselineUctr] = useState(
    defaultBaselineUctr && defaultBaselineUctr > 0 ? String((defaultBaselineUctr * 100).toFixed(2)) : '17'
  )
  const [mdePt, setMdePt] = useState('3')
  const [armCount, setArmCount] = useState('2')
  const [projectedTotalUv, setProjectedTotalUv] = useState('4000')
  const [result, setResult] = useState<PromoPowerCheck | null>(null)

  const checkPower = useCheckPromoPower()

  const handleCheck = () => {
    checkPower.mutate(
      {
        baselineUctr: Number(baselineUctr) / 100,
        mdePt: Number(mdePt),
        armCount: Number(armCount),
        projectedTotalUv: Number(projectedTotalUv),
      },
      { onSuccess: setResult }
    )
  }

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <Calculator className="size-4" />
          开测前预检
        </CardTitle>
        <CardDescription>
          先算这一轮能不能测出结果。样本不够时，测完也只会得到「看着有差别但不显著」。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="space-y-1.5">
            <Label htmlFor="power-baseline">对照组点击率 (%)</Label>
            <Input
              id="power-baseline"
              value={baselineUctr}
              onChange={(event) => setBaselineUctr(event.target.value)}
              inputMode="decimal"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="power-mde">想检出的提升 (pt)</Label>
            <Input
              id="power-mde"
              value={mdePt}
              onChange={(event) => setMdePt(event.target.value)}
              inputMode="decimal"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="power-arms">版本数（含对照组）</Label>
            <Input
              id="power-arms"
              value={armCount}
              onChange={(event) => setArmCount(event.target.value)}
              inputMode="numeric"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="power-uv">预计总曝光 UV</Label>
            <Input
              id="power-uv"
              value={projectedTotalUv}
              onChange={(event) => setProjectedTotalUv(event.target.value)}
              inputMode="numeric"
            />
          </div>
        </div>

        <Button onClick={handleCheck} disabled={checkPower.isPending}>
          {checkPower.isPending ? '计算中…' : '算一下这轮能不能测出来'}
        </Button>

        {result ? (
          <Alert variant={result.verdict === 'underpowered' ? 'destructive' : 'default'}>
            {result.verdict === 'underpowered' ? (
              <AlertTriangle className="size-4" />
            ) : (
              <CheckCircle2 className="size-4" />
            )}
            <AlertTitle>
              {result.verdict === 'underpowered' ? '这一轮大概率测不出结果' : '这一轮能得出结论'}
            </AlertTitle>
            <AlertDescription className="space-y-2">
              <p className="leading-relaxed">{result.note}</p>
              <div className="grid gap-2 text-xs sm:grid-cols-3">
                <span>每组需要曝光 UV：{result.requiredUvPerArm.toLocaleString()}</span>
                <span>每组预计可得：{Math.round(result.projectedUvPerArm).toLocaleString()}</span>
                <span>当前设计可检出：{result.detectableLiftPt.toFixed(2)}pt 以上</span>
              </div>
            </AlertDescription>
          </Alert>
        ) : null}
      </CardContent>
    </Card>
  )
}
