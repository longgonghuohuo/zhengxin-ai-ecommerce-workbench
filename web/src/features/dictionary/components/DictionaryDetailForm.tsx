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
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Button } from '@/components/ui/button'
import type { NuwaDictionaryDetail, NuwaDictionaryDetailRequest } from '../types'

// 表单验证模式定义
const dictionaryDetailFormSchema = z.object({
  label: z.string().min(1, '展示值不能为空').max(100, '展示值最多100个字符'),
  value: z.string().min(1, '字典值不能为空').max(100, '字典值最多100个字符'),
  extend: z.string().max(200, '扩展值最多200个字符').optional(),
  status: z.boolean(),
  sort: z.number().min(0, '排序标记不能小于0').max(9999, '排序标记不能大于9999'),
})

// 表单默认值
const defaultValues: Partial<NuwaDictionaryDetailRequest> = {
  label: '',
  value: '',
  extend: '',
  status: true,
  sort: 0,
}

interface DictionaryDetailFormProps {
  detail?: NuwaDictionaryDetail
  sysDictionaryID: number
  isLoading?: boolean
  isEdit?: boolean
  onSubmit: (data: NuwaDictionaryDetailRequest) => void
  onCancel?: () => void
}

export function DictionaryDetailForm({
  detail,
  sysDictionaryID,
  isLoading = false,
  isEdit = false,
  onSubmit,
  onCancel,
}: DictionaryDetailFormProps) {
  // 创建表单实例
  const form = useForm<z.infer<typeof dictionaryDetailFormSchema>>({
    resolver: zodResolver(dictionaryDetailFormSchema),
    defaultValues: detail
      ? {
          label: detail.label,
          value: detail.value,
          extend: detail.extend,
          status: detail.status,
          sort: detail.sort,
        }
      : defaultValues,
  })

  // 处理表单提交
  const handleSubmit = (data: z.infer<typeof dictionaryDetailFormSchema>) => {
    const submitData: NuwaDictionaryDetailRequest = {
      ...data,
      extend: data.extend || '',
      sysDictionaryID,
      ...(isEdit && detail && { ID: detail.ID }),
    }
    onSubmit(submitData)
  }

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        {/* 展示值 */}
        <FormField
          control={form.control}
          name="label"
          render={({ field }) => (
            <FormItem>
              <FormLabel>展示值</FormLabel>
              <FormControl>
                <Input placeholder="请输入展示值" {...field} disabled={isLoading} />
              </FormControl>
              <FormDescription>用户界面上显示的文本</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 字典值 */}
        <FormField
          control={form.control}
          name="value"
          render={({ field }) => (
            <FormItem>
              <FormLabel>字典值</FormLabel>
              <FormControl>
                <Input placeholder="请输入字典值" {...field} disabled={isLoading} />
              </FormControl>
              <FormDescription>程序中使用的实际值</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 扩展值 */}
        <FormField
          control={form.control}
          name="extend"
          render={({ field }) => (
            <FormItem>
              <FormLabel>扩展值</FormLabel>
              <FormControl>
                <Input placeholder="请输入扩展值（可选）" {...field} disabled={isLoading} />
              </FormControl>
              <FormDescription>可选的扩展信息</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 排序标记 */}
        <FormField
          control={form.control}
          name="sort"
          render={({ field }) => (
            <FormItem>
              <FormLabel>排序标记</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  placeholder="请输入排序标记"
                  {...field}
                  onChange={(e) => field.onChange(parseInt(e.target.value) || 0)}
                  disabled={isLoading}
                />
              </FormControl>
              <FormDescription>数字越小排序越靠前</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 启用状态 */}
        <FormField
          control={form.control}
          name="status"
          render={({ field }) => (
            <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
              <div className="space-y-0.5">
                <FormLabel className="text-base">启用状态</FormLabel>
                <FormDescription>启用后字典项可以正常使用</FormDescription>
              </div>
              <FormControl>
                <Switch
                  checked={field.value}
                  onCheckedChange={field.onChange}
                  disabled={isLoading}
                />
              </FormControl>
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
  )
}
