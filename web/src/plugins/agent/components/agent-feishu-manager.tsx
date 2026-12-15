/**
 * 机器人对接管理面板（嵌入 智能体编辑页 / 项目编辑页）；当前支持飞书，未来可接企业微信等
 * - 把智能体 / 项目「一键」做成一个飞书自建应用机器人：用户在飞书里跟它对话，消息路由到 agent/项目，回复发回飞书
 * - 我方「一键」= 填 4 个飞书凭证 + 自动生成专属事件回调 URL；飞书后台建应用/配权限是飞书侧步骤
 * - 列表展示每个 bot 的专属回调 URL（复制即用）、启停、连通自测、编辑、删除
 */
import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { format } from 'date-fns'
import { Bot, Copy, Link2, Loader2, Pencil, Plus, Radio, Trash2, Webhook, Zap } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Switch } from '@/components/ui/switch'
import { Skeleton } from '@/components/ui/skeleton'
import { Card, CardContent } from '@/components/ui/card'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  createFeishuBot,
  deleteFeishuBot,
  getFeishuBotList,
  testFeishuBot,
  updateFeishuBot,
} from '../api'
import type { FeishuBotItem, FeishuBotMode, FeishuBotTargetType } from '../types'

// ---------- 工具 ----------

/** 把后端给的 callbackPath 拼成完整公网回调地址（飞书事件订阅请求地址）。
 * 与前端访问后端的入口同源：origin + API 前缀(VITE_BASE_API) + path。 */
function resolveCallbackURL(callbackPath: string): string {
  const base = (((import.meta as unknown as { env: Record<string, string> }).env
    ?.VITE_BASE_API as string) || '/api').replace(/\/$/, '')
  if (/^https?:\/\//i.test(base)) return base + callbackPath
  return window.location.origin + base + callbackPath
}

function formatDateTime(iso?: string | null): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return format(date, 'yyyy-MM-dd HH:mm')
}

/** 复制并按结果 toast（复制走 @/lib/clipboard 的降级实现） */
async function copyWithToast(text: string, label = '已复制到剪贴板') {
  if (await copyText(text)) {
    toast.success(label)
  } else {
    toast.error('复制失败，请手动复制')
  }
}

/** 机器人收发消息 + 发图 + 接收群@ 所需的飞书权限点 */
const FEISHU_REQUIRED_SCOPES = [
  'im:message', // 收发单聊/群消息
  'im:message:send_as_bot', // 以应用身份发消息
  'im:message.group_at_msg:readonly', // 接收群聊中 @机器人消息
  'im:resource', // 上传/获取图片资源（发图片消息用）
]

/** 飞书「权限管理 → 批量导入」可直接粘贴的 JSON */
const FEISHU_SCOPE_IMPORT_JSON = JSON.stringify(
  { scopes: { tenant: FEISHU_REQUIRED_SCOPES, user: [] } },
  null,
  2
)

// ---------- 创建 / 编辑 表单 Sheet ----------

const botFormSchema = z.object({
  name: z.string().max(64, '备注名最多 64 字').optional(),
  mode: z.enum(['callback', 'websocket']),
  appID: z.string().min(1, '请填写 App ID'),
  appSecret: z.string().optional(),
  verificationToken: z.string().optional(),
  encryptKey: z.string().optional(),
  enabled: z.boolean(),
})

type BotFormValues = z.infer<typeof botFormSchema>

interface BotFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  targetType: FeishuBotTargetType
  targetUUID: string
  /** 传入则为编辑模式 */
  bot?: FeishuBotItem | null
}

