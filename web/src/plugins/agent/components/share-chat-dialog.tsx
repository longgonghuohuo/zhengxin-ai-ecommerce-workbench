import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Lock, Globe, Check, Copy, Loader2 } from 'lucide-react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { createSessionShare } from '../api'

interface ShareChatDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  sessionId: string
}

// 分享对话弹窗（参考 Claude「Share chat」）：保持私密 / 创建公开链接 → 生成分享链接并复制。
export function ShareChatDialog({ open, onOpenChange, sessionId }: ShareChatDialogProps) {
  const [mode, setMode] = useState<'private' | 'public'>('private')
  const [shareUrl, setShareUrl] = useState<string>('')

  const resolveFullUrl = (url: string) =>
    url.startsWith('http') ? url : `${window.location.origin}${url.startsWith('/') ? '' : '/'}${url}`

  const createMutation = useMutation({
    mutationFn: () => createSessionShare({ sessionID: sessionId, shareType: 'public' }),
    onSuccess: (item) => {
      const full = resolveFullUrl(item.shareURL || '')
      setShareUrl(full)
      copyText(full).then((ok) =>
        ok ? toast.success('分享链接已复制') : toast.success('分享链接已生成')
      )
    },
    onError: (e: unknown) =>
      toast.error(e instanceof Error ? e.message : '创建分享链接失败'),
  })

  // 关闭时重置内部状态，下次打开回到初始
  const handleOpenChange = (v: boolean) => {
    if (!v) {
      setMode('private')
      setShareUrl('')
    }
    onOpenChange(v)
  }

  const copyLink = () => {
    if (!shareUrl) return
    copyText(shareUrl).then((ok) =>
      ok ? toast.success('已复制') : toast.error('复制失败')
    )
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-[460px]">
        <DialogHeader>
          <DialogTitle className="text-xl">分享对话</DialogTitle>
          <DialogDescription>仅会分享到当前这条消息为止的内容。</DialogDescription>
        </DialogHeader>

        <div className="space-y-2 py-1">
          {/* 保持私密 */}
          <button
            type="button"
            onClick={() => setMode('private')}
            className={cn(
              'flex w-full items-center gap-3 rounded-lg border p-3 text-left transition-colors',
              mode === 'private' ? 'border-primary bg-primary/5' : 'border-border hover:bg-accent'
            )}
          >
            <Lock className="size-5 shrink-0 text-muted-foreground" />
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium">保持私密</p>
              <p className="text-xs text-muted-foreground">仅你本人可访问</p>
            </div>
            {mode === 'private' && <Check className="size-5 shrink-0 text-primary" />}
          </button>

          {/* 创建公开链接 */}
          <button
            type="button"
            onClick={() => setMode('public')}
            className={cn(
              'flex w-full items-center gap-3 rounded-lg border p-3 text-left transition-colors',
              mode === 'public' ? 'border-primary bg-primary/5' : 'border-border hover:bg-accent'
            )}
          >
            <Globe className="size-5 shrink-0 text-muted-foreground" />
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium">创建公开链接</p>
              <p className="text-xs text-muted-foreground">任何拿到链接的人都可查看</p>
            </div>
            {mode === 'public' && <Check className="size-5 shrink-0 text-primary" />}
          </button>
        </div>

        {/* 已生成的分享链接 */}
        {shareUrl && (
          <div className="flex items-center gap-2">
            <Input readOnly value={shareUrl} className="flex-1 text-xs" onFocus={(e) => e.target.select()} />
            <Button type="button" variant="outline" size="icon" onClick={copyLink} title="复制链接">
              <Copy className="size-4" />
            </Button>
          </div>
        )}

        <p className="text-xs text-muted-foreground">
          请勿在未经许可的情况下分享个人信息或第三方内容。
        </p>

        <DialogFooter>
          {mode === 'private' ? (
            <Button variant="outline" onClick={() => handleOpenChange(false)}>
              完成
            </Button>
          ) : shareUrl ? (
            <Button onClick={() => handleOpenChange(false)}>完成</Button>
          ) : (
            <Button onClick={() => createMutation.mutate()} disabled={createMutation.isPending}>
              {createMutation.isPending ? <Loader2 className="mr-2 size-4 animate-spin" /> : null}
              创建分享链接
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
