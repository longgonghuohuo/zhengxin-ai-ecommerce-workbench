import { useState, useRef, useCallback } from 'react'
import { Button } from '@/components/ui/button'
import { ChevronLeft, ChevronRight, Upload, X, Loader2 } from 'lucide-react'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'

export interface ImageItem {
  id: string
  url: string
  isUploading?: boolean
  /** 同一批本地文件去重用；服务端 URL 仍会再次去重校验。 */
  fingerprint?: string
}

interface MultiImageUploaderProps {
  images: ImageItem[]
  onImagesChange: (images: ImageItem[]) => void
  maxCount?: number
  pathPrefix?: string
  className?: string
  label?: string
  showOrder?: boolean
  acceptedMimeTypes?: string[]
  maxFileSizeMB?: number
}

export const MultiImageUploader = ({
  images,
  onImagesChange,
  maxCount = 5,
  pathPrefix = 'ai-image',
  className,
  label = '参考图片',
  showOrder = false,
  acceptedMimeTypes,
  maxFileSizeMB,
}: MultiImageUploaderProps) => {
  const [isDragging, setIsDragging] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const imagesRef = useRef(images)
  imagesRef.current = images

  const uploadFile = useCallback(
    async (file: File): Promise<string | null> => {
      try {
        return await uploadFileDirectlyToQiniu(file, pathPrefix)
      } catch (error) {
        console.warn('[ai-image-gen] 上传参考图片失败:', error)
        return null
      }
    },
    [pathPrefix]
  )

  const handleFiles = useCallback(
    async (fileList: FileList) => {
      const existingFingerprints = new Set(
        imagesRef.current
          .map((image) => image.fingerprint)
          .filter((fingerprint): fingerprint is string => Boolean(fingerprint))
      )
      const batchFingerprints = new Set<string>()
      const incomingFiles = Array.from(fileList)
      const allowedTypes = acceptedMimeTypes ? new Set(acceptedMimeTypes) : null
      const maxBytes = maxFileSizeMB ? maxFileSizeMB * 1024 * 1024 : null
      if (
        incomingFiles.some(
          (file) =>
            !file.type.startsWith('image/') || (allowedTypes && !allowedTypes.has(file.type))
        )
      ) {
        toast.error(acceptedMimeTypes ? '仅支持 JPG、PNG、WEBP 图片' : '请选择图片文件')
      }
      if (maxBytes && incomingFiles.some((file) => file.size > maxBytes)) {
        toast.error(`单张图片不能超过 ${maxFileSizeMB} MB`)
      }

      const files = incomingFiles.filter((file) => {
        if (!file.type.startsWith('image/') || (allowedTypes && !allowedTypes.has(file.type)))
          return false
        if (maxBytes && file.size > maxBytes) return false
        const fingerprint = `${file.name}:${file.size}:${file.lastModified}`
        if (existingFingerprints.has(fingerprint) || batchFingerprints.has(fingerprint))
          return false
        batchFingerprints.add(fingerprint)
        return true
      })
      if (files.length === 0) return

      const currentImages = imagesRef.current
      const remaining = maxCount - currentImages.length
      if (remaining <= 0) {
        toast.error(`最多上传 ${maxCount} 张图片`)
        return
      }

      const filesToUpload = files.slice(0, remaining)
      const tempImages: ImageItem[] = filesToUpload.map((f) => ({
        id: `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
        url: URL.createObjectURL(f),
        isUploading: true,
        fingerprint: `${f.name}:${f.size}:${f.lastModified}`,
      }))

      let updatedImages = [...currentImages, ...tempImages]
      onImagesChange(updatedImages)

      for (let i = 0; i < filesToUpload.length; i++) {
        const uploadedUrl = await uploadFile(filesToUpload[i])
        // 预览用的 blob URL 已被真实 URL 取代或丢弃，及时回收避免内存泄漏
        URL.revokeObjectURL(tempImages[i].url)
        if (uploadedUrl) {
          updatedImages = imagesRef.current.map((img) =>
            img.id === tempImages[i].id ? { ...img, url: uploadedUrl, isUploading: false } : img
          )
          onImagesChange(updatedImages)
        } else {
          updatedImages = imagesRef.current.filter((img) => img.id !== tempImages[i].id)
          onImagesChange(updatedImages)
          toast.error('图片上传失败')
        }
      }
    },
    [acceptedMimeTypes, maxCount, maxFileSizeMB, onImagesChange, uploadFile]
  )

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files.length > 0) {
      handleFiles(e.target.files)
    }
    e.target.value = ''
  }

  const handleDrop = useCallback(
    (e: React.DragEvent<HTMLDivElement>) => {
      e.preventDefault()
      e.stopPropagation()
      setIsDragging(false)
      if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
        handleFiles(e.dataTransfer.files)
      }
    },
    [handleFiles]
  )

  const removeImage = (id: string) => {
    const target = images.find((img) => img.id === id)
    if (target?.url.startsWith('blob:')) URL.revokeObjectURL(target.url)
    onImagesChange(images.filter((img) => img.id !== id))
  }

  const clearAll = () => {
    images.forEach((img) => {
      if (img.url.startsWith('blob:')) URL.revokeObjectURL(img.url)
    })
    onImagesChange([])
  }

  const moveImage = (index: number, offset: -1 | 1) => {
    const target = index + offset
    if (target < 0 || target >= images.length) return
    const next = [...images]
    ;[next[index], next[target]] = [next[target], next[index]]
    onImagesChange(next)
  }

  const canAddMore = images.length < maxCount

  return (
    <div className={cn('space-y-3', className)}>
      <div className="flex items-center justify-between">
        <span className="text-xs text-muted-foreground">
          {label} ({images.length}/{maxCount})
        </span>
        {images.length > 0 && (
          <Button variant="ghost" size="sm" className="h-6 text-xs px-2" onClick={clearAll}>
            清空
          </Button>
        )}
      </div>

      <div className="grid grid-cols-5 gap-2">
        {images.map((img, index) => (
          <div
            key={img.id}
            className="relative aspect-square rounded-md overflow-hidden border bg-muted group"
          >
            <img
              src={img.url}
              alt=""
              className={cn('w-full h-full object-cover', img.isUploading && 'opacity-50')}
            />
            {showOrder && (
              <span className="absolute left-1 top-1 rounded bg-black/65 px-1.5 py-0.5 text-[10px] font-medium text-white">
                #{index + 1}
              </span>
            )}
            {img.isUploading && (
              <div className="absolute inset-0 flex items-center justify-center">
                <Loader2 className="h-5 w-5 animate-spin text-primary" />
              </div>
            )}
            {!img.isUploading && (
              <button
                type="button"
                onClick={() => removeImage(img.id)}
                className="absolute top-1 right-1 p-0.5 bg-black/60 rounded-full text-white opacity-0 group-hover:opacity-100 hover:bg-destructive transition-all"
                aria-label={`移除第 ${index + 1} 张${label}`}
                title="移除"
              >
                <X className="h-3 w-3" />
              </button>
            )}
            {showOrder && !img.isUploading && images.length > 1 && (
              <div className="absolute inset-x-1 bottom-1 flex justify-center gap-1">
                <button
                  type="button"
                  onClick={() => moveImage(index, -1)}
                  disabled={index === 0}
                  className="rounded bg-black/65 p-0.5 text-white disabled:opacity-30"
                  aria-label={`将第 ${index + 1} 张图片前移`}
                  title="前移"
                >
                  <ChevronLeft className="h-3 w-3" />
                </button>
                <button
                  type="button"
                  onClick={() => moveImage(index, 1)}
                  disabled={index === images.length - 1}
                  className="rounded bg-black/65 p-0.5 text-white disabled:opacity-30"
                  aria-label={`将第 ${index + 1} 张图片后移`}
                  title="后移"
                >
                  <ChevronRight className="h-3 w-3" />
                </button>
              </div>
            )}
          </div>
        ))}

        {canAddMore && (
          <div
            onDrop={handleDrop}
            onDragOver={(e) => {
              e.preventDefault()
              setIsDragging(true)
            }}
            onDragLeave={(e) => {
              e.preventDefault()
              setIsDragging(false)
            }}
            onClick={() => fileInputRef.current?.click()}
            role="button"
            tabIndex={0}
            onKeyDown={(event) => {
              if (event.key === 'Enter' || event.key === ' ') fileInputRef.current?.click()
            }}
            aria-label={`添加${label}`}
            className={cn(
              'aspect-square rounded-md border-2 border-dashed flex items-center justify-center cursor-pointer transition-colors',
              isDragging ? 'border-primary bg-primary/10' : 'border-border hover:border-primary/50'
            )}
          >
            <Upload className="h-5 w-5 text-muted-foreground" />
            <input
              ref={fileInputRef}
              type="file"
              className="hidden"
              onChange={handleFileChange}
              accept={acceptedMimeTypes?.join(',') ?? 'image/*'}
              multiple
            />
          </div>
        )}
      </div>
    </div>
  )
}
