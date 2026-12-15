import { useId, useRef, useState } from 'react'
import { Ellipsis, Pencil, Share2, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useDeleteConversation, useRenameConversation } from '../hooks'
import type { AnalysisSession, MemberKey, TeamScope } from '../types'

export function ConversationActions({
  scope,
  memberKey,
  session,
  onShare,
  onDeleted,
}: {
  scope: TeamScope
  memberKey: MemberKey
  session: AnalysisSession
  onShare: () => void
  onDeleted: (memberKey: MemberKey, sessionID: string) => void
}) {
  const [editing, setEditing] = useState(false)
  const [title, setTitle] = useState('')
  const inputID = useId()
  const locked = useRef(false)
  const rename = useRenameConversation()
  const remove = useDeleteConversation()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const label = session.title || '未命名对话'
  const target = { scope, memberKey, sessionID: session.sessionID }
  const pending = rename.isPending || remove.isPending

  async function save() {
    if (!title.trim() || locked.current) return
    locked.current = true
    try {
      await rename.mutateAsync({ ...target, title: title.trim() })
      setEditing(false)
    } catch (error) {
      console.warn('[operations-analysis] 保留重命名输入', target.sessionID, error)
    } finally {
      locked.current = false
    }
  }
  async function deleteConversation() {
    if (locked.current) return
    locked.current = true
    try {
      if (
        !(await confirm({
          title: `删除“${label}”？`,
          description: '删除后，这段对话将从历史记录中移除。请确认已保存需要的内容。',
          confirmText: '删除对话',
          variant: 'destructive',
        }))
      )
        return
      await remove.mutateAsync(target)
      onDeleted(memberKey, session.sessionID)
    } catch (error) {
      console.warn('[operations-analysis] 保留删除失败的对话', target.sessionID, error)
    } finally {
      locked.current = false
    }
  }
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            type="button"
            size="icon"
            variant="ghost"
            disabled={pending}
            className="mr-1 size-7 shrink-0 text-muted-foreground"
            aria-label={`对话操作 ${label}`}
          >
            <Ellipsis />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuGroup>
            <DropdownMenuItem
              onSelect={() => {
                setTitle(session.title || '')
                setEditing(true)
              }}
            >
              <Pencil />
              重命名
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={onShare}>
              <Share2 />
              分享
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" onSelect={() => void deleteConversation()}>
            <Trash2 />
            删除
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Dialog
        open={editing}
        onOpenChange={(open) => {
          if (!pending) setEditing(open)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>重命名对话</DialogTitle>
            <DialogDescription>为这段对话设置一个方便查找的名称。</DialogDescription>
          </DialogHeader>
          <form
            onSubmit={(event) => {
              event.preventDefault()
              void save()
            }}
          >
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor={inputID}>对话名称</FieldLabel>
                <Input
                  id={inputID}
                  value={title}
                  disabled={pending}
                  onChange={(event) => setTitle(event.target.value)}
                  autoFocus
                />
              </Field>
            </FieldGroup>
            <DialogFooter className="mt-4">
              <Button
                type="button"
                variant="outline"
                disabled={pending}
                onClick={() => setEditing(false)}
              >
                取消
              </Button>
              <Button type="submit" disabled={pending || !title.trim()}>
                {rename.isPending ? '保存中…' : '保存'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <ConfirmDialog />
    </>
  )
}
