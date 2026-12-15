/**
 * 个人中心页面
 */

import { useState } from 'react'
import { PageContainer } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  User,
  Phone,
  Mail,
  Lock,
  Edit,
  Building,
  Users,
  Network,
  ShieldCheck,
} from 'lucide-react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import {
  useProfile,
  usePasswordManagement,
  usePhoneManagement,
  useEmailManagement,
} from '../hooks/useProfile'
import {
  useUserOrganizationsWithCurrent,
  useCurrentOrganization,
} from '@/plugins/organizational/hooks/useUserLoginOrganizations'

// 组织类型标签
const ORG_TYPE_LABELS: Record<number, string> = {
  1: '公司',
  2: '部门',
  3: '其它',
}

// 表单验证模式
const passwordSchema = z
  .object({
    password: z.string().min(6, '密码至少6位'),
    newPassword: z.string().min(6, '新密码至少6位'),
    confirmPassword: z.string().min(6, '确认密码至少6位'),
  })
  .refine((data) => data.newPassword === data.confirmPassword, {
    message: '两次密码不一致',
    path: ['confirmPassword'],
  })

const phoneSchema = z.object({
  phone: z.string().regex(/^1[3-9]\d{9}$/, '请输入正确的手机号'),
  code: z.string().min(4, '请输入验证码'),
})

const emailSchema = z.object({
  email: z.string().email('请输入正确的邮箱地址'),
  code: z.string().min(4, '请输入验证码'),
})