function BotFormSheet({ open, onOpenChange, targetType, targetUUID, bot }: BotFormSheetProps) {
  const queryClient = useQueryClient()
  const isEdit = Boolean(bot)

  const form = useForm<BotFormValues>({
    resolver: zodResolver(botFormSchema),
    defaultValues: {
      name: '',
      mode: 'callback',
      appID: '',
      appSecret: '',
      verificationToken: '',
      encryptKey: '',
      enabled: true,
    },
  })
  const { register, handleSubmit, watch, setValue, reset, formState } = form
  const enabled = watch('enabled')
  const mode = watch('mode')

  useEffect(() => {
    if (!open) return
    if (bot) {
      reset({
        name: bot.name || '',
        mode: bot.mode || 'callback',
        appID: bot.appID || '',
        appSecret: '',
        verificationToken: '',
        encryptKey: '',
        enabled: bot.enabled,
      })
    } else {
      reset({
        name: '',
        mode: 'callback',
        appID: '',
        appSecret: '',
        verificationToken: '',
        encryptKey: '',
        enabled: true,
      })
    }
  }, [open, bot, reset])

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentFeishuBots', targetType, targetUUID] })

  const createMutation = useMutation({
    mutationFn: createFeishuBot,
    onSuccess: async () => {
      toast.success('机器人已创建，请按提示完成飞书后台配置')
      await invalidate()
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '创建失败')
    },
  })

  const updateMutation = useMutation({
    mutationFn: updateFeishuBot,
    onSuccess: async () => {
      toast.success('已更新')
      await invalidate()
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '更新失败')
    },
  })

  const submitting = createMutation.isPending || updateMutation.isPending

  const onSubmit = (values: BotFormValues) => {
    if (!isEdit && !values.appSecret?.trim()) {
      form.setError('appSecret', { message: '请填写 App Secret' })
      return
    }
    if (isEdit && bot) {
      updateMutation.mutate({
        ID: bot.ID,
        name: values.name?.trim() || '',
        mode: values.mode,
        appID: values.appID.trim(),
        // 密钥类留空 = 不修改
        appSecret: values.appSecret?.trim() || undefined,
        verificationToken: values.verificationToken?.trim() || undefined,
        encryptKey: values.encryptKey?.trim() || undefined,
        enabled: values.enabled,
      })
    } else {
      createMutation.mutate({
        targetType,
        targetUUID,
        mode: values.mode,
        name: values.name?.trim() || undefined,
        appID: values.appID.trim(),
        appSecret: (values.appSecret ?? '').trim(), // 上方已校验非空
        verificationToken: values.verificationToken?.trim() || undefined,
        encryptKey: values.encryptKey?.trim() || undefined,
        enabled: values.enabled,
      })
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[480px]">
        <SheetHeader className="shrink-0 space-y-1 border-b px-4 py-4 pr-12">
          <SheetTitle>{isEdit ? '编辑机器人' : '对接机器人'}</SheetTitle>
          <SheetDescription>
            在飞书开放平台创建「自建应用」，添加机器人能力，把下方凭证填进来即可
          </SheetDescription>
        </SheetHeader>

        <form
          onSubmit={handleSubmit(onSubmit)}
          className="flex min-h-0 flex-1 flex-col overflow-hidden"
        >
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-4 py-5">
            {/* 启用开关 */}
            <div className="flex items-center justify-between rounded-lg border p-3">
              <div className="space-y-0.5">
                <Label>启用此机器人</Label>
                <p className="text-xs text-muted-foreground">关闭后将不再响应飞书消息</p>
              </div>
              <Switch checked={enabled} onCheckedChange={(checked) => setValue('enabled', checked)} />
            </div>

            <div className="space-y-2">
              <Label htmlFor="feishu-name">备注名（可选）</Label>
              <Input id="feishu-name" placeholder="例如：客服助手机器人" {...register('name')} />
              {formState.errors.name && (
                <p className="text-sm text-destructive">{formState.errors.name.message}</p>
              )}
            </div>

            {/* 入站接入方式 */}
            <div className="space-y-2">
              <Label>接入方式</Label>
              <RadioGroup
                value={mode}
                onValueChange={(value) => setValue('mode', value as FeishuBotMode)}
                className="grid grid-cols-2 gap-3"
              >
                <label
                  className={cn(
                    'flex cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm transition-colors',
                    mode === 'callback' ? 'border-primary bg-primary/5' : 'hover:bg-muted/50'
                  )}
                >
                  <RadioGroupItem value="callback" />
                  <Webhook className="h-4 w-4 text-muted-foreground" />
                  <span>事件回调</span>
                </label>
                <label
                  className={cn(
                    'flex cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm transition-colors',
                    mode === 'websocket' ? 'border-primary bg-primary/5' : 'hover:bg-muted/50'
                  )}
                >
                  <RadioGroupItem value="websocket" />
                  <Radio className="h-4 w-4 text-muted-foreground" />
                  <span>长连接</span>
                </label>
              </RadioGroup>
              <p className="text-xs text-muted-foreground">
                {mode === 'websocket'
                  ? '长连接：服务端主动连飞书收消息，免公网回调地址，适合内网/不暴露端点'
                  : '事件回调：飞书把消息 POST 到公网回调地址（需服务可被飞书访问）'}
              </p>
            </div>

            <div className="space-y-2">
              <Label htmlFor="feishu-appid">App ID</Label>
              <Input id="feishu-appid" placeholder="cli_xxxxxxxxxxxx" {...register('appID')} />
              {formState.errors.appID && (
                <p className="text-sm text-destructive">{formState.errors.appID.message}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="feishu-secret">App Secret</Label>
              <Input
                id="feishu-secret"
                type="password"
                autoComplete="new-password"
                placeholder={isEdit && bot?.hasAppSecret ? '已配置，留空不修改' : '应用凭证 App Secret'}
                {...register('appSecret')}
              />
              {formState.errors.appSecret && (
                <p className="text-sm text-destructive">{formState.errors.appSecret.message}</p>
              )}
            </div>

            {/* 回调模式才需要 Verification Token / Encrypt Key；长连接无需 */}
            {mode === 'callback' && (
              <>
                <div className="space-y-2">
                  <Label htmlFor="feishu-vtoken">Verification Token</Label>
                  <Input
                    id="feishu-vtoken"
                    placeholder={
                      isEdit && bot?.hasVerificationToken ? '已配置，留空不修改' : '事件订阅 Verification Token'
                    }
                    {...register('verificationToken')}
                  />
                </div>

                <div className="space-y-2">
                  <Label htmlFor="feishu-ekey">Encrypt Key（加密模式才需要）</Label>
                  <Input
                    id="feishu-ekey"
                    placeholder={isEdit && bot?.hasEncryptKey ? '已配置，留空不修改' : '事件订阅 Encrypt Key，可空'}
                    {...register('encryptKey')}
                  />
                </div>
              </>
            )}

            {/* 飞书后台配置提示（按模式不同） */}
            <div className="space-y-1.5 rounded-lg border border-border/60 bg-muted/20 p-3 text-xs text-muted-foreground">
              <p className="font-medium text-foreground">飞书后台需要做的：</p>
              <p>1. 添加「机器人」能力并发布应用</p>
              <div className="space-y-1.5">
                <p>2. 开通权限（复制后去飞书「权限管理 → 批量导入」粘贴即可）：</p>
                <div className="flex flex-wrap gap-1">
                  {FEISHU_REQUIRED_SCOPES.map((s) => (
                    <code key={s} className="rounded bg-muted px-1">
                      {s}
                    </code>
                  ))}
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="h-7 gap-1"
                  onClick={() =>
                    copyWithToast(FEISHU_SCOPE_IMPORT_JSON, '权限已复制，去飞书「权限管理 → 批量导入」粘贴')
                  }
                >
                  <Copy className="h-3.5 w-3.5" />
                  复制权限（飞书批量导入）
                </Button>
              </div>
              {mode === 'websocket' ? (
                <p>
                  3. 事件订阅 →「订阅方式」选
                  <span className="text-foreground">「使用长连接接收事件」</span>
                  ，订阅
                  <code className="rounded bg-muted px-1">im.message.receive_v1</code>
                  （无需配置回调地址）
                </p>
              ) : (
                <p>
                  3. 事件订阅，订阅
                  <code className="rounded bg-muted px-1">im.message.receive_v1</code>
                  ，请求地址用保存后生成的「专属回调地址」
                </p>
              )}
            </div>
          </div>

          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-4 py-3">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={submitting}>
              取消
            </Button>
            <Button type="submit" disabled={submitting}>
              {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              {isEdit ? '保存' : '创建'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}

// ---------- 单条机器人卡片 ----------

interface BotCardProps {
  bot: FeishuBotItem
  onEdit: (bot: FeishuBotItem) => void
  onDelete: (bot: FeishuBotItem) => void
  onToggle: (bot: FeishuBotItem, enabled: boolean) => void
  onTest: (bot: FeishuBotItem) => void
  toggling: boolean
  testing: boolean
}

function BotCard({ bot, onEdit, onDelete, onToggle, onTest, toggling, testing }: BotCardProps) {
  const callbackURL = resolveCallbackURL(bot.callbackPath)

  return (
    <Card className="overflow-hidden">
      <CardContent className="space-y-3 p-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0 space-y-1">
            <div className="flex items-center gap-2">
              <span className="truncate font-medium">{bot.name || '未命名机器人'}</span>
              <Badge
                className={
                  bot.enabled
                    ? 'border-transparent bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
                    : 'border-transparent bg-muted text-muted-foreground'
                }
              >
                {bot.enabled ? '已启用' : '已停用'}
              </Badge>
            </div>
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
              <span className="inline-flex items-center gap-1">
                <Bot className="h-3 w-3" />
                {bot.appID || '未填 App ID'}
              </span>
              {bot.lastEventAt && <span>最近消息：{formatDateTime(bot.lastEventAt)}</span>}
            </div>
          </div>

          <div className="flex shrink-0 items-center gap-1">
            <Switch
              checked={bot.enabled}
              disabled={toggling}
              onCheckedChange={(checked) => onToggle(bot, checked)}
              title={bot.enabled ? '停用' : '启用'}
            />
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              title="连通自测"
              disabled={testing}
              onClick={() => onTest(bot)}
            >
              {testing ? <Loader2 className="h-4 w-4 animate-spin" /> : <Zap className="h-4 w-4" />}
            </Button>
            <Button variant="ghost" size="icon" className="h-8 w-8" title="编辑" onClick={() => onEdit(bot)}>
              <Pencil className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-muted-foreground hover:text-destructive"
              title="删除"
              onClick={() => onDelete(bot)}
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          </div>
        </div>

        {/* 接入方式：长连接 → 状态；回调 → 专属回调地址 */}
        {bot.mode === 'websocket' ? (
          <div className="flex items-center gap-2 rounded-lg border bg-muted/20 px-3 py-2 text-xs">
            <Radio className="h-3.5 w-3.5 text-muted-foreground" />
            <span className="text-muted-foreground">长连接模式 · 无需回调地址 ·</span>
            <span
              className={cn(
                'inline-flex items-center gap-1 font-medium',
                bot.wsRunning ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'
              )}
            >
              <span
                className={cn(
                  'h-1.5 w-1.5 rounded-full',
                  bot.wsRunning ? 'bg-emerald-500' : 'bg-muted-foreground/50'
                )}
              />
              {bot.wsRunning ? '已连接' : bot.enabled ? '连接中…' : '未启用'}
            </span>
          </div>
        ) : (
          <div className="space-y-1">
            <p className="text-xs text-muted-foreground">飞书事件订阅「请求地址」：</p>
            <div className="flex items-center gap-2">
              <div className="relative flex-1">
                <Link2 className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
                <Input readOnly value={callbackURL} className="h-9 bg-muted/30 pl-8 text-xs" />
              </div>
              <Button
                variant="outline"
                size="sm"
                className="h-9 gap-1"
                onClick={() => copyWithToast(callbackURL, '回调地址已复制')}
              >
                <Copy className="h-3.5 w-3.5" />
                复制
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

// ---------- 主面板 ----------

interface FeishuBotManagerProps {
  targetType: FeishuBotTargetType
  targetUUID: string
}

export function FeishuBotManager({ targetType, targetUUID }: FeishuBotManagerProps) {
  const queryClient = useQueryClient()
  const [formOpen, setFormOpen] = useState(false)
  const [editingBot, setEditingBot] = useState<FeishuBotItem | null>(null)
  const [confirmDelete, setConfirmDelete] = useState<FeishuBotItem | null>(null)
  const [testingId, setTestingId] = useState<number | null>(null)

  const listQuery = useQuery({
    queryKey: ['agentFeishuBots', targetType, targetUUID],
    queryFn: () => getFeishuBotList({ targetType, targetUUID }),
    enabled: Boolean(targetUUID),
  })

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentFeishuBots', targetType, targetUUID] })

  const toggleMutation = useMutation({
    mutationFn: (vars: { id: number; enabled: boolean }) =>
      updateFeishuBot({ ID: vars.id, enabled: vars.enabled }),
    onSuccess: async () => {
      await invalidate()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '操作失败')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteFeishuBot(id),
    onSuccess: async () => {
      toast.success('已删除')
      await invalidate()
      setConfirmDelete(null)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '删除失败')
    },
  })

  const testMutation = useMutation({
    mutationFn: (id: number) => testFeishuBot(id),
    onSuccess: () => toast.success('连通正常'),
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '连通失败')
    },
    onSettled: () => setTestingId(null),
  })

  const bots = listQuery.data ?? []
  const emptyMessage =
    listQuery.error instanceof Error
      ? listQuery.error.message
      : '还没有对接机器人，点击右上角创建一个'

  const handleTest = (bot: FeishuBotItem) => {
    setTestingId(bot.ID)
    testMutation.mutate(bot.ID)
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
      {/* 顶部说明 + 创建按钮 */}
      <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <p className="text-sm font-medium">对接机器人</p>
          <p className="text-xs text-muted-foreground">
            {targetType === 'project'
              ? '把该项目做成机器人，用户在飞书里对话即可调用项目组长 + 团队专家'
              : '把该智能体做成机器人，用户在飞书里直接对话即可'}
          </p>
        </div>
        <Button
          onClick={() => {
            setEditingBot(null)
            setFormOpen(true)
          }}
          className="shrink-0"
        >
          <Plus className="mr-2 h-4 w-4" />
          创建机器人
        </Button>
      </div>

      {/* 列表 */}
      <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
        {listQuery.isLoading &&
          Array.from({ length: 2 }).map((_, index) => (
            <Skeleton key={`feishu-skeleton-${index}`} className="h-32 w-full rounded-xl" />
          ))}

        {!listQuery.isLoading &&
          bots.map((bot) => (
            <BotCard
              key={bot.ID}
              bot={bot}
              onEdit={(b) => {
                setEditingBot(b)
                setFormOpen(true)
              }}
              onDelete={(b) => setConfirmDelete(b)}
              onToggle={(b, checked) => toggleMutation.mutate({ id: b.ID, enabled: checked })}
              onTest={handleTest}
              toggling={toggleMutation.isPending}
              testing={testingId === bot.ID}
            />
          ))}

        {!listQuery.isLoading && bots.length === 0 && (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed py-16 text-center text-muted-foreground">
            <Bot className="h-8 w-8 text-muted-foreground/60" />
            <span>{emptyMessage}</span>
          </div>
        )}
      </div>

      {/* 创建 / 编辑 Sheet */}
      <BotFormSheet
        open={formOpen}
        onOpenChange={setFormOpen}
        targetType={targetType}
        targetUUID={targetUUID}
        bot={editingBot}
      />

      {/* 删除确认 */}
      <AlertDialog open={Boolean(confirmDelete)} onOpenChange={(open) => !open && setConfirmDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除此机器人？</AlertDialogTitle>
            <AlertDialogDescription>
              删除后「{confirmDelete?.name || '未命名机器人'}」将停止响应飞书消息，且无法恢复。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMutation.isPending}
              onClick={(event) => {
                event.preventDefault()
                if (confirmDelete) deleteMutation.mutate(confirmDelete.ID)
              }}
            >
              {deleteMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
