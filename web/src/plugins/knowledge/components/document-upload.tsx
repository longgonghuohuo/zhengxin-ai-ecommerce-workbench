import React, { useRef, useState } from 'react'
import { Upload, AlertCircle, Loader2 } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Progress } from '@/components/ui/progress'

interface DocumentUploadProps {
  onFilesSelected: (files: File[]) => void
  acceptedFileTypes?: string
  maxFileSize?: number // In MB
  multiple?: boolean
  isUploading?: boolean
}

export function DocumentUpload({
  onFilesSelected,
  acceptedFileTypes = '.pdf,.txt,.html,.md,.docx,.xlsx,.xls,.csv',
  maxFileSize = 10, // Default 10MB
  multiple = true,
  isUploading = false,
}: DocumentUploadProps) {
  const [dragActive, setDragActive] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const handleFiles = (files: FileList | null) => {
    if (!files || files.length === 0) return

    setError(null)
    const acceptedFiles: File[] = []
    const fileTypesArray = acceptedFileTypes.split(',').map((type) => type.trim())

    Array.from(files).forEach((file) => {
      // Check file size
      if (file.size > maxFileSize * 1024 * 1024) {
        setError(`文件 "${file.name}" 超过大小限制 (${maxFileSize}MB)`)
        return
      }

      // Check file type
      const fileExtension = `.${file.name.split('.').pop()}`.toLowerCase()
      if (!fileTypesArray.some((type) => type === fileExtension || type === '.*')) {
        setError(`文件 "${file.name}" 类型不支持。支持的类型: ${acceptedFileTypes}`)
        return
      }

      acceptedFiles.push(file)
    })

    if (acceptedFiles.length > 0) {
      onFilesSelected(acceptedFiles)
    }
  }

  const handleDrag = (e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault()
    e.stopPropagation()

    if (e.type === 'dragenter' || e.type === 'dragover') {
      setDragActive(true)
    } else if (e.type === 'dragleave') {
      setDragActive(false)
    }
  }

  const handleDrop = (e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault()
    e.stopPropagation()
    setDragActive(false)

    handleFiles(e.dataTransfer.files)
  }

  const handleClick = () => {
    inputRef.current?.click()
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    handleFiles(e.target.files)
  }

  return (
    <div className="w-full">
      {error && (
        <Alert variant="destructive" className="mb-4">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      <div
        className={`flex flex-col items-center justify-center w-full h-40 border-2 border-dashed rounded-lg cursor-pointer ${
          dragActive
            ? 'bg-accent/50 border-primary'
            : isUploading
              ? 'bg-accent/30 border-muted cursor-not-allowed'
              : 'bg-background hover:bg-accent/20'
        }`}
        onDragEnter={!isUploading ? handleDrag : undefined}
        onDragOver={!isUploading ? handleDrag : undefined}
        onDragLeave={!isUploading ? handleDrag : undefined}
        onDrop={!isUploading ? handleDrop : undefined}
        onClick={!isUploading ? handleClick : undefined}
      >
        {isUploading ? (
          <div className="flex flex-col items-center justify-center pt-5 pb-6">
            <Loader2 className="w-8 h-8 mb-3 text-primary animate-spin" />
            <p className="mb-2 text-sm text-muted-foreground">正在上传文件，请稍候...</p>
            <div className="w-4/5 mt-2">
              <Progress value={65} className="h-2" />
            </div>
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center pt-5 pb-6">
            <Upload className="w-8 h-8 mb-3 text-muted-foreground" />
            <p className="mb-2 text-sm text-muted-foreground">
              <span className="font-semibold">点击上传</span> 或拖放文件
            </p>
            <p className="text-xs text-muted-foreground">
              支持 {acceptedFileTypes} 格式，最大 {maxFileSize}MB
            </p>
          </div>
        )}
        <input
          ref={inputRef}
          id="file-upload"
          type="file"
          className="hidden"
          multiple={multiple}
          accept={acceptedFileTypes}
          onChange={handleChange}
          disabled={isUploading}
        />
      </div>
    </div>
  )
}
