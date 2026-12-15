/**
 * 企业微信机器人对接管理面板（嵌入 智能体编辑页 / 项目编辑页 的「机器人」面板）
 * - 把智能体 / 项目对接成一个企微自建应用：企业成员在企微里跟它对话，消息路由到 agent/项目，回复发回企微
 * - 复用 PowerWeChat：填 CorpID/AgentID/Secret + 接收消息 Token/EncodingAESKey，自动生成专属回调 URL
 * - 企微消息不可编辑，回复为一次性下发（长回复自动分条），无飞书那种流式卡片
 */
import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { format } from 'date-fns'
import { Building2, Copy, Link2, Loader2, Pencil, Plus, Trash2, Zap } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Switch } from '@/components/ui/switch'
import { Skeleton } from '@/components/ui/skeleton'
import { Card, CardContent } from '@/components/ui/card'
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
  createWecomBot,
  deleteWecomBot,
  getWecomBotList,
  testWecomBot,
  updateWecomBot,
} from '../api'
import type { FeishuBotTargetType, WecomBotItem } from '../types'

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

// ---------- 创建 / 编辑 表单 ----------

const wecomFormSchema = z.object({
  name: z.string().max(64, '备注名最多 64 字').optional(),
  corpID: z.string().min(1, '请填写 CorpID'),
  agentID: z.string().min(1, '请填写 AgentID'),
  secret: z.string().optional(),
  token: z.string().optional(),
  encodingAESKey: z.string().optional(),
  enabled: z.boolean(),
})

type WecomFormValues = z.infer<typeof wecomFormSchema>

interface WecomFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  targetType: FeishuBotTargetType
  targetUUID: string
  bot?: WecomBotItem | null
}

