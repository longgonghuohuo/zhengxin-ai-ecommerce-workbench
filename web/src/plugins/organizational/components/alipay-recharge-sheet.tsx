/**
 * 支付宝团队余额充值 Sheet:选充值金额(元) → 生成支付宝订单(二维码/跳转) → 轮询到账
 */

import { useEffect, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { CheckCircle2, ExternalLink, Loader2, Wallet } from 'lucide-react'
import QRCode from 'qrcode'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from '@/components/ui/sheet'
import { formatMoney } from '@/lib/money'
import { createPointsOrder, queryPointsOrder } from '../api'

interface AlipayRechargeSheetProps {
  orgId: number
  orgName?: string
}

// 充值金额套餐(元)
const AMOUNT_PACKAGES = [10, 50, 100, 500]

export const AlipayRechargeSheet = ({ orgId, orgName }: AlipayRechargeSheetProps) => {
  const [open, setOpen] = useState(false)
  const [amountYuan, setAmountYuan] = useState<number>(AMOUNT_PACKAGES[0])
  const [customAmount, setCustomAmount] = useState('')
  const [creating, setCreating] = useState(false)
  const [payUrl, setPayUrl] = useState('')
  const [outTradeNo, setOutTradeNo] = useState('')
  const [totalAmount, setTotalAmount] = useState('')
  const [qrDataUrl, setQrDataUrl] = useState('')
  const [paid, setPaid] = useState(false)

  const queryClient = useQueryClient()

  // 有效金额(元)
  const effectiveYuan = customAmount ? Number(customAmount) || 0 : amountYuan
  // 提交给后端的金额(分):字段名沿用 points,值 = 元 × 100
  const effectiveCents = Math.round(effectiveYuan * 100)

  // 轮询订单状态直到入账
  const { data: order } = useQuery({
    queryKey: ['alipayPointsOrder', outTradeNo],
    queryFn: () => queryPointsOrder(outTradeNo),
    enabled: !!outTradeNo && !paid,
    refetchInterval: 3000,
  })

  useEffect(() => {
    if (order?.credited && !paid) {
      setPaid(true)
      toast.success(`充值 ${formatMoney(order.points)} 成功`)
      queryClient.invalidateQueries({ queryKey: ['orgPointsBalance'] })
      queryClient.invalidateQueries({ queryKey: ['pointTransactions'] })
    }
  }, [order?.credited, order?.points, paid, queryClient])

  useEffect(() => {
    if (!payUrl) {
      setQrDataUrl('')
      return
    }
    QRCode.toDataURL(payUrl, { width: 220, margin: 1 })
      .then(setQrDataUrl)
      .catch(() => setQrDataUrl(''))
  }, [payUrl])

  const handleCreateOrder = async () => {
    if (!effectiveYuan || effectiveYuan <= 0) {
      toast.error('请输入要充值的金额')
      return
    }
    setCreating(true)
    try {
      const result = await createPointsOrder({
        orgNodeId: orgId,
        points: effectiveCents,
        payType: 'page',
      })
      setPayUrl(result.payUrl)
      setOutTradeNo(result.outTradeNo)
      setTotalAmount(result.totalAmount)
    } catch (error) {
      toast.error((error as Error)?.message || '创建充值订单失败')
    } finally {
      setCreating(false)
    }
  }

  const resetState = () => {
    setPayUrl('')
    setOutTradeNo('')
    setTotalAmount('')
    setQrDataUrl('')
    setPaid(false)
    setCustomAmount('')
    setAmountYuan(AMOUNT_PACKAGES[0])
  }

  const handleOpenChange = (next: boolean) => {
    setOpen(next)
    if (!next) resetState()
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetTrigger asChild>
        <Button>
          <Wallet className="mr-2 h-4 w-4" />
          充值
        </Button>
      </SheetTrigger>
      <SheetContent className="flex w-full flex-col sm:max-w-md">
        <SheetHeader className="px-4">
          <SheetTitle>支付宝充值</SheetTitle>
          <SheetDescription>
            {orgName ? `为「${orgName}」账户充值。` : '为团队账户充值。'}
            支付成功后自动入账并留台账。
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 space-y-6 overflow-y-auto px-4 pb-6">
          {paid ? (
            <div className="flex flex-col items-center gap-3 py-12 text-center">
              <CheckCircle2 className="h-12 w-12 text-green-600" />
              <p className="text-lg font-medium">充值成功</p>
              <p className="text-sm text-muted-foreground">
                {formatMoney(order?.points)} 已入账团队账户(¥{order?.totalAmount})
              </p>
              <Button variant="outline" onClick={resetState}>
                再充一笔
              </Button>
            </div>
          ) : payUrl ? (
            <div className="flex flex-col items-center gap-4 py-4 text-center">
              <p className="text-sm text-muted-foreground">
                订单金额 <span className="font-semibold text-foreground">¥{totalAmount}</span>
              </p>
              {qrDataUrl && (
                <img
                  src={qrDataUrl}
                  alt="支付宝支付二维码"
                  className="h-[220px] w-[220px] rounded-md border"
                />
              )}
              <p className="text-xs text-muted-foreground">
                用支付宝扫码,或点击下方按钮打开支付页完成付款
              </p>
              <Button asChild variant="outline">
                <a href={payUrl} target="_blank" rel="noreferrer">
                  <ExternalLink className="mr-1 h-4 w-4" /> 打开支付宝支付页
                </a>
              </Button>
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <Loader2 className="h-3 w-3 animate-spin" />
                等待支付结果…支付完成后自动入账
              </div>
            </div>
          ) : (
            <>
              <div className="grid gap-2">
                <Label>选择充值金额</Label>
                <div className="grid grid-cols-2 gap-2">
                  {AMOUNT_PACKAGES.map((pkg) => (
                    <button
                      key={pkg}
                      type="button"
                      onClick={() => {
                        setAmountYuan(pkg)
                        setCustomAmount('')
                      }}
                      className={`rounded-md border p-3 text-left transition-colors ${
                        !customAmount && amountYuan === pkg
                          ? 'border-primary bg-primary/5'
                          : 'hover:bg-muted/50'
                      }`}
                    >
                      <div className="font-semibold">¥{pkg.toLocaleString()}</div>
                    </button>
                  ))}
                </div>
              </div>
              <div className="grid gap-2">
                <Label>或自定义充值金额(元)</Label>
                <Input
                  type="number"
                  min={0}
                  step={0.01}
                  placeholder="输入充值金额(元)"
                  value={customAmount}
                  onChange={(e) => setCustomAmount(e.target.value)}
                />
              </div>
              <div className="flex items-center justify-between rounded-md border bg-muted/30 p-3">
                <span className="text-sm text-muted-foreground">应付金额</span>
                <span className="text-lg font-semibold">
                  {effectiveYuan > 0 ? formatMoney(effectiveCents) : '—'}
                </span>
              </div>
              <Button className="w-full" onClick={handleCreateOrder} disabled={creating}>
                {creating ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" /> 创建订单中…
                  </>
                ) : (
                  '去支付宝支付'
                )}
              </Button>
            </>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}

export default AlipayRechargeSheet
