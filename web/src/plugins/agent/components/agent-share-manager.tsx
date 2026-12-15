/**
 * 智能体「对外发布」管理面板（嵌入智能体编辑页 Tab）
 * - 把智能体做成免登录分享链接 / 网页嵌入，对外提供对话
 * - 支持 公开 / 口令 两种访问控制、有效期、调用次数上限
 * - 列表展示状态徽章 / 用量 / 对外链接 / 二维码 / 嵌入代码，并可编辑 / 停用 / 删除
 */
import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { format } from 'date-fns'
import QRCode from 'qrcode'
import {
  Ban,
  Code2,
  Copy,
  Globe,
  Infinity as InfinityIcon,
  Link2,
  Loader2,
  Lock,
  Pencil,
  Plus,
  QrCode,
  Share2,
  Trash2,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { Skeleton } from '@/components/ui/skeleton'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Card, CardContent } from '@/components/ui/card'
import { copyText } from '@/lib/clipboard'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { NuwaDatePicker } from '@/components/ui/nuwa-date-picker'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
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
import { cn } from '@/lib/utils'
import {
  createAgentShare,
  deleteAgentShare,
  getAgentShareList,
  revokeAgentShare,
  updateAgentShare,
} from '../api'
import type { AgentShareItem, AgentShareStatus } from '../types'

const PAGE_SIZE = 10

type ExpiresOption = 'never' | '7d' | '30d' | 'custom'

// ---------- 工具 ----------

function statusMeta(status: AgentShareStatus): { label: string; className: string } {
  switch (status) {
    case 'active':
      return {
        label: '生效中',
        className: 'border-transparent bg-emerald-500/15 text-emerald-600 dark:text-emerald-400',
      }
    case 'disabled':
      return { label: '已停用', className: 'border-transparent bg-muted text-muted-foreground' }
    case 'expired':
      return {
        label: '已过期',
        className: 'border-transparent bg-amber-500/15 text-amber-600 dark:text-amber-400',
      }
    case 'exhausted':
      return { label: '次数耗尽', className: 'border-transparent bg-destructive/15 text-destructive' }
    default:
      return { label: status, className: '' }
  }
}

function formatDateTime(iso?: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return format(date, 'yyyy-MM-dd HH:mm')
}

function computeExpiresAt(option: ExpiresOption, date?: Date | null): string | undefined {
  const now = Date.now()
  const DAY = 24 * 60 * 60 * 1000
  switch (option) {
    case 'never':
      return undefined
    case '7d':
      return new Date(now + 7 * DAY).toISOString()
    case '30d':
      return new Date(now + 30 * DAY).toISOString()
    case 'custom':
      return date ? date.toISOString() : undefined
    default:
      return undefined
  }
}

/** 复制并按结果 toast（复制走 @/lib/clipboard 的降级实现） */
async function copyWithToast(text: string, label = '已复制到剪贴板') {
  if (await copyText(text)) {
    toast.success(label)
  } else {
    toast.error('复制失败，请手动复制')
  }
}

// ---------- 二维码 ----------

function ShareQrCode({ value }: { value: string }) {
  const [dataUrl, setDataUrl] = useState('')
  useEffect(() => {
    let active = true
    QRCode.toDataURL(value, { width: 220, margin: 1 })
      .then((url) => active && setDataUrl(url))
      .catch(() => active && setDataUrl(''))
    return () => {
      active = false
    }
  }, [value])

  if (!dataUrl) {
    return (
      <div className="flex h-[180px] w-[180px] items-center justify-center">
        <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
      </div>
    )
  }
  return <img src={dataUrl} alt="分享二维码" className="h-[180px] w-[180px]" />
}

// ---------- 创建 / 编辑 表单 Sheet ----------

const shareFormSchema = z.object({
  name: z.string().max(50, '备注名最多 50 字').optional(),
  accessType: z.enum(['public', 'password']),
  password: z.string().optional(),
  expiresOption: z.enum(['never', '7d', '30d', 'custom']),
  expiresDate: z.date().nullable().optional(),
  limitEnabled: z.boolean(),
  callLimit: z.string().optional(),
  /** 仅编辑模式使用：启用 / 停用 */
  enabled: z.boolean(),
})

type ShareFormValues = z.infer<typeof shareFormSchema>

interface ShareFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  agentUUID: string
  /** 传入则为编辑模式 */
  share?: AgentShareItem | null
}