function WecomFormSheet({ open, onOpenChange, targetType, targetUUID, bot }: WecomFormSheetProps) {
  const queryClient = useQueryClient()
  const isEdit = Boolean(bot)

  const form = useForm<WecomFormValues>({
    resolver: zodResolver(wecomFormSchema),
    defaultValues: {
      name: '',
      corpID: '',
      agentID: '',
      secret: '',
      token: '',
      encodingAESKey: '',
      enabled: true,
    },
  })
  const { register, handleSubmit, watch, setValue, reset, formState } = form
  const enabled = watch('enabled')

  useEffect(() => {
    if (!open) return
    if (bot) {
      reset({
        name: bot.name || '',
        corpID: bot.corpID || '',
        agentID: bot.agentID ? String(bot.agentID) : '',
        secret: '',
        token: '',
        encodingAESKey: '',
        enabled: bot.enabled,
      })
    } else {
      reset({
        name: '',
        corpID: '',
        agentID: '',
        secret: '',
        token: '',
        encodingAESKey: '',
        enabled: true,
      })
    }
  }, [open, bot, reset])

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentWecomBots', targetType, targetUUID] })

  const createMutation = useMutation({
    mutationFn: createWecomBot,
    onSuccess: async () => {
      toast.success('机器人已创建，请按提示完成企微后台配置')
      await invalidate()
      onOpenChange(false)
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '创建失败'),
  })
  const updateMutation = useMutation({
    mutationFn: updateWecomBot,
    onSuccess: async () => {
      toast.success('已更新')
      await invalidate()
      onOpenChange(false)
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '更新失败'),
  })
  const submitting = createMutation.isPending || updateMutation.isPending

  const onSubmit = (values: WecomFormValues) => {
    const agentIDNum = Number(values.agentID)
    if (!Number.isInteger(agentIDNum) || agentIDNum <= 0) {
      form.setError('agentID', { message: 'AgentID 应为正整数' })
      return
    }
    if (!isEdit && !values.secret?.trim()) {
      form.setError('secret', { message: '请填写 Secret' })
      return
    }
    if (isEdit && bot) {
      updateMutation.mutate({
        ID: bot.ID,
        name: values.name?.trim() || '',
        corpID: values.corpID.trim(),
        agentID: agentIDNum,
        secret: values.secret?.trim() || undefined,
        token: values.token?.trim() || undefined,
        encodingAESKey: values.encodingAESKey?.trim() || undefined,
        enabled: values.enabled,
      })
    } else {
      createMutation.mutate({
        targetType,
        targetUUID,
        name: values.name?.trim() || undefined,
        corpID: values.corpID.trim(),
        agentID: agentIDNum,
        secret: (values.secret ?? '').trim(),
        token: values.token?.trim() || undefined,
        encodingAESKey: values.encodingAESKey?.trim() || undefined,
        enabled: values.enabled,
      })
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[480px]">
        <SheetHeader className="shrink-0 space-y-1 border-b px-4 py-4 pr-12">
          <SheetTitle>{isEdit ? '编辑企微机器人' : '对接企业微信机器人'}</SheetTitle>
          <SheetDescription>
            在企业微信管理后台「应用管理」创建自建应用，把下方凭证填进来即可
          </SheetDescription>
        </SheetHeader>

        <form onSubmit={handleSubmit(onSubmit)} className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-4 py-5">
            <div className="flex items-center justify-between rounded-lg border p-3">
              <div className="space-y-0.5">
                <Label>启用此机器人</Label>
                <p className="text-xs text-muted-foreground">关闭后将不再响应企微消息</p>
              </div>
              <Switch checked={enabled} onCheckedChange={(c) => setValue('enabled', c)} />
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-name">备注名（可选）</Label>
              <Input id="wecom-name" placeholder="例如：企微客服助手" {...register('name')} />
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-corpid">CorpID（企业ID）</Label>
              <Input id="wecom-corpid" placeholder="ww xxxxxxxxxxxx" {...register('corpID')} />
              {formState.errors.corpID && (
                <p className="text-sm text-destructive">{formState.errors.corpID.message}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-agentid">AgentID（应用ID）</Label>
              <Input id="wecom-agentid" inputMode="numeric" placeholder="例如：1000002" {...register('agentID')} />
              {formState.errors.agentID && (
                <p className="text-sm text-destructive">{formState.errors.agentID.message}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-secret">Secret（应用 Secret）</Label>
              <Input
                id="wecom-secret"
                type="password"
                autoComplete="new-password"
                placeholder={isEdit && bot?.hasSecret ? '已配置，留空不修改' : '应用 Secret'}
                {...register('secret')}
              />
              {formState.errors.secret && (
                <p className="text-sm text-destructive">{formState.errors.secret.message}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-token">Token（接收消息）</Label>
              <Input
                id="wecom-token"
                placeholder={isEdit && bot?.hasToken ? '已配置，留空不修改' : '接收消息 Token'}
                {...register('token')}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="wecom-aeskey">EncodingAESKey（接收消息）</Label>
              <Input
                id="wecom-aeskey"
                placeholder={isEdit && bot?.hasEncodingAESKey ? '已配置，留空不修改' : '接收消息 EncodingAESKey'}
                {...register('encodingAESKey')}
              />
            </div>

            <div className="space-y-1.5 rounded-lg border border-border/60 bg-muted/20 p-3 text-xs text-muted-foreground">
              <p className="font-medium text-foreground">企微后台需要做的：</p>
              <p>1. 应用管理 → 自建 → 创建应用，拿到 AgentID / Secret</p>
              <p>2.「接收消息」→ 设置API接收：URL 填保存后生成的专属回调地址，随机生成 Token / EncodingAESKey 后一并填回这里</p>
              <p>3. 应用「可见范围」加上要使用机器人的成员（自建应用对本企业成员默认可发消息，无需额外申请权限）</p>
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

// ---------- 卡片 ----------

interface WecomCardProps {
  bot: WecomBotItem
  onEdit: (b: WecomBotItem) => void
  onDelete: (b: WecomBotItem) => void
  onToggle: (b: WecomBotItem, enabled: boolean) => void
  onTest: (b: WecomBotItem) => void
  toggling: boolean
  testing: boolean
}

function WecomCard({ bot, onEdit, onDelete, onToggle, onTest, toggling, testing }: WecomCardProps) {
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
                <Building2 className="h-3 w-3" />
                {bot.corpID || '未填 CorpID'} · 应用 {bot.agentID || '-'}
              </span>
              {bot.lastEventAt && <span>最近消息：{formatDateTime(bot.lastEventAt)}</span>}
            </div>
          </div>

          <div className="flex shrink-0 items-center gap-1">
            <Switch
              checked={bot.enabled}
              disabled={toggling}
              onCheckedChange={(c) => onToggle(bot, c)}
              title={bot.enabled ? '停用' : '启用'}
            />
            <Button variant="ghost" size="icon" className="h-8 w-8" title="连通自测" disabled={testing} onClick={() => onTest(bot)}>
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

        <div className="space-y-1">
          <p className="text-xs text-muted-foreground">企微「接收消息」回调地址：</p>
          <div className="flex items-center gap-2">
            <div className="relative flex-1">
              <Link2 className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input readOnly value={callbackURL} className="h-9 bg-muted/30 pl-8 text-xs" />
            </div>
            <Button variant="outline" size="sm" className="h-9 gap-1" onClick={() => copyWithToast(callbackURL, '回调地址已复制')}>
              <Copy className="h-3.5 w-3.5" />
              复制
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------- 主面板 ----------

interface WecomBotManagerProps {
  targetType: FeishuBotTargetType
  targetUUID: string
}

export function WecomBotManager({ targetType, targetUUID }: WecomBotManagerProps) {
  const queryClient = useQueryClient()
  const [formOpen, setFormOpen] = useState(false)
  const [editingBot, setEditingBot] = useState<WecomBotItem | null>(null)
  const [confirmDelete, setConfirmDelete] = useState<WecomBotItem | null>(null)
  const [testingId, setTestingId] = useState<number | null>(null)

  const listQuery = useQuery({
    queryKey: ['agentWecomBots', targetType, targetUUID],
    queryFn: () => getWecomBotList({ targetType, targetUUID }),
    enabled: Boolean(targetUUID),
  })

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentWecomBots', targetType, targetUUID] })

  const toggleMutation = useMutation({
    mutationFn: (vars: { id: number; enabled: boolean }) =>
      updateWecomBot({ ID: vars.id, enabled: vars.enabled }),
    onSuccess: async () => {
      await invalidate()
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '操作失败'),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteWecomBot(id),
    onSuccess: async () => {
      toast.success('已删除')
      await invalidate()
      setConfirmDelete(null)
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '删除失败'),
  })

  const testMutation = useMutation({
    mutationFn: (id: number) => testWecomBot(id),
    onSuccess: () => toast.success('连通正常'),
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '连通失败'),
    onSettled: () => setTestingId(null),
  })

  const bots = listQuery.data ?? []
  const emptyMessage =
    listQuery.error instanceof Error ? listQuery.error.message : '还没有对接企业微信机器人，点击右上角创建一个'

  const handleTest = (bot: WecomBotItem) => {
    setTestingId(bot.ID)
    testMutation.mutate(bot.ID)
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
      <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <p className="text-sm font-medium">对接企业微信机器人</p>
          <p className="text-xs text-muted-foreground">
            {targetType === 'project'
              ? '把该项目做成企微自建应用，企业成员在企微里对话即可调用项目组长 + 团队专家'
              : '把该智能体做成企微自建应用，企业成员在企微里直接对话即可'}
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

      <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
        {listQuery.isLoading &&
          Array.from({ length: 2 }).map((_, index) => (
            <Skeleton key={`wecom-skeleton-${index}`} className="h-32 w-full rounded-xl" />
          ))}

        {!listQuery.isLoading &&
          bots.map((bot) => (
            <WecomCard
              key={bot.ID}
              bot={bot}
              onEdit={(b) => {
                setEditingBot(b)
                setFormOpen(true)
              }}
              onDelete={(b) => setConfirmDelete(b)}
              onToggle={(b, c) => toggleMutation.mutate({ id: b.ID, enabled: c })}
              onTest={handleTest}
              toggling={toggleMutation.isPending}
              testing={testingId === bot.ID}
            />
          ))}

        {!listQuery.isLoading && bots.length === 0 && (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed py-16 text-center text-muted-foreground">
            <Building2 className="h-8 w-8 text-muted-foreground/60" />
            <span>{emptyMessage}</span>
          </div>
        )}
      </div>

      <WecomFormSheet
        open={formOpen}
        onOpenChange={setFormOpen}
        targetType={targetType}
        targetUUID={targetUUID}
        bot={editingBot}
      />

      <AlertDialog open={Boolean(confirmDelete)} onOpenChange={(open) => !open && setConfirmDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除此机器人？</AlertDialogTitle>
            <AlertDialogDescription>
              删除后「{confirmDelete?.name || '未命名机器人'}」将停止响应企微消息，且无法恢复。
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
