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
import { Textarea } from '@/components/ui/textarea'
import type { NuwaDictionary, NuwaDictionaryRequest } from '../types'

// 表单验证模式定义
const dictionaryFormSchema = z.object({
  name: z.string().min(1, '字典名（中）不能为空').max(100, '字典名（中）最多100个字符'),
  type: z.string().min(1, '字典名（英）不能为空').max(100, '字典名（英）最多100个字符'),
  status: z.boolean(),
  desc: z.string().min(1, '描述不能为空').max(500, '描述最多500个字符'),
})

// 表单默认值
const defaultValues: Partial<NuwaDictionaryRequest> = {
  name: '',
  type: '',
  status: true,
  desc: '',
}

interface DictionaryFormProps {
  dictionary?: NuwaDictionary
  isLoading?: boolean
  isEdit?: boolean
  onSubmit: (data: NuwaDictionaryRequest) => void
  onCancel?: () => void
}

export function DictionaryForm({
  dictionary,
  isLoading = false,
  isEdit = false,
  onSubmit,
  onCancel,
}: DictionaryFormProps) {
  // 创建表单实例
  const form = useForm<z.infer<typeof dictionaryFormSchema>>({
    resolver: zodResolver(dictionaryFormSchema),
    defaultValues: dictionary
      ? {
          name: dictionary.name,
          type: dictionary.type,
          status: dictionary.status,
          desc: dictionary.desc,
        }
      : defaultValues,
  })

  // 处理表单提交
  const handleSubmit = (data: z.infer<typeof dictionaryFormSchema>) => {
    const submitData: NuwaDictionaryRequest = {
      ...data,
      ...(isEdit && dictionary && { ID: dictionary.ID }),
    }
    onSubmit(submitData)
  }

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        {/* 字典名（中） */}
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>字典名（中）</FormLabel>
              <FormControl>
                <Input placeholder="请输入字典名（中）" {...field} disabled={isLoading} />
              </FormControl>
              <FormDescription>字典的中文名称，用于显示</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 字典名（英） */}
        <FormField
          control={form.control}
          name="type"
          render={({ field }) => (
            <FormItem>
              <FormLabel>字典名（英）</FormLabel>
              <FormControl>
                <Input placeholder="请输入字典名（英）" {...field} disabled={isLoading} />
              </FormControl>
              <FormDescription>字典的英文标识，用于程序调用</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* 状态 */}
        <FormField
          control={form.control}
          name="status"
          render={({ field }) => (
            <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
              <div className="space-y-0.5">
                <FormLabel className="text-base">状态</FormLabel>
                <FormDescription>启用后字典可以正常使用</FormDescription>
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

        {/* 描述 */}
        <FormField
          control={form.control}
          name="desc"
          render={({ field }) => (
            <FormItem>
              <FormLabel>描述</FormLabel>
              <FormControl>
                <Textarea placeholder="请输入描述" {...field} disabled={isLoading} rows={3} />
              </FormControl>
              <FormDescription>字典的详细描述信息</FormDescription>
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
  )
}
