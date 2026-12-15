import { useEffect } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import * as z from 'zod'
import { updateKnowledgeBase } from '../api'
import type { KnowledgeBaseResponse } from '../types'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { TagInput } from '@/components/ui/tag-input'
import { Textarea } from '@/components/ui/textarea'

const formSchema = z.object({
  name: z.string().min(1, '知识库名称不能为空'),
  description: z.string().optional(),
  tags: z.array(z.string()),
  status: z.coerce.number().default(1),
  visibilityScope: z.enum(['private', 'organization']).default('organization'),
})

type FormValues = z.infer<typeof formSchema>

interface KnowledgeBaseSettingsProps {
  id: string
  knowledgeBase: KnowledgeBaseResponse | null
  isLoading: boolean
}

/**
 * 知识库设置（Claude 风）：窄列安静表单，结果反馈走 toast，不做大标题卡片。
 */
export function KnowledgeBaseSettings({
  id,
  knowledgeBase,
  isLoading,
}: KnowledgeBaseSettingsProps) {
  const queryClient = useQueryClient()

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      description: '',
      tags: [],
      status: 1,
      visibilityScope: 'organization',
    },
  })

  useEffect(() => {
    if (!knowledgeBase) return

    form.reset({
      name: knowledgeBase.name || '',
      description: knowledgeBase.description || '',
      tags: knowledgeBase.tags
        ? knowledgeBase.tags
            .split(',')
            .map((tag: string) => tag.trim())
            .filter(Boolean)
        : [],
      status: knowledgeBase.status ?? 1,
      visibilityScope: knowledgeBase.visibilityScope ?? 'organization',
    })
  }, [knowledgeBase, form])

  const updateMutation = useMutation({
    mutationFn: updateKnowledgeBase,
    onSuccess: () => {
      void Promise.all([
        queryClient.invalidateQueries({ queryKey: ['knowledgeBase', id] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['qa-knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-tag-options'] }),
      ])
      toast.success('知识库更新成功')
    },
    onError: (error) => {
      console.error('Failed to update knowledge base:', error)
      toast.error('更新知识库失败，请稍后重试')
    },
  })

  const onSubmit = (data: FormValues) => {
    if (!id) return

    updateMutation.mutate({
      id: Number.parseInt(id, 10),
      name: data.name,
      description: data.description || '',
      tags: data.tags.join(','),
      status: data.status,
      visibilityScope: data.visibilityScope,
    })
  }

  return (
    <div className="w-full space-y-12">
      {isLoading ? (
        <div className="space-y-6">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      ) : (
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input
                      placeholder="输入知识库名称"
                      className="border-border/60 bg-card shadow-none"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="description"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>描述</FormLabel>
                  <FormControl>
                    <Textarea
                      placeholder="描述该知识库的用途、内容等信息"
                      className="min-h-28 resize-y border-border/60 bg-card shadow-none"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid gap-6 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="visibilityScope"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>可见范围</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="border-border/60 bg-card shadow-none">
                          <SelectValue placeholder="选择可见范围" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="organization">组织内可见</SelectItem>
                        <SelectItem value="private">仅创建者可见</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>状态</FormLabel>
                    <Select
                      value={String(field.value)}
                      onValueChange={(value) => field.onChange(Number(value))}
                    >
                      <FormControl>
                        <SelectTrigger className="border-border/60 bg-card shadow-none">
                          <SelectValue placeholder="选择状态" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="1">启用</SelectItem>
                        <SelectItem value="0">禁用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="tags"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>标签</FormLabel>
                  <FormControl>
                    <TagInput
                      placeholder="输入标签后按回车添加"
                      value={field.value}
                      onChange={field.onChange}
                      className="border-border/60 bg-card shadow-none"
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="flex justify-end border-t border-border/60 pt-6">
              <Button type="submit" disabled={updateMutation.isPending}>
                {updateMutation.isPending ? '处理中…' : '保存更改'}
              </Button>
            </div>
          </form>
        </Form>
      )}
    </div>
  )
}
