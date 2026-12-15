import { useState, useCallback } from 'react'
import { useDropzone } from 'react-dropzone'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import { Badge } from '@/components/ui/badge'
import { Upload, X, Video, FileVideo, CheckCircle, AlertCircle, Loader2 } from 'lucide-react'
import { toast } from 'sonner'
import { uploadVideoWithThumbnail, type VideoUploadResult, type VideoInfo } from '@/lib/upload'

interface VideoUploadProps {
  onUploadSuccess?: (result: VideoUploadResult) => void
  onUploadError?: (error: Error) => void
  maxSize?: number // 最大文件大小(字节)，默认500MB
  accept?: string[] // 接受的文件类型
  prefix?: string // 上传路径前缀
  disabled?: boolean
  className?: string
}

interface UploadState {
  status: 'idle' | 'uploading' | 'success' | 'error'
  progress: number
  stage: 'info' | 'video' | 'thumbnail'
  file?: File
  result?: VideoUploadResult
  error?: string
}

export function VideoUpload({
  onUploadSuccess,
  onUploadError,
  maxSize = 500 * 1024 * 1024, // 500MB
  accept = ['video/mp4', 'video/mov', 'video/avi', 'video/webm'],
  prefix = 'digital-human',
  disabled = false,
  className = '',
}: VideoUploadProps) {
  const [uploadState, setUploadState] = useState<UploadState>({
    status: 'idle',
    progress: 0,
    stage: 'info',
  })

  // 重置上传状态
  const resetUpload = () => {
    setUploadState({
      status: 'idle',
      progress: 0,
      stage: 'info',
    })
  }

  // 处理文件上传
  const handleUpload = async (file: File) => {
    try {
      setUploadState({
        status: 'uploading',
        progress: 0,
        stage: 'info',
        file,
      })

      const result = await uploadVideoWithThumbnail(file, prefix, (percent, stage) => {
        setUploadState((prev) => ({
          ...prev,
          progress: percent,
          stage,
        }))
      })

      setUploadState((prev) => ({
        ...prev,
        status: 'success',
        result,
      }))

      toast.success('视频上传成功')
      onUploadSuccess?.(result)
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : '上传失败'
      setUploadState((prev) => ({
        ...prev,
        status: 'error',
        error: errorMessage,
      }))

      toast.error(errorMessage)
      onUploadError?.(error instanceof Error ? error : new Error(errorMessage))
    }
  }

  // 文件验证
  const validateFile = (file: File): string | null => {
    if (!accept.includes(file.type)) {
      return `不支持的文件类型: ${file.type}`
    }

    if (file.size > maxSize) {
      return `文件大小超过限制: ${(file.size / 1024 / 1024).toFixed(1)}MB > ${(maxSize / 1024 / 1024).toFixed(0)}MB`
    }

    return null
  }

  // 拖拽处理
  const onDrop = useCallback(
    (acceptedFiles: File[]) => {
      if (disabled || uploadState.status === 'uploading') return

      const file = acceptedFiles[0]
      if (!file) return

      const error = validateFile(file)
      if (error) {
        toast.error(error)
        return
      }

      handleUpload(file)
    },
    [disabled, uploadState.status, maxSize, accept]
  )

  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    onDrop,
    accept: accept.reduce((acc, type) => ({ ...acc, [type]: [] }), {}),
    maxFiles: 1,
    disabled: disabled || uploadState.status === 'uploading',
  })

  // 格式化文件大小
  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
  }

  // 格式化时长
  const formatDuration = (seconds: number) => {
    const mins = Math.floor(seconds / 60)
    const secs = Math.floor(seconds % 60)
    return `${mins}:${secs.toString().padStart(2, '0')}`
  }

  // 获取上传阶段文本
  const getStageText = () => {
    switch (uploadState.stage) {
      case 'info':
        return '分析视频信息...'
      case 'video':
        return '上传视频文件...'
      case 'thumbnail':
        return '生成封面图...'
      default:
        return '处理中...'
    }
  }

  return (
    <div className={`space-y-4 ${className}`}>
      {/* 上传区域 */}
      {uploadState.status === 'idle' && (
        <div
          {...getRootProps()}
          className={`
            border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-colors
            ${
              isDragActive
                ? 'border-primary bg-primary/5'
                : 'border-muted-foreground/25 hover:border-primary/50'
            }
            ${disabled ? 'opacity-50 cursor-not-allowed' : ''}
          `}
        >
          <input {...getInputProps()} />
          <Upload className="h-12 w-12 text-muted-foreground mx-auto mb-4" />
          <div className="space-y-2">
            <p className="text-lg font-medium">
              {isDragActive ? '释放文件开始上传' : '拖拽视频文件到此处'}
            </p>
            <p className="text-sm text-muted-foreground">
              或者 <span className="text-primary font-medium">点击选择文件</span>
            </p>
            <div className="flex flex-wrap justify-center gap-2 mt-4">
              {accept.map((type) => (
                <Badge key={type} variant="secondary" className="text-xs">
                  {type.split('/')[1].toUpperCase()}
                </Badge>
              ))}
            </div>
            <p className="text-xs text-muted-foreground">最大文件大小: {formatFileSize(maxSize)}</p>
          </div>
        </div>
      )}

      {/* 上传中状态 */}
      {uploadState.status === 'uploading' && uploadState.file && (
        <Card>
          <CardContent className="p-6">
            <div className="flex items-start space-x-4">
              <div className="w-16 h-16 bg-muted rounded-lg flex items-center justify-center">
                <FileVideo className="h-8 w-8 text-muted-foreground" />
              </div>

              <div className="flex-1 space-y-3">
                <div>
                  <p className="font-medium">{uploadState.file.name}</p>
                  <p className="text-sm text-muted-foreground">
                    {formatFileSize(uploadState.file.size)}
                  </p>
                </div>

                <div className="space-y-2">
                  <div className="flex items-center justify-between text-sm">
                    <span className="text-muted-foreground">{getStageText()}</span>
                    <span className="font-medium">{Math.round(uploadState.progress)}%</span>
                  </div>
                  <Progress value={uploadState.progress} className="h-2" />
                </div>
              </div>

              <Loader2 className="h-5 w-5 animate-spin text-primary" />
            </div>
          </CardContent>
        </Card>
      )}

      {/* 上传成功状态 */}
      {uploadState.status === 'success' && uploadState.result && (
        <Card>
          <CardContent className="p-6">
            <div className="flex items-start space-x-4">
              <div className="w-20 h-20 bg-muted rounded-lg overflow-hidden flex items-center justify-center">
                <img
                  src={uploadState.result.thumbnailUrl}
                  alt="视频封面"
                  className="max-w-full max-h-full object-contain"
                />
              </div>

              <div className="flex-1 space-y-2">
                <div className="flex items-center space-x-2">
                  <p className="font-medium">{uploadState.result.videoInfo.name}</p>
                  <CheckCircle className="h-4 w-4 text-green-500" />
                </div>

                <div className="grid grid-cols-2 gap-4 text-sm text-muted-foreground">
                  <div>
                    <span>文件大小: </span>
                    <span>{formatFileSize(uploadState.result.videoInfo.size)}</span>
                  </div>
                  <div>
                    <span>时长: </span>
                    <span>{formatDuration(uploadState.result.videoInfo.duration)}</span>
                  </div>
                  <div>
                    <span>分辨率: </span>
                    <span>
                      {uploadState.result.videoInfo.width}x{uploadState.result.videoInfo.height}
                    </span>
                  </div>
                  <div>
                    <span>格式: </span>
                    <span>{uploadState.result.videoInfo.type.split('/')[1].toUpperCase()}</span>
                  </div>
                </div>
              </div>

              <Button variant="ghost" size="sm" onClick={resetUpload}>
                <X className="h-4 w-4" />
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {/* 上传失败状态 */}
      {uploadState.status === 'error' && (
        <Card className="border-destructive">
          <CardContent className="p-6">
            <div className="flex items-center space-x-4">
              <AlertCircle className="h-8 w-8 text-destructive" />
              <div className="flex-1">
                <p className="font-medium text-destructive">上传失败</p>
                <p className="text-sm text-muted-foreground">{uploadState.error}</p>
              </div>
              <Button variant="outline" size="sm" onClick={resetUpload}>
                重新上传
              </Button>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
