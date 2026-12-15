/**
 * 我的团队:团队负责人自助控制台
 * 成员/额度/账单/邀请注册/支付宝充值,全部限定在当前登录团队
 */

import { useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { format } from 'date-fns'
import { Coins, Copy, ImageIcon, Link2, Loader2, ShieldCheck, Users } from 'lucide-react'
import { toast } from 'sonner'
import { copyText } from '@/lib/clipboard'
import { formatMoney } from '@/lib/money'
import { PageHeader } from '@/components/ui/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { PointsTransactionList } from '../components/PointsTransactionList'
import { OrgBrandingDialog } from '../components/org-branding-dialog'
import { InviteMemberDialog } from '../components/invite-member-dialog'
import { AlipayRechargeSheet } from '../components/alipay-recharge-sheet'
import { MemberPointsHistorySheet } from '../components/member-points-history-sheet'
import {
  useDisableInvite,
  useMyTeam,
  useResetMemberPointsUsed,
  useSetMemberPointsLimit,
  useTeamBalance,
  useTeamInvites,
  useTeamMemberPoints,
  useTeamMembers,
} from '../hooks/use-my-team'
import type { InviteItem, MemberPointsItem, OrganizationMember } from '../types'

interface MemberRow {
  userId: number
  nickName: string
  userName: string
  authorityName: string
  isAdmin: boolean
  quota?: MemberPointsItem
}

export const MyTeamPage = () => {
  const { orgId, orgName, orgLogo, orgBrandEnabled, isSuperAdmin, canManage, isLoading } =
    useMyTeam()
  const queryClient = useQueryClient()

  const { data: balance, isLoading: balanceLoading } = useTeamBalance(canManage ? orgId : undefined)
  const { data: members, isLoading: membersLoading } = useTeamMembers(canManage ? orgId : undefined)
  const { data: memberPoints } = useTeamMemberPoints(canManage ? orgId : undefined)
  const { data: invites, isLoading: invitesLoading } = useTeamInvites(canManage ? orgId : undefined)

  const setLimitMutation = useSetMemberPointsLimit(orgId)
  const resetUsedMutation = useResetMemberPointsUsed(orgId)
  const disableInviteMutation = useDisableInvite(orgId)

  // 配额 Sheet
  const [limitTarget, setLimitTarget] = useState<MemberRow | null>(null)
  const [limitValue, setLimitValue] = useState('')
  // 重置已用确认
  const [resetTarget, setResetTarget] = useState<MemberRow | null>(null)
  // 成员账单 Sheet
  const [historyTarget, setHistoryTarget] = useState<MemberRow | null>(null)
  // 停用邀请确认
  const [disableTarget, setDisableTarget] = useState<InviteItem | null>(null)
  // 品牌设置(仅平台管理员)
  const [brandingOpen, setBrandingOpen] = useState(false)

  const memberRows = useMemo<MemberRow[]>(() => {
    const quotaMap = new Map<number, MemberPointsItem>()
    for (const item of memberPoints ?? []) {
      quotaMap.set(item.userId, item)
    }
    return (members ?? []).map((member: OrganizationMember) => ({
      userId: member.user_id,
      nickName: member.user?.nickName || `用户 ${member.user_id}`,
      userName: member.user?.userName || '-',
      authorityName: member.authority?.authorityName || '-',
      isAdmin: !!member.is_admin,
      quota: quotaMap.get(member.user_id),
    }))
  }, [members, memberPoints])

  const activeInviteCount = useMemo(
    () =>
      (invites ?? []).filter(
        (invite) =>
          invite.status === 1 &&
          (!invite.expiresAt || new Date(invite.expiresAt) > new Date()) &&
          (invite.maxUses === 0 || invite.usedCount < invite.maxUses)
      ).length,
    [invites]
  )

  const copyInviteLink = async (code: string) => {
    const link = `${window.location.origin}/invite?code=${code}`
    if (await copyText(link)) {
      toast.success('邀请链接已复制')
    } else {
      toast.error('复制失败，请手动复制链接', { description: link })
    }
  }

  const openLimitSheet = (row: MemberRow) => {
    setLimitTarget(row)
    // 输入框以「元」为单位展示,后端存「分」
    setLimitValue(String((row.quota?.pointsLimit ?? 0) / 100))
  }

  const handleSaveLimit = async () => {
    if (!limitTarget || !orgId) return
    await setLimitMutation.mutateAsync({
      orgNodeId: orgId,
      userId: limitTarget.userId,
      // 用户输入元,提交前 ×100 转分
      pointsLimit: Math.round((Number(limitValue) || 0) * 100),
    })
    setLimitTarget(null)
  }

  if (isLoading) {
    return (
      <div className="flex w-full items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin" />
      </div>
    )
  }

  if (!orgId || !canManage) {
    return (
      <div className="w-full">
        <PageHeader title="我的团队" description="团队负责人的成员、余额与邀请管理" />
        <div className="flex flex-col items-center gap-3 py-24 text-center">
          <ShieldCheck className="h-12 w-12 text-muted-foreground/40" />
          <p className="text-lg font-medium">仅团队负责人可访问</p>
          <p className="max-w-md text-sm text-muted-foreground">
            当前账号不是「{orgName || '当前团队'}」的负责人。如需管理团队,请联系管理员为你开启团队负责人身份,或在顶部切换到你负责的团队。
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="w-full space-y-6">
      <PageHeader
        title="我的团队"
        description={`当前团队「${orgName || `#${orgId}`}」的成员、余额与邀请管理`}
      >
        <div className="flex gap-2">
          {isSuperAdmin && (
            <Button variant="outline" onClick={() => setBrandingOpen(true)}>
              {orgBrandEnabled && orgLogo ? (
                <img src={orgLogo} alt={orgName} className="mr-2 h-4 w-4 rounded-sm object-cover" />
              ) : (
                <ImageIcon className="mr-2 h-4 w-4" />
              )}
              品牌设置
            </Button>
          )}
          <InviteMemberDialog orgId={orgId} orgName={orgName} />
          <AlipayRechargeSheet orgId={orgId} orgName={orgName} />
        </div>
      </PageHeader>

      {/* 统计卡片 */}
      <div className="grid gap-4 sm:grid-cols-3">
        <Card>
          <CardContent className="flex items-center gap-4 p-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary/10">
              <Coins className="h-5 w-5 text-primary" />
            </div>
            <div>
              <p className="text-sm text-muted-foreground">账户余额</p>
              {balanceLoading ? (
                <Skeleton className="mt-1 h-8 w-20" />
              ) : (
                <p className="text-2xl font-semibold">{formatMoney(balance)}</p>
              )}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center gap-4 p-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary/10">
              <Users className="h-5 w-5 text-primary" />
            </div>
            <div>
              <p className="text-sm text-muted-foreground">成员数量</p>
              {membersLoading ? (
                <Skeleton className="mt-1 h-8 w-12" />
              ) : (
                <p className="text-2xl font-semibold">{memberRows.length}</p>
              )}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="flex items-center gap-4 p-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary/10">
              <Link2 className="h-5 w-5 text-primary" />
            </div>
            <div>
              <p className="text-sm text-muted-foreground">生效中的邀请</p>
              {invitesLoading ? (
                <Skeleton className="mt-1 h-8 w-12" />
              ) : (
                <p className="text-2xl font-semibold">{activeInviteCount}</p>
              )}
            </div>
          </CardContent>
        </Card>
      </div>

      <Tabs defaultValue="members">
        <TabsList>
          <TabsTrigger value="members">成员管理</TabsTrigger>
          <TabsTrigger value="transactions">消费/充值记录</TabsTrigger>
          <TabsTrigger value="invites">邀请记录</TabsTrigger>
        </TabsList>

        {/* 成员管理 */}
        <TabsContent value="members" className="mt-4">
          <Card>
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>成员</TableHead>
                    <TableHead>角色</TableHead>
                    <TableHead>消费额度(已用/上限)</TableHead>
                    <TableHead className="text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {membersLoading &&
                    memberRows.length === 0 &&
                    Array.from({ length: 4 }).map((_, i) => (
                      <TableRow key={`sk-${i}`}>
                        <TableCell colSpan={4}>
                          <Skeleton className="h-8 w-full" />
                        </TableCell>
                      </TableRow>
                    ))}
                  {memberRows.map((row) => (
                    <TableRow key={row.userId}>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <div>
                            <div className="font-medium">{row.nickName}</div>
                            <div className="text-xs text-muted-foreground">{row.userName}</div>
                          </div>
                          {row.isAdmin && <Badge variant="secondary">负责人</Badge>}
                        </div>
                      </TableCell>
                      <TableCell>{row.authorityName}</TableCell>
                      <TableCell>
                        {row.quota?.limited ? (
                          <span>
                            {formatMoney(row.quota.pointsUsed)} /{' '}
                            {formatMoney(row.quota.pointsLimit)}
                            <span className="ml-2 text-xs text-muted-foreground">
                              剩 {formatMoney(row.quota.pointsRemaining)}
                            </span>
                          </span>
                        ) : (
                          <span className="text-muted-foreground">
                            {formatMoney(row.quota?.pointsUsed ?? 0)} / 不限
                          </span>
                        )}
                      </TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          <Button variant="ghost" size="sm" onClick={() => setHistoryTarget(row)}>
                            账单
                          </Button>
                          <Button variant="ghost" size="sm" onClick={() => openLimitSheet(row)}>
                            设置额度
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            disabled={!row.quota || row.quota.pointsUsed === 0}
                            onClick={() => setResetTarget(row)}
                          >
                            重置已用
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                  {!membersLoading && memberRows.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={4} className="py-12 text-center text-muted-foreground">
                        当前团队「{orgName}」下暂无成员,点击右上角「邀请成员」拉人进来
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>

        {/* 消费/充值记录 */}
        <TabsContent value="transactions" className="mt-4">
          <Card>
            <CardContent className="p-4">
              <PointsTransactionList organizationId={orgId} />
            </CardContent>
          </Card>
        </TabsContent>

        {/* 邀请记录 */}
        <TabsContent value="invites" className="mt-4">
          <Card>
            <CardContent className="p-0">
              {invitesLoading && (invites ?? []).length === 0 ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 3 }).map((_, i) => (
                    <Skeleton key={i} className="h-10 w-full" />
                  ))}
                </div>
              ) : (invites ?? []).length === 0 ? (
                <div className="flex flex-col items-center gap-3 py-16 text-center">
                  <Link2 className="h-10 w-10 text-muted-foreground/40" />
                  <p className="font-medium">还没有邀请记录</p>
                  <p className="text-sm text-muted-foreground">
                    点击右上角「邀请成员」生成注册链接,新人注册后自动加入本团队
                  </p>
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>创建时间</TableHead>
                      <TableHead>分配角色</TableHead>
                      <TableHead>使用情况</TableHead>
                      <TableHead>有效期至</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead className="text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {(invites ?? []).map((invite) => {
                      const expired = !!invite.expiresAt && new Date(invite.expiresAt) < new Date()
                      const exhausted = invite.maxUses > 0 && invite.usedCount >= invite.maxUses
                      const active = invite.status === 1 && !expired && !exhausted
                      return (
                        <TableRow key={invite.ID}>
                          <TableCell className="whitespace-nowrap text-xs">
                            {format(new Date(invite.CreatedAt), 'yyyy-MM-dd HH:mm')}
                          </TableCell>
                          <TableCell>{invite.authorityName || '-'}</TableCell>
                          <TableCell>
                            {invite.usedCount} / {invite.maxUses === 0 ? '不限' : invite.maxUses}
                          </TableCell>
                          <TableCell className="whitespace-nowrap text-xs">
                            {invite.expiresAt
                              ? format(new Date(invite.expiresAt), 'yyyy-MM-dd HH:mm')
                              : '永久'}
                          </TableCell>
                          <TableCell>
                            {active ? (
                              <Badge>生效中</Badge>
                            ) : (
                              <Badge variant="secondary">
                                {invite.status !== 1 ? '已停用' : expired ? '已过期' : '已用完'}
                              </Badge>
                            )}
                          </TableCell>
                          <TableCell className="text-right">
                            <div className="flex justify-end gap-2">
                              <Button
                                variant="ghost"
                                size="sm"
                                disabled={!active}
                                onClick={() => copyInviteLink(invite.code)}
                              >
                                <Copy className="mr-1 h-3.5 w-3.5" /> 复制链接
                              </Button>
                              <Button
                                variant="ghost"
                                size="sm"
                                disabled={invite.status !== 1}
                                onClick={() => setDisableTarget(invite)}
                              >
                                停用
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      )
                    })}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* 设置配额 Sheet */}
      <Sheet open={!!limitTarget} onOpenChange={(open) => !open && setLimitTarget(null)}>
        <SheetContent className="flex w-full flex-col sm:max-w-md">
          <SheetHeader className="px-4">
            <SheetTitle>设置「{limitTarget?.nickName}」的消费额度</SheetTitle>
            <SheetDescription>
              限制该成员在本团队可消耗的金额总量,0 表示不限。已用 {formatMoney(limitTarget?.quota?.pointsUsed ?? 0)}。
            </SheetDescription>
          </SheetHeader>
          <div className="flex-1 space-y-4 px-4">
            <div className="grid gap-2">
              <Label>消费额度(元,0=不限)</Label>
              <Input
                type="number"
                min={0}
                step={0.01}
                value={limitValue}
                onChange={(e) => setLimitValue(e.target.value)}
              />
            </div>
          </div>
          <SheetFooter className="px-4 pb-4">
            <Button onClick={handleSaveLimit} disabled={setLimitMutation.isPending}>
              {setLimitMutation.isPending ? '保存中…' : '保存'}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 重置已用确认 */}
      <AlertDialog open={!!resetTarget} onOpenChange={(open) => !open && setResetTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>重置「{resetTarget?.nickName}」的已用额度?</AlertDialogTitle>
            <AlertDialogDescription>
              将该成员的已用额度归零,额度上限保持不变。此操作只影响个人用量统计,不影响团队账户余额。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={async () => {
                if (resetTarget) await resetUsedMutation.mutateAsync(resetTarget.userId)
                setResetTarget(null)
              }}
            >
              确认重置
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 停用邀请确认 */}
      <AlertDialog open={!!disableTarget} onOpenChange={(open) => !open && setDisableTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>停用这条邀请链接?</AlertDialogTitle>
            <AlertDialogDescription>
              停用后该链接立即失效,已注册的成员不受影响。此操作不可恢复,如需继续邀请请重新生成链接。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={async () => {
                if (disableTarget) await disableInviteMutation.mutateAsync(disableTarget.ID)
                setDisableTarget(null)
              }}
            >
              确认停用
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 成员账单 Sheet */}
      <MemberPointsHistorySheet
        orgId={orgId}
        userId={historyTarget?.userId}
        memberName={historyTarget?.nickName}
        open={!!historyTarget}
        onOpenChange={(open) => !open && setHistoryTarget(null)}
      />

      {/* 品牌设置对话框(仅超管入口,设置当前团队的名称+Logo) */}
      <OrgBrandingDialog
        open={brandingOpen}
        onOpenChange={setBrandingOpen}
        org={orgId ? { ID: orgId, name: orgName, logo: orgLogo, brandEnabled: orgBrandEnabled } : null}
        onSaved={() => {
          // 页头团队名与 Logo 来自可登录组织列表,改名/改Logo后刷新
          queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
        }}
      />
    </div>
  )
}

export default MyTeamPage
