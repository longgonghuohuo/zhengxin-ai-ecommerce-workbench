import { FormEvent, useEffect, useMemo, useState } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { createOrgMember } from '../api'
import type { AuthorityListItem } from '../types'

interface MemberOnboardSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  orgNodeId?: number
  authorityList: AuthorityListItem[]
  onCreated: () => void
}

const emptyForm = { username: '', nickName: '', password: '', phone: '', email: '' }

export const MemberOnboardSheet = ({
  open,
  onOpenChange,
  orgNodeId,
  authorityList,
  onCreated,
}: MemberOnboardSheetProps) => {
  const [form, setForm] = useState(emptyForm)
  const [authorityId, setAuthorityId] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const roleOptions = useMemo(
    () =>
      authorityList
        .filter((item) => item.authority_id && item.authority_id !== 888)
        .map((item) => ({
          id: item.authority_id as number,
          name: item.authority?.authorityName || `角色 ${item.authority_id}`,
        })),
    [authorityList]
  )

  useEffect(() => {
    if (!open) {
      setForm(emptyForm)
      setAuthorityId('')
      setShowPassword(false)
    }
  }, [open])

  const updateField = (key: keyof typeof emptyForm, value: string) =>
    setForm((current) => ({ ...current, [key]: value }))

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!orgNodeId) return
    if (!form.username.trim() || !form.nickName.trim()) {
      toast.error('登录用户名和姓名不能为空')
      return
    }
    if (form.password.length < 6) {
      toast.error('初始密码至少 6 位')
      return
    }
    if (!authorityId) {
      toast.error('请选择员工角色')
      return
    }

    setSubmitting(true)
    try {
      await createOrgMember({
        orgNodeId,
        authorityId: Number(authorityId),
        username: form.username.trim(),
        nickName: form.nickName.trim(),
        password: form.password,
        phone: form.phone.trim() || undefined,
        email: form.email.trim() || undefined,
      })
      toast.success('员工创建成功')
      onOpenChange(false)
      onCreated()
    } catch (error) {
      console.warn('新增员工失败:', error)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="overflow-y-auto sm:max-w-md">
        <SheetHeader>
          <SheetTitle>新增员工</SheetTitle>
          <SheetDescription>创建登录账号，并加入当前选中的组织节点。</SheetDescription>
        </SheetHeader>
        <form onSubmit={handleSubmit} className="space-y-4 px-4 pb-4">
          <div className="space-y-2">
            <Label htmlFor="employee-username">登录用户名</Label>
            <Input
              id="employee-username"
              value={form.username}
              onChange={(event) => updateField('username', event.target.value)}
              placeholder="3-32 位，创建后不可修改"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="employee-name">姓名 / 昵称</Label>
            <Input
              id="employee-name"
              value={form.nickName}
              onChange={(event) => updateField('nickName', event.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="employee-password">初始密码</Label>
            <div className="flex gap-2">
              <Input
                id="employee-password"
                type={showPassword ? 'text' : 'password'}
                value={form.password}
                onChange={(event) => updateField('password', event.target.value)}
                placeholder="至少 6 位"
              />
              <Button type="button" variant="outline" size="icon" onClick={() => setShowPassword((value) => !value)}>
                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                <span className="sr-only">{showPassword ? '隐藏密码' : '显示密码'}</span>
              </Button>
            </div>
          </div>
          <div className="space-y-2">
            <Label>角色</Label>
            <Select value={authorityId} onValueChange={setAuthorityId}>
              <SelectTrigger>
                <SelectValue placeholder={roleOptions.length ? '请选择角色' : '没有可分配的角色'} />
              </SelectTrigger>
              <SelectContent>
                {roleOptions.map((role) => (
                  <SelectItem key={role.id} value={String(role.id)}>{role.name}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="employee-phone">手机号（选填）</Label>
              <Input id="employee-phone" value={form.phone} onChange={(event) => updateField('phone', event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="employee-email">邮箱（选填）</Label>
              <Input id="employee-email" type="email" value={form.email} onChange={(event) => updateField('email', event.target.value)} />
            </div>
          </div>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={submitting || !orgNodeId || roleOptions.length === 0}>
              {submitting ? '创建中...' : '创建并入职'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
