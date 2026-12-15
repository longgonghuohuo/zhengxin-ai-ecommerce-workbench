/**
 * 分享设置弹窗：三档访问级别的快捷入口。
 * 创建成功后自动弹一次（variant="post-create"），编辑页头部按钮可随时再开（variant="manage"）。
 * 高级正交组合（如仅自己可见 + 开链接）仍走「Agent 设置」/「对外发布」。
 */
import { useEffect, useState } from 'react'
import { Building2, Check, Copy, Globe, Landmark, Loader2, Lock } from 'lucide-react'
import { toast } from 'sonner'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import type { AgentVisibilityScope } from '../types/agent'
import {
  SHARE_TIER_META,
  getAgentShareLink,
  resolveShareTier,
  shareTierToConfig,
  type AgentShareConfig,
  type AgentShareTier,
} from '../utils/agent-visibility'

const TIER_ICONS: Record<AgentShareTier, React.ReactNode> = {
  private: <Lock className="h-4 w-4" />,
  organization: <Building2 className="h-4 w-4" />,
  link: <Globe className="h-4 w-4" />,
}

const TIER_ORDER: AgentShareTier[] = ['private', 'organization', 'link']

interface AgentVisibilityDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  agentUUID: string
  currentScope: AgentVisibilityScope
  currentIsPublic: boolean
  isSuperAdmin: boolean
  isSaving: boolean
  /** 选择结果回传父级；父级负责比对是否有变化、发起保存并在成功后关弹窗 */
  onConfirm: (config: AgentShareConfig) => void
  variant?: 'post-create' | 'manage'
}

export function AgentVisibilityDialog({
  open,
  onOpenChange,
  agentUUID,
  currentScope,
  currentIsPublic,
  isSuperAdmin,
  isSaving,
  onConfirm,
  variant = 'manage',
}: AgentVisibilityDialogProps) {
  const [selectedTier, setSelectedTier] = useState<AgentShareTier | null>(null)
  const [initialTier, setInitialTier] = useState<AgentShareTier | null>(null)
  const [copied, setCopied] = useState(false)

  // 每次打开时从当前字段值同步选中档位。
  // platform 且未开链接时不预选：三档没有一档能如实代表「平台公用」，
  // 折叠成「组织内可见」会让超管「打开就点保存」静默降级平台档
  useEffect(() => {
    if (open) {
      const tier =
        currentScope === 'platform' && !currentIsPublic
          ? null
          : resolveShareTier(currentScope, currentIsPublic)
      setSelectedTier(tier)
      setInitialTier(tier)
      setCopied(false)
    }
  }, [open, currentScope, currentIsPublic])

  // platform 是超管设的平台公用档，非超管不能通过快捷档位改动 scope（后端也会拒绝）
  const platformLocked = currentScope === 'platform' && !isSuperAdmin

  const shareLink = getAgentShareLink(agentUUID)

  const handleConfirmClick = () => {
    // 未选或未变更 → 视为无操作直接关闭；非超管在 platform 档上只有 link 是有效变更
    if (!selectedTier || selectedTier === initialTier) {
      onOpenChange(false)
      return
    }
    if (platformLocked && selectedTier !== 'link') {
      onOpenChange(false)
      return
    }
    onConfirm(shareTierToConfig(selectedTier, currentScope))
  }

  const handleCopyLink = async () => {
    if (!shareLink) return
    if (await copyText(shareLink)) {
      setCopied(true)
      toast.success('链接已复制到剪贴板')
      setTimeout(() => setCopied(false), 2000)
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        // 保存进行中不允许经 ESC / 遮罩关闭，与「取消」按钮的 disabled 保持一致
        if (!next && isSaving) return
        onOpenChange(next)
      }}
    >
      <DialogContent className="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>
            {variant === 'post-create' ? '创建成功，设置谁可以访问' : '分享设置'}
          </DialogTitle>
          <DialogDescription>
            {variant === 'post-create'
              ? '默认组织内可见，之后也可以随时在这里调整。'
              : '控制这个智能体对谁可见、谁能对话。'}
          </DialogDescription>
        </DialogHeader>

        {currentScope === 'platform' && (
          <div className="flex items-start gap-2 rounded-md border bg-muted/50 px-3 py-2 text-xs text-muted-foreground">
            <Landmark className="mt-0.5 h-3.5 w-3.5 shrink-0" />
            <span>
              {isSuperAdmin
                ? '该智能体当前为平台公用（所有组织可见）。选择下方档位会调整可见范围。'
                : '该智能体已由平台管理员设为平台公用，可见范围仅超级管理员可调整；你仍可在此开启公开链接，关闭链接请到「Agent 设置」。'}
            </span>
          </div>
        )}

        <RadioGroup
          value={selectedTier ?? ''}
          onValueChange={(value) => setSelectedTier(value as AgentShareTier)}
          className="gap-2"
        >
          {TIER_ORDER.map((tier) => {
            const disabled = platformLocked && tier !== 'link'
            return (
              <label
                key={tier}
                className={cn(
                  'flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors',
                  selectedTier === tier
                    ? 'border-primary bg-primary/5'
                    : 'hover:bg-muted/60',
                  disabled && 'cursor-not-allowed opacity-50 hover:bg-transparent'
                )}
              >
                <RadioGroupItem value={tier} disabled={disabled} className="mt-0.5" />
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="flex items-center gap-1.5 text-sm font-medium">
                    {TIER_ICONS[tier]}
                    {SHARE_TIER_META[tier].label}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {SHARE_TIER_META[tier].description}
                  </span>
                </div>
              </label>
            )
          })}
        </RadioGroup>

        {selectedTier === 'link' && shareLink && (
          <div className="space-y-1.5">
            <div className="flex items-center gap-2">
              <Input readOnly value={shareLink} className="h-8 bg-muted text-xs" />
              {/* 未保存前复制会散发死链（is_public 还是 false），持久化后才放开 */}
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="h-8 shrink-0"
                disabled={!currentIsPublic}
                onClick={handleCopyLink}
              >
                {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                复制
              </Button>
            </div>
            {!currentIsPublic && (
              <p className="text-xs text-muted-foreground">
                保存后链接才会生效，届时可在此复制。
              </p>
            )}
          </div>
        )}

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            disabled={isSaving}
            onClick={() => onOpenChange(false)}
          >
            {variant === 'post-create' ? '暂不设置' : '取消'}
          </Button>
          <Button type="button" disabled={isSaving} onClick={handleConfirmClick}>
            {isSaving && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
