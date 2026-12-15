import { useState } from 'react'
import { Dialog, DialogContent, DialogTrigger } from '@/components/ui/dialog'
import { Badge } from '@/components/ui/badge'
import { FileIcon, ImageIcon, VideoIcon, FileTextIcon, ArchiveIcon } from 'lucide-react'
import { fileUtils } from '../api'
import type { FilePreviewProps } from '../types'

export function FilePreview({ file, size = 'medium' }: FilePreviewProps) {
  const [imageError, setImageError] = useState(false)

  // 根据文件类型获取图标
  const getFileIcon = (tag: string) => {
    const lowerTag = tag.toLowerCase()

    if (fileUtils.isImageFile(tag)) {
      return <ImageIcon className="h-4 w-4" />
    }

    if (['mp4', 'avi', 'mov', 'wmv', 'flv', 'webm'].includes(lowerTag)) {
      return <VideoIcon className="h-4 w-4" />
    }

    if (['pdf', 'doc', 'docx', 'txt', 'md'].includes(lowerTag)) {
      return <FileTextIcon className="h-4 w-4" />
    }

    if (['zip', 'rar', '7z', 'tar', 'gz'].includes(lowerTag)) {
      return <ArchiveIcon className="h-4 w-4" />
    }

    return <FileIcon className="h-4 w-4" />
  }

  // 获取预览尺寸
  const getPreviewSize = () => {
    switch (size) {
      case 'small':
        return 'w-16 h-16'
      case 'large':
        return 'w-32 h-32'
      default:
        return 'w-20 h-20'
    }
  }

  // 获取完整的文件URL
  const getFileUrl = () => {
    if (file.url.startsWith('http')) {
      return file.url
    }
    const baseUrl = import.meta.env.VITE_BASE_API || ''
    return `${baseUrl}/${file.url}`
  }

  // 如果是图片且没有加载错误，显示图片预览
  if (fileUtils.isImageFile(file.tag) && !imageError) {
    const imageUrl = getFileUrl()

    return (
      <Dialog>
        <DialogTrigger asChild>
          <div
            className={`${getPreviewSize()} cursor-pointer rounded-lg overflow-hidden border border-border hover:border-primary transition-colors`}
          >
            <img
              src={imageUrl}
              alt={file.name}
              className="w-full h-full object-cover"
              onError={() => setImageError(true)}
            />
          </div>
        </DialogTrigger>
        <DialogContent className="max-w-4xl max-h-[80vh] p-0">
          <div className="relative">
            <img
              src={imageUrl}
              alt={file.name}
              className="w-full h-auto max-h-[80vh] object-contain"
            />
            <div className="absolute bottom-0 left-0 right-0 bg-black/50 text-white p-4">
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="font-medium">{file.name}</h3>
                  <div className="flex items-center gap-2 text-sm text-muted-foreground">
                    <Badge variant="secondary" className="text-xs">
                      {file.tag.toUpperCase()}
                    </Badge>
                    <span>更新于 {new Date(file.UpdatedAt).toLocaleDateString()}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    )
  }

  // 非图片文件或图片加载失败，显示文件图标
  return (
    <div
      className={`${getPreviewSize()} flex items-center justify-center bg-muted rounded-lg border border-border`}
    >
      <div className="flex flex-col items-center gap-1">
        {getFileIcon(file.tag)}
        <Badge variant="secondary" className="text-xs">
          {file.tag.toUpperCase()}
        </Badge>
      </div>
    </div>
  )
}
