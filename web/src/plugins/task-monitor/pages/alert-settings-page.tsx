import { useEffect, useMemo, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { BellOff, Loader2, Save, Search } from 'lucide-react'
import { PageHeader } from '@/components/ui/page-header'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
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
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { cn } from '@/lib/utils'
import {
  useAlertConfig,
  useUpdateAlertConfig,
  useTaskTypes,
} from '../hooks'
import { NotificationChannelPicker } from '@/plugins/notification/components/notification-channel-picker'

const schema = z.object({
  enabled: z.boolean(),
  // 以分钟为单位展示，最小 1 分钟
  dedupWindowMin: z
    .number({ invalid_type_error: '请输入分钟数' })
    .int('请输入整数分钟')
    .min(1, '至少 1 分钟'),
  channelIds: z.array(z.number()), // 选中的渠道ID；空=发所有启用渠道
  excludeTypes: z.array(z.string()), // 排除的 task type
})

type FormValues = z.infer<typeof schema>

// 逗号分隔串 -> 字符串数组（去空白/空项）
const splitCsv = (csv: string): string[] =>
  csv
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)

// 逗号分隔串 -> 数字数组（渠道ID）
const splitCsvNum = (csv: string): number[] =>
  splitCsv(csv)
    .map(Number)
    .filter((n) => Number.isFinite(n) && n > 0)

