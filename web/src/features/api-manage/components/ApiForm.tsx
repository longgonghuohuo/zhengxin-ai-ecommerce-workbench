import React, { useEffect } from 'react'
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
import { Combobox } from '@/components/ui/combobox'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { InfoIcon } from 'lucide-react'
import type { NuwaApi, NuwaApiRequest, MethodOption, ApiGroupOption } from '../types/api'

// 表单验证模式定义
const apiFormSchema = z.object({
  path: z.string().min(1, 'API路径不能为空').regex(/^\//, 'API路径必须以 / 开头'),
  description: z.string().min(1, 'API描述不能为空').max(200, 'API描述最多200个字符'),
  apiGroup: z.string().min(1, 'API分组不能为空'),
  method: z.string().min(1, '请求方法不能为空'),
})

// 表单默认值
const defaultValues: Partial<NuwaApiRequest> = {
  path: '',
  description: '',
  apiGroup: '',
  method: '',
}

interface ApiFormProps {
  api?: NuwaApi
  methodOptions: MethodOption[]
  groupOptions: ApiGroupOption[]
  isLoading?: boolean
  isEdit?: boolean
  onSubmit: (data: NuwaApiRequest) => void
  onCancel?: () => void
}

export function ApiForm({
  api,
  methodOptions,
  groupOptions,
  isLoading = false,
  isEdit = false,
  onSubmit,
  onCancel,
}: ApiFormProps) {
  // 创建表单实例
  const form = useForm<z.infer<typeof apiFormSchema>>({
    resolver: zodResolver(apiFormSchema),
    defaultValues: defaultValues,
  })

  // 当传入的API数据变化时，更新表单数据
  useEffect(() => {
    if (api) {
      // 先重置表单到默认值
      form.reset(defaultValues)

      // 然后逐个设置字段值
      setTimeout(() => {
        form.setValue('path', api.path || '')
        form.setValue('description', api.description || '')
        form.setValue('apiGroup', api.apiGroup || '')
        form.setValue('method', api.method || '')
      }, 0)
    } else {
      form.reset(defaultValues)
    }
  }, [api, form])

  // 处理表单提交
  const handleSubmit = (data: z.infer<typeof apiFormSchema>) => {
    const submitData: NuwaApiRequest = {
      ...data,
      ...(isEdit && api && { ID: api.ID }),
    }
    onSubmit(submitData)
  }

  return (
    <Card>
      <CardContent className="pt-6">
        <Alert className="mb-6">
          <InfoIcon className="h-4 w-4" />
          <AlertDescription>新增API后，需要在角色管理中配置权限才可使用</AlertDescription>
        </Alert>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
            {/* API路径 */}
            <FormField
              control={form.control}
              name="path"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>API路径</FormLabel>
                  <FormControl>
                    <Input
                      placeholder="请输入API路径，如：/user/list"
                      {...field}
                      disabled={isLoading}
                    />
                  </FormControl>
                  <FormDescription>API的访问路径，必须以 / 开头</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 请求方法 */}
            <FormField
              control={form.control}
              name="method"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>请求方法</FormLabel>
                  <Select
                    key={`method-${api?.ID || 'new'}`}
                    onValueChange={field.onChange}
                    value={field.value}
                    disabled={isLoading}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择请求方法" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {methodOptions.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                          <div className="flex items-center gap-2">
                            <span className="font-mono">{option.value}</span>
                            <span className="text-muted-foreground">({option.label})</span>
                          </div>
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormDescription>HTTP请求方法</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* API分组 */}
            <FormField
              control={form.control}
              name="apiGroup"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>API分组</FormLabel>
                  <FormControl>
                    <Combobox
                      key={`apiGroup-${api?.ID || 'new'}`}
                      options={groupOptions}
                      value={field.value}
                      onValueChange={field.onChange}
                      placeholder="请选择或输入API分组"
                      disabled={isLoading}
                      className="w-full"
                    />
                  </FormControl>
                  <FormDescription>
                    API的功能分组，用于权限管理和组织。可以选择现有分组或输入新分组名称
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* API描述 */}
            <FormField
              control={form.control}
              name="description"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>API描述</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入API功能描述" {...field} disabled={isLoading} />
                  </FormControl>
                  <FormDescription>简要描述API的功能和用途</FormDescription>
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
