import React, { useState, useRef } from 'react'
import { Input } from '@/components/ui/input'
import { Upload, Loader2 } from 'lucide-react'
import { toast } from 'sonner'

interface UploadMusicProps {
  musicUrl?: string
  fileSize?: number // KB
  classId?: number
  onSuccess: (data: { url: string; duration?: number; filename?: string; size?: number }) => void
  pathPrefix?: string // 上传路径前缀，用于指定后端保存路径
}

const UploadMusic: React.FC<UploadMusicProps> = ({
  musicUrl = '',
  fileSize = 10240, // 10M
  classId = 0,
  onSuccess,
  pathPrefix,
}) => {
  const [loading, setLoading] = useState(false)
  const [dragActive, setDragActive] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 获取token
  const getToken = () => {
    return localStorage.getItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_token') || ''
  }

  const beforeMusicUpload = (file: File): boolean => {
    const isMP3 = file.type?.toLowerCase() === 'audio/mpeg'
    const isWAV = file.type?.toLowerCase() === 'audio/wav'
    const isAAC = file.type?.toLowerCase() === 'audio/aac'
    const isM4A = file.type?.toLowerCase() === 'audio/m4a'

    if (!isMP3 && !isWAV && !isAAC && !isM4A) {
      toast.error('上传音乐只能是 MP3、WAV、AAC 或 M4A 格式!')
      return false
    }

    const isRightSize = file.size / 1024 < fileSize
    if (!isRightSize) {
      toast.error(`文件大小不能超过 ${Math.floor(fileSize / 1024)}M!`)
      return false
    }

    return true
  }

  // 获取音频文件时长
  const getAudioDuration = (file: File): Promise<number> => {
    return new Promise((resolve) => {
      const audio = document.createElement('audio')
      const url = URL.createObjectURL(file)

      audio.addEventListener('loadedmetadata', () => {
        resolve(audio.duration)
        URL.revokeObjectURL(url)
      })

      audio.addEventListener('error', () => {
        resolve(0) // 如果获取失败，返回0
        URL.revokeObjectURL(url)
      })

      audio.src = url
    })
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
      // 获取音频时长
      const duration = await getAudioDuration(file)

      const response = await fetch(`/api/fileUploadAndDownload/upload`, {
        method: 'POST',
        headers,
        body: formData,
      })

      const result = await response.json()

      if (result.data?.file?.url) {
        onSuccess({
          url: result.data.file.url,
          duration,
          filename: result.data.file.name,
          size: file.size,
        })
        toast.success('音乐上传成功')
      } else {
        throw new Error('上传失败')
      }
    } catch (error) {
      toast.error('音乐上传失败')
    }
  }

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const files = event.target.files
    if (!files || files.length === 0) return

    const file = files[0]
    setLoading(true)

    try {
      if (beforeMusicUpload(file)) {
        await uploadFile(file)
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
      setLoading(true)

      try {
        if (beforeMusicUpload(file)) {
          await uploadFile(file)
        }
      } finally {
        setLoading(false)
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
        accept="audio/mpeg,audio/wav,audio/aac,audio/m4a"
        onChange={handleFileChange}
        className="hidden"
      />

      <div
        className={`
          relative border-2 border-dashed rounded-lg p-6 text-center cursor-pointer transition-colors
          ${dragActive ? 'border-primary/30 bg-primary/10' : 'border-border hover:border-border'}
          ${loading ? 'pointer-events-none opacity-50' : ''}
        `}
        onDragEnter={handleDrag}
        onDragLeave={handleDrag}
        onDragOver={handleDrag}
        onDrop={handleDrop}
        onClick={handleClick}
      >
        <div className="flex flex-col items-center justify-center space-y-2">
          {loading ? (
            <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
          ) : (
            <Upload className="h-8 w-8 text-muted-foreground" />
          )}

          <div className="space-y-1">
            <p className="text-sm font-medium">
              {loading ? '上传中...' : '拖拽音乐文件到此处或点击上传'}
            </p>
            <p className="text-xs text-muted-foreground">
              支持 MP3、WAV、AAC、M4A 格式，文件大小不超过 {Math.floor(fileSize / 1024)}M
            </p>
          </div>
        </div>
      </div>

      {musicUrl && (
        <div className="mt-2">
          <audio controls className="w-full">
            <source src={musicUrl} type="audio/mpeg" />
            您的浏览器不支持音频播放。
          </audio>
        </div>
      )}
    </div>
  )
}

export default UploadMusic
