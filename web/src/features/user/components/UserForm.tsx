import { useState, useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'

import { Cascader, type CascaderOption } from '@/components/ui/cascader'

import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { AvatarUpload } from '@/components/avatar-upload'
import { Eye, EyeOff } from 'lucide-react'
import type { NuwaUser, NuwaUserRequest, ChangeUserInfoRequest } from '../types/user'

// 表单验证模式定义
const userFormSchema = z
  .object({
    ID: z.number().optional(),
    userName: z.string().min(5, '用户名至少5个字符').max(30, '用户名最多30个字符'),
    nickName: z.string().min(2, '昵称至少2个字符').max(30, '昵称最多30个字符'),
    password: z.string().min(6, '密码至少6个字符').max(30, '密码最多30个字符').optional(),
    confirmPassword: z.string().optional(),
    headerImg: z.string().optional(),
    authorityId: z.number().optional(),
    authorityIds: z.array(z.number()).min(1, '请至少选择一个角色'),
    phone: z
      .string()
      .min(11, '手机号格式不正确')
      .max(11, '手机号格式不正确')
      .optional()
      .or(z.literal('')),
    email: z.string().email('邮箱格式不正确').optional().or(z.literal('')),
    enable: z.number().default(1), // 1正常 2冻结
  })
  .refine(
    (data) => !data.password || !data.confirmPassword || data.password === data.confirmPassword,
    {
      message: '两次输入的密码不一致',
      path: ['confirmPassword'],
    }
  )

// 表单默认值
const defaultValues: Partial<NuwaUserRequest & { confirmPassword?: string }> = {
  userName: '',
  nickName: '',
  password: '',
  confirmPassword: '',
  headerImg: 'https://qmplusimg.henrongyi.top/gva_header.jpg',
  authorityIds: [888], // 默认普通用户权限
  phone: '',
  email: '',
  enable: 1,
}

interface UserFormProps {
  user?: NuwaUser
  authorities: CascaderOption[]
  isLoading?: boolean
  isEdit?: boolean
  onSubmit: (data: NuwaUserRequest) => void
  onCancel?: () => void
}

export function UserForm({
  user,
  authorities,
  isLoading = false,
  isEdit = false,
  onSubmit,
  onCancel,
}: UserFormProps) {
  // 密码显示状态
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirmPassword, setShowConfirmPassword] = useState(false)

  // 创建表单实例
  const form = useForm<z.infer<typeof userFormSchema>>({
    resolver: zodResolver(userFormSchema),
    defaultValues: user
      ? {
          ID: user.ID,
          userName: user.userName,
          nickName: user.nickName,
          headerImg: user.headerImg,
          authorityIds: (() => {
            // 优先使用 authorities 数组，如果为空则使用主要角色 authority
            if (user.authorities && user.authorities.length > 0) {
              return user.authorities.map((auth) => auth.authorityId)
            } else if (user.authority && user.authority.authorityId) {
              return [user.authority.authorityId]
            } else if (user.authorityId) {
              return [user.authorityId]
            }
            return [888] // 默认普通用户权限
          })(),
          phone: user.phone || '',
          email: user.email || '',
          enable: user.enable,
        }
      : defaultValues,
  })

  // 当用户数据变化时，重新设置表单值
  useEffect(() => {
    if (user && isEdit && authorities && authorities.length > 0) {
      // 创建一个函数来递归查找所有可用的权限ID
      const getAllAvailableAuthorityIds = (options: CascaderOption[]): (number | string)[] => {
        const ids: (number | string)[] = []
        options.forEach((option) => {
          ids.push(option.value)
          if (option.children && option.children.length > 0) {
            ids.push(...getAllAvailableAuthorityIds(option.children))
          }
        })
        return ids
      }

      const availableIds = getAllAvailableAuthorityIds(authorities)

      const authorityIds = (() => {
        let userAuthorityIds: number[] = []

        // 优先使用 authorities 数组，如果为空则使用主要角色 authority
        if (user.authorities && user.authorities.length > 0) {
          userAuthorityIds = user.authorities.map((auth) => auth.authorityId)
        } else if (user.authority && user.authority.authorityId) {
          userAuthorityIds = [user.authority.authorityId]
        } else if (user.authorityId) {
          userAuthorityIds = [user.authorityId]
        } else {
          userAuthorityIds = [888] // 默认普通用户权限
        }

        // 只保留在当前权限选项中存在的角色ID
        const filteredIds = userAuthorityIds.filter((id) => availableIds.includes(id))
        return filteredIds
      })()

      // 使用 setValue 逐个设置字段值
      form.setValue('ID', user.ID)
      form.setValue('userName', user.userName)
      form.setValue('nickName', user.nickName)
      form.setValue('headerImg', user.headerImg)
      form.setValue('authorityIds', authorityIds)
      form.setValue('phone', user.phone || '')
      form.setValue('email', user.email || '')
      form.setValue('enable', user.enable)
    } else if (!isEdit) {
      form.reset(defaultValues)
    }
  }, [user, isEdit, form, authorities])

  // 处理表单提交
  const handleSubmit = (data: z.infer<typeof userFormSchema>) => {
    if (isEdit) {
      // 编辑模式：发送符合ChangeUserInfo结构的数据
      const updateData: ChangeUserInfoRequest = {
        ID: data.ID!,
        nickName: data.nickName,
        headerImg: data.headerImg || '',
        authorityIds: data.authorityIds,
        phone: data.phone || '',
        email: data.email || '',
        enable: data.enable,
      }
      onSubmit(updateData as any)
    } else {
      // 创建模式：发送符合Register结构的数据
      const createData: NuwaUserRequest = {
        userName: data.userName,
        nickName: data.nickName,
        password: data.password,
        headerImg: data.headerImg,
        authorityId: data.authorityIds?.[0], // 主要角色ID为第一个选中的角色
        authorityIds: data.authorityIds, // 多角色ID数组
        phone: data.phone || '',
        email: data.email || '',
        enable: data.enable,
      }
      onSubmit(createData)
    }
  }

  return (
    <div className="w-full">
      <Form {...form}>
        <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
          {/* 基本信息区域 */}
          <div className="space-y-4">
            <h3 className="text-lg font-medium border-b pb-2">基本信息</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {/* 用户名 */}
              <FormField
                control={form.control}
                name="userName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>用户名</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="请输入用户名"
                        {...field}
                        disabled={isLoading || (isEdit && true)}
                      />
                    </FormControl>
                    <FormDescription>用户登录系统的账号名，创建后不可修改</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 昵称 */}
              <FormField
                control={form.control}
                name="nickName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>昵称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入昵称" {...field} disabled={isLoading} />
                    </FormControl>
                    <FormDescription>用户显示的名称</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* 头像 */}
            <div className="md:col-span-2">
              <FormField
                control={form.control}
                name="headerImg"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>头像</FormLabel>
                    <FormControl>
                      <div className="flex justify-start">
                        <AvatarUpload
                          value={field.value}
                          onChange={field.onChange}
                          onRemove={() => field.onChange('')}
                          disabled={isLoading}
                          size="md"
                          placeholder="点击更换头像"
                        />
                      </div>
                    </FormControl>
                    <FormDescription>点击上传用户头像，支持拖拽上传</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>

          {/* 密码设置区域 - 仅新增时显示 */}
          {!isEdit && (
            <div className="space-y-4">
              <h3 className="text-lg font-medium border-b pb-2">密码设置</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="password"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>密码</FormLabel>
                      <FormControl>
                        <div className="relative">
                          <Input
                            type={showPassword ? 'text' : 'password'}
                            placeholder="请输入密码"
                            {...field}
                            disabled={isLoading}
                            className="pr-10"
                          />
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="absolute right-0 top-0 h-full px-3 py-2 hover:bg-transparent"
                            onClick={() => setShowPassword(!showPassword)}
                            disabled={isLoading}
                          >
                            {showPassword ? (
                              <EyeOff className="h-4 w-4 text-muted-foreground" />
                            ) : (
                              <Eye className="h-4 w-4 text-muted-foreground" />
                            )}
                            <span className="sr-only">
                              {showPassword ? '隐藏密码' : '显示密码'}
                            </span>
                          </Button>
                        </div>
                      </FormControl>
                      <FormDescription>用户登录密码，至少6个字符</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="confirmPassword"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>确认密码</FormLabel>
                      <FormControl>
                        <div className="relative">
                          <Input
                            type={showConfirmPassword ? 'text' : 'password'}
                            placeholder="请再次输入密码"
                            {...field}
                            disabled={isLoading}
                            className="pr-10"
                          />
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="absolute right-0 top-0 h-full px-3 py-2 hover:bg-transparent"
                            onClick={() => setShowConfirmPassword(!showConfirmPassword)}
                            disabled={isLoading}
                          >
                            {showConfirmPassword ? (
                              <EyeOff className="h-4 w-4 text-muted-foreground" />
                            ) : (
                              <Eye className="h-4 w-4 text-muted-foreground" />
                            )}
                            <span className="sr-only">
                              {showConfirmPassword ? '隐藏确认密码' : '显示确认密码'}
                            </span>
                          </Button>
                        </div>
                      </FormControl>
                      <FormDescription>请再次输入密码确认</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </div>
          )}

          {/* 权限与联系方式区域 */}
          <div className="space-y-4">
            <h3 className="text-lg font-medium border-b pb-2">权限与联系方式</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {/* 角色 */}
              <FormField
                control={form.control}
                name="authorityIds"
                render={({ field }) => {
                  return (
                    <FormItem>
                      <FormLabel>角色</FormLabel>
                      <FormControl>
                        <div>
                          <Cascader
                            key={`authorities-${user?.ID || 'new'}-${isEdit}`}
                            options={authorities}
                            value={field.value || []}
                            onChange={field.onChange}
                            placeholder="请选择角色..."
                            disabled={isLoading}
                            multiple={true}
                          />
                        </div>
                      </FormControl>
                      <FormDescription>用户的系统角色，可以选择多个角色</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )
                }}
              />

              {/* 状态 */}
              <FormField
                control={form.control}
                name="enable"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>账号状态</FormLabel>
                    <div className="flex flex-row items-center space-x-3 space-y-0 rounded-md border p-4">
                      <FormControl>
                        <Checkbox
                          checked={field.value === 1}
                          onCheckedChange={(checked) => {
                            field.onChange(checked ? 1 : 2)
                          }}
                          disabled={isLoading}
                        />
                      </FormControl>
                      <div className="space-y-1 leading-none">
                        <FormLabel>启用账号</FormLabel>
                        <FormDescription>账号是否可以登录系统</FormDescription>
                      </div>
                    </div>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 手机号 */}
              <FormField
                control={form.control}
                name="phone"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>手机号</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="请输入手机号"
                        {...field}
                        value={field.value || ''}
                        disabled={isLoading}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 邮箱 */}
              <FormField
                control={form.control}
                name="email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>邮箱</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="请输入邮箱"
                        {...field}
                        value={field.value || ''}
                        disabled={isLoading}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>

          {/* 表单操作按钮 */}
          <div className="flex justify-end space-x-2 pt-6 border-t">
            {onCancel && (
              <Button type="button" variant="outline" onClick={onCancel} disabled={isLoading}>
                取消
              </Button>
            )}
            <Button type="submit" disabled={isLoading}>
              {isLoading ? '提交中...' : isEdit ? '更新' : '创建'}
            </Button>
          </div>
        </form>
      </Form>
    </div>
  )
}
