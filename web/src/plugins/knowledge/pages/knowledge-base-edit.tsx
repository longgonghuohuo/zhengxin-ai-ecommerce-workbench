import { useState, useEffect } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Button } from '@/components/ui/button'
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
import { getKnowledgeBase, updateKnowledgeBase, createKnowledgeBase } from '../api'
import { useHeaderExtension, usePluginHeaderExtensions } from '@/hooks/useHeaderExtensions'

const formSchema = z.object({
  name: z.string().min(1, '知识库名称不能为空'),
  description: z.string().optional(),
  tags: z.array(z.string()),
  status: z.coerce.number().default(1),
  contentType: z.enum(['document', 'qa']).default('document'),
  visibilityScope: z.enum(['private', 'organization']).default('organization'),
})

type FormValues = z.infer<typeof formSchema>

/**
 * 知识库创建 / 编辑（Claude 风）：
 * 居中窄列单表单，衬线标题，无预览侧栏、无装饰卡片；结果反馈走 toast。
 */
export function KnowledgeBaseEdit() {
  const [searchParams] = useSearchParams()
  const kbId = searchParams.get('kbId')
  const id = kbId
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const location = useLocation()
  const isQaMode = location.pathname.startsWith('/knowledge/qa/')
  const listPath = isQaMode ? '/knowledge/qa/list' : '/knowledge/kb/list'
  const isCreateMode = !id || location.pathname.endsWith('/create')
  const nounLabel = isQaMode ? 'QA 知识库' : '文档知识库'
  const [isLoading, setIsLoading] = useState(!isCreateMode)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      description: '',
      tags: [],
      status: 1,
      contentType: isQaMode ? 'qa' : 'document',
      visibilityScope: 'organization',
    },
  })

  useEffect(() => {
    const fetchKnowledgeBase = async () => {
      if (isCreateMode) {
        setIsLoading(false)
        return
      }

      try {
        setIsLoading(true)

        const response = await getKnowledgeBase(parseInt(id!, 10))
        if (!response) {
          toast.error('无法获取知识库信息')
          return
        }

        form.reset({
          name: response.name,
          description: response.description || '',
          tags: response.tags
            ? response.tags
                .split(',')
                .map((tag: string) => tag.trim())
                .filter(Boolean)
            : [],
          status: response.status ?? 1,
          contentType: response.contentType ?? (isQaMode ? 'qa' : 'document'),
          visibilityScope: response.visibilityScope ?? 'organization',
        })
      } catch (err) {
        console.error('Failed to fetch knowledge base:', err)
        toast.error('无法加载知识库信息，请稍后重试')
      } finally {
        setIsLoading(false)
      }
    }

    fetchKnowledgeBase()
  }, [form, id, isCreateMode, isQaMode])

  usePluginHeaderExtensions('knowledge')
  useHeaderExtension({
    id: 'kb-edit-back',
    pluginId: 'knowledge',
    position: 'left',
    priority: 1,
    component: (
      <Button variant="ghost" size="sm" onClick={() => navigate(listPath)}>
        返回
      </Button>
    ),
  })

  const onSubmit = async (data: FormValues) => {
    try {
      setIsSubmitting(true)

      if (isCreateMode) {
        await createKnowledgeBase({
          name: data.name,
          description: data.description || '',
          tags: data.tags.join(','),
          status: data.status,
          contentType: data.contentType,
          visibilityScope: data.visibilityScope,
        })
      } else {
        await updateKnowledgeBase({
          id: parseInt(id!, 10),
          name: data.name,
          description: data.description || '',
          tags: data.tags.join(','),
          status: data.status,
          contentType: data.contentType,
          visibilityScope: data.visibilityScope,
        })
      }

      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['knowledgeBase', id] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['qa-knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-tag-options'] }),
        queryClient.refetchQueries({ queryKey: ['knowledge-base-list'], type: 'all' }),
        queryClient.refetchQueries({ queryKey: ['qa-knowledge-base-list'], type: 'all' }),
        queryClient.refetchQueries({ queryKey: ['knowledge-base-tag-options'], type: 'all' }),
      ])

      toast.success(isCreateMode ? '知识库创建成功' : '知识库更新成功')
      if (isCreateMode) {
        navigate(listPath)
      } else {
        navigate(-1)
      }
    } catch (err) {
      console.error(
        isCreateMode ? 'Failed to create knowledge base:' : 'Failed to update knowledge base:',
        err
      )
      toast.error(isCreateMode ? '创建知识库失败，请稍后重试' : '更新知识库失败，请稍后重试')
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="w-full">
      <header className="pb-10 pt-8">
        <h1 className="font-serif text-3xl font-semibold tracking-tight text-foreground">
          {isCreateMode ? `创建${nounLabel}` : `编辑${nounLabel}`}
        </h1>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          {isQaMode
            ? '沉淀标准问、相似问与答案，创建后可录入问答或批量导入 CSV。'
            : '沉淀长文档与产品资料，创建后可上传文件并自动解析为知识块。'}
        </p>
      </header>

      {isLoading && !isCreateMode ? (
        <div className="space-y-8">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      ) : (
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-8">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input
                      placeholder={isQaMode ? '例如：售后退款 FAQ' : '例如：产品资料中心'}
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
                      placeholder={
                        isQaMode
                          ? '这个 QA 知识库覆盖哪些问答主题、由谁维护'
                          : '这个知识库沉淀什么资料、适用哪些场景'
                      }
                      className="min-h-28 border-border/60 bg-card shadow-none"
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>帮助协作者理解这里该放什么内容，可留空。</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="contentType"
              render={({ field }) => (
                <input type="hidden" {...field} value={field.value} readOnly />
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
                  <FormDescription>用于在列表页筛选，建议 3 个以内。</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="flex items-center justify-end gap-3 border-t border-border/60 pt-6">
              <Button
                type="button"
                variant="ghost"
                onClick={(event) => {
                  event.stopPropagation()
                  navigate(-1)
                }}
              >
                取消
              </Button>
              <Button type="submit" disabled={isSubmitting}>
                {isSubmitting ? '处理中…' : isCreateMode ? '创建' : '保存'}
              </Button>
            </div>
          </form>
        </Form>
      )}
    </div>
  )
}
