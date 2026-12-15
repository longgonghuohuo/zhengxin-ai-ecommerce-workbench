/**
 * 邀请成员注册侧栏:选角色/有效期/次数 → 生成邀请链接 → 复制发给新人
 */

import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Copy, UserPlus } from 'lucide-react'
import { copyText } from '@/lib/clipboard'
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
  SheetTrigger,
} from '@/components/ui/sheet'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { getInviteAuthorityList } from '../api'
import { useCreateInvite } from '../hooks/use-my-team'

interface InviteMemberDialogProps {
  orgId: number
  orgName?: string
}

const EXPIRE_OPTIONS = [
  { value: '7', label: '7 天' },
  { value: '30', label: '30 天' },
  { value: '0', label: '永久有效' },
]

export const InviteMemberDialog = ({ orgId, orgName }: InviteMemberDialogProps) => {
  const [open, setOpen] = useState(false)
  const [authorityId, setAuthorityId] = useState<string>('')
  const [expireDays, setExpireDays] = useState('7')
  const [maxUses, setMaxUses] = useState('0')
  const [inviteUrl, setInviteUrl] = useState('')

  const createMutation = useCreateInvite()

  // 邀请只允许当前登录角色的全部后代角色，后端创建邀请时会执行相同校验。
  const { data: authorities, isLoading: authoritiesLoading } = useQuery({
    queryKey: ['inviteAuthorityOptions', orgId],
    queryFn: () => getInviteAuthorityList(orgId),
    enabled: open,
  })

  const authorityOptions = useMemo(() => {
    return (authorities ?? [])
      .map((item) => ({
        id: item.authorityId,
        name: item.authorityName || `角色 ${item.authorityId}`,
      }))
  }, [authorities])

  const noRoleAvailable = !authoritiesLoading && authorityOptions.length === 0

  const handleCreate = async () => {
    if (!authorityId) {
      toast.error('请选择注册后分配的角色')
      return
    }
    const invite = await createMutation.mutateAsync({
      orgNodeId: orgId,
      authorityId: Number(authorityId),
      expireDays: Number(expireDays),
      maxUses: Number(maxUses) || 0,
    })
    setInviteUrl(`${window.location.origin}/invite?code=${invite.code}`)
  }

  const copyLink = async () => {
    if (!inviteUrl) return
    if (await copyText(inviteUrl)) {
      toast.success('邀请链接已复制,发给新成员注册即可')
    } else {
      toast.error('复制失败，请手动复制链接', { description: inviteUrl })
    }
  }

  const handleOpenChange = (next: boolean) => {
    setOpen(next)
    if (!next) {
      setInviteUrl('')
      setAuthorityId('')
      setExpireDays('7')
      setMaxUses('0')
    }
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetTrigger asChild>
        <Button variant="outline">
          <UserPlus className="mr-2 h-4 w-4" />
          邀请成员
        </Button>
      </SheetTrigger>
      <SheetContent className="flex w-full flex-col sm:max-w-md">
        <SheetHeader className="px-4">
          <SheetTitle>邀请成员加入{orgName ? `「${orgName}」` : '团队'}</SheetTitle>
          <SheetDescription>
            生成邀请链接发给新成员,对方注册后自动加入本团队并获得所选角色。
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 overflow-y-auto px-4">
          {inviteUrl ? (
            <div className="space-y-3">
              <Label>邀请链接</Label>
              <div className="flex gap-2">
                <Input readOnly value={inviteUrl} className="font-mono text-xs" />
                <Button onClick={copyLink}>
                  <Copy className="mr-1 h-4 w-4" /> 复制
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                链接有效期与使用次数以创建时的设置为准,可在「邀请记录」中随时停用。
              </p>
            </div>
          ) : (
            <div className="grid gap-4">
              <div className="grid gap-2">
                <Label>注册后分配的角色</Label>
                <Select
                  value={authorityId}
                  onValueChange={setAuthorityId}
                  disabled={authoritiesLoading || noRoleAvailable}
                >
                  <SelectTrigger>
                    <SelectValue
                      placeholder={
                        authoritiesLoading
                          ? '加载角色中…'
                          : noRoleAvailable
                            ? '暂无可分配角色'
                            : '选择角色'
                      }
                    />
                  </SelectTrigger>
                  <SelectContent>
                    {authorityOptions.map((option) => (
                      <SelectItem key={option.id} value={String(option.id)}>
                        {option.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {noRoleAvailable && (
                  <p className="text-xs text-destructive">
                    当前角色没有可用于邀请的子角色或更深层后代角色。
                  </p>
                )}
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid gap-2">
                  <Label>有效期</Label>
                  <Select value={expireDays} onValueChange={setExpireDays}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {EXPIRE_OPTIONS.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                          {option.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="grid gap-2">
                  <Label>使用次数上限(0=不限)</Label>
                  <Input
                    type="number"
                    min={0}
                    value={maxUses}
                    onChange={(e) => setMaxUses(e.target.value)}
                  />
                </div>
              </div>
            </div>
          )}
        </div>

        <SheetFooter className="px-4 pb-4">
          {inviteUrl ? (
            <Button variant="outline" onClick={() => setInviteUrl('')}>
              再生成一条
            </Button>
          ) : (
            <Button
              onClick={handleCreate}
              disabled={createMutation.isPending || noRoleAvailable || !authorityId}
            >
              {createMutation.isPending ? '生成中…' : '生成邀请链接'}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

export default InviteMemberDialog
