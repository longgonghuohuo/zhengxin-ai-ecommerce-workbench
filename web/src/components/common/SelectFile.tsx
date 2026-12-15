import React, { useState, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Upload, X, File, Loader2 } from 'lucide-react'
import { toast } from 'sonner'

interface FileItem {
  name: string
  url: string
}

interface SelectFileProps {
  value: FileItem[]
  onChange: (files: FileItem[]) => void
  limit?: number
  accept?: string
  onSuccess?: (response: any) => void
  onError?: (error: any) => void
}

const SelectFile: React.FC<SelectFileProps> = ({
  value = [],
  onChange,
  limit = 3,
  accept = '',
  onSuccess,
  onError,
}) => {
  const [loading, setLoading] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // 获取基础URL
  const getBaseUrl = () => {
    return '/api'
  }

  // 获取token
  const getToken = () => {
    return localStorage.getItem('token') || ''
  }

  const uploadFile = async (file: File): Promise<FileItem | null> => {
    const formData = new FormData()
    formData.append('file', file)

    try {
      const response = await fetch(`${getBaseUrl()}/fileUploadAndDownload/upload?noSave=1`, {
        method: 'POST',
        headers: {
          'x-token': getToken(),
        },
        body: formData,
      })

      const result = await response.json()

      if (result.code !== 0) {
        toast.error('上传失败: ' + result.msg)
        return null
      }

      if (result.data?.file) {
        const fileItem: FileItem = {
          name: result.data.file.name,
          url: result.data.file.url,
        }

        onSuccess?.(result)
        return fileItem
      } else {
        throw new Error('上传失败')
      }
    } catch (error) {
      toast.error('上传失败')
      onError?.(error)
      return null
    }
  }

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const files = event.target.files
    if (!files || files.length === 0) return

    // 检查文件数量限制
    if (value.length + files.length > limit) {
      toast.error(`最多只能上传 ${limit} 个文件`)
      return
    }

    setLoading(true)

    try {
      const uploadPromises = Array.from(files).map((file) => uploadFile(file))
      const results = await Promise.all(uploadPromises)

      const successFiles = results.filter((item): item is FileItem => item !== null)
      if (successFiles.length > 0) {
        const newFiles = [...value, ...successFiles]
        onChange(newFiles)
        toast.success(`成功上传 ${successFiles.length} 个文件`)
      }
    } finally {
      setLoading(false)
      // 清空input值
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  const handleRemove = (index: number) => {
    const newFiles = value.filter((_, i) => i !== index)
    onChange(newFiles)
  }

  const handleClick = () => {
    if (value.length >= limit) {
      toast.error(`最多只能上传 ${limit} 个文件`)
      return
    }
    fileInputRef.current?.click()
  }

  return (
    <div className="space-y-4">
      <div>
        <Input
          ref={fileInputRef}
          type="file"
          accept={accept}
          multiple
          onChange={handleFileChange}
          className="hidden"
        />
        <Button
          onClick={handleClick}
          disabled={loading || value.length >= limit}
          className="flex items-center gap-2"
        >
          {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <Upload className="h-4 w-4" />}
          上传文件 ({value.length}/{limit})
        </Button>
      </div>

      {value.length > 0 && (
        <div className="space-y-2">
          <div className="text-sm text-muted-foreground">已上传文件:</div>
          <div className="space-y-2">
            {value.map((file, index) => (
              <div key={index} className="flex items-center gap-2 p-2 border rounded-md">
                <File className="h-4 w-4 text-primary" />
                <a
                  href={file.url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex-1 text-sm text-primary hover:text-primary truncate"
                >
                  {file.name}
                </a>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => handleRemove(index)}
                  className="h-6 w-6 p-0"
                >
                  <X className="h-3 w-3" />
                </Button>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

export default SelectFile
