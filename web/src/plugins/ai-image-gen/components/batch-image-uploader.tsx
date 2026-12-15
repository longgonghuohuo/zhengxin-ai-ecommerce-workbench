import { useCallback, useEffect, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import {
  Attachment, AttachmentMedia, AttachmentContent, AttachmentTitle,
  AttachmentDescription, AttachmentActions, AttachmentAction, AttachmentGroup,
} from '@/components/ui/attachment'
import { Upload, X, Loader2 } from 'lucide-react'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'

const formatBytes = (n: number) => {
  if (!n) return ''
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

export interface BatchImage {
  id: string
  file: File
  url: string
  previewUrl?: string
  uploading?: boolean
}

interface BatchImageUploaderProps {
  images: BatchImage[]
  onImagesChange: (images: BatchImage[]) => void
  title?: string
  description?: string
}

const revokePreviewUrl = (image?: Pick<BatchImage, 'previewUrl'>) => {
  if (image?.previewUrl) {
    URL.revokeObjectURL(image.previewUrl)
  }
}

export const BatchImageUploader = ({
  images,
  onImagesChange,
  title = '批量上传',
  description = '支持多选或拖拽多张图片',
}: BatchImageUploaderProps) => {
  const [isDragging, setIsDragging] = useState(false)
  const [isUploading, setIsUploading] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const imagesRef = useRef(images)
  const mountedRef = useRef(true)
  imagesRef.current = images

  useEffect(() => {
    return () => {
      mountedRef.current = false
      imagesRef.current.forEach(revokePreviewUrl)
    }
  }, [])

  const setImages = useCallback(
    (nextImages: BatchImage[]) => {
      imagesRef.current = nextImages
      onImagesChange(nextImages)
    },
    [onImagesChange]
  )

  const uploadFile = useCallback(async (file: File): Promise<string> => {
    return uploadFileDirectlyToQiniu(file, 'ai-image')
  }, [])

  const handleFiles = useCallback(
    async (fileList: FileList) => {
      const files = Array.from(fileList).filter((file) => file.type.startsWith('image/'))
      if (files.length === 0) return

      setIsUploading(true)

      const newImages: BatchImage[] = files.map((file) => ({
        id: `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
        file,
        url: '',
        previewUrl: URL.createObjectURL(file),
        uploading: true,
      }))

      setImages([...imagesRef.current, ...newImages])

      let successCount = 0
      for (const img of newImages) {
        try {
          const url = await uploadFile(img.file)
          const currentImage = imagesRef.current.find((item) => item.id === img.id)
          if (!currentImage) {
            revokePreviewUrl(img)
            continue
          }

          successCount += 1
          revokePreviewUrl(currentImage)
          setImages(
            imagesRef.current.map((item) =>
              item.id === img.id
                ? { ...item, url, previewUrl: undefined, uploading: false }
                : item
            )
          )
        } catch (error) {
          console.warn('[ai-image-gen] 批量图片上传失败:', img.file.name, error)
          const failedImage = imagesRef.current.find((item) => item.id === img.id)
          revokePreviewUrl(failedImage ?? img)
          setImages(imagesRef.current.filter((item) => item.id !== img.id))
          toast.error(`上传失败: ${img.file.name}`)
        }
      }
      if (mountedRef.current) {
        setIsUploading(false)
      }

      if (successCount < files.length) {
        toast.warning(`${successCount}/${files.length} 张图片上传成功`)
      }
    },
    [setImages, uploadFile]
  )

  const handleFileChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    if (event.target.files && event.target.files.length > 0) {
      handleFiles(event.target.files)
    }
    event.target.value = ''
  }

  const handleDrop = useCallback(
    (event: React.DragEvent<HTMLDivElement>) => {
      event.preventDefault()
      event.stopPropagation()
      setIsDragging(false)
      if (event.dataTransfer.files && event.dataTransfer.files.length > 0) {
        handleFiles(event.dataTransfer.files)
      }
    },
    [handleFiles]
  )

  const removeImage = (id: string) => {
    const removedImage = imagesRef.current.find((img) => img.id === id)
    revokePreviewUrl(removedImage)
    setImages(imagesRef.current.filter((img) => img.id !== id))
  }

  const clearAll = () => {
    imagesRef.current.forEach(revokePreviewUrl)
    setImages([])
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-semibold">
          {title}
          {images.length > 0 && (
            <span className="ml-2 px-2 py-0.5 text-xs bg-primary text-primary-foreground rounded-full">
              {images.length}
            </span>
          )}
        </h3>
        {images.length > 0 && (
          <Button variant="ghost" size="sm" onClick={clearAll} className="text-xs h-7">
            清空全部
          </Button>
        )}
      </div>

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
        onClick={() => !isUploading && fileInputRef.current?.click()}
        className={cn(
          'relative w-full min-h-[120px] bg-muted rounded-lg flex items-center justify-center border-2 border-dashed cursor-pointer transition-colors',
          isDragging ? 'border-primary bg-primary/10' : 'border-border hover:border-primary/50',
          isUploading && 'pointer-events-none opacity-60'
        )}
      >
        <div className="flex flex-col items-center justify-center text-muted-foreground w-full h-full p-6 text-center">
          {isUploading ? (
            <>
              <Loader2 className="h-10 w-10 mb-2 animate-spin" />
              <p className="mb-1 text-sm font-semibold">上传中...</p>
            </>
          ) : (
            <>
              <Upload className="h-10 w-10 mb-2" />
              <p className="mb-1 text-sm font-semibold">点击或拖拽上传</p>
              <p className="text-xs">{description}</p>
            </>
          )}
          <input
            ref={fileInputRef}
            type="file"
            className="hidden"
            onChange={handleFileChange}
            accept="image/*"
            multiple
          />
        </div>
      </div>

      {images.length > 0 && (
        <AttachmentGroup className="max-h-[40vh] overflow-y-auto pr-1">
          {images.map((img) => (
            <Attachment key={img.id} state={img.uploading ? 'uploading' : 'done'} className="p-1.5">
              <AttachmentMedia variant="image" className="size-10 rounded-md">
                <img src={img.url || img.previewUrl || ''} alt={img.file.name} />
              </AttachmentMedia>
              <AttachmentContent>
                <AttachmentTitle>{img.file.name}</AttachmentTitle>
                <AttachmentDescription>{img.uploading ? '上传中…' : formatBytes(img.file.size)}</AttachmentDescription>
              </AttachmentContent>
              <AttachmentActions>
                {img.uploading ? (
                  <Loader2 className="mr-1 h-4 w-4 animate-spin text-muted-foreground" />
                ) : (
                  <AttachmentAction
                    aria-label="移除"
                    title="移除"
                    onClick={(e) => {
                      e.stopPropagation()
                      removeImage(img.id)
                    }}
                  >
                    <X className="h-3.5 w-3.5" />
                  </AttachmentAction>
                )}
              </AttachmentActions>
            </Attachment>
          ))}
        </AttachmentGroup>
      )}
    </div>
  )
}