export function ProfilePage() {
  const [editingNickname, setEditingNickname] = useState(false)
  const [nickname, setNickname] = useState('')

  const { profile, isLoading, updateProfile, isUpdating } = useProfile()
  const { data: organizations } = useUserOrganizationsWithCurrent()
  const { data: currentOrg } = useCurrentOrganization()

  // 密码管理
  const {
    isDialogOpen: isPasswordDialogOpen,
    setIsDialogOpen: setPasswordDialogOpen,
    changePassword,
    isChanging: isChangingPassword,
  } = usePasswordManagement()
  const passwordForm = useForm({
    resolver: zodResolver(passwordSchema),
    defaultValues: {
      password: '',
      newPassword: '',
      confirmPassword: '',
    },
  })

  // 手机号管理
  const {
    isDialogOpen: isPhoneDialogOpen,
    setIsDialogOpen: setPhoneDialogOpen,
    countdown: phoneCountdown,
    sendCode: sendPhoneCode,
    changePhone,
    isSendingCode: isSendingPhoneCode,
    isChanging: isChangingPhone,
  } = usePhoneManagement()
  const phoneForm = useForm({
    resolver: zodResolver(phoneSchema),
    defaultValues: {
      phone: '',
      code: '',
    },
  })

  // 邮箱管理
  const {
    isDialogOpen: isEmailDialogOpen,
    setIsDialogOpen: setEmailDialogOpen,
    countdown: emailCountdown,
    sendCode: sendEmailCode,
    changeEmail,
    isSendingCode: isSendingEmailCode,
    isChanging: isChangingEmail,
  } = useEmailManagement()
  const emailForm = useForm({
    resolver: zodResolver(emailSchema),
    defaultValues: {
      email: '',
      code: '',
    },
  })

  // 处理昵称编辑
  const handleEditNickname = () => {
    setNickname(profile?.nickName || '')
    setEditingNickname(true)
  }

  const handleSaveNickname = () => {
    if (nickname.trim()) {
      updateProfile({ nickName: nickname.trim() })
      setEditingNickname(false)
    }
  }

  const handleCancelEdit = () => {
    setEditingNickname(false)
    setNickname('')
  }

  // 处理密码修改
  const handlePasswordSubmit = (data: z.infer<typeof passwordSchema>) => {
    changePassword({
      password: data.password,
      newPassword: data.newPassword,
    })
  }

  // 处理手机号修改
  const handlePhoneSubmit = (data: z.infer<typeof phoneSchema>) => {
    changePhone(data)
  }

  // 处理邮箱修改
  const handleEmailSubmit = (data: z.infer<typeof emailSchema>) => {
    changeEmail(data)
  }

  if (isLoading) {
    return (
      <PageContainer title="个人中心" description="管理您的个人信息和偏好设置" showBreadcrumb={false}>
        <div className="flex items-center justify-center h-64">
          <div className="text-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto mb-2"></div>
            <p className="text-muted-foreground">加载中...</p>
          </div>
        </div>
      </PageContainer>
    )
  }

  return (
    <PageContainer title="个人中心" description="管理您的个人信息和偏好设置" showBreadcrumb={false}>
      <div className="space-y-6">
        {/* 顶部个人信息卡片 */}
        <Card>
          <CardContent className="px-6 pb-6">
            <div className="flex flex-col lg:flex-row items-start gap-6">
              {/* 头像 */}
              <div className="flex-shrink-0 mx-auto lg:mx-0">
                <Avatar className="h-24 w-24 ring-1 ring-border ring-offset-2 ring-offset-card">
                  <AvatarImage src={profile?.headerImg} alt={profile?.nickName} />
                  <AvatarFallback className="text-2xl">
                    {profile?.nickName?.charAt(0) || 'U'}
                  </AvatarFallback>
                </Avatar>
              </div>

              {/* 用户信息 */}
              <div className="flex-1 pt-4 w-full">
                <div className="flex flex-col lg:flex-row items-start lg:items-center justify-between gap-4">
                  <div>
                    <div className="flex items-center gap-3 mb-3">
                      {!editingNickname ? (
                        <>
                          <h2 className="font-serif text-2xl font-semibold tracking-tight text-foreground">
                            {profile?.nickName}
                          </h2>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={handleEditNickname}
                            className="text-muted-foreground hover:text-muted-foreground"
                          >
                            <Edit className="h-4 w-4" />
                          </Button>
                        </>
                      ) : (
                        <div className="flex items-center gap-2">
                          <Input
                            value={nickname}
                            onChange={(e) => setNickname(e.target.value)}
                            className="w-48"
                            placeholder="请输入昵称"
                          />
                          <Button size="sm" onClick={handleSaveNickname} disabled={isUpdating}>
                            确认
                          </Button>
                          <Button size="sm" variant="outline" onClick={handleCancelEdit}>
                            取消
                          </Button>
                        </div>
                      )}
                    </div>

                    <div className="flex flex-col lg:flex-row items-start lg:items-center gap-4 lg:gap-8 text-muted-foreground dark:text-muted-foreground">
                      <div className="flex items-center gap-2">
                        <Building className="h-4 w-4" />
                        <span>{currentOrg?.organizational?.name || '未加入组织'}</span>
                      </div>
                      {currentOrg?.authority?.authorityName && (
                        <div className="flex items-center gap-2">
                          <Users className="h-4 w-4" />
                          <span>{currentOrg.authority.authorityName}</span>
                        </div>
                      )}
                      {currentOrg?.is_admin && (
                        <div className="flex items-center gap-2 text-primary">
                          <ShieldCheck className="h-4 w-4" />
                          <span>组织管理员</span>
                        </div>
                      )}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 基本信息 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <User className="h-5 w-5 text-primary" />
              基本信息
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="divide-y divide-border">
              <div className="flex items-center justify-between py-3 first:pt-0 last:pb-0">
                <div className="flex items-center gap-3">
                  <Phone className="h-4 w-4 text-muted-foreground" />
                  <span className="w-20 text-muted-foreground">手机号码</span>
                  <span className="font-medium">{profile?.phone || '未设置'}</span>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  className="text-muted-foreground hover:text-foreground"
                  onClick={() => setPhoneDialogOpen(true)}
                >
                  修改
                </Button>
              </div>

              <div className="flex items-center justify-between py-3 first:pt-0 last:pb-0">
                <div className="flex items-center gap-3">
                  <Mail className="h-4 w-4 text-muted-foreground" />
                  <span className="w-20 text-muted-foreground">邮箱地址</span>
                  <span className="font-medium">{profile?.email || '未设置'}</span>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  className="text-muted-foreground hover:text-foreground"
                  onClick={() => setEmailDialogOpen(true)}
                >
                  修改
                </Button>
              </div>

              <div className="flex items-center justify-between py-3 first:pt-0 last:pb-0">
                <div className="flex items-center gap-3">
                  <Lock className="h-4 w-4 text-muted-foreground" />
                  <span className="w-20 text-muted-foreground">账号密码</span>
                  <span className="font-medium">已设置</span>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  className="text-muted-foreground hover:text-foreground"
                  onClick={() => setPasswordDialogOpen(true)}
                >
                  修改
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 所属团队 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Network className="h-5 w-5 text-primary" />
              所属团队
            </CardTitle>
          </CardHeader>
          <CardContent>
            {organizations.length === 0 ? (
              <p className="text-sm text-muted-foreground">暂未加入任何组织</p>
            ) : (
              <div className="space-y-3">
                {organizations.map((org) => (
                  <div
                    key={org.org_id}
                    className={`flex items-center justify-between rounded-lg border p-4 ${
                      org.isCurrent ? 'border-primary/50 bg-primary/5' : ''
                    }`}
                  >
                    <div className="flex items-center gap-3">
                      <div className="flex h-9 w-9 items-center justify-center rounded-md bg-secondary text-primary">
                        <Building className="h-4 w-4" />
                      </div>
                      <div>
                        <div className="flex items-center gap-2">
                          <span className="font-medium">
                            {org.organizational?.name || '未命名组织'}
                          </span>
                          {org.isCurrent && (
                            <Badge variant="default" className="h-5 px-1.5 text-xs">
                              当前
                            </Badge>
                          )}
                        </div>
                        <span className="text-xs text-muted-foreground">
                          {ORG_TYPE_LABELS[org.organizational?.type ?? 0] || '组织'}
                        </span>
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      {org.authority?.authorityName ? (
                        <Badge variant="secondary">{org.authority.authorityName}</Badge>
                      ) : (
                        <Badge variant="outline" className="text-muted-foreground">
                          未分配角色
                        </Badge>
                      )}
                      {org.is_admin && (
                        <Badge variant="outline" className="gap-1 text-primary">
                          <ShieldCheck className="h-3 w-3" />
                          管理员
                        </Badge>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* 修改密码对话框 */}
      <Dialog open={isPasswordDialogOpen} onOpenChange={setPasswordDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>修改密码</DialogTitle>
            <DialogDescription>请输入当前密码和新密码</DialogDescription>
          </DialogHeader>
          <Form {...passwordForm}>
            <form onSubmit={passwordForm.handleSubmit(handlePasswordSubmit)} className="space-y-4">
              <FormField
                control={passwordForm.control}
                name="password"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>当前密码</FormLabel>
                    <FormControl>
                      <Input type="password" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={passwordForm.control}
                name="newPassword"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>新密码</FormLabel>
                    <FormControl>
                      <Input type="password" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={passwordForm.control}
                name="confirmPassword"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>确认密码</FormLabel>
                    <FormControl>
                      <Input type="password" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setPasswordDialogOpen(false)}
                >
                  取消
                </Button>
                <Button type="submit" disabled={isChangingPassword}>
                  {isChangingPassword ? '修改中...' : '确定'}
                </Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>

      {/* 修改手机号对话框 */}
      <Dialog open={isPhoneDialogOpen} onOpenChange={setPhoneDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>修改手机号</DialogTitle>
            <DialogDescription>请输入新的手机号码和验证码</DialogDescription>
          </DialogHeader>
          <Form {...phoneForm}>
            <form onSubmit={phoneForm.handleSubmit(handlePhoneSubmit)} className="space-y-4">
              <FormField
                control={phoneForm.control}
                name="phone"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>手机号</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入新的手机号码" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={phoneForm.control}
                name="code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>验证码</FormLabel>
                    <div className="flex gap-2">
                      <FormControl>
                        <Input placeholder="请输入验证码" {...field} />
                      </FormControl>
                      <Button
                        type="button"
                        variant="outline"
                        disabled={phoneCountdown > 0 || isSendingPhoneCode}
                        onClick={() => {
                          const phone = phoneForm.getValues('phone')
                          if (phone) sendPhoneCode(phone)
                        }}
                      >
                        {phoneCountdown > 0 ? `${phoneCountdown}s` : '获取验证码'}
                      </Button>
                    </div>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <DialogFooter>
                <Button type="button" variant="outline" onClick={() => setPhoneDialogOpen(false)}>
                  取消
                </Button>
                <Button type="submit" disabled={isChangingPhone}>
                  {isChangingPhone ? '修改中...' : '确定'}
                </Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>

      {/* 修改邮箱对话框 */}
      <Dialog open={isEmailDialogOpen} onOpenChange={setEmailDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>修改邮箱</DialogTitle>
            <DialogDescription>请输入新的邮箱地址和验证码</DialogDescription>
          </DialogHeader>
          <Form {...emailForm}>
            <form onSubmit={emailForm.handleSubmit(handleEmailSubmit)} className="space-y-4">
              <FormField
                control={emailForm.control}
                name="email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>邮箱</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入新的邮箱地址" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={emailForm.control}
                name="code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>验证码</FormLabel>
                    <div className="flex gap-2">
                      <FormControl>
                        <Input placeholder="请输入验证码" {...field} />
                      </FormControl>
                      <Button
                        type="button"
                        variant="outline"
                        disabled={emailCountdown > 0 || isSendingEmailCode}
                        onClick={() => {
                          const email = emailForm.getValues('email')
                          if (email) sendEmailCode(email)
                        }}
                      >
                        {emailCountdown > 0 ? `${emailCountdown}s` : '获取验证码'}
                      </Button>
                    </div>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <DialogFooter>
                <Button type="button" variant="outline" onClick={() => setEmailDialogOpen(false)}>
                  取消
                </Button>
                <Button type="submit" disabled={isChangingEmail}>
                  {isChangingEmail ? '修改中...' : '确定'}
                </Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>
    </PageContainer>
  )
}
