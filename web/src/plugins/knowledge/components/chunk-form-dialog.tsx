import { useEffect, useMemo, useRef, useState, type ClipboardEvent, type DragEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Eye, Loader2, PencilLine, UploadCloud } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { cn } from '@/lib/utils'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { createChunk, updateChunk } from '../api'
import type { ChunkResponse } from '../types'
import { AttachmentRichText, parseAttachmentContent } from './attachment-rich-text'
import {
  AttachmentUploadToolbar,
  detectAttachmentType,
  uploadAttachmentsAndInsert,
  type AttachmentUploadProgress,
} from './attachment-upload-toolbar'

/** 与后端 chunkContentMaxRunes 保持一致 */
const CHUNK_CONTENT_MAX = 10000

interface ChunkFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  knowledgeBaseID: number
  documentID: number
  chunk?: ChunkResponse | null
  onSuccess: () => void
}

export function ChunkFormDialog({
  open,
  onOpenChange,
  knowledgeBaseID,
  documentID,
  chunk,
  onSuccess,
}: ChunkFormDialogProps) {
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const dragDepthRef = useRef(0)
  const [content, setContent] = useState('')
  const [mode, setMode] = useState<'edit' | 'preview'>('edit')
  const [isDragging, setIsDragging] = useState(false)
  const [isUploadingAttachment, setIsUploadingAttachment] = useState(false)
  const [dropProgress, setDropProgress] = useState<AttachmentUploadProgress | null>(null)
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const isEditMode = !!chunk

  useEffect(() => {
    if (open) {
      setContent(chunk?.content || '')
      setMode('edit')
      dragDepthRef.current = 0
      setIsDragging(false)
    }
  }, [chunk, open])

  const createChunkMutation = useMutation({
    mutationFn: createChunk,
    onSuccess: () => {
      toast.success('知识块添加成功')
      setContent('')
      onSuccess()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '知识块添加失败')
    },
  })

  const updateChunkMutation = useMutation({
    mutationFn: updateChunk,
    onSuccess: () => {
      toast.success('知识块更新成功')
      onSuccess()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '知识块更新失败')
    },
  })

  const isSubmitting = createChunkMutation.isPending || updateChunkMutation.isPending
  const contentLength = content.length
  const isOverLimit = contentLength > CHUNK_CONTENT_MAX
  const isDirty = content.trim() !== (chunk?.content || '').trim()

  const attachmentSummary = useMemo(() => {
    const nodes = parseAttachmentContent(content)
    const counts = { image: 0, video: 0, file: 0 }
    let plainTextLength = 0

    for (const node of nodes) {
      if (node.type === 'text') {
        plainTextLength += node.value.trim().length
      } else {
        counts[node.type]++
      }
    }

    const parts: string[] = []
    if (counts.image) parts.push(`${counts.image} 张图片`)
    if (counts.video) parts.push(`${counts.video} 个视频`)
    if (counts.file) parts.push(`${counts.file} 个文件`)

    return {
      label: parts.join(' · '),
      hasAttachment: parts.length > 0,
      plainTextLength,
    }
  }, [content])

  // 附件多但文字少时，语义向量几乎没有可用信息，提示补充描述
  const needsDescriptionHint =
    attachmentSummary.hasAttachment && attachmentSummary.plainTextLength < 10

  const insertContentAtCursor = (textToInsert: string) => {
    const textarea = textareaRef.current

    setContent((prev) => {
      const start = textarea?.selectionStart ?? prev.length
      const end = textarea?.selectionEnd ?? prev.length
      // 附件标签独占一行，避免和正文黏连
      const needsLeadingNewline = start > 0 && prev[start - 1] !== '\n'
      const insertion = `${needsLeadingNewline ? '\n' : ''}${textToInsert}`
      const next = `${prev.slice(0, start)}${insertion}${prev.slice(end)}`

      if (textarea) {
        requestAnimationFrame(() => {
          const nextCursor = start + insertion.length
          textarea.focus()
          textarea.setSelectionRange(nextCursor, nextCursor)
        })
      }

      return next
    })
  }

  const uploadDroppedFiles = async (files: File[]) => {
    // isUploadingAttachment 兜底互斥：工具栏与拖拽/粘贴两条上传链不允许并发，
    // 否则先结束的一方会提前解锁保存按钮
    if (!files.length || isSubmitting || isUploadingAttachment) {
      return
    }

    setMode('edit')
    setIsUploadingAttachment(true)
    const { success } = await uploadAttachmentsAndInsert(
      files,
      detectAttachmentType,
      insertContentAtCursor,
      setDropProgress
    )
    setIsUploadingAttachment(false)

    if (success > 0) {
      toast.success(files.length > 1 ? `${success} 个附件已插入内容` : '附件已插入内容')
    }
  }

  const handleDragEnter = (event: DragEvent<HTMLDivElement>) => {
    if (!event.dataTransfer.types.includes('Files')) {
      return
    }
    event.preventDefault()
    dragDepthRef.current++
    setIsDragging(true)
  }

  const handleDragLeave = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1)
    if (dragDepthRef.current === 0) {
      setIsDragging(false)
    }
  }

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    dragDepthRef.current = 0
    setIsDragging(false)
    void uploadDroppedFiles(Array.from(event.dataTransfer.files ?? []))
  }

  const handlePaste = (event: ClipboardEvent<HTMLTextAreaElement>) => {
    const files = Array.from(event.clipboardData?.files ?? [])
    if (!files.length) {
      return
    }
    event.preventDefault()
    void uploadDroppedFiles(files)
  }

  const handleSubmit = () => {
    const trimmedContent = content.trim()
    if (!trimmedContent) {
      toast.error('请输入知识块内容')
      return
    }

    if (isOverLimit) {
      toast.error(`内容超出 ${CHUNK_CONTENT_MAX} 字上限，请精简后再保存`)
      return
    }

    if (isUploadingAttachment) {
      toast.error('附件上传中，请稍候')
      return
    }

    if (isEditMode && chunk) {
      updateChunkMutation.mutate({
        ID: chunk.ID,
        content: trimmedContent,
      })
      return
    }

    createChunkMutation.mutate({
      knowledgeBaseID,
      documentID,
      content: trimmedContent,
    })
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (nextOpen) {
      onOpenChange(true)
      return
    }

    if (isSubmitting || isUploadingAttachment) {
      toast.info(isUploadingAttachment ? '附件上传中，请稍候再关闭' : '正在保存，请稍候')
      return
    }

    if (isDirty && content.trim()) {
      void confirm({
        title: '放弃未保存的内容？',
        description: '当前编辑的知识块内容尚未保存，关闭后将丢失。',
        confirmText: '放弃并关闭',
        cancelText: '继续编辑',
        variant: 'destructive',
      }).then((confirmed) => {
        if (confirmed) {
          setContent('')
          onOpenChange(false)
        }
      })
      return
    }

    setContent('')
    onOpenChange(false)
  }

  const handleKeyDown = (event: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault()
      handleSubmit()
    }
  }

  return (
    <Sheet open={open} onOpenChange={handleOpenChange}>
      <SheetContent className="flex flex-col gap-0 sm:max-w-[680px]">
        <SheetHeader className="border-b px-4 py-4">
          <SheetTitle>
            {isEditMode ? `编辑知识块 #${chunk?.ID}` : '新增知识块'}
          </SheetTitle>
          <SheetDescription>
            录入文本，或上传 / 拖拽 / 粘贴附件自动插入
            <code className="mx-1 rounded bg-muted px-1 py-0.5 text-xs">{'<图片>链接</图片>'}</code>
            标签；保存后自动向量化，供语义检索召回。
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 space-y-3 overflow-y-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <Label htmlFor="chunk-content">知识块内容</Label>
            <div className="flex items-center gap-0.5 rounded-md bg-muted p-0.5">
              <button
                type="button"
                className={cn(
                  'flex items-center gap-1 rounded px-2 py-1 text-xs transition-colors',
                  mode === 'edit'
                    ? 'bg-background text-foreground shadow-sm'
                    : 'text-muted-foreground hover:text-foreground'
                )}
                onClick={() => setMode('edit')}
              >
                <PencilLine className="h-3 w-3" />
                编辑
              </button>
              <button
                type="button"
                className={cn(
                  'flex items-center gap-1 rounded px-2 py-1 text-xs transition-colors',
                  mode === 'preview'
                    ? 'bg-background text-foreground shadow-sm'
                    : 'text-muted-foreground hover:text-foreground'
                )}
                onClick={() => setMode('preview')}
              >
                <Eye className="h-3 w-3" />
                预览
              </button>
            </div>
          </div>

          <div
            className={cn(
              'relative overflow-hidden rounded-lg border transition-colors',
              mode === 'edit' && 'focus-within:border-ring focus-within:ring-1 focus-within:ring-ring/30',
              isDragging && 'border-primary ring-1 ring-primary/40'
            )}
            onDragEnter={handleDragEnter}
            onDragOver={(event) => event.preventDefault()}
            onDragLeave={handleDragLeave}
            onDrop={handleDrop}
          >
            {mode === 'edit' ? (
              <>
                <AttachmentUploadToolbar
                  className="border-b bg-muted/30"
                  disabled={isSubmitting || isUploadingAttachment}
                  onInsert={insertContentAtCursor}
                  onUploadingChange={setIsUploadingAttachment}
                />
                <Textarea
                  id="chunk-content"
                  ref={textareaRef}
                  rows={14}
                  value={content}
                  onChange={(event) => setContent(event.target.value)}
                  onPaste={handlePaste}
                  onKeyDown={handleKeyDown}
                  placeholder={
                    '请输入知识块内容…\n\n也可以直接拖拽或粘贴图片 / 视频 / 文件到这里，上传后自动插入附件标签'
                  }
                  disabled={isSubmitting}
                  className="min-h-[280px] resize-y rounded-none border-0 shadow-none focus-visible:ring-0"
                />
                <div className="flex items-center justify-between border-t bg-muted/20 px-3 py-1.5 text-xs text-muted-foreground">
                  <span className="flex items-center gap-1.5">
                    {dropProgress ? (
                      <>
                        <Loader2 className="h-3 w-3 animate-spin" />
                        上传中 {dropProgress.total > 1 ? `${dropProgress.index}/${dropProgress.total} · ` : ''}
                        {dropProgress.percent}%
                      </>
                    ) : (
                      attachmentSummary.label || '暂无附件'
                    )}
                  </span>
                  <span className={cn(isOverLimit && 'font-medium text-destructive')}>
                    {contentLength} / {CHUNK_CONTENT_MAX}
                  </span>
                </div>
              </>
            ) : (
              <div className="min-h-[280px] px-4 py-3">
                {content.trim() ? (
                  <AttachmentRichText content={content} />
                ) : (
                  <p className="py-10 text-center text-sm text-muted-foreground">
                    暂无内容，切回「编辑」开始录入
                  </p>
                )}
              </div>
            )}

            {isDragging && (
              <div className="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-background/90">
                <UploadCloud className="h-8 w-8 text-primary" />
                <p className="text-sm font-medium text-primary">松开即可上传附件</p>
              </div>
            )}
          </div>

          {needsDescriptionHint && (
            <p className="text-xs text-amber-600 dark:text-amber-500">
              当前知识块几乎只有附件，建议补充文字说明，否则语义检索很难命中该知识块。
            </p>
          )}
        </div>

        <div className="flex items-center justify-between gap-2 border-t px-4 py-3">
          <span className="hidden text-xs text-muted-foreground sm:block">
            {navigator.platform.toUpperCase().includes('MAC') ? '⌘' : 'Ctrl'} + Enter 快速保存
          </span>
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => handleOpenChange(false)}
              disabled={isSubmitting}
            >
              取消
            </Button>
            <Button
              type="button"
              onClick={handleSubmit}
              disabled={isSubmitting || isUploadingAttachment || isOverLimit || !content.trim()}
            >
              {isSubmitting ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  保存中...
                </>
              ) : isUploadingAttachment ? (
                '附件上传中…'
              ) : isEditMode ? (
                '保存修改'
              ) : (
                '保存知识块'
              )}
            </Button>
          </div>
        </div>
      </SheetContent>

      <ConfirmDialog />
    </Sheet>
  )
}
