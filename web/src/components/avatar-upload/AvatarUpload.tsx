import React, { useState, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Card, CardContent } from '@/components/ui/card'
import { Upload, X, User, Camera, Crop } from 'lucide-react'
import { cn } from '@/lib/utils'
import { fileApi } from '@/features/file/api'
import { toast } from 'sonner'
import { getUrl } from '@/utils'
import { ImageCropper } from './ImageCropper'
import type { AvatarUploadProps } from './types'

const sizeClasses = {
  sm: 'w-16 h-16',
  md: 'w-24 h-24',
  lg: 'w-32 h-32',
}

export function AvatarUpload({
  value,
  onChange,
  onRemove,
  className,
  size = 'md',
  disabled = false,
  placeholder = '点击上传头像',
}: AvatarUploadProps) {
  const [uploading, setUploading] = useState(false)
  const [dragOver, setDragOver] = useState(false)
  const [cropperOpen, setCropperOpen] = useState(false)
  const [selectedImageUrl, setSelectedImageUrl] = useState<string>('')
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 处理文件选择
  const handleFileSelect = async (file: File) => {
    if (!file) return

    // 验证文件类型
    if (!file.type.startsWith('image/')) {
      toast.error('请选择图片文件')
      return
    }

    // 验证文件大小 (5MB)
    if (file.size > 5 * 1024 * 1024) {
      toast.error('图片大小不能超过5MB')
      return
    }

    // 创建临时URL用于裁剪
    const imageUrl = URL.createObjectURL(file)
    setSelectedImageUrl(imageUrl)
    setCropperOpen(true)
  }

  // 处理裁剪确认
  const handleCropConfirm = async (croppedImageUrl: string) => {
    setUploading(true)

    try {
      // 将裁剪后的图片转换为File对象
      const response = await fetch(croppedImageUrl)
      const blob = await response.blob()
      const file = new File([blob], 'avatar.png', { type: 'image/png' })

      const formData = new FormData()
      formData.append('file', file)

      const uploadResponse = await fileApi.uploadFile(formData)

      if (uploadResponse.file.url) {
        onChange?.(uploadResponse.file.url)
        toast.success('头像上传成功')
      } else {
        console.error('上传响应格式错误:', uploadResponse)
        throw new Error('上传响应格式错误')
      }

      // 清理临时URL
      URL.revokeObjectURL(croppedImageUrl)
    } catch (error) {
      console.error('头像上传失败:', error)
      toast.error('头像上传失败，请重试')
    } finally {
      setUploading(false)
    }
  }

  // 处理裁剪器关闭
  const handleCropperClose = (open: boolean) => {
    setCropperOpen(open)
    if (!open && selectedImageUrl) {
      URL.revokeObjectURL(selectedImageUrl)
      setSelectedImageUrl('')
    }
  }

  // 点击上传
  const handleClick = () => {
    if (disabled || uploading) return
    fileInputRef.current?.click()
  }

  // 文件输入变化
  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) {
      handleFileSelect(file)
    }
    // 清空input值，允许重复选择同一文件
    e.target.value = ''
  }

  // 拖拽处理
  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault()
    if (!disabled && !uploading) {
      setDragOver(true)
    }
  }

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault()
    setDragOver(false)
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragOver(false)

    if (disabled || uploading) return

    const files = Array.from(e.dataTransfer.files)
    const imageFile = files.find((file) => file.type.startsWith('image/'))

    if (imageFile) {
      handleFileSelect(imageFile)
    } else {
      toast.error('请拖拽图片文件')
    }
  }

  // 移除头像
  const handleRemove = (e: React.MouseEvent) => {
    e.stopPropagation()
    onRemove?.()
  }

  return (
    <div className={cn('relative', className)}>
      <Card
        className={cn(
          'cursor-pointer transition-all duration-200 shadow-none border-none',
          dragOver && 'border-primary bg-primary/5',
          disabled && 'cursor-not-allowed opacity-50',
          uploading && 'cursor-wait'
        )}
        onClick={handleClick}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        <CardContent className="p-4 flex flex-col items-center justify-center space-y-2">
          <div className="relative">
            <Avatar className={cn(sizeClasses[size])}>
              <AvatarImage src={getUrl(value)} alt="头像" />
              <AvatarFallback>
                <User className="w-1/2 h-1/2" />
              </AvatarFallback>
            </Avatar>

            {/* 上传图标覆盖层 */}
            {!value && (
              <div
                className={cn(
                  'absolute inset-0 flex items-center justify-center bg-muted/80 rounded-full',
                  sizeClasses[size]
                )}
              >
                {uploading ? (
                  <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-primary" />
                ) : (
                  <Camera className="w-6 h-6 text-muted-foreground" />
                )}
              </div>
            )}

            {/* 删除按钮 */}
            {value && !disabled && !uploading && onRemove && (
              <Button
                variant="destructive"
                size="sm"
                className="absolute -top-2 -right-2 h-6 w-6 rounded-full p-0"
                onClick={handleRemove}
              >
                <X className="h-3 w-3" />
              </Button>
            )}
          </div>

          <div className="text-center">
            <p className="text-sm font-medium">
              {uploading ? '上传中...' : value ? '点击更换头像' : placeholder}
            </p>
            {!value && (
              <p className="text-xs text-muted-foreground mt-1">
                支持 JPG、PNG 格式，大小不超过 5MB
              </p>
            )}
          </div>

          {/* 拖拽提示 */}
          {dragOver && (
            <div className="absolute inset-0 flex items-center justify-center bg-primary/10 rounded-lg border-2 border-dashed border-primary">
              <div className="text-center">
                <Upload className="w-8 h-8 text-primary mx-auto mb-2" />
                <p className="text-sm font-medium text-primary">释放以上传图片</p>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 隐藏的文件输入 */}
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        onChange={handleFileChange}
        className="hidden"
        disabled={disabled || uploading}
      />

      {/* 图片裁剪器 */}
      <ImageCropper
        open={cropperOpen}
        onOpenChange={handleCropperClose}
        imageSrc={selectedImageUrl}
        onConfirm={handleCropConfirm}
      />
    </div>
  )
}
