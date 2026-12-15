import { useMemo, useState } from 'react'
import { ImageOff } from 'lucide-react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'
import type { AuditMessage } from '../types'
import {
  extractAuditMessageContent,
  type AuditImage,
} from '../utils/audit-message-content'

export function AuditMessageBody({ message }: { message: AuditMessage }) {
  const { text, images } = useMemo(() => extractAuditMessageContent(message), [message])
  const [preview, setPreview] = useState<AuditImage | null>(null)
  const [failedURLs, setFailedURLs] = useState<Set<string>>(() => new Set())

  return (
    <>
      {text && <div className="whitespace-pre-wrap">{text}</div>}
      {images.length > 0 && (
        <div
          className={cn(
            'mt-2 grid gap-2',
            images.length === 1 ? 'grid-cols-1' : 'grid-cols-2'
          )}
        >
          {images.map((image) =>
            failedURLs.has(image.url) ? (
              <div
                key={image.url}
                className="flex aspect-square max-w-52 flex-col items-center justify-center gap-2 rounded-lg border bg-muted/40 p-3 text-center text-xs text-muted-foreground"
              >
                <ImageOff className="h-5 w-5" />
                <span>图片加载失败</span>
              </div>
            ) : (
              <button
                key={image.url}
                type="button"
                className="aspect-square max-w-52 overflow-hidden rounded-lg border bg-muted text-left transition-opacity hover:opacity-90"
                onClick={() => setPreview(image)}
              >
                <img
                  src={image.url}
                  alt={image.alt}
                  loading="lazy"
                  referrerPolicy="no-referrer"
                  className="h-full w-full object-cover"
                  onError={() => {
                    setFailedURLs((current) => {
                      const next = new Set(current)
                      next.add(image.url)
                      return next
                    })
                  }}
                />
              </button>
            )
          )}
        </div>
      )}
      {!text && images.length === 0 && <span className="opacity-60">无可显示内容</span>}

      <Dialog open={Boolean(preview)} onOpenChange={(open) => !open && setPreview(null)}>
        <DialogContent className="max-w-5xl bg-background/95 p-2" showCloseButton>
          <DialogTitle className="sr-only">图片预览</DialogTitle>
          <DialogDescription className="sr-only">查看会话审计中的原始图片</DialogDescription>
          {preview && (
            <img
              src={preview.url}
              alt={`${preview.alt}预览`}
              referrerPolicy="no-referrer"
              className="max-h-[85dvh] w-full rounded-md object-contain"
            />
          )}
        </DialogContent>
      </Dialog>
    </>
  )
}
