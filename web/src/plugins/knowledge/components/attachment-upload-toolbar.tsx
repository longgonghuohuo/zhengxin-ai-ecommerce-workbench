import { useRef, useState, type ChangeEvent } from 'react'
import { Film, ImagePlus, Loader2, Paperclip } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { uploadKnowledgeAttachment } from '../api'

export type AttachmentTagType = 'image' | 'video' | 'file'

const attachmentTagLabelMap: Record<AttachmentTagType, string> = {
  image: '图片',
  video: '视频',
  file: '文件',
}

const attachmentAcceptMap: Record<AttachmentTagType, string> = {
  image: 'image/*',
  video: 'video/*',
  file: '.pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.md,.csv,.zip,.rar,.7z,.mp3,.wav,.aac,.ogg',
}

const attachmentSizeLimitMap: Record<AttachmentTagType, number> = {
  image: 10 * 1024 * 1024,
  video: 200 * 1024 * 1024,
  file: 100 * 1024 * 1024,
}

export const buildAttachmentTag = (type: AttachmentTagType, url: string) =>
  `<${attachmentTagLabelMap[type]}>${url}</${attachmentTagLabelMap[type]}>`

/** 按文件 MIME 推断附件类型（拖拽/粘贴场景使用） */
export const detectAttachmentType = (file: File): AttachmentTagType => {
  if (file.type.startsWith('image/')) {
    return 'image'
  }
  if (file.type.startsWith('video/')) {
    return 'video'
  }
  return 'file'
}

export const validateAttachmentFile = (file: File, type: AttachmentTagType) => {
  if (type === 'image' && !file.type.startsWith('image/')) {
    return `「${file.name}」不是图片文件`
  }

  if (type === 'video' && !file.type.startsWith('video/')) {
    return `「${file.name}」不是视频文件`
  }

  const sizeLimit = attachmentSizeLimitMap[type]
  if (file.size > sizeLimit) {
    return `「${file.name}」超过${attachmentTagLabelMap[type]}大小上限 ${Math.round(sizeLimit / 1024 / 1024)}MB`
  }

  return null
}

export interface AttachmentUploadProgress {
  /** 当前第几个文件（从 1 开始） */
  index: number
  total: number
  percent: number
  fileName: string
}

/**
 * 串行上传一批附件并逐个插入标签。校验失败/上传失败的文件单独 toast，不阻断后续文件。
 * 结束时回调 onProgress(null) 复位进度。
 */
export const uploadAttachmentsAndInsert = async (
  files: File[],
  resolveType: (file: File) => AttachmentTagType,
  onInsert: (tag: string) => void,
  onProgress?: (progress: AttachmentUploadProgress | null) => void
): Promise<{ success: number; failed: number }> => {
  let success = 0
  let failed = 0

  try {
    for (let i = 0; i < files.length; i++) {
      const file = files[i]
      const type = resolveType(file)

      const validationMessage = validateAttachmentFile(file, type)
      if (validationMessage) {
        toast.error(validationMessage)
        failed++
        continue
      }

      onProgress?.({ index: i + 1, total: files.length, percent: 0, fileName: file.name })

      try {
        const result = await uploadKnowledgeAttachment(file, (percent) => {
          onProgress?.({
            index: i + 1,
            total: files.length,
            percent: Math.round(percent),
            fileName: file.name,
          })
        })
        onInsert(buildAttachmentTag(type, result.url))
        success++
      } catch (error: unknown) {
        console.warn('上传附件失败:', file.name, error)
        toast.error(
          error instanceof Error ? `「${file.name}」上传失败: ${error.message}` : `「${file.name}」上传失败`
        )
        failed++
      }
    }
  } finally {
    onProgress?.(null)
  }

  return { success, failed }
}

interface AttachmentUploadToolbarProps {
  disabled?: boolean
  onInsert: (text: string) => void
  className?: string
  /** 上传状态变化回调，供外层在上传期间禁用提交 */
  onUploadingChange?: (uploading: boolean) => void
}

const toolbarButtons: Array<{ type: AttachmentTagType; label: string; icon: typeof ImagePlus }> = [
  { type: 'image', label: '图片', icon: ImagePlus },
  { type: 'video', label: '视频', icon: Film },
  { type: 'file', label: '文件', icon: Paperclip },
]

export function AttachmentUploadToolbar({
  disabled = false,
  onInsert,
  className,
  onUploadingChange,
}: AttachmentUploadToolbarProps) {
  const fileInputRef = useRef<HTMLInputElement | null>(null)
  const [uploadType, setUploadType] = useState<AttachmentTagType>('image')
  const [progress, setProgress] = useState<AttachmentUploadProgress | null>(null)
  const isUploading = progress !== null

  const triggerUpload = (type: AttachmentTagType) => {
    if (disabled || isUploading) {
      return
    }

    setUploadType(type)
    fileInputRef.current?.click()
  }

  const handleUploadChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(event.target.files ?? [])
    event.target.value = ''

    if (!files.length) {
      return
    }

    onUploadingChange?.(true)
    const { success } = await uploadAttachmentsAndInsert(
      files,
      () => uploadType,
      onInsert,
      setProgress
    )
    onUploadingChange?.(false)

    if (success > 0) {
      toast.success(files.length > 1 ? `${success} 个附件已插入内容` : '附件已插入内容')
    }
  }

  return (
    <div className={cn('flex flex-wrap items-center gap-1 px-1.5 py-1', className)}>
      {toolbarButtons.map(({ type, label, icon: Icon }) => (
        <Button
          key={type}
          type="button"
          variant="ghost"
          size="sm"
          className="h-7 gap-1.5 px-2 text-xs text-muted-foreground hover:text-foreground"
          onClick={() => triggerUpload(type)}
          disabled={disabled || isUploading}
        >
          <Icon className="h-3.5 w-3.5" />
          {label}
        </Button>
      ))}

      {progress ? (
        <span className="ml-auto flex items-center gap-1.5 pr-1 text-xs text-muted-foreground">
          <Loader2 className="h-3.5 w-3.5 animate-spin" />
          {progress.total > 1 ? `${progress.index}/${progress.total} · ` : ''}
          {progress.percent}%
        </span>
      ) : (
        <span className="ml-auto hidden pr-1 text-xs text-muted-foreground/70 sm:block">
          支持多选，上传后插入光标位置
        </span>
      )}

      <input
        ref={fileInputRef}
        type="file"
        multiple
        accept={attachmentAcceptMap[uploadType]}
        className="hidden"
        onChange={handleUploadChange}
      />
    </div>
  )
}
