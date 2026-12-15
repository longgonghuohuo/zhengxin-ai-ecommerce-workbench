import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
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
import { Textarea } from '@/components/ui/textarea'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { ScheduledTask, TaskTypeMeta } from '../types'
import { QUEUE_NAMES } from './task-utils'

// cron 字段校验（5 或 6 段，或 @ 描述符如 @every 1h / @daily）
const cronRegex = /^(@(annually|yearly|monthly|weekly|daily|hourly|every\s+.+)|(\S+\s+){4,5}\S+)$/

// payload JSON 校验（允许空）
const jsonOptional = (val: string) => {
  if (!val || val.trim() === '') return true
  try {
    JSON.parse(val)
    return true
  } catch {
    return false
  }
}

const schema = z.object({
  name: z.string().min(1, '请输入任务名称'),
  taskType: z.string().min(1, '请选择 task type'),
  cron: z
    .string()
    .min(1, '请输入 cron 表达式')
    .refine((v) => cronRegex.test(v.trim()), 'cron 表达式格式不正确（如 0 * * * * 或 @every 5m）'),
  queue: z.string().min(1, '请选择目标队列'),
  payload: z.string().refine(jsonOptional, 'payload 必须是合法 JSON'),
  enabled: z.boolean(),
  remark: z.string().optional(),
})

type FormValues = z.infer<typeof schema>

interface ScheduledTaskFormSheetProps {
  open: boolean
  onOpenChange: (o: boolean) => void
  initialData?: ScheduledTask
  taskTypes: TaskTypeMeta[]
  submitting?: boolean
  onSubmit: (values: FormValues) => Promise<void> | void
}

const emptyValues: FormValues = {
  name: '',
  taskType: '',
  cron: '',
  queue: 'default',
  payload: '',
  enabled: true,
  remark: '',
}

export const ScheduledTaskFormSheet = ({
  open,
  onOpenChange,
  initialData,
  taskTypes,
  submitting,
  onSubmit,
}: ScheduledTaskFormSheetProps) => {
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: emptyValues,
  })

  useEffect(() => {
    if (!open) return
    if (initialData) {
      form.reset({
        name: initialData.name,
        taskType: initialData.taskType,
        cron: initialData.cron,
        queue: initialData.queue || 'default',
        payload: initialData.payload || '',
        enabled: initialData.enabled,
        remark: initialData.remark || '',
      })
    } else {
      form.reset(emptyValues)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initialData, open])

  // 仅展示可定时的 task type
  const schedulableTypes = taskTypes.filter((t) => t.schedulable)

  const handleSubmit = async (values: FormValues) => {
    await onSubmit(values)
    onOpenChange(false)
  }

  // 选择 task type 时自动带出默认队列
  const handleTypeChange = (value: string) => {
    form.setValue('taskType', value, { shouldValidate: true })
    const meta = taskTypes.find((t) => t.type === value)
    if (meta?.defaultQueue) {
      form.setValue('queue', meta.defaultQueue, { shouldValidate: true })
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[560px] sm:max-w-[560px]">
        <SheetHeader>
          <SheetTitle>{initialData ? '编辑定时任务' : '新建定时任务'}</SheetTitle>
          <SheetDescription>配置 cron 表达式与 payload，启用后将由调度器定时入队</SheetDescription>
        </SheetHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="flex flex-col">
            <div className="space-y-5 px-4 py-6">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>任务名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入任务名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="taskType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Task Type</FormLabel>
                    <Select value={field.value} onValueChange={handleTypeChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="选择要定时执行的 task type" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {schedulableTypes.length === 0 ? (
                          <div className="px-2 py-1.5 text-sm text-muted-foreground">
                            无可定时的 task type
                          </div>
                        ) : (
                          schedulableTypes.map((t) => (
                            <SelectItem key={t.type} value={t.type}>
                              <span className="flex flex-col items-start">
                                <span>{t.name}</span>
                                <span className="font-mono text-xs text-muted-foreground">
                                  {t.type} · {t.plugin}
                                </span>
                              </span>
                            </SelectItem>
                          ))
                        )}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="cron"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Cron 表达式</FormLabel>
                    <FormControl>
                      <Input placeholder="如 0 0 * * * 或 @every 5m" {...field} />
                    </FormControl>
                    <FormDescription>
                      支持标准 5/6 段 cron，或 @every / @daily 等描述符
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="queue"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>目标队列</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="选择队列" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {QUEUE_NAMES.map((q) => (
                          <SelectItem key={q} value={q}>
                            {q}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="payload"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Payload (JSON)</FormLabel>
                    <FormControl>
                      <Textarea
                        placeholder='如 {"key":"value"}，可留空'
                        className="min-h-28 font-mono text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>留空表示无 payload，需为合法 JSON</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="remark"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>备注</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="enabled"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between rounded-md border p-3">
                    <div>
                      <FormLabel>启用</FormLabel>
                      <FormDescription>关闭后调度器不会注册该任务</FormDescription>
                    </div>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />
            </div>

            <SheetFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button type="submit" disabled={submitting || form.formState.isSubmitting}>
                保存
              </Button>
            </SheetFooter>
          </form>
        </Form>
      </SheetContent>
    </Sheet>
  )
}
