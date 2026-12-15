import { useEffect, useState } from 'react'
import { Check, Copy, Link2, ShieldCheck, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { BRAND } from '@/config/brand'
import { copyText } from '@/lib/clipboard'
import { useCreateConversationShare, useCreateProjectShare, useRevokeShare } from '../hooks'
import type { MemberKey, ShareItem, TeamScope } from '../types'

type ShareTarget =
  | { scope: 'project'; projectID: number; title: string }
  | {
      scope: 'conversation'
      projectID: number
      memberKey: MemberKey
      sessionID: string
      title: string
    }

export function ShareDialog({
  scope,
  target,
  open,
  onOpenChange,
}: {
  scope: TeamScope
  target: ShareTarget
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const projectShare = useCreateProjectShare()
  const conversationShare = useCreateConversationShare()
  const revoke = useRevokeShare(scope)
  const [share, setShare] = useState<ShareItem | null>(null)
  const [copied, setCopied] = useState(false)
  const [includeConversations, setIncludeConversations] = useState(true)

  useEffect(() => {
    if (!open) {
      setShare(null)
      setCopied(false)
      setIncludeConversations(true)
    }
  }, [open])

  const pending = projectShare.isPending || conversationShare.isPending
  const shareLink = share ? new URL(share.shareURL, window.location.origin).toString() : ''

  function create() {
    if (target.scope === 'project') {
      projectShare.mutate(
        { projectID: target.projectID, includeConversations },
        { onSuccess: setShare }
      )
      return
    }
    conversationShare.mutate(
      {
        projectID: target.projectID,
        memberKey: target.memberKey,
        sessionID: target.sessionID,
      },
      { onSuccess: setShare }
    )
  }

  async function copy() {
    const ok = await copyText(shareLink)
    if (!ok) {
      toast.error('复制失败，请手动复制链接')
      return
    }
    setCopied(true)
    toast.success('分享链接已复制')
  }

  function revokeCurrent() {
    if (!share) return
    revoke.mutate(share.id, {
      onSuccess: () => {
        setShare(null)
        setCopied(false)
      },
    })
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!pending && !revoke.isPending) onOpenChange(next)
      }}
    >
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>分享{target.scope === 'project' ? '整个项目' : '这段对话'}</DialogTitle>
          <DialogDescription>
            {target.scope === 'project'
              ? includeConversations
                ? `将「${target.title}」的小组配置与你自己的聊天记录生成一份快照。`
                : `仅分享「${target.title}」的小组配置，不包含任何聊天记录。`
              : `将「${target.title}」当前已有内容生成一份快照。`}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4 py-2">
          {target.scope === 'project' && (
            <RadioGroup
              aria-label="分享内容"
              value={includeConversations ? 'with-conversations' : 'config-only'}
              onValueChange={(value) => setIncludeConversations(value === 'with-conversations')}
              disabled={pending || !!share}
              className="gap-2"
            >
              <label className="flex items-start gap-3 rounded-lg border p-3 has-[[data-state=checked]]:bg-muted">
                <RadioGroupItem
                  value="with-conversations"
                  aria-label="小组配置和我的聊天记录"
                  className="mt-0.5"
                />
                <span className="space-y-1 text-sm">
                  <span className="block font-medium">小组配置和我的聊天记录</span>
                  <span className="block text-xs leading-5 text-muted-foreground">
                    包含成员配置及你在此项目中的全部聊天记录。
                  </span>
                </span>
              </label>
              <label className="flex items-start gap-3 rounded-lg border p-3 has-[[data-state=checked]]:bg-muted">
                <RadioGroupItem value="config-only" aria-label="仅小组配置" className="mt-0.5" />
                <span className="space-y-1 text-sm">
                  <span className="block font-medium">仅小组配置</span>
                  <span className="block text-xs leading-5 text-muted-foreground">
                    包含项目说明、成员、提示词和模型选择，不含聊天记录及聊天附件。
                  </span>
                </span>
              </label>
            </RadioGroup>
          )}
          <div className="rounded-lg border bg-muted/30 p-4 text-sm leading-6 text-muted-foreground">
            <p className="flex items-center gap-2 font-medium text-foreground">
              <ShieldCheck className="size-4" /> 分享边界
            </p>
            <p className="mt-2">
              链接 7 天内有效，只有已登录的{BRAND.name}
              用户可查看和继承。不包含模型密钥、隐藏推理和工具调用记录。
            </p>
          </div>

          {share ? (
            <div className="space-y-3">
              <label className="text-sm font-medium" htmlFor="operations-share-link">
                分享链接
              </label>
              <div className="flex gap-2">
                <Input id="operations-share-link" readOnly value={shareLink} />
                <Button type="button" variant="outline" onClick={() => void copy()}>
                  {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
                  {copied ? '已复制' : '复制'}
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                有效期至 {new Date(share.expiresAt).toLocaleString('zh-CN')}
              </p>
            </div>
          ) : (
            <div className="flex items-center gap-3 rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
              <Link2 className="size-5 shrink-0" />
              生成后内容即固定，后续修改不会自动更新到该链接。
            </div>
          )}
        </div>

        <DialogFooter className="gap-2 sm:justify-between">
          {share ? (
            <Button
              type="button"
              variant="ghost"
              onClick={revokeCurrent}
              disabled={revoke.isPending}
            >
              <X className="size-4" />
              {revoke.isPending ? '正在撤销…' : '撤销这条链接'}
            </Button>
          ) : (
            <span />
          )}
          <Button
            type="button"
            onClick={share ? () => onOpenChange(false) : create}
            disabled={pending}
          >
            {share ? '完成' : pending ? '正在生成…' : '生成分享链接'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
