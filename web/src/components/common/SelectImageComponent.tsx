import React, { useState } from 'react'
import { Plus, X, Play } from 'lucide-react'
import { cn } from '@/lib/utils'
import { getUrl } from '@/utils'

interface SelectImageComponentProps {
  value?: string | string[]
  rounded?: boolean
  onChoose?: () => void
  onDelete?: () => void
  className?: string
  fileType?: 'image' | 'video'
  multiple?: boolean
  onChange?: (value: string | string[]) => void
  // react-hook-form field props
  field?: {
    value?: string | string[]
    onChange?: (value: string | string[]) => void
  }
}

const SelectImageComponent: React.FC<SelectImageComponentProps> = ({
  value = '',
  rounded = false,
  onChoose,
  onDelete,
  className,
  fileType = 'image',
  multiple = false,
  onChange,
  field,
  ...rest
}) => {
  const [imageError, setImageError] = useState(false)
  const [showPreview, setShowPreview] = useState(false)

  // 处理react-hook-form的field props
  const fieldValue = field?.value || value
  const fieldOnChange = field?.onChange || onChange

  // 判断是否为视频文件
  const isVideoExt = (url: string) => {
    if (!url) return false
    const videoExts = ['.mp4', '.webm', '.ogg', '.avi', '.mov']
    return videoExts.some((ext) => url.toLowerCase().includes(ext))
  }

  const handleImageError = () => {
    setImageError(true)
  }

  const handleImageLoad = () => {
    setImageError(false)
  }

  const handleChoose = () => {
    if (onChoose) {
      onChoose()
    } else {
      // 默认的文件选择逻辑
      const input = document.createElement('input')
      input.type = 'file'
      input.accept = fileType === 'image' ? 'image/*' : 'video/*'
      input.multiple = multiple

      input.onchange = (e) => {
        const files = (e.target as HTMLInputElement).files
        if (files && files.length > 0) {
          if (multiple) {
            const urls = Array.from(files).map((file) => URL.createObjectURL(file))
            fieldOnChange?.(urls)
          } else {
            const url = URL.createObjectURL(files[0])
            fieldOnChange?.(url)
          }
        }
      }

      input.click()
    }
  }

  const handleDelete = () => {
    if (onDelete) {
      onDelete()
    } else {
      fieldOnChange?.(multiple ? [] : '')
    }
  }

  // 处理多文件显示
  if (multiple && Array.isArray(fieldValue)) {
    return (
      <div className="space-y-2">
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
          {fieldValue.map((url, index) => (
            <div
              key={index}
              className={cn(
                'w-32 h-32 relative rounded border border-dashed border-border cursor-pointer group',
                rounded && 'rounded-full',
                className
              )}
            >
              <div className={cn('w-full h-full overflow-hidden', rounded && 'rounded-full')}>
                {url && !imageError ? (
                  <>
                    {isVideoExt(url) || fileType === 'video' ? (
                      <div className="relative w-full h-full">
                        <video className="w-full h-full object-cover" muted preload="metadata">
                          <source src={`${getUrl(url)}#t=1`} />
                        </video>
                        <Play className="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-6 h-6 text-white" />
                      </div>
                    ) : (
                      <img
                        className="w-full h-full object-cover cursor-pointer"
                        src={getUrl(url)}
                        alt="预览图"
                        onError={handleImageError}
                        onLoad={handleImageLoad}
                        onClick={() => setShowPreview(true)}
                      />
                    )}
                  </>
                ) : (
                  <div className="text-muted-foreground w-full h-full flex flex-col justify-center items-center">
                    <X className="w-4 h-4" />
                  </div>
                )}
              </div>

              {/* 删除按钮 */}
              <div
                className="absolute -top-2 -right-2 hidden group-hover:flex justify-center items-center bg-red-500 rounded-full w-6 h-6 cursor-pointer hover:bg-red-600 transition-colors z-10"
                onClick={(e) => {
                  e.stopPropagation()
                  const newValue = fieldValue.filter((_, i) => i !== index)
                  fieldOnChange?.(newValue)
                }}
              >
                <X className="w-4 h-4 text-white" />
              </div>
            </div>
          ))}

          {/* 添加按钮 */}
          <div
            className={cn(
              'w-32 h-32 relative rounded border border-dashed border-border cursor-pointer group',
              rounded && 'rounded-full',
              className
            )}
            onClick={handleChoose}
          >
            <div className="text-muted-foreground group-hover:bg-muted group-hover:opacity-60 w-full h-full flex flex-col justify-center items-center transition-colors">
              <Plus className="w-6 h-6 mb-1" />
              <span className="text-sm">添加</span>
            </div>
          </div>
        </div>
      </div>
    )
  }

  // 单文件显示
  const singleValue = Array.isArray(fieldValue) ? fieldValue[0] : fieldValue
  const imgUrl = getUrl(singleValue)
  const isVideo = isVideoExt(singleValue) || fileType === 'video'

  return (
    <>
      <div
        className={cn(
          'w-40 h-40 relative rounded border border-dashed border-border cursor-pointer group',
          rounded && 'rounded-full',
          className
        )}
      >
        <div className={cn('w-full h-full overflow-hidden', rounded && 'rounded-full')}>
          {singleValue && !imageError ? (
            <>
              {isVideo ? (
                <div className="relative w-full h-full">
                  <video className="w-full h-full object-cover" muted preload="metadata">
                    <source src={`${imgUrl}#t=1`} />
                  </video>
                  <Play className="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-8 h-8 text-white" />
                </div>
              ) : (
                <img
                  className="w-full h-full object-cover cursor-pointer"
                  src={imgUrl}
                  alt="预览图"
                  onError={handleImageError}
                  onLoad={handleImageLoad}
                  onClick={() => setShowPreview(true)}
                />
              )}
            </>
          ) : (
            <div
              className="text-muted-foreground group-hover:bg-muted group-hover:opacity-60 w-full h-full flex flex-col justify-center items-center transition-colors"
              onClick={handleChoose}
            >
              <Plus className="w-6 h-6 mb-1" />
              <span className="text-sm">上传</span>
            </div>
          )}
        </div>

        {/* 删除按钮 */}
        {singleValue && (
          <div
            className="absolute -top-2 -right-2 hidden group-hover:flex justify-center items-center bg-red-500 rounded-full w-6 h-6 cursor-pointer hover:bg-red-600 transition-colors z-10"
            onClick={(e) => {
              e.stopPropagation()
              handleDelete()
            }}
          >
            <X className="w-4 h-4 text-white" />
          </div>
        )}
      </div>

      {/* 图片预览模态框 */}
      {showPreview && imgUrl && !isVideo && (
        <div
          className="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50"
          onClick={() => setShowPreview(false)}
        >
          <div className="relative max-w-4xl max-h-4xl">
            <img src={imgUrl} alt="预览图" className="max-w-full max-h-full object-contain" />
            <button
              className="absolute top-4 right-4 text-white hover:text-muted-foreground transition-colors"
              onClick={() => setShowPreview(false)}
            >
              <X className="w-8 h-8" />
            </button>
          </div>
        </div>
      )}
    </>
  )
}

export default SelectImageComponent
