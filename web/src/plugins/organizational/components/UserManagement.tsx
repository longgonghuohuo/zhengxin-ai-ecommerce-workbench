/**
 * 用户管理组件
 */

import React, { useState, useEffect, useCallback, useRef } from 'react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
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
import { toast } from 'sonner'
import { Plus, Edit, Trash2, Wallet, Coins, SlidersHorizontal, RotateCcw, Loader2 } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Skeleton } from '@/components/ui/skeleton'
import { ScrollArea } from '@/components/ui/scroll-area'
import { UserSelectionDialog } from './UserSelectionDialog'
import { MemberOnboardSheet } from './member-onboard-sheet'
import { PointsManagementDialog } from './PointsManagementDialog'
import type { OrganizationMember, AuthorityListItem, MemberPointsItem, Organization } from '../types'
import {
  getOrganizationalMember,
  joinOrganizationalMember,
  removeOrganizationalMember,
  setMemberAuthority,
  setNodeAdmin,
  getNodeAdminAuthorityList,
  getMemberPointsList,
  getOrganizationPointBalance,
  setMemberPointsLimit,
  resetMemberPointsUsed,
} from '../api'
import { useAuthStore } from '@/store/auth.store'
import { formatMoney } from '@/lib/money'

interface UserManagementProps {
  organizationId?: number
  organization?: Organization | null
  onBalanceChange?: () => void
}

