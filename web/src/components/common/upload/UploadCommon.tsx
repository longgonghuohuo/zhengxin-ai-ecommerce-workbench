import React, { useState, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Upload, Loader2 } from 'lucide-react'
import { toast } from 'sonner'

interface UploadCommonProps {
  classId?: number
  onSuccess: (url: string) => void
  multiple?: boolean
  accept?: string
}

const UploadCommon: React.FC<UploadCommonProps> = ({
  classId = 0,
  onSuccess,
  multiple = true,
  accept = 'image/*,video/*',
}) => {
  const [loading, setLoading] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 获取基础URL
  const getBaseUrl = () => {
    return '/api'
  }

  // 获取token - 这里需要根据实际的状态管理方案
  const getToken = () => {
    return localStorage.getItem('token') || ''
  }

  const isVideoMime = (type: string) => {
    return ['video/mp4', 'video/webm'].includes(type)
  }

  const isImageMime = (type: string) => {
    return ['image/jpeg', 'image/jpg', 'image/png', 'image/svg+xml', 'image/webp'].includes(type)
  }

  const checkFile = (file: File): boolean => {
    const isLt500K = file.size / 1024 / 1024 < 0.5 // 500K
    const isLt5M = file.size / 1024 / 1024 < 5 // 5MB
    const isVideo = isVideoMime(file.type)
    const isImage = isImageMime(file.type)

    if (!isVideo && !isImage) {
      toast.error('上传图片只能是 jpg,png,svg,webp 格式, 上传视频只能是 mp4,webm 格式!')
      return false
    }

    if (!isLt5M && isVideo) {
      toast.error('上传视频大小不能超过 5MB')
      return false
    }

    if (!isLt500K && isImage) {
      toast.error('未压缩的上传图片大小不能超过 500KB，请使用压缩上传')
      return false
    }

    return true
  }

  const uploadFile = async (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('classId', classId.toString())

    try {
      const response = await fetch(`${getBaseUrl()}/fileUploadAndDownload/upload`, {
        method: 'POST',
        headers: {
          'x-token': getToken(),
        },
        body: formData,
      })

      const result = await response.json()

      if (result.data?.file?.url) {
        onSuccess(result.data.file.url)
        toast.success('文件上传完成')
      } else {
        throw new Error('上传失败')
      }
    } catch (error) {
      toast.error('文件上传过程中出现错误')
    }
  }

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const files = event.target.files
    if (!files || files.length === 0) return

    setLoading(true)

    try {
      for (let i = 0; i < files.length; i++) {
        const file = files[i]
        if (checkFile(file)) {
          await uploadFile(file)
        }
      }
    } finally {
      setLoading(false)
      // 清空input值，允许重复上传同一文件
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  const handleClick = () => {
    fileInputRef.current?.click()
  }

  return (
    <div>
      <Input
        ref={fileInputRef}
        type="file"
        accept={accept}
        multiple={multiple}
        onChange={handleFileChange}
        className="hidden"
      />
      <Button onClick={handleClick} disabled={loading} className="flex items-center gap-2">
        {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Upload className="h-4 w-4" />}
        普通上传
      </Button>
    </div>
  )
}

export default UploadCommon
