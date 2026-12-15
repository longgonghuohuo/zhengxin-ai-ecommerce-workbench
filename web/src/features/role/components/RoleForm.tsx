import React from 'react'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import type { Role, RoleRequest, CreateRoleRequest, RoleOption } from '../types'

// 表单验证模式定义
const roleFormSchema = z.object({
  authorityId: z.number().min(1, '角色ID必须大于0'),
  authorityName: z.string().min(2, '角色名称至少2个字符').max(50, '角色名称最多50个字符'),
  parentId: z.number().optional(),
})

interface RoleFormProps {
  role?: Role
  roleOptions: RoleOption[]
  isLoading?: boolean
  isEdit?: boolean
  onSubmit: (data: CreateRoleRequest) => void
  onCancel?: () => void
}

export function RoleForm({
  role,
  roleOptions,
  isLoading = false,
  isEdit = false,
  onSubmit,
  onCancel,
}: RoleFormProps) {
  // 创建表单实例
  const form = useForm<z.infer<typeof roleFormSchema>>({
    resolver: zodResolver(roleFormSchema),
    defaultValues: role
      ? {
          authorityId: role.authorityId,
          authorityName: role.authorityName,
          parentId: role.parentId || 0,
        }
      : {
          authorityId: 0,
          authorityName: '',
          parentId: 0, // 默认为根角色
        },
  })

  // 处理表单提交
  const handleSubmit = (data: z.infer<typeof roleFormSchema>) => {
    // 确保数据完整性
    const submitData: CreateRoleRequest = {
      ...data,
      parentId: data.parentId, // 保持原值，包括0
    }
    onSubmit(submitData)
  }

  // 过滤角色选项（编辑时不能选择自己作为父级）
  const filteredRoleOptions = roleOptions.filter(
    (option) => !isEdit || option.authorityId !== role?.authorityId
  )

  return (
    <Card>
      <CardContent className="pt-6">
        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
            {/* 父级角色 */}
            <FormField
              control={form.control}
              name="parentId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>父级角色</FormLabel>
                  <Select
                    onValueChange={(value) => field.onChange(parseInt(value))}
                    value={field.value?.toString()}
                    disabled={isLoading}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择父级角色" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {filteredRoleOptions.map((option) => (
                        <SelectItem
                          key={option.authorityId}
                          value={option.authorityId.toString()}
                          disabled={option.disabled}
                        >
                          {option.authorityName}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormDescription>选择角色的父级，根角色请选择"根角色"</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 角色ID */}
            <FormField
              control={form.control}
              name="authorityId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>角色ID</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="请输入角色ID"
                      {...field}
                      value={field.value || ''}
                      onChange={(e) => field.onChange(parseInt(e.target.value) || undefined)}
                      disabled={isLoading || isEdit} // 编辑模式下角色ID不可修改
                      maxLength={15}
                    />
                  </FormControl>
                  <FormDescription>角色的唯一标识符，创建后不可修改</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 角色名称 */}
            <FormField
              control={form.control}
              name="authorityName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>角色名称</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入角色名称" {...field} disabled={isLoading} />
                  </FormControl>
                  <FormDescription>角色的显示名称</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 表单操作按钮 */}
            <div className="flex justify-end space-x-2">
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
      </CardContent>
    </Card>
  )
}
