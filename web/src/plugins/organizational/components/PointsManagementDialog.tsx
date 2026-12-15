import React, { useState, useEffect } from 'react'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { AlertCircle, Loader2 } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { toast } from 'sonner'
import {
  systemRechargePoints,
  systemDeductPoints,
  getOrganizationPointBalance,
} from '../api'
import { useAuthStore } from '@/store/auth.store'
import { formatMoney } from '@/lib/money'
import type { Organization } from '../types'

interface PointsManagementDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  organization: Organization | null
  onSuccess?: () => void
}

export const PointsManagementDialog: React.FC<PointsManagementDialogProps> = ({
  open,
  onOpenChange,
  organization,
  onSuccess,
}) => {
  const { user: currentUser } = useAuthStore()
  const [activeTab, setActiveTab] = useState<'add' | 'deduct'>('add')
  const [loading, setLoading] = useState(false)
  const [points, setPoints] = useState<string>('')
  const [remarks, setRemarks] = useState('')
  const [currentBalance, setCurrentBalance] = useState<number>(0)

  // 获取组织当前余额
  useEffect(() => {
    if (!open || !organization) return

    const fetchBalance = async () => {
      try {
        const balance = await getOrganizationPointBalance(organization.ID)
        setCurrentBalance(balance || 0)
      } catch (error) {
        console.error('获取账户余额失败:', error)
      }
    }

    void fetchBalance()
  }, [open, organization])

  // 重置表单
  useEffect(() => {
    if (!open) {
      setPoints('')
      setRemarks('')
      setActiveTab('add')
    }
  }, [open])

  const handleSubmit = async () => {
    if (!organization) return

    // 用户输入「元」,提交前 ×100 转「分」
    const yuan = parseFloat(points)
    if (isNaN(yuan) || yuan <= 0) {
      toast.error('请输入有效的金额')
      return
    }
    const cents = Math.round(yuan * 100)

    if (activeTab === 'deduct' && cents > currentBalance) {
      toast.error('扣除金额不能大于当前余额')
      return
    }

    setLoading(true)
    try {
      if (activeTab === 'add') {
        await systemRechargePoints({
          orgNodeId: organization.ID,
          points: cents,
          remarks: remarks || '管理员充值',
          operatorId: currentUser?.ID || 1,
        })
      } else {
        await systemDeductPoints({
          orgNodeId: organization.ID,
          points: cents,
          remarks: remarks || '管理员扣除',
          operatorId: currentUser?.ID || 1,
        })
      }

      toast.success(activeTab === 'add' ? '充值成功' : '扣除成功')
      onOpenChange(false)
      onSuccess?.()
    } catch (error) {
      // 业务错误已由 Axios 拦截器展示真实后端消息，这里只保留诊断信息，避免通用提示覆盖它。
      console.error('账户余额操作失败:', error)
    } finally {
      setLoading(false)
    }
  }

  if (!organization) return null

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full gap-0 overflow-y-auto sm:max-w-md">
        <SheetHeader>
          <SheetTitle>账户余额管理 - {organization.name}</SheetTitle>
          <SheetDescription>调整该团队的共享账户余额（成员消耗从此账户扣除）。</SheetDescription>
        </SheetHeader>

        <div className="space-y-4 px-4 pb-6">
          {/* 当前账户余额 */}
          <Alert>
            <AlertCircle className="h-4 w-4" />
            <AlertDescription>
              当前账户余额：
              <span className="ml-1 text-xl font-bold text-primary">{formatMoney(currentBalance)}</span>
            </AlertDescription>
          </Alert>

          <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'add' | 'deduct')}>
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="add">充值</TabsTrigger>
              <TabsTrigger value="deduct">扣除</TabsTrigger>
            </TabsList>

            <TabsContent value="add" className="space-y-4 pt-4">
              <div className="space-y-2">
                <Label htmlFor="add-points">金额(元)</Label>
                <Input
                  id="add-points"
                  type="number"
                  min="0"
                  step="0.01"
                  value={points}
                  onChange={(e) => setPoints(e.target.value)}
                  placeholder="请输入要充值的金额(元)"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="add-remarks">备注</Label>
                <Textarea
                  id="add-remarks"
                  value={remarks}
                  onChange={(e) => setRemarks(e.target.value)}
                  placeholder="请输入操作备注（选填）"
                  rows={3}
                />
              </div>
              <Button onClick={handleSubmit} disabled={loading || !points} className="w-full">
                {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                确认充值
              </Button>
            </TabsContent>

            <TabsContent value="deduct" className="space-y-4 pt-4">
              <div className="space-y-2">
                <Label htmlFor="deduct-points">金额(元)</Label>
                <Input
                  id="deduct-points"
                  type="number"
                  min="0"
                  step="0.01"
                  max={currentBalance / 100}
                  value={points}
                  onChange={(e) => setPoints(e.target.value)}
                  placeholder="请输入要扣除的金额(元)"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="deduct-remarks">备注</Label>
                <Textarea
                  id="deduct-remarks"
                  value={remarks}
                  onChange={(e) => setRemarks(e.target.value)}
                  placeholder="请输入操作备注（选填）"
                  rows={3}
                />
              </div>
              <Button
                onClick={handleSubmit}
                disabled={loading || !points}
                variant="destructive"
                className="w-full"
              >
                {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                确认扣除
              </Button>
            </TabsContent>
          </Tabs>
        </div>
      </SheetContent>
    </Sheet>
  )
}