export const UserManagement: React.FC<UserManagementProps> = ({
  organizationId,
  organization,
  onBalanceChange,
}) => {
  const { user: currentUser } = useAuthStore()
  const [memberList, setMemberList] = useState<OrganizationMember[]>([])
  // 成员消费额度（团队共享账户 + 每人上限，金额单位：分）
  const [pointsMap, setPointsMap] = useState<Record<number, MemberPointsItem>>({})
  const [poolBalance, setPoolBalance] = useState<number>(0)
  const [poolSheetOpen, setPoolSheetOpen] = useState(false)
  const [limitSheetOpen, setLimitSheetOpen] = useState(false)
  const [limitEditing, setLimitEditing] = useState<OrganizationMember | null>(null)
  const [limitInput, setLimitInput] = useState('')
  const [savingLimit, setSavingLimit] = useState(false)
  const [resetTarget, setResetTarget] = useState<OrganizationMember | null>(null)
  const [authorityList, setAuthorityList] = useState<AuthorityListItem[]>([])
  const [loading, setLoading] = useState(false)
  const [userSelectionOpen, setUserSelectionOpen] = useState(false)
  const [memberOnboardOpen, setMemberOnboardOpen] = useState(false)
  const [editDialogOpen, setEditDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [memberToEdit, setMemberToEdit] = useState<OrganizationMember | null>(null)
  const [memberToDelete, setMemberToDelete] = useState<OrganizationMember | null>(null)
  const [isCurrentUserAdmin, setIsCurrentUserAdmin] = useState(false)
  const [pagination, setPagination] = useState({
    page: 1,
    pageSize: 10,
    total: 0,
  })

  // 获取组织成员列表
  const fetchMemberList = useCallback(async () => {
    if (!organizationId) {
      setMemberList([])
      setPagination((prev) => ({ ...prev, total: 0 }))
      setIsCurrentUserAdmin(false)
      return
    }

    try {
      setLoading(true)
      const response = await getOrganizationalMember({
        ID: organizationId,
        page: pagination.page,
        pageSize: pagination.pageSize,
      })

      setMemberList(response.list || [])
      setPagination((prev) => ({
        ...prev,
        total: response.total,
      }))
      // 管理权由后端下发(与写接口同一个判定 CanManageOrgNode,认祖先继承):
      // 前端自己捞全量成员找 is_admin 的老算法不认继承,企业老板点开子部门会被误判成无权限。
      setIsCurrentUserAdmin(Boolean(response.canManage))
    } catch (error) {
      console.error('获取成员列表失败:', error)
      setMemberList([])
      setPagination((prev) => ({ ...prev, total: 0 }))
      toast.error('获取成员列表失败')
    } finally {
      setLoading(false)
    }
  }, [organizationId, pagination.page, pagination.pageSize])

  // 获取成员消费额度 + 团队账户余额（两者独立，互不拖累）
  const pointsSeqRef = useRef(0)
  const fetchPointsData = useCallback(async () => {
    if (!organizationId) {
      setPointsMap({})
      setPoolBalance(0)
      return
    }
    // 竞态守卫(修复审查):快速切换组织时,只接受最新一次请求的结果,丢弃迟到的旧响应
    const seq = ++pointsSeqRef.current
    const [listRes, balanceRes] = await Promise.allSettled([
      getMemberPointsList(organizationId),
      getOrganizationPointBalance(organizationId),
    ])
    if (seq !== pointsSeqRef.current) return
    if (listRes.status === 'fulfilled') {
      const map: Record<number, MemberPointsItem> = {}
      ;(listRes.value ?? []).forEach((m) => {
        map[m.userId] = m
      })
      setPointsMap(map)
    } else {
      // 失败时清空,避免显示上一个组织的残留配额(修复审查跨组织残留)
      setPointsMap({})
    }
    if (balanceRes.status === 'fulfilled') {
      setPoolBalance(balanceRes.value || 0)
    } else {
      setPoolBalance(0)
    }
  }, [organizationId])

  const handlePoolBalanceChange = useCallback(() => {
    void fetchPointsData()
    onBalanceChange?.()
  }, [fetchPointsData, onBalanceChange])

  // 打开"设置个人上限"（输入框以「元」为单位，后端存「分」）
  const openLimitSheet = (member: OrganizationMember) => {
    const cur = pointsMap[member.user_id]
    setLimitEditing(member)
    setLimitInput(cur && cur.pointsLimit > 0 ? String(cur.pointsLimit / 100) : '')
    setLimitSheetOpen(true)
  }

  const handleSaveLimit = async () => {
    if (!limitEditing || !organizationId) return
    // 用户输入「元」,转成「分」提交
    const yuan = limitInput.trim() === '' ? 0 : parseFloat(limitInput)
    if (isNaN(yuan) || yuan < 0) {
      toast.error('请输入有效的额度（0 或留空表示不限）')
      return
    }
    const limit = Math.round(yuan * 100)
    if (limit > 999_999_999) {
      toast.error('额度数值过大，请输入合理范围')
      return
    }
    // 防止把上限设到低于已用值(会立刻让成员被拦截且剩余为负)——先提示先重置(修复审查 footgun)
    const used = pointsMap[limitEditing.user_id]?.pointsUsed ?? 0
    if (limit > 0 && limit < used) {
      toast.error(`额度不能低于该成员已用(${formatMoney(used)})；如需收紧，请先「重置已用」再设置`)
      return
    }
    setSavingLimit(true)
    try {
      await setMemberPointsLimit({
        orgNodeId: organizationId,
        userId: limitEditing.user_id,
        pointsLimit: limit,
      })
      toast.success('已保存个人额度')
      setLimitSheetOpen(false)
      setLimitEditing(null)
      fetchPointsData()
    } catch (error) {
      // axios 拦截器已对业务失败弹出真实 msg,这里不再二次 toast(修复审查重复弹窗),仅记日志
      console.error('设置个人上限失败:', error)
    } finally {
      setSavingLimit(false)
    }
  }

  const handleResetUsed = async () => {
    if (!resetTarget || !organizationId) return
    try {
      await resetMemberPointsUsed(organizationId, resetTarget.user_id)
      toast.success('已重置该成员的已用额度')
      fetchPointsData()
    } catch (error) {
      console.error('重置已用额度失败:', error)
    } finally {
      setResetTarget(null)
    }
  }

  // 检查当前用户是否有管理员权限（使用新的状态）
  const hasAdminPermission = isCurrentUserAdmin || currentUser?.authorityId === 888 // 系统管理员

  // 专门检查当前用户的管理员状态

  // 获取权限角色列表:按选中节点计算,和后端「按目标节点校验可分配范围」同口径,
  // 否则下拉给出的角色可能在提交时被拒(登录节点与选中节点范围不同时)。
  // 平台超管(888)角色永远滤掉:后端 ensureCanAssignRole 对它必拒,留在下拉里只会误点
  const fetchAuthorityList = useCallback(async () => {
    try {
      const response = await getNodeAdminAuthorityList(organizationId)
      setAuthorityList((response || []).filter((item) => item.authority_id !== 888))
    } catch (error) {
      console.error('获取权限列表失败:', error)
    }
  }, [organizationId])

  // 设置成员权限角色
  const handleAuthorityChange = async (member: OrganizationMember, authorityId: number) => {
    try {
      await setMemberAuthority({
        user_ids: [member.user_id],
        org_id: member.org_id,
        authority_id: authorityId,
      })

      toast.success('设置成功')

      // 更新当前编辑的成员信息
      if (memberToEdit && memberToEdit.user_id === member.user_id) {
        const updatedAuthority = authorityList.find((item) => item.authority_id === authorityId)
        setMemberToEdit({
          ...memberToEdit,
          authority_id: authorityId,
          authority: updatedAuthority?.authority,
        })
      }

      fetchMemberList()
    } catch (error) {
      // 具体报错(如「该角色不在你的可分配范围内」)由 axios 拦截器 toast,这里只留痕
      console.warn('设置成员角色失败:', error)
    }
  }

  // 设置/取消管理员
  const handleToggleAdmin = async (member: OrganizationMember) => {
    try {
      await setNodeAdmin({
        user_id: member.user_id,
        org_id: member.org_id,
        is_admin: !member.is_admin,
      })

      toast.success('设置成功')

      // 更新当前编辑的成员信息
      if (memberToEdit && memberToEdit.user_id === member.user_id) {
        setMemberToEdit({
          ...memberToEdit,
          is_admin: !member.is_admin,
        })
      }

      fetchMemberList()
    } catch (error) {
      console.warn('设置节点管理员失败:', error)
    }
  }

  // 编辑成员
  const handleEditMember = (member: OrganizationMember) => {
    setMemberToEdit(member)
    setEditDialogOpen(true)
  }

  // 删除成员
  const handleDeleteMember = (member: OrganizationMember) => {
    setMemberToDelete(member)
    setDeleteDialogOpen(true)
  }

  // 确认删除成员
  const confirmDeleteMember = async () => {
    if (!memberToDelete) return

    try {
      await removeOrganizationalMember({
        org_id: memberToDelete.org_id,
        user_ids: [memberToDelete.user_id], // 用 join 行的 user_id,user 可能为 null(成员被软删)会崩
      })

      toast.success('移除成功')
      fetchMemberList()
      fetchPointsData()
    } catch (error) {
      console.warn('移除成员失败:', error)
    } finally {
      setDeleteDialogOpen(false)
      setMemberToDelete(null)
    }
  }

  // 打开添加用户对话框
  const handleOpenJoinDialog = () => {
    setUserSelectionOpen(true)
  }

  // 处理用户选择确认
  const handleUserSelectionConfirm = async (selectedUserIds: number[]) => {
    if (!organizationId) return

    try {
      await joinOrganizationalMember({
        org_id: organizationId,
        user_ids: selectedUserIds,
      })

      toast.success('添加成功')
      fetchMemberList()
      fetchPointsData()
    } catch (error) {
      // 具体报错(如「只能分配当前企业的在职成员」)由 axios 拦截器 toast,这里只留痕
      console.warn('添加组织成员失败:', error)
    }
  }

  // 获取已有成员的用户ID列表（用于排除）
  const getExistingMemberIds = () => {
    return memberList.map((member) => member.user_id)
  }

  // 分页处理
  const handlePageChange = (page: number) => {
    setPagination((prev) => ({ ...prev, page }))
  }

  // 渲染表格加载状态
  const renderTableSkeleton = () => (
    <Table className="table-fixed">
      <TableHeader>
        <TableRow>
          <TableHead className="w-[110px]">姓名</TableHead>
          <TableHead className="w-[170px]">角色</TableHead>
          <TableHead className="w-[150px]">管理员</TableHead>
          <TableHead className="w-[240px]">消费额度</TableHead>
          <TableHead className="w-[80px]">状态</TableHead>
          <TableHead className="w-[150px]">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {Array(5)
          .fill(0)
          .map((_, i) => (
            <TableRow key={i}>
              <TableCell>
                <Skeleton className="h-4 w-20" />
              </TableCell>
              <TableCell>
                <Skeleton className="h-4 w-16" />
              </TableCell>
              <TableCell>
                <Skeleton className="h-4 w-24" />
              </TableCell>
              <TableCell>
                <Skeleton className="h-4 w-28" />
              </TableCell>
              <TableCell>
                <Skeleton className="h-4 w-12" />
              </TableCell>
              <TableCell>
                <Skeleton className="h-4 w-20" />
              </TableCell>
            </TableRow>
          ))}
      </TableBody>
    </Table>
  )

  useEffect(() => {
    fetchMemberList()
    fetchAuthorityList()
    fetchPointsData()
  }, [fetchAuthorityList, fetchMemberList, fetchPointsData])

  return (
    <div className="flex h-full w-full min-h-0 flex-1 flex-col">
      <div className="flex flex-col gap-3 border-b p-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 className="text-lg font-semibold">用户列表</h3>
          <p className="text-sm text-muted-foreground">
            当前权限:{' '}
            {hasAdminPermission ? (
              <span className="text-green-600">有管理员权限</span>
            ) : (
              <span className="text-orange-600">无管理员权限</span>
            )}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {/* 团队共享账户 */}
          <div className="flex items-center gap-2 rounded-lg bg-muted/40 px-3 py-1.5">
            <Wallet className="h-4 w-4 text-primary" />
            <span className="text-sm text-muted-foreground">团队账户</span>
            <span className="text-base font-bold text-primary">{formatMoney(poolBalance)}</span>
          </div>
          {/* 团队账户充值/扣除=铸造余额,仅平台超管(888)可操作(修复审查越权铸币) */}
          {currentUser?.authorityId === 888 && (
            <Button variant="outline" onClick={() => setPoolSheetOpen(true)} disabled={!organizationId}>
              <Coins className="mr-2 h-4 w-4" />
              团队充值 / 扣除
            </Button>
          )}
          {hasAdminPermission && (
            <>
              <Button variant="outline" onClick={handleOpenJoinDialog} disabled={!organizationId}>
                <Plus className="h-4 w-4 mr-2" />
                分配已有成员
              </Button>
              <Button onClick={() => setMemberOnboardOpen(true)} disabled={!organizationId}>
                <Plus className="h-4 w-4 mr-2" />
                新增员工
              </Button>
            </>
          )}
        </div>
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-4 p-4">
        <div className="min-h-0 flex-1">
          {loading ? (
            renderTableSkeleton()
          ) : (
            <>
              {/* 桌面端表格视图 */}
              <ScrollArea className="hidden h-full rounded-md border md:block">
                <Table className="table-fixed">
                  <TableHeader className="sticky top-0 z-10 bg-background">
                    <TableRow>
                      <TableHead className="w-[110px]">姓名</TableHead>
                      <TableHead className="w-[190px]">角色</TableHead>
                      <TableHead className="w-[170px]">管理员</TableHead>
                      <TableHead className="w-[240px]">消费额度</TableHead>
                      <TableHead className="w-[80px]">状态</TableHead>
                      <TableHead className="w-[150px]">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {memberList.length === 0 ? (
                      <TableRow>
                        <TableCell colSpan={6} className="py-8 text-center text-muted-foreground">
                          暂无数据
                        </TableCell>
                      </TableRow>
                    ) : (
                      memberList.map((member, index) => (
                        <TableRow key={member.user_id ?? member.ID ?? index}>
                          <TableCell className="font-medium">
                            {member.user?.nickName || '未知用户'}
                          </TableCell>
                          <TableCell>
                            {member.authority_id === 888 ? (
                              <Badge variant="default">平台超级管理员</Badge>
                            ) : hasAdminPermission ? (
                              <Select
                                value={member.authority_id?.toString() || ''}
                                onValueChange={(value) =>
                                  handleAuthorityChange(member, parseInt(value))
                                }
                              >
                                <SelectTrigger className="w-full">
                                  <SelectValue placeholder="请选择角色" />
                                </SelectTrigger>
                                <SelectContent>
                                  {authorityList.map((item) => {
                                    if (item.authority_id && item.authority) {
                                      return (
                                        <SelectItem
                                          key={item.authority_id}
                                          value={item.authority_id.toString()}
                                        >
                                          {item.authority.authorityName}
                                        </SelectItem>
                                      )
                                    }
                                    return null
                                  })}
                                </SelectContent>
                              </Select>
                            ) : (
                              <Badge variant="outline">
                                {member.authority?.authorityName || '未设置'}
                              </Badge>
                            )}
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center space-x-2">
                              {member.authority_id === 888 ? (
                                <Badge variant="outline">全平台管理</Badge>
                              ) : (
                                <>
                                  {member.is_admin && <Badge variant="default">管理员</Badge>}
                                  <Button variant="outline" size="sm" onClick={() => handleToggleAdmin(member)}>
                                    {member.is_admin ? '取消管理' : '设置管理'}
                                  </Button>
                                </>
                              )}
                            </div>
                          </TableCell>
                          <TableCell>
                            {(() => {
                              const mp = pointsMap[member.user_id]
                              const used = mp?.pointsUsed ?? 0
                              const limited = mp?.limited ?? false
                              const remaining = mp?.pointsRemaining ?? -1
                              const over = limited && remaining <= 0
                              return (
                                <div className="flex items-center gap-2">
                                  <div className="min-w-0 text-sm">
                                    <span className="text-muted-foreground">已用 </span>
                                    <span className="font-medium">{formatMoney(used)}</span>
                                    <span className="text-muted-foreground"> / </span>
                                    {limited ? (
                                      <span className="font-medium">{formatMoney(mp!.pointsLimit)}</span>
                                    ) : (
                                      <span className="text-muted-foreground">不限</span>
                                    )}
                                    {limited && (
                                      <span
                                        className={
                                          over
                                            ? 'ml-1 text-xs font-semibold text-destructive'
                                            : 'ml-1 text-xs text-green-600'
                                        }
                                      >
                                        (剩{formatMoney(remaining)})
                                      </span>
                                    )}
                                  </div>
                                  {/* 配额读写需管理员权限,无权限隐藏按钮(避免点了必 403,修复审查) */}
                                  {hasAdminPermission && (
                                    <>
                                      <Button
                                        variant="ghost"
                                        size="sm"
                                        className="h-7 px-2"
                                        title="设置个人上限"
                                        aria-label="设置个人上限"
                                        onClick={() => openLimitSheet(member)}
                                      >
                                        <SlidersHorizontal className="h-3.5 w-3.5" />
                                      </Button>
                                      <Button
                                        variant="ghost"
                                        size="sm"
                                        className="h-7 px-2"
                                        title="重置已用额度"
                                        aria-label="重置已用额度"
                                        disabled={used <= 0}
                                        onClick={() => setResetTarget(member)}
                                      >
                                        <RotateCcw className="h-3.5 w-3.5" />
                                      </Button>
                                    </>
                                  )}
                                </div>
                              )
                            })()}
                          </TableCell>
                          <TableCell>
                            <Badge variant={member.user?.enable === 1 ? 'default' : 'destructive'}>
                              {member.user?.enable === 1 ? '正常' : '冻结'}
                            </Badge>
                          </TableCell>
                          <TableCell>
                            {member.authority_id === 888 ? (
                              <span className="text-sm text-muted-foreground">受保护</span>
                            ) : (
                              <div className="flex items-center space-x-2">
                                <Button variant="outline" size="sm" onClick={() => handleEditMember(member)}>
                                  <Edit className="mr-1 h-4 w-4" />
                                  编辑
                                </Button>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onClick={() => handleDeleteMember(member)}
                                  className="text-destructive hover:text-destructive"
                                >
                                  <Trash2 className="mr-1 h-4 w-4" />
                                  删除
                                </Button>
                              </div>
                            )}
                          </TableCell>
                        </TableRow>
                      ))
                    )}
                  </TableBody>
                </Table>
              </ScrollArea>

              {/* 移动端卡片视图 */}
              <ScrollArea className="h-full md:hidden">
                <div className="space-y-4 pr-4">
                  {memberList.length === 0 ? (
                    <div className="py-8 text-center text-muted-foreground">暂无数据</div>
                  ) : (
                    memberList.map((member, index) => (
                      <div
                        key={member.user_id ?? member.ID ?? index}
                        className="space-y-3 rounded-lg border bg-card p-4"
                      >
                        <div className="flex items-start justify-between">
                          <div className="space-y-1">
                            <h4 className="font-medium">{member.user?.nickName || '未知用户'}</h4>
                            <div className="flex flex-wrap items-center gap-2">
                              {member.is_admin && <Badge variant="default">管理员</Badge>}
                              <Badge variant={member.user?.enable === 1 ? 'default' : 'destructive'}>
                                {member.user?.enable === 1 ? '正常' : '冻结'}
                              </Badge>
                            </div>
                          </div>
                        </div>

                        <div className="space-y-2">
                          <div className="flex items-center justify-between">
                            <span className="text-sm text-muted-foreground">角色:</span>
                            {member.authority_id === 888 ? (
                              <Badge variant="default">平台超级管理员</Badge>
                            ) : hasAdminPermission ? (
                              <Select
                                value={member.authority_id?.toString() || ''}
                                onValueChange={(value) =>
                                  handleAuthorityChange(member, parseInt(value))
                                }
                              >
                                <SelectTrigger className="h-8 w-[140px]">
                                  <SelectValue placeholder="请选择角色" />
                                </SelectTrigger>
                                <SelectContent>
                                  {authorityList.map((item) => {
                                    if (item.authority_id && item.authority) {
                                      return (
                                        <SelectItem
                                          key={item.authority_id}
                                          value={item.authority_id.toString()}
                                        >
                                          {item.authority.authorityName}
                                        </SelectItem>
                                      )
                                    }
                                    return null
                                  })}
                                </SelectContent>
                              </Select>
                            ) : (
                              <Badge variant="outline">
                                {member.authority?.authorityName || '未设置'}
                              </Badge>
                            )}
                          </div>
                        </div>

                        {/* 消费额度 */}
                        <div className="flex items-center justify-between border-t pt-2">
                          <div className="text-sm">
                            <span className="text-muted-foreground">额度: 已用 </span>
                            <span className="font-medium">{formatMoney(pointsMap[member.user_id]?.pointsUsed ?? 0)}</span>
                            <span className="text-muted-foreground"> / </span>
                            {pointsMap[member.user_id]?.limited ? (
                              <span className="font-medium">{formatMoney(pointsMap[member.user_id]!.pointsLimit)}</span>
                            ) : (
                              <span className="text-muted-foreground">不限</span>
                            )}
                          </div>
                          {hasAdminPermission && (
                            <div className="flex items-center gap-1">
                              <Button
                                variant="ghost"
                                size="sm"
                                className="h-8 px-2"
                                onClick={() => openLimitSheet(member)}
                              >
                                <SlidersHorizontal className="mr-1 h-3.5 w-3.5" />
                                上限
                              </Button>
                              <Button
                                variant="ghost"
                                size="sm"
                                className="h-8 px-2"
                                title="重置已用额度"
                                aria-label="重置已用额度"
                                disabled={(pointsMap[member.user_id]?.pointsUsed ?? 0) <= 0}
                                onClick={() => setResetTarget(member)}
                              >
                                <RotateCcw className="h-3.5 w-3.5" />
                              </Button>
                            </div>
                          )}
                        </div>

                        {member.authority_id === 888 ? (
                          <div className="border-t pt-2 text-sm text-muted-foreground">平台身份受保护</div>
                        ) : (
                        <div className="flex items-center gap-2 border-t pt-2">
                          <Button
                            variant="outline"
                            size="sm"
                            className="flex-1"
                            onClick={() => handleToggleAdmin(member)}
                          >
                            {member.is_admin ? '取消管理' : '设置管理'}
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            className="flex-1"
                            onClick={() => handleEditMember(member)}
                          >
                            <Edit className="mr-1 h-4 w-4" />
                            编辑
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleDeleteMember(member)}
                            className="text-destructive hover:text-destructive"
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                        )}
                      </div>
                    ))
                  )}
                </div>
              </ScrollArea>
            </>
          )}
        </div>

        {/* 分页 */}
        {!loading && memberList.length > 0 && (
          <div className="flex flex-col sm:flex-row items-center justify-between gap-2 mt-4">
            <div className="text-sm text-muted-foreground">
              共 {pagination.total} 条记录，第 {pagination.page} /{' '}
              {Math.ceil(pagination.total / pagination.pageSize)} 页
            </div>
            <div className="flex items-center space-x-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => handlePageChange(pagination.page - 1)}
                disabled={pagination.page <= 1}
              >
                上一页
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => handlePageChange(pagination.page + 1)}
                disabled={pagination.page >= Math.ceil(pagination.total / pagination.pageSize)}
              >
                下一页
              </Button>
            </div>
          </div>
        )}
      </div>

      {/* 用户选择对话框 */}
      <MemberOnboardSheet
        open={memberOnboardOpen}
        onOpenChange={setMemberOnboardOpen}
        orgNodeId={organizationId}
        authorityList={authorityList}
        onCreated={() => {
          fetchMemberList()
          fetchPointsData()
        }}
      />

      <UserSelectionDialog
        open={userSelectionOpen}
        onOpenChange={setUserSelectionOpen}
        onConfirm={handleUserSelectionConfirm}
        excludeUserIds={getExistingMemberIds()}
        title="添加成员"
        description="请选择要添加到组织的用户"
      />

      {/* 编辑成员对话框 */}
      <Dialog open={editDialogOpen} onOpenChange={setEditDialogOpen}>
        <DialogContent className="sm:max-w-lg max-h-[80vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>编辑成员 - {memberToEdit?.user?.nickName || '未知用户'}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label>用户信息</Label>
              <div className="p-3 bg-muted rounded-md">
                <p>
                  <strong>姓名：</strong>
                  {memberToEdit?.user?.nickName || '未知用户'}
                </p>
                <p>
                  <strong>用户名：</strong>
                  {memberToEdit?.user?.userName || '-'}
                </p>
                <p>
                  <strong>邮箱：</strong>
                  {memberToEdit?.user?.email || '未设置'}
                </p>
                <p>
                  <strong>手机：</strong>
                  {memberToEdit?.user?.phone || '未设置'}
                </p>
              </div>
            </div>

            <div className="space-y-2">
              <Label>角色权限</Label>
              <Select
                value={memberToEdit?.authority_id?.toString() || ''}
                onValueChange={(value) => {
                  if (memberToEdit) {
                    handleAuthorityChange(memberToEdit, parseInt(value))
                  }
                }}
              >
                <SelectTrigger>
                  <SelectValue placeholder="请选择角色" />
                </SelectTrigger>
                <SelectContent>
                  {authorityList.map((item) => {
                    if (item.authority_id && item.authority) {
                      return (
                        <SelectItem key={item.authority_id} value={item.authority_id.toString()}>
                          {item.authority.authorityName}
                        </SelectItem>
                      )
                    }
                    return null
                  })}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label>管理员权限</Label>
              <div className="flex items-center space-x-2">
                {memberToEdit?.is_admin && <Badge variant="default">当前是管理员</Badge>}
                <Button
                  variant="outline"
                  onClick={() => {
                    if (memberToEdit) {
                      handleToggleAdmin(memberToEdit)
                    }
                  }}
                >
                  {memberToEdit?.is_admin ? '取消管理员' : '设为管理员'}
                </Button>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditDialogOpen(false)}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              确定要移除成员 "{memberToDelete?.user?.nickName || '未知用户'}" 吗？
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDeleteMember}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              移除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 团队共享池 充值/扣除 */}
      <PointsManagementDialog
        open={poolSheetOpen}
        onOpenChange={setPoolSheetOpen}
        organization={
          organization ||
          ({
            ID: organizationId || 0,
            name: `组织 ${organizationId}`,
            type: 1,
            parent_id: 0,
            sort: 0,
            status: 1,
            CreatedAt: '',
            UpdatedAt: '',
          } as Organization)
        }
        onSuccess={handlePoolBalanceChange}
      />

      {/* 设置个人消费额度 */}
      <Sheet open={limitSheetOpen} onOpenChange={setLimitSheetOpen}>
        <SheetContent className="w-full gap-0 overflow-y-auto sm:max-w-md">
          <SheetHeader>
            <SheetTitle>设置个人消费额度</SheetTitle>
            <SheetDescription>
              {limitEditing
                ? `${limitEditing.user?.nickName || '该成员'} 在本团队内的消费额度上限。`
                : ''}
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-4 px-4 pb-6">
            <div className="rounded-lg bg-muted/40 p-3 text-sm">
              <div className="flex justify-between">
                <span className="text-muted-foreground">当前已用</span>
                <span className="font-medium">
                  {formatMoney(limitEditing ? pointsMap[limitEditing.user_id]?.pointsUsed ?? 0 : 0)}
                </span>
              </div>
            </div>
            <div className="space-y-2">
              <Label htmlFor="member-limit">消费额度(元)</Label>
              <Input
                id="member-limit"
                type="number"
                min="0"
                step="0.01"
                value={limitInput}
                onChange={(e) => setLimitInput(e.target.value)}
                placeholder="留空或 0 表示不限"
              />
              <p className="text-xs text-muted-foreground">
                成员从团队共享账户消费，累计已用达到额度后将被拦截；留空 / 填 0 表示不设个人额度。
              </p>
            </div>
            <Button className="w-full" onClick={handleSaveLimit} disabled={savingLimit}>
              {savingLimit && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              保存
            </Button>
          </div>
        </SheetContent>
      </Sheet>

      {/* 重置已用确认 */}
      <AlertDialog open={!!resetTarget} onOpenChange={(o) => !o && setResetTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>重置已用额度</AlertDialogTitle>
            <AlertDialogDescription>
              确定要把 {resetTarget?.user?.nickName || '该成员'} 的已用额度重置为 0 吗？该成员将重新获得完整的个人额度。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={handleResetUsed}>确认重置</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
