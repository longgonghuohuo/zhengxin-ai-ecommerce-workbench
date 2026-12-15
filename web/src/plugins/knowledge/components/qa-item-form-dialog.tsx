import { useEffect, useRef } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { zodResolver } from '@hookform/resolvers/zod'
import { useFieldArray, useForm } from 'react-hook-form'
import * as z from 'zod'
import { Loader2, Plus, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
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
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { createQaItem, getQaItem, updateQaItem } from '../api'
import { AttachmentUploadToolbar } from './attachment-upload-toolbar'

const formSchema = z.object({
  standardQuestion: z.string().min(1, '标准问不能为空'),
  similarQuestions: z.array(z.object({ value: z.string().optional() })),
  answer: z.string().min(1, '答案不能为空'),
})

type FormValues = z.infer<typeof formSchema>

interface QaItemFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  knowledgeBaseID: number
  qaItemId?: number
  onSuccess: () => void
}

const emptyValues: FormValues = {
  standardQuestion: '',
  similarQuestions: [{ value: '' }],
  answer: '',
}

export function QaItemFormDialog({
  open,
  onOpenChange,
  knowledgeBaseID,
  qaItemId,
  onSuccess,
}: QaItemFormDialogProps) {
  const isEditMode = Boolean(qaItemId)
  const answerTextareaRef = useRef<HTMLTextAreaElement | null>(null)
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: emptyValues,
  })

  const { fields, append, remove, replace } = useFieldArray({
    control: form.control,
    name: 'similarQuestions',
  })

  const { data: qaItem, isLoading } = useQuery({
    queryKey: ['qa-item', qaItemId],
    queryFn: () => getQaItem(qaItemId as number),
    enabled: open && isEditMode && !!qaItemId,
  })

  useEffect(() => {
    if (!open) {
      form.reset(emptyValues)
      return
    }

    if (!isEditMode) {
      form.reset(emptyValues)
      return
    }

    if (qaItem) {
      const similarQuestions =
        qaItem.questions
          ?.filter((question) => !question.isPrimary)
          .map((question) => ({
            value: question.question,
          })) || []

      form.reset({
        standardQuestion: qaItem.standardQuestion,
        similarQuestions: similarQuestions.length > 0 ? similarQuestions : [{ value: '' }],
        answer: qaItem.answer,
      })
    }
  }, [form, isEditMode, open, qaItem])

  const createMutation = useMutation({
    mutationFn: createQaItem,
    onSuccess: () => {
      toast.success('QA问答创建成功')
      onSuccess()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : 'QA问答创建失败')
    },
  })

  const updateMutation = useMutation({
    mutationFn: updateQaItem,
    onSuccess: () => {
      toast.success('QA问答更新成功')
      onSuccess()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : 'QA问答更新失败')
    },
  })

  const isSubmitting = createMutation.isPending || updateMutation.isPending

  const insertAnswerAtCursor = (textToInsert: string) => {
    const textarea = answerTextareaRef.current
    const currentValue = form.getValues('answer') || ''

    if (!textarea) {
      form.setValue('answer', `${currentValue}${currentValue ? '\n' : ''}${textToInsert}`, {
        shouldDirty: true,
        shouldValidate: true,
      })
      return
    }

    const start = textarea.selectionStart ?? currentValue.length
    const end = textarea.selectionEnd ?? currentValue.length
    const nextValue = `${currentValue.slice(0, start)}${textToInsert}${currentValue.slice(end)}`

    form.setValue('answer', nextValue, {
      shouldDirty: true,
      shouldValidate: true,
    })

    requestAnimationFrame(() => {
      const nextCursor = start + textToInsert.length
      textarea.focus()
      textarea.setSelectionRange(nextCursor, nextCursor)
    })
  }

  const handleSubmit = (values: FormValues) => {
    const similarQuestions = values.similarQuestions
      .map((item) => item.value?.trim() || '')
      .filter(Boolean)

    if (isEditMode && qaItemId) {
      updateMutation.mutate({
        id: qaItemId,
        standardQuestion: values.standardQuestion.trim(),
        similarQuestions,
        answer: values.answer.trim(),
      })
      return
    }

    createMutation.mutate({
      knowledgeBaseID,
      standardQuestion: values.standardQuestion.trim(),
      similarQuestions,
      answer: values.answer.trim(),
    })
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (!isSubmitting) {
      onOpenChange(nextOpen)
    }
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetContent className="w-full gap-0 p-0 sm:max-w-2xl">
        <SheetHeader className="border-b px-5 pt-6 pb-4 sm:px-6">
          <SheetTitle>{isEditMode ? '编辑 QA 问答' : '新增 QA 问答'}</SheetTitle>
          <SheetDescription>
            维护标准问、相似问和答案，检索时只会索引问题文本。答案支持插入图片、视频和文件标签。
          </SheetDescription>
        </SheetHeader>

        {isEditMode && isLoading ? (
          <div className="flex-1 space-y-4 px-5 py-6 sm:px-6">
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-32 w-full" />
          </div>
        ) : (
          <Form {...form}>
            <form onSubmit={form.handleSubmit(handleSubmit)} className="flex h-full flex-col">
              <div className="flex-1 space-y-5 overflow-y-auto px-5 py-6 sm:px-6">
                <FormField
                  control={form.control}
                  name="standardQuestion"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>标准问</FormLabel>
                      <FormControl>
                        <Input placeholder="例如：如何退款？" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <div className="space-y-3">
                  <div className="flex items-center justify-between gap-3">
                    <FormLabel>相似问</FormLabel>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => append({ value: '' })}
                    >
                      <Plus className="mr-2 h-4 w-4" />
                      新增相似问
                    </Button>
                  </div>

                  <div className="space-y-3">
                    {fields.map((field, index) => (
                      <FormField
                        key={field.id}
                        control={form.control}
                        name={`similarQuestions.${index}.value`}
                        render={({ field: itemField }) => (
                          <FormItem>
                            <div className="flex items-center gap-2">
                              <FormControl>
                                <Input placeholder={`相似问 ${index + 1}`} {...itemField} />
                              </FormControl>
                              <Button
                                type="button"
                                variant="ghost"
                                size="icon"
                                onClick={() => {
                                  if (fields.length === 1) {
                                    replace([{ value: '' }])
                                    return
                                  }
                                  remove(index)
                                }}
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </div>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    ))}
                  </div>
                </div>

                <FormField
                  control={form.control}
                  name="answer"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>答案</FormLabel>
                      <AttachmentUploadToolbar
                        className="rounded-md border bg-muted/30"
                        disabled={isSubmitting}
                        onInsert={insertAnswerAtCursor}
                      />
                      <FormControl>
                        <Textarea
                          placeholder="请输入标准答案，或使用上方按钮插入 <图片>/<视频>/<文件> 标签"
                          className="min-h-40 max-h-80 overflow-y-auto"
                          {...field}
                          ref={(node) => {
                            field.ref(node)
                            answerTextareaRef.current = node
                          }}
                        />
                      </FormControl>
                      <p className="text-xs text-muted-foreground">
                        当前支持格式：`&lt;图片&gt;链接&lt;/图片&gt;`、`&lt;视频&gt;链接&lt;/视频&gt;`、`&lt;文件&gt;链接&lt;/文件&gt;`
                      </p>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <SheetFooter className="border-t bg-background px-5 py-4 sm:px-6">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => onOpenChange(false)}
                  disabled={isSubmitting}
                >
                  取消
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      保存中...
                    </>
                  ) : isEditMode ? (
                    '保存修改'
                  ) : (
                    '创建问答'
                  )}
                </Button>
              </SheetFooter>
            </form>
          </Form>
        )}
      </SheetContent>
    </Sheet>
  )
}