function ShareFormSheet({ open, onOpenChange, agentUUID, share }: ShareFormSheetProps) {
  const queryClient = useQueryClient()
  const isEdit = Boolean(share)

  const form = useForm<ShareFormValues>({
    resolver: zodResolver(shareFormSchema),
    defaultValues: {
      name: '',
      accessType: 'public',
      password: '',
      expiresOption: 'never',
      expiresDate: null,
      limitEnabled: false,
      callLimit: '',
      enabled: true,
    },
  })
  const { register, handleSubmit, watch, setValue, reset, formState } = form
  const accessType = watch('accessType')
  const expiresOption = watch('expiresOption')
  const expiresDate = watch('expiresDate')
  const limitEnabled = watch('limitEnabled')
  const enabled = watch('enabled')

  // 打开时按模式回填
  useEffect(() => {
    if (!open) return
    if (share) {
      reset({
        name: share.name || '',
        accessType: share.accessType,
        password: '',
        expiresOption: share.expiresAt ? 'custom' : 'never',
        expiresDate: share.expiresAt ? new Date(share.expiresAt) : null,
        limitEnabled: share.callLimit != null,
        callLimit: share.callLimit != null ? String(share.callLimit) : '',
        enabled: share.enabled,
      })
    } else {
      reset({
        name: '',
        accessType: 'public',
        password: '',
        expiresOption: 'never',
        expiresDate: null,
        limitEnabled: false,
        callLimit: '',
        enabled: true,
      })
    }
  }, [open, share, reset])

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentShareList', agentUUID] })

  const createMutation = useMutation({
    mutationFn: createAgentShare,
    onSuccess: async () => {
      toast.success('分享链接已生成')
      await invalidate()
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '生成失败')
    },
  })

  const updateMutation = useMutation({
    mutationFn: updateAgentShare,
    onSuccess: async () => {
      toast.success('分享已更新')
      await invalidate()
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '更新失败')
    },
  })

  const submitting = createMutation.isPending || updateMutation.isPending

  const onSubmit = (values: ShareFormValues) => {
    // 口令校验
    if (values.accessType === 'password') {
      const needPassword = !isEdit || !share?.hasPassword
      if (needPassword && !values.password?.trim()) {
        form.setError('password', { message: '请设置访问口令' })
        return
      }
    }
    if (values.expiresOption === 'custom' && !values.expiresDate) {
      form.setError('expiresDate', { message: '请选择到期日期' })
      return
    }
    const limitNum = Number(values.callLimit)
    if (values.limitEnabled && (!values.callLimit || Number.isNaN(limitNum) || limitNum <= 0)) {
      form.setError('callLimit', { message: '请输入有效的次数上限' })
      return
    }

    const expiresAt = computeExpiresAt(values.expiresOption, values.expiresDate)

    if (isEdit && share) {
      updateMutation.mutate({
        id: share.id,
        name: values.name?.trim() || '',
        accessType: values.accessType,
        // 切到公开 => 清除口令；口令型仅在输入了新口令时才更新，留空保持原口令
        password:
          values.accessType === 'public'
            ? ''
            : values.password?.trim()
              ? values.password.trim()
              : undefined,
        expiresAt: values.expiresOption === 'never' ? undefined : expiresAt,
        clearExpiresAt: values.expiresOption === 'never' ? true : undefined,
        callLimit: values.limitEnabled ? limitNum : undefined,
        clearCallLimit: values.limitEnabled ? undefined : true,
        enabled: values.enabled,
      })
    } else {
      createMutation.mutate({
        agentUUID,
        name: values.name?.trim() || undefined,
        accessType: values.accessType,
        password: values.accessType === 'password' ? values.password?.trim() : undefined,
        expiresAt,
        callLimit: values.limitEnabled ? limitNum : undefined,
      })
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[480px]">
        <SheetHeader className="shrink-0 space-y-1 border-b px-4 py-4 pr-12">
          <SheetTitle>{isEdit ? '编辑分享' : '生成分享链接'}</SheetTitle>
          <SheetDescription>
            {isEdit ? '调整访问控制、有效期与调用次数上限' : '把该智能体做成免登录链接对外提供对话'}
          </SheetDescription>
        </SheetHeader>

        <form
          onSubmit={handleSubmit(onSubmit)}
          className="flex min-h-0 flex-1 flex-col overflow-hidden"
        >
          <div className="min-h-0 flex-1 space-y-6 overflow-y-auto px-4 py-5">
            {/* 启用开关（仅编辑） */}
            {isEdit && (
              <div className="flex items-center justify-between rounded-lg border p-3">
                <div className="space-y-0.5">
                  <Label>启用此分享</Label>
                  <p className="text-xs text-muted-foreground">关闭后对外链接立即失效</p>
                </div>
                <Switch
                  checked={enabled}
                  onCheckedChange={(checked) => setValue('enabled', checked)}
                />
              </div>
            )}

            {/* 备注名 */}
            <div className="space-y-2">
              <Label htmlFor="share-name">备注名（可选）</Label>
              <Input
                id="share-name"
                placeholder="例如：官网客服入口"
                {...register('name')}
              />
              {formState.errors.name && (
                <p className="text-sm text-destructive">{formState.errors.name.message}</p>
              )}
            </div>

            {/* 访问类型 */}
            <div className="space-y-2">
              <Label>访问类型</Label>
              <RadioGroup
                value={accessType}
                onValueChange={(value) =>
                  setValue('accessType', value as ShareFormValues['accessType'])
                }
                className="grid grid-cols-2 gap-3"
              >
                <label
                  className={cn(
                    'flex cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm transition-colors',
                    accessType === 'public' ? 'border-primary bg-primary/5' : 'hover:bg-muted/50'
                  )}
                >
                  <RadioGroupItem value="public" />
                  <Globe className="h-4 w-4 text-muted-foreground" />
                  <span>公开访问</span>
                </label>
                <label
                  className={cn(
                    'flex cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm transition-colors',
                    accessType === 'password' ? 'border-primary bg-primary/5' : 'hover:bg-muted/50'
                  )}
                >
                  <RadioGroupItem value="password" />
                  <Lock className="h-4 w-4 text-muted-foreground" />
                  <span>口令访问</span>
                </label>
              </RadioGroup>
            </div>

            {/* 口令 */}
            {accessType === 'password' && (
              <div className="space-y-2">
                <Label htmlFor="share-password">访问口令</Label>
                <Input
                  id="share-password"
                  type="text"
                  placeholder={
                    isEdit && share?.hasPassword ? '留空则保持原口令不变' : '设置访问口令'
                  }
                  {...register('password')}
                />
                {formState.errors.password && (
                  <p className="text-sm text-destructive">{formState.errors.password.message}</p>
                )}
              </div>
            )}

            {/* 有效期 */}
            <div className="space-y-2">
              <Label>有效期</Label>
              <RadioGroup
                value={expiresOption}
                onValueChange={(value) => setValue('expiresOption', value as ExpiresOption)}
                className="grid grid-cols-2 gap-2"
              >
                {(
                  [
                    ['never', '永久有效'],
                    ['7d', '7 天'],
                    ['30d', '30 天'],
                    ['custom', '自定义日期'],
                  ] as [ExpiresOption, string][]
                ).map(([value, label]) => (
                  <label
                    key={value}
                    className={cn(
                      'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm transition-colors',
                      expiresOption === value ? 'border-primary bg-primary/5' : 'hover:bg-muted/50'
                    )}
                  >
                    <RadioGroupItem value={value} />
                    <span>{label}</span>
                  </label>
                ))}
              </RadioGroup>
              {expiresOption === 'custom' && (
                <div className="pt-1">
                  <NuwaDatePicker
                    value={expiresDate ?? null}
                    onChange={(date) => setValue('expiresDate', date)}
                    placeholder="选择到期时间"
                  />
                  {formState.errors.expiresDate && (
                    <p className="mt-1 text-sm text-destructive">
                      {formState.errors.expiresDate.message}
                    </p>
                  )}
                </div>
              )}
            </div>

            {/* 调用次数上限 */}
            <div className="space-y-3 rounded-lg border p-3">
              <div className="flex items-center justify-between">
                <div className="space-y-0.5">
                  <Label>限制调用次数</Label>
                  <p className="text-xs text-muted-foreground">关闭则不限次数</p>
                </div>
                <Switch
                  checked={limitEnabled}
                  onCheckedChange={(checked) => setValue('limitEnabled', checked)}
                />
              </div>
              {limitEnabled && (
                <div>
                  <Input
                    type="number"
                    min={1}
                    placeholder="例如：100"
                    {...register('callLimit')}
                  />
                  {formState.errors.callLimit && (
                    <p className="mt-1 text-sm text-destructive">
                      {formState.errors.callLimit.message}
                    </p>
                  )}
                </div>
              )}
            </div>
          </div>

          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-4 py-3">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={submitting}
            >
              取消
            </Button>
            <Button type="submit" disabled={submitting}>
              {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              {isEdit ? '保存' : '生成链接'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}

// ---------- 单条分享卡片 ----------

interface ShareCardProps {
  share: AgentShareItem
  onEdit: (share: AgentShareItem) => void
  onRevoke: (share: AgentShareItem) => void
  onDelete: (share: AgentShareItem) => void
}

function ShareCard({ share, onEdit, onRevoke, onDelete }: ShareCardProps) {
  const status = statusMeta(share.status)
  const canRevoke = share.enabled && share.status !== 'disabled'

  return (
    <Card className="overflow-hidden">
      <CardContent className="space-y-3 p-4">
        {/* 头部：名称 + 状态 + 操作 */}
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0 space-y-1">
            <div className="flex items-center gap-2">
              <span className="truncate font-medium">
                {share.name || '未命名分享'}
              </span>
              <Badge className={status.className}>{status.label}</Badge>
            </div>
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
              <span className="inline-flex items-center gap-1">
                {share.accessType === 'password' ? (
                  <>
                    <Lock className="h-3 w-3" />
                    口令访问
                  </>
                ) : (
                  <>
                    <Globe className="h-3 w-3" />
                    公开访问
                  </>
                )}
              </span>
              <span>
                有效期：{share.expiresAt ? formatDateTime(share.expiresAt) : '永久'}
              </span>
              <span className="inline-flex items-center gap-1">
                用量：{share.usageCount} /{' '}
                {share.callLimit == null ? (
                  <InfinityIcon className="h-3 w-3" />
                ) : (
                  share.callLimit
                )}
              </span>
            </div>
          </div>

          <div className="flex shrink-0 items-center gap-1">
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              title="编辑"
              onClick={() => onEdit(share)}
            >
              <Pencil className="h-4 w-4" />
            </Button>
            {canRevoke && (
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 text-muted-foreground hover:text-amber-600"
                title="停用"
                onClick={() => onRevoke(share)}
              >
                <Ban className="h-4 w-4" />
              </Button>
            )}
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-muted-foreground hover:text-destructive"
              title="删除"
              onClick={() => onDelete(share)}
            >
              <Trash2 className="h-4 w-4" />
            </Button>
          </div>
        </div>

        {/* 对外链接 */}
        <div className="flex items-center gap-2">
          <div className="relative flex-1">
            <Link2 className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input readOnly value={share.shareURL} className="h-9 bg-muted/30 pl-8 text-xs" />
          </div>
          <Button
            variant="outline"
            size="sm"
            className="h-9 gap-1"
            onClick={() => copyWithToast(share.shareURL, '分享链接已复制')}
          >
            <Copy className="h-3.5 w-3.5" />
            复制
          </Button>
          {/* 二维码 */}
          <Popover>
            <PopoverTrigger asChild>
              <Button variant="outline" size="sm" className="h-9 gap-1" title="二维码">
                <QrCode className="h-3.5 w-3.5" />
                二维码
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-auto p-3" align="end">
              <div className="flex flex-col items-center gap-2">
                <ShareQrCode value={share.shareURL} />
                <p className="max-w-[180px] text-center text-xs text-muted-foreground">
                  扫码即可访问该智能体
                </p>
              </div>
            </PopoverContent>
          </Popover>
          {/* 嵌入代码 */}
          <Popover>
            <PopoverTrigger asChild>
              <Button variant="outline" size="sm" className="h-9 gap-1" title="嵌入代码">
                <Code2 className="h-3.5 w-3.5" />
                嵌入
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-80 space-y-2" align="end">
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">嵌入网页</span>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-7 gap-1"
                  onClick={() => copyWithToast(share.embedCode, '嵌入代码已复制')}
                >
                  <Copy className="h-3.5 w-3.5" />
                  复制
                </Button>
              </div>
              <Textarea
                readOnly
                value={share.embedCode}
                className="h-28 resize-none bg-muted/30 font-mono text-xs"
              />
            </PopoverContent>
          </Popover>
        </div>
      </CardContent>
    </Card>
  )
}

// ---------- 主面板 ----------

interface AgentShareManagerProps {
  agentUUID: string
}

export function AgentShareManager({ agentUUID }: AgentShareManagerProps) {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [formOpen, setFormOpen] = useState(false)
  const [editingShare, setEditingShare] = useState<AgentShareItem | null>(null)
  const [confirm, setConfirm] = useState<{
    type: 'revoke' | 'delete'
    share: AgentShareItem
  } | null>(null)

  const listQuery = useQuery({
    queryKey: ['agentShareList', agentUUID, page],
    queryFn: () => getAgentShareList({ agentUUID, page, pageSize: PAGE_SIZE }),
    enabled: Boolean(agentUUID),
  })

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentShareList', agentUUID] })

  const revokeMutation = useMutation({
    mutationFn: (id: number) => revokeAgentShare(id),
    onSuccess: async () => {
      toast.success('分享已停用，链接已失效')
      await invalidate()
      setConfirm(null)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '停用失败')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteAgentShare(id),
    onSuccess: async () => {
      toast.success('分享已删除')
      await invalidate()
      setConfirm(null)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '删除失败')
    },
  })

  const shares = listQuery.data?.list ?? []
  const total = listQuery.data?.total ?? 0
  const emptyMessage =
    listQuery.error instanceof Error ? listQuery.error.message : '还没有对外分享，点击右上角生成一个'

  const handleCreate = () => {
    setEditingShare(null)
    setFormOpen(true)
  }
  const handleEdit = (share: AgentShareItem) => {
    setEditingShare(share)
    setFormOpen(true)
  }

  const confirmMeta = useMemo(() => {
    if (!confirm) return null
    if (confirm.type === 'revoke') {
      return {
        title: '停用此分享？',
        description: `停用后「${confirm.share.name || '未命名分享'}」的对外链接将立即失效，访客无法再访问。`,
        actionLabel: '停用',
        actionClass: '',
        pending: revokeMutation.isPending,
        run: () => revokeMutation.mutate(confirm.share.id),
      }
    }
    return {
      title: '删除此分享？',
      description: `删除后「${confirm.share.name || '未命名分享'}」将无法恢复，对外链接彻底失效。`,
      actionLabel: '删除',
      actionClass: 'bg-destructive text-destructive-foreground hover:bg-destructive/90',
      pending: deleteMutation.isPending,
      run: () => deleteMutation.mutate(confirm.share.id),
    }
  }, [confirm, revokeMutation, deleteMutation])

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
      {/* 顶部说明 + 生成按钮 */}
      <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <p className="text-sm font-medium">对外发布</p>
          <p className="text-xs text-muted-foreground">
            生成免登录链接或网页嵌入代码，把该智能体直接提供给外部访客使用
          </p>
        </div>
        <Button onClick={handleCreate} className="shrink-0">
          <Plus className="mr-2 h-4 w-4" />
          生成分享链接
        </Button>
      </div>

      {/* 列表 */}
      <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
        {listQuery.isLoading &&
          Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={`skeleton-${index}`} className="h-32 w-full rounded-xl" />
          ))}

        {!listQuery.isLoading &&
          shares.map((share) => (
            <ShareCard
              key={share.id}
              share={share}
              onEdit={handleEdit}
              onRevoke={(s) => setConfirm({ type: 'revoke', share: s })}
              onDelete={(s) => setConfirm({ type: 'delete', share: s })}
            />
          ))}

        {!listQuery.isLoading && shares.length === 0 && (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed py-16 text-center text-muted-foreground">
            <Share2 className="h-8 w-8 text-muted-foreground/60" />
            <span>{emptyMessage}</span>
          </div>
        )}
      </div>

      {/* 分页 */}
      {total > PAGE_SIZE && (
        <div className="shrink-0 rounded-xl border border-border/60 bg-muted/20 px-4 py-3">
          <CustomPagination
            current={page}
            pageSize={PAGE_SIZE}
            total={total}
            onChange={(nextPage) => setPage(nextPage)}
          />
        </div>
      )}

      {/* 创建 / 编辑 Sheet */}
      <ShareFormSheet
        open={formOpen}
        onOpenChange={setFormOpen}
        agentUUID={agentUUID}
        share={editingShare}
      />

      {/* 停用 / 删除 确认 */}
      <AlertDialog open={Boolean(confirm)} onOpenChange={(open) => !open && setConfirm(null)}>
        <AlertDialogContent>
          {confirmMeta && (
            <>
              <AlertDialogHeader>
                <AlertDialogTitle>{confirmMeta.title}</AlertDialogTitle>
                <AlertDialogDescription>{confirmMeta.description}</AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={confirmMeta.pending}>取消</AlertDialogCancel>
                <AlertDialogAction
                  className={confirmMeta.actionClass}
                  disabled={confirmMeta.pending}
                  onClick={(event) => {
                    event.preventDefault()
                    confirmMeta.run()
                  }}
                >
                  {confirmMeta.pending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  {confirmMeta.actionLabel}
                </AlertDialogAction>
              </AlertDialogFooter>
            </>
          )}
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
