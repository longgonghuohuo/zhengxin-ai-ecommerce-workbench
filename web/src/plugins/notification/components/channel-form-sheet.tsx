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
import { FeishuIcon, WecomIcon, DingtalkIcon, EmailIcon } from './channel-icons'
import type { NotificationChannel } from '../types'

// 按类型分支校验：webhook 类校验 url 非空且合法；email 类校验 recipients 非空
const schema = z
  .object({
    name: z.string().min(1, '请输入渠道名称'),
    type: z.enum(['feishu', 'wecom', 'dingtalk', 'email']),
    webhookUrl: z.string().optional().default(''),
    recipients: z.string().optional().default(''),
    secret: z.string().optional().default(''),
    enabled: z.boolean(),
    remark: z.string().optional().default(''),
  })
  .superRefine((val, ctx) => {
    if (val.type === 'email') {
      if (!val.recipients?.trim()) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['recipients'],
          message: '请输入至少一个收件人邮箱',
        })
      }
    } else {
      // feishu / wecom：webhook 必填且合法
      const url = val.webhookUrl?.trim() ?? ''
      if (!url) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['webhookUrl'],
          message: '请输入 Webhook URL',
        })
      } else if (!/^https?:\/\/.+/i.test(url)) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['webhookUrl'],
          message: '请输入合法的 URL',
        })
      }
    }
  })

type FormValues = z.input<typeof schema>

interface ChannelFormSheetProps {
  open: boolean
  onOpenChange: (o: boolean) => void
  initialData?: NotificationChannel
  submitting?: boolean
  onSubmit: (values: SubmitValues) => Promise<void> | void
}

// 提交给上层的纯净数据（已按类型清理无关字段）
export interface SubmitValues {
  name: string
  type: 'feishu' | 'wecom' | 'dingtalk' | 'email'
  webhookUrl: string
  recipients: string
  secret: string
  enabled: boolean
  remark: string
}

const emptyValues: FormValues = {
  name: '',
  type: 'feishu',
  webhookUrl: '',
  recipients: '',
  secret: '',
  enabled: true,
  remark: '',
}

export const ChannelFormSheet = ({
  open,
  onOpenChange,
  initialData,
  submitting,
  onSubmit,
}: ChannelFormSheetProps) => {
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: emptyValues,
  })

  useEffect(() => {
    if (!open) return
    if (initialData) {
      form.reset({
        name: initialData.name,
        type: initialData.type,
        webhookUrl: initialData.webhookUrl || '',
        recipients: initialData.recipients || '',
        secret: initialData.secret || '',
        enabled: initialData.enabled,
        remark: initialData.remark || '',
      })
    } else {
      form.reset(emptyValues)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initialData, open])

  const type = form.watch('type')
  const isEmail = type === 'email'
  const isWebhook = type === 'feishu' || type === 'wecom' || type === 'dingtalk'
  // 飞书 / 钉钉 支持加签密钥
  const showSecret = type === 'feishu' || type === 'dingtalk'

  const handleSubmit = async (values: FormValues) => {
    const t = values.type
    // 按类型清理不相关字段
    await onSubmit({
      name: values.name,
      type: t,
      webhookUrl: t === 'email' ? '' : (values.webhookUrl ?? '').trim(),
      recipients: t === 'email' ? (values.recipients ?? '').trim() : '',
      secret: t === 'feishu' || t === 'dingtalk' ? (values.secret ?? '') : '',
      enabled: values.enabled,
      remark: values.remark ?? '',
    })
    onOpenChange(false)
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[520px] sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle>{initialData ? '编辑渠道' : '新建渠道'}</SheetTitle>
          <SheetDescription>
            配置飞书 / 企微 / 钉钉群机器人 Webhook 或邮箱收件人，启用后即可接收平台通知
          </SheetDescription>
        </SheetHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="flex flex-col">
            <div className="space-y-5 px-4 py-6">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>渠道名称</FormLabel>
                    <FormControl>
                      <Input placeholder="如 运营告警群" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="type"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>渠道类型</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="选择渠道类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="feishu">
                          <span className="flex items-center gap-2">
                            <FeishuIcon className="h-4 w-4" />
                            飞书群机器人
                          </span>
                        </SelectItem>
                        <SelectItem value="wecom">
                          <span className="flex items-center gap-2">
                            <WecomIcon className="h-4 w-4" />
                            企微群机器人
                          </span>
                        </SelectItem>
                        <SelectItem value="dingtalk">
                          <span className="flex items-center gap-2">
                            <DingtalkIcon className="h-4 w-4" />
                            钉钉群机器人
                          </span>
                        </SelectItem>
                        <SelectItem value="email">
                          <span className="flex items-center gap-2">
                            <EmailIcon className="h-4 w-4" />
                            邮箱
                          </span>
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {isWebhook && (
                <FormField
                  control={form.control}
                  name="webhookUrl"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Webhook URL</FormLabel>
                      <FormControl>
                        <Input placeholder="群机器人的 Webhook 地址" {...field} />
                      </FormControl>
                      <FormDescription>在群机器人设置中获取的 Webhook 地址</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {showSecret && (
                <FormField
                  control={form.control}
                  name="secret"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>签名密钥</FormLabel>
                      <FormControl>
                        <Input
                          placeholder={`${type === 'dingtalk' ? '钉钉' : '飞书'}加签密钥，不加签留空`}
                          {...field}
                        />
                      </FormControl>
                      <FormDescription>
                        {type === 'dingtalk' ? '钉钉' : '飞书'}加签密钥，机器人未开启加签则留空
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {isEmail && (
                <FormField
                  control={form.control}
                  name="recipients"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>收件人</FormLabel>
                      <FormControl>
                        <Textarea
                          rows={2}
                          placeholder="a@x.com, b@y.com"
                          {...field}
                        />
                      </FormControl>
                      <FormDescription>多个收件人用英文逗号分隔</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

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
                      <FormDescription>关闭后该渠道不会接收通知</FormDescription>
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
