/**
 * 邀请注册公开页(/invite?code=xxx):凭邀请码注册账号并自动加入团队,无需登录
 */

import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'
import { CheckCircle2, Loader2, XCircle } from 'lucide-react'
import { BRAND } from '@/config/brand'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { getInviteInfo, registerByInvite } from '../api'

export const InviteRegisterPage = () => {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const code = searchParams.get('code') || ''

  const [username, setUsername] = useState('')
  const [nickName, setNickName] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [registered, setRegistered] = useState(false)

  const {
    data: inviteInfo,
    isLoading,
    isError,
  } = useQuery({
    queryKey: ['inviteInfo', code],
    queryFn: () => getInviteInfo(code),
    enabled: !!code,
    retry: false,
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (username.trim().length < 3) {
      toast.error('用户名至少 3 个字符')
      return
    }
    if (!nickName.trim()) {
      toast.error('请输入昵称')
      return
    }
    if (password.length < 6) {
      toast.error('密码至少 6 位')
      return
    }
    if (password !== confirmPassword) {
      toast.error('两次输入的密码不一致')
      return
    }
    setSubmitting(true)
    try {
      await registerByInvite({
        code,
        username: username.trim(),
        nickName: nickName.trim(),
        password,
      })
      setRegistered(true)
    } catch (error) {
      toast.error((error as Error)?.message || '注册失败')
    } finally {
      setSubmitting(false)
    }
  }

  const renderBody = () => {
    if (!code) {
      return (
        <div className="flex flex-col items-center gap-3 py-8 text-center">
          <XCircle className="h-10 w-10 text-destructive/60" />
          <p className="font-medium">缺少邀请码</p>
          <p className="text-sm text-muted-foreground">请通过团队负责人发送的完整邀请链接打开本页</p>
        </div>
      )
    }
    if (isLoading) {
      return (
        <div className="flex justify-center py-12">
          <Loader2 className="h-6 w-6 animate-spin" />
        </div>
      )
    }
    if (isError || !inviteInfo) {
      return (
        <div className="flex flex-col items-center gap-3 py-8 text-center">
          <XCircle className="h-10 w-10 text-destructive/60" />
          <p className="font-medium">邀请链接无效</p>
          <p className="text-sm text-muted-foreground">链接可能已被停用或不存在,请联系邀请人重新生成</p>
        </div>
      )
    }
    if (!inviteInfo.valid) {
      return (
        <div className="flex flex-col items-center gap-3 py-8 text-center">
          <XCircle className="h-10 w-10 text-destructive/60" />
          <p className="font-medium">{inviteInfo.reason || '邀请不可用'}</p>
          <p className="text-sm text-muted-foreground">请联系邀请人重新生成邀请链接</p>
        </div>
      )
    }
    if (registered) {
      return (
        <div className="flex flex-col items-center gap-3 py-8 text-center">
          <CheckCircle2 className="h-10 w-10 text-green-600" />
          <p className="font-medium">注册成功</p>
          <p className="text-sm text-muted-foreground">
            你已加入「{inviteInfo.orgName}」,现在可以用新账号登录了
          </p>
          <Button onClick={() => navigate('/login')}>去登录</Button>
        </div>
      )
    }
    return (
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="grid gap-2">
          <Label htmlFor="invite-username">用户名</Label>
          <Input
            id="invite-username"
            placeholder="登录用的用户名(至少3个字符)"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoComplete="username"
          />
        </div>
        <div className="grid gap-2">
          <Label htmlFor="invite-nickname">昵称</Label>
          <Input
            id="invite-nickname"
            placeholder="团队里展示的名字"
            value={nickName}
            onChange={(e) => setNickName(e.target.value)}
          />
        </div>
        <div className="grid gap-2">
          <Label htmlFor="invite-password">密码</Label>
          <Input
            id="invite-password"
            type="password"
            placeholder="至少6位"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="new-password"
          />
        </div>
        <div className="grid gap-2">
          <Label htmlFor="invite-confirm-password">确认密码</Label>
          <Input
            id="invite-confirm-password"
            type="password"
            placeholder="再输入一次密码"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            autoComplete="new-password"
          />
        </div>
        <Button type="submit" className="w-full" disabled={submitting}>
          {submitting ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" /> 注册中…
            </>
          ) : (
            '注册并加入团队'
          )}
        </Button>
      </form>
    )
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-muted/30 p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="mx-auto mb-2 flex items-center justify-center gap-2">
            <img src={BRAND.logo} alt={BRAND.name} className="h-8 w-8" />
            <span className="text-lg font-semibold">{BRAND.name}</span>
          </div>
          <CardTitle>
            {inviteInfo?.valid ? `加入「${inviteInfo.orgName}」` : '团队邀请注册'}
          </CardTitle>
          {inviteInfo?.valid && (
            <CardDescription>
              {inviteInfo.inviterName ? `${inviteInfo.inviterName} 邀请你加入团队,` : ''}
              填写以下信息完成注册
            </CardDescription>
          )}
        </CardHeader>
        <CardContent>{renderBody()}</CardContent>
      </Card>
    </div>
  )
}

export default InviteRegisterPage
