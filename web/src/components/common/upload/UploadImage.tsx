import React, { useState, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Upload, Loader2, X, Edit3, ExternalLink, Crop } from 'lucide-react'
import { toast } from 'sonner'
import { ImageCropper } from './ImageCropper'

interface UploadImageProps {
  imageUrl?: string
  fileSize?: number // KB
  maxWH?: number // 图片最大宽高
  classId?: number
  onSuccess: (url: string) => void
  onDelete?: () => void // 删除回调
  mode?: 'button' | 'dropzone' // 新增模式选择
  enableCrop?: boolean // 是否启用裁剪
  aspectRatio?: number // 裁剪宽高比，默认9/16
  cropShape?: 'rect' | 'circle' // 裁剪形状
  className?: string // 自定义样式类名
  pathPrefix?: string // 上传路径前缀，用于指定后端保存路径
  compact?: boolean // 是否紧凑模式
}

const UploadImage: React.FC<UploadImageProps> = ({
  imageUrl = '',
  fileSize = 2048, // 2M 超出后执行压缩
  maxWH = 1920, // 图片长宽上限
  classId = 0,
  onSuccess,
  onDelete,
  mode = 'button', // 默认按钮模式
  enableCrop = false, // 默认不启用裁剪
  aspectRatio = 16 / 9, // 默认9:16
  cropShape = 'rect', // 默认矩形
  className = '', // 自定义样式类名
  pathPrefix, // 上传路径前缀
  compact = false, // 是否紧凑模式
}) => {
  const [loading, setLoading] = useState(false)
  const [dragActive, setDragActive] = useState(false)
  const [showCropper, setShowCropper] = useState(false)
  const [tempImageUrl, setTempImageUrl] = useState('')
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 获取token
  const getToken = () => {
    return localStorage.getItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token') || ''
  }

  // 图片压缩函数
  const compressImage = (file: File, maxSize: number, maxWidth: number): Promise<File> => {
    return new Promise((resolve) => {
      const canvas = document.createElement('canvas')
      const ctx = canvas.getContext('2d')
      const img = new Image()

      img.onload = () => {
        // 计算压缩后的尺寸
        let { width, height } = img
        if (width > maxWidth || height > maxWidth) {
          if (width > height) {
            height = (height * maxWidth) / width
            width = maxWidth
          } else {
            width = (width * maxWidth) / height
            height = maxWidth
          }
        }

        canvas.width = width
        canvas.height = height

        // 绘制压缩后的图片
        ctx?.drawImage(img, 0, 0, width, height)

        // 转换为blob
        canvas.toBlob(
          (blob) => {
            if (blob) {
              const compressedFile = new File([blob], file.name, {
                type: file.type,
                lastModified: Date.now(),
              })
              resolve(compressedFile)
            } else {
              resolve(file)
            }
          },
          file.type,
          0.8 // 压缩质量
        )
      }

      img.src = URL.createObjectURL(file)
    })
  }

  const beforeImageUpload = async (file: File): Promise<File | false> => {
    const isJPG = file.type?.toLowerCase() === 'image/jpeg'
    const isPng = file.type?.toLowerCase() === 'image/png'

    if (!isJPG && !isPng) {
      toast.error('上传头像图片只能是 jpg或png 格式!')
      return false
    }

    const isRightSize = file.size / 1024 < fileSize
    if (!isRightSize) {
      // 需要压缩
      try {
        const compressedFile = await compressImage(file, fileSize, maxWH)
        return compressedFile
      } catch (error) {
        toast.error('图片压缩失败')
        return false
      }
    }

    return file
  }

  const uploadFile = async (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('classId', classId.toString())

    // 构建headers
    const headers: Record<string, string> = {
      'x-token': getToken(),
    }

    // 如果指定了路径前缀，添加到header中
    if (pathPrefix) {
      headers['path'] = pathPrefix
    }

    try {
      const response = await fetch(`/api/fileUploadAndDownload/upload`, {
        method: 'POST',
        headers,
        body: formData,
      })

      const result = await response.json()

      if (result.data?.file?.url) {
        onSuccess(result.data.file.url)
        toast.success('图片上传成功')
      } else {
        throw new Error('上传失败')
      }
    } catch (error) {
      toast.error('图片上传失败')
    }
  }

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const files = event.target.files
    if (!files || files.length === 0) return

    const file = files[0]

    // 如果启用裁剪，直接显示裁剪器
    if (enableCrop) {
      const tempUrl = URL.createObjectURL(file)
      setTempImageUrl(tempUrl)
      setShowCropper(true)
      return
    }

    setLoading(true)

    try {
      const processedFile = await beforeImageUpload(file)
      if (processedFile) {
        await uploadFile(processedFile)
      }
    } finally {
      setLoading(false)
      // 清空input值
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  const handleDrag = (e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    if (e.type === 'dragenter' || e.type === 'dragover') {
      setDragActive(true)
    } else if (e.type === 'dragleave') {
      setDragActive(false)
    }
  }

  const handleDrop = async (e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setDragActive(false)

    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      const file = e.dataTransfer.files[0]

      // 如果启用裁剪，直接显示裁剪器
      if (enableCrop) {
        const tempUrl = URL.createObjectURL(file)
        setTempImageUrl(tempUrl)
        setShowCropper(true)
        return
      }

      setLoading(true)

      try {
        const processedFile = await beforeImageUpload(file)
        if (processedFile) {
          await uploadFile(processedFile)
        }
      } finally {
        setLoading(false)
      }
    }
  }

  const handleClick = () => {
    fileInputRef.current?.click()
  }

  // 处理裁剪确认
  const handleCropConfirm = async (croppedImageUrl: string) => {
    setLoading(true)
    try {
      // 将blob URL转换为File对象
      const response = await fetch(croppedImageUrl)
      const blob = await response.blob()
      const file = new File([blob], 'cropped-image.jpg', { type: 'image/jpeg' })

      // 上传裁剪后的文件
      await uploadFile(file)
    } catch (error) {
      toast.error('裁剪图片上传失败')
    } finally {
      setLoading(false)
      // 清理临时URL
      if (tempImageUrl) {
        URL.revokeObjectURL(tempImageUrl)
        setTempImageUrl('')
      }
      // 清空input值
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  // 处理裁剪取消
  const handleCropCancel = () => {
    if (tempImageUrl) {
      URL.revokeObjectURL(tempImageUrl)
      setTempImageUrl('')
    }
    // 清空input值
    if (fileInputRef.current) {
      fileInputRef.current.value = ''
    }
  }

  // 按钮模式
  if (mode === 'button') {
    return (
      <div>
        <Input
          ref={fileInputRef}
          type="file"
          accept="image/jpeg,image/jpg,image/png"
          onChange={handleFileChange}
          className="hidden"
        />
        <Button onClick={handleClick} disabled={loading} className="flex items-center gap-2">
          {loading ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : enableCrop ? (
            <Crop className="h-4 w-4" />
          ) : (
            <Upload className="h-4 w-4" />
          )}
          {enableCrop ? '裁剪上传' : '压缩上传'}
        </Button>
      </div>
    )
  }

  // 拖拽上传框模式
  return (
    <div className={className}>
      <Input
        ref={fileInputRef}
        type="file"
        accept="image/jpeg,image/jpg,image/png"
        onChange={handleFileChange}
        className="hidden"
      />

      {imageUrl ? (
        // 显示已上传的图片
        <div className="relative group w-full aspect-square rounded-md overflow-hidden border">
          <img src={imageUrl} alt="封面预览" className="w-full h-full object-cover" />

          {/* 悬浮时显示的操作按钮 */}
          <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 transition-opacity duration-200 flex items-center justify-center">
            <div className="flex gap-2">
              <Button
                type="button"
                variant="secondary"
                size="sm"
                onClick={handleClick}
                disabled={loading}
                className="h-8 w-8 p-0 bg-white/90 hover:bg-white text-black border-0"
              >
                {loading ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Edit3 className="h-4 w-4" />
                )}
              </Button>

              {onDelete && (
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  onClick={onDelete}
                  className="h-8 w-8 p-0 bg-red-500/90 hover:bg-red-500 text-white border-0"
                >
                  <X className="h-4 w-4" />
                </Button>
              )}
            </div>
          </div>
        </div>
      ) : (
        // 显示上传框
        <div
          className={`
            relative w-full h-full border-2 border-dashed rounded-lg text-center cursor-pointer transition-colors flex items-center justify-center
            ${dragActive ? 'border-primary/30 bg-primary/10' : 'border-border hover:border-border'}
            ${loading ? 'pointer-events-none opacity-50' : ''}
          `}
          onDragEnter={handleDrag}
          onDragLeave={handleDrag}
          onDragOver={handleDrag}
          onDrop={handleDrop}
          onClick={handleClick}
        >
          <div className="flex flex-col items-center justify-center space-y-1 p-2">
            {loading ? (
              <Loader2 className={compact ? "h-6 w-6 animate-spin text-muted-foreground" : "h-6 w-6 animate-spin text-muted-foreground"} />
            ) : (
              <Upload className={compact ? "h-6 w-6 text-muted-foreground" : "h-6 w-6 text-muted-foreground"} />
            )}

            {!compact && (
              <div className="space-y-1">
                <p className="text-xs font-medium leading-tight">
                  {loading ? '上传中...' : '拖拽图片文件到此处或点击上传'}
                </p>
                <p className="text-xs text-muted-foreground leading-tight">
                  支持 JPG、PNG 格式，文件大小不超过 {Math.floor(fileSize / 1024)}M
                </p>
              </div>
            )}
          </div>
        </div>
      )}

      {/* 图片裁剪器 */}
      <ImageCropper
        open={showCropper}
        onOpenChange={(open) => {
          setShowCropper(open)
          if (!open) {
            handleCropCancel()
          }
        }}
        imageSrc={tempImageUrl}
        onConfirm={handleCropConfirm}
        aspectRatio={aspectRatio}
        cropShape={cropShape}
        title={cropShape === 'circle' ? '裁剪头像' : '裁剪封面图'}
      />
    </div>
  )
}

export default UploadImage
