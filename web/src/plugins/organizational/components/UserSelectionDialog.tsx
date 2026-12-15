/**
 * 选择本企业成员加入组织节点
 *
 * 数据源必须是 /org/getUser(按当前企业过滤,只返回 ID+昵称),
 * 不能用平台级 /user/getUserList —— 那是全表查询且返回邮箱手机号,
 * 企业管理员调用等于看到全平台所有账号的联系方式(跨企业信息泄露)。
 * 后端 joinOrganizationalMember 也只接受本企业在职成员,用平台列表选出来的人会被打回。
 */

import React, { useEffect, useMemo, useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Skeleton } from '@/components/ui/skeleton'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Search, X, Users } from 'lucide-react'
import { toast } from 'sonner'
import { getTenantMemberCandidates } from '../api'

interface Candidate {
  ID: number
  nickName: string
}

interface UserSelectionDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: (selectedUserIds: number[]) => void
  excludeUserIds?: number[] // 已经是本节点成员的用户
  title?: string
  description?: string
}

export const UserSelectionDialog: React.FC<UserSelectionDialogProps> = ({
  open,
  onOpenChange,
  onConfirm,
  excludeUserIds = [],
  title = '选择成员',
  description = '从本企业已入职的成员中选择，加入当前组织节点',
}) => {
  const [candidates, setCandidates] = useState<Candidate[]>([])
  const [loading, setLoading] = useState(false)
  const [selectedUserIds, setSelectedUserIds] = useState<number[]>([])
  const [keyword, setKeyword] = useState('')

  useEffect(() => {
    if (!open) return
    let cancelled = false
    const load = async () => {
      setLoading(true)
      try {
        const data = await getTenantMemberCandidates()
        if (!cancelled) setCandidates(Array.isArray(data) ? data : [])
      } catch (error) {
        // 具体报错由 axios 拦截器 toast,这里只留痕
        console.warn('获取企业成员候选失败:', error)
        if (!cancelled) setCandidates([])
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void load()
    return () => {
      cancelled = true
    }
  }, [open])

  // 一家企业的成员规模有限,搜索在前端做即可,不必再往后端加分页接口
  const visible = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return candidates
      .filter((u) => !excludeUserIds.includes(u.ID))
      .filter((u) => !kw || (u.nickName || '').toLowerCase().includes(kw))
  }, [candidates, excludeUserIds, keyword])

  const selectedUsers = useMemo(
    () => candidates.filter((u) => selectedUserIds.includes(u.ID)),
    [candidates, selectedUserIds]
  )

  const allVisibleSelected = visible.length > 0 && visible.every((u) => selectedUserIds.includes(u.ID))

  const toggleUser = (userId: number, checked: boolean) =>
    setSelectedUserIds((prev) => (checked ? [...prev, userId] : prev.filter((id) => id !== userId)))

  const toggleAll = (checked: boolean) => {
    const ids = visible.map((u) => u.ID)
    setSelectedUserIds((prev) =>
      checked ? [...new Set([...prev, ...ids])] : prev.filter((id) => !ids.includes(id))
    )
  }

  const handleClose = () => {
    setSelectedUserIds([])
    setKeyword('')
    onOpenChange(false)
  }

  const handleConfirm = () => {
    if (selectedUserIds.length === 0) {
      toast.error('请至少选择一个成员')
      return
    }
    onConfirm(selectedUserIds)
    handleClose()
  }

  return (
    <Dialog open={open} onOpenChange={(next) => (next ? onOpenChange(true) : handleClose())}>
      <DialogContent className="flex max-h-[80vh] max-w-[80vw] flex-col sm:max-w-[40vw]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Users className="h-5 w-5" />
            {title}
          </DialogTitle>
          <p className="text-sm text-muted-foreground">{description}</p>
        </DialogHeader>

        <div className="flex min-h-0 flex-1 flex-col gap-4">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="搜索昵称…"
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              className="pl-10"
            />
          </div>

          {selectedUserIds.length > 0 && (
            <div className="rounded-lg border bg-muted/50 p-3">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-sm font-medium">已选择 {selectedUserIds.length} 人</span>
                <Button variant="ghost" size="sm" onClick={() => setSelectedUserIds([])}>
                  清空
                </Button>
              </div>
              <div className="flex max-h-20 flex-wrap gap-2 overflow-y-auto">
                {selectedUsers.map((user) => (
                  <Badge key={user.ID} variant="secondary" className="flex items-center gap-1">
                    {user.nickName}
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="h-4 w-4 p-0 hover:bg-transparent"
                      onClick={() => toggleUser(user.ID, false)}
                    >
                      <X className="h-3 w-3" />
                    </Button>
                  </Badge>
                ))}
              </div>
            </div>
          )}

          <div className="min-h-0 flex-1 overflow-y-auto rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-12">
                    <Checkbox checked={allVisibleSelected} onCheckedChange={toggleAll} />
                  </TableHead>
                  <TableHead>成员</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  Array(5)
                    .fill(0)
                    .map((_, i) => (
                      <TableRow key={i}>
                        <TableCell>
                          <Skeleton className="h-4 w-4" />
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-3">
                            <Skeleton className="h-8 w-8 rounded-full" />
                            <Skeleton className="h-4 w-24" />
                          </div>
                        </TableCell>
                      </TableRow>
                    ))
                ) : visible.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={2} className="py-8 text-center text-muted-foreground">
                      {candidates.length === 0
                        ? '当前还没有其他可选成员，请先通过邀请链接添加成员'
                        : '没有匹配的成员'}
                    </TableCell>
                  </TableRow>
                ) : (
                  visible.map((user) => (
                    <TableRow key={user.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedUserIds.includes(user.ID)}
                          onCheckedChange={(checked) => toggleUser(user.ID, checked as boolean)}
                        />
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-3">
                          <Avatar className="h-8 w-8">
                            <AvatarFallback>{user.nickName?.charAt(0) || 'U'}</AvatarFallback>
                          </Avatar>
                          <span className="font-medium">{user.nickName}</span>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          <p className="text-xs text-muted-foreground">共 {visible.length} 位可选成员</p>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={handleClose}>
            取消
          </Button>
          <Button onClick={handleConfirm}>确定添加 ({selectedUserIds.length})</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
