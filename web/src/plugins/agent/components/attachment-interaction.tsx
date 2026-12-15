import type { ReactNode } from 'react'
import { Copy, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuTrigger } from '@/components/ui/context-menu'
import { attachmentReference, writeAttachmentDrag, type AttachmentReference } from '../utils/attachment-transfer'
import { copyAttachment } from '../utils/attachment-clipboard'

export function AttachmentInteraction({ attachment, children, onRemove, disabled = false }: {
  attachment: AttachmentReference
  children: ReactNode
  onRemove?: () => void
  disabled?: boolean
}) {
  const valid = !disabled && attachmentReference(attachment)
  return <ContextMenu>
    <ContextMenuTrigger asChild disabled={!valid}>
      <div className="inline-flex max-w-full" draggable={!!valid}
        onContextMenu={event => event.stopPropagation()}
        onDragStart={event => {
          event.stopPropagation()
          if (!valid) { event.preventDefault(); return }
          writeAttachmentDrag(event.dataTransfer, valid)
        }}>
        {children}
      </div>
    </ContextMenuTrigger>
    <ContextMenuContent onClick={event => event.stopPropagation()}>
      <ContextMenuItem onSelect={() => {
        void copyAttachment(attachment).then(result => {
          toast.success(result === 'image' ? '图片已复制，可粘贴到聊天框或其他应用' : '附件已复制，可粘贴到其他聊天框')
        }).catch(error => {
          console.warn('[attachment-copy] Copy failed', error)
          toast.error(error instanceof Error ? error.message : '复制失败，请重试')
        })
      }}><Copy className="mr-2 h-4 w-4" />{attachment.type.startsWith('image/') ? '复制图片' : '复制文件'}</ContextMenuItem>
      {onRemove && <ContextMenuItem onSelect={onRemove}><Trash2 className="mr-2 h-4 w-4" />移除附件</ContextMenuItem>}
    </ContextMenuContent>
  </ContextMenu>
}