export const AlertSettingsPage = () => {
  const { data: config, isLoading: configLoading } = useAlertConfig()
  const { data: taskTypes = [], isLoading: typesLoading } = useTaskTypes()
  const updateMutation = useUpdateAlertConfig()

  const [typeKeyword, setTypeKeyword] = useState('')

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      enabled: true,
      dedupWindowMin: 10,
      channelIds: [],
      excludeTypes: [],
    },
  })

  // 加载到配置后回填表单（秒 -> 分钟）
  useEffect(() => {
    if (!config) return
    form.reset({
      enabled: config.enabled,
      dedupWindowMin: Math.max(1, Math.round(config.dedupWindowSec / 60)),
      channelIds: splitCsvNum(config.channelIds),
      excludeTypes: splitCsv(config.excludeTypes),
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [config])

  const enabled = form.watch('enabled')

  const filteredTypes = useMemo(() => {
    const kw = typeKeyword.trim().toLowerCase()
    if (!kw) return taskTypes
    return taskTypes.filter((t) =>
      `${t.type} ${t.name} ${t.plugin}`.toLowerCase().includes(kw)
    )
  }, [taskTypes, typeKeyword])

  const handleSubmit = (values: FormValues) => {
    updateMutation.mutate({
      enabled: values.enabled,
      dedupWindowSec: values.dedupWindowMin * 60, // 分钟 -> 秒 存回
      channelIds: values.channelIds.join(','),
      channelNames: '', // 已改用渠道ID，清空旧名单避免兜底覆盖
      excludeTypes: values.excludeTypes.join(','),
    })
  }

  // 总开关关闭时，下方设置项灰显但仍可编辑前可视提示
  const disabledLook = !enabled

  return (
    <div className="space-y-4">
      <PageHeader
        title="告警设置"
        description="配置任务最终失败 / panic 时的自动告警：总开关、去重防刷屏、定向渠道、按任务类型排除"
      />

      <Form {...form}>
        <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
          {/* 总开关 */}
          <Card>
            <CardContent className="pt-6">
              <FormField
                control={form.control}
                name="enabled"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between rounded-md border p-4">
                    <div className="space-y-0.5">
                      <FormLabel className="text-base">告警总开关</FormLabel>
                      <FormDescription>
                        关闭后，任务失败将不会触发任何告警
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        disabled={configLoading}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />
              {disabledLook && (
                <Alert className="mt-3">
                  <BellOff className="h-4 w-4" />
                  <AlertDescription>
                    已关闭，任务失败不会告警。以下设置在重新开启前不会生效。
                  </AlertDescription>
                </Alert>
              )}
            </CardContent>
          </Card>

          {/* 下方设置区：总开关关闭时整体灰显 */}
          <div
            className={cn(
              'space-y-4 transition-opacity',
              disabledLook && 'pointer-events-none opacity-50'
            )}
            aria-disabled={disabledLook}
          >
            {/* 去重窗口 */}
            <Card>
              <CardHeader>
                <CardTitle>去重窗口</CardTitle>
                <CardDescription>
                  同一类任务多久最多告警一次，防刷屏
                </CardDescription>
              </CardHeader>
              <CardContent>
                <FormField
                  control={form.control}
                  name="dedupWindowMin"
                  render={({ field }) => (
                    <FormItem className="max-w-xs">
                      <FormLabel>告警间隔（分钟）</FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          min={1}
                          step={1}
                          value={Number.isFinite(field.value) ? field.value : ''}
                          onChange={(e) =>
                            field.onChange(
                              e.target.value === '' ? NaN : Number(e.target.value)
                            )
                          }
                          onBlur={field.onBlur}
                          disabled={disabledLook}
                        />
                      </FormControl>
                      <FormDescription>
                        最小 1 分钟。窗口内同类任务的重复失败只告警一次。
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </CardContent>
            </Card>

            {/* 发送渠道 */}
            <Card>
              <CardHeader>
                <CardTitle>发送渠道</CardTitle>
                <CardDescription>
                  勾选要发送的渠道；不选 = 发送所有启用渠道
                </CardDescription>
              </CardHeader>
              <CardContent>
                <FormField
                  control={form.control}
                  name="channelIds"
                  render={({ field }) => (
                    <FormItem>
                      <NotificationChannelPicker
                        value={field.value}
                        onChange={field.onChange}
                        disabled={disabledLook}
                        hideAllHint
                      />
                      <FormDescription className="mt-2">
                        {field.value.length === 0
                          ? '当前未选择 = 发送所有启用渠道'
                          : `已选择 ${field.value.length} 个渠道`}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </CardContent>
            </Card>

            {/* 排除任务类型 */}
            <Card>
              <CardHeader>
                <CardTitle>排除任务类型</CardTitle>
                <CardDescription>
                  勾选的任务类型失败时不告警
                </CardDescription>
              </CardHeader>
              <CardContent>
                <FormField
                  control={form.control}
                  name="excludeTypes"
                  render={({ field }) => (
                    <FormItem>
                      <div className="relative mb-3 max-w-xs">
                        <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                        <Input
                          className="pl-8"
                          placeholder="搜索任务类型 / 名称 / 插件"
                          value={typeKeyword}
                          onChange={(e) => setTypeKeyword(e.target.value)}
                          disabled={disabledLook}
                        />
                      </div>

                      {typesLoading ? (
                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                          <Loader2 className="h-4 w-4 animate-spin" />
                          加载任务类型中…
                        </div>
                      ) : taskTypes.length === 0 ? (
                        <p className="text-sm text-muted-foreground">暂无已注册的任务类型</p>
                      ) : filteredTypes.length === 0 ? (
                        <p className="text-sm text-muted-foreground">没有匹配的任务类型</p>
                      ) : (
                        <div className="grid max-h-72 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                          {filteredTypes.map((t) => {
                            const checked = field.value.includes(t.type)
                            return (
                              <Label
                                key={t.type}
                                className={cn(
                                  'flex cursor-pointer items-start gap-2 rounded-md border p-3 font-normal transition-colors hover:bg-accent',
                                  checked && 'border-primary bg-accent/50'
                                )}
                              >
                                <Checkbox
                                  className="mt-0.5"
                                  checked={checked}
                                  disabled={disabledLook}
                                  onCheckedChange={(v) => {
                                    const next = v === true
                                    field.onChange(
                                      next
                                        ? [...field.value, t.type]
                                        : field.value.filter((x) => x !== t.type)
                                    )
                                  }}
                                />
                                <span className="flex flex-col">
                                  <span className="text-sm">{t.name}</span>
                                  <span className="font-mono text-xs text-muted-foreground">
                                    {t.type} · {t.plugin}
                                  </span>
                                </span>
                              </Label>
                            )
                          })}
                        </div>
                      )}

                      {field.value.length > 0 && (
                        <FormDescription className="mt-2">
                          已排除 {field.value.length} 个任务类型
                        </FormDescription>
                      )}
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </CardContent>
            </Card>
          </div>

          {/* 保存 */}
          <div className="flex justify-end">
            <Button type="submit" disabled={configLoading || updateMutation.isPending}>
              {updateMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Save className="mr-2 h-4 w-4" />
              )}
              保存
            </Button>
          </div>
        </form>
      </Form>
    </div>
  )
}

export default AlertSettingsPage
