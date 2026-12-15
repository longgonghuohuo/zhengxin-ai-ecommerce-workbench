/**
 * Avatar Picker 组件
 * 支持 emoji 选择和图片上传两种方式
 */
import { useState, useCallback } from 'react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import {
  EmojiPicker,
  EmojiPickerSearch,
  EmojiPickerContent,
  EmojiPickerFooter,
} from '@/components/ui/emoji-picker'
import { ImagePlus, Bot, X } from 'lucide-react'

// Avatar 数据类型
export interface AvatarData {
  type: 'emoji' | 'image' | 'default'
  value: string // emoji 字符或图片 URL
}

// 默认机器人 emoji
const DEFAULT_AVATAR: AvatarData = {
  type: 'default',
  value: '🤖',
}

interface AvatarPickerProps {
  value?: AvatarData
  onChange?: (avatar: AvatarData) => void
  onUpload?: (file: File) => Promise<string> // 返回上传后的 URL
  size?: 'sm' | 'md' | 'lg'
  className?: string
  disabled?: boolean
}

const sizeMap = {
  sm: 'h-10 w-10 text-lg',
  md: 'h-16 w-16 text-2xl',
  lg: 'h-20 w-20 text-3xl',
}

const popoverSizeMap = {
  sm: 'w-[280px]',
  md: 'w-[320px]',
  lg: 'w-[360px]',
}

export function AvatarPicker({
  value,
  onChange,
  onUpload,
  size = 'md',
  className,
  disabled = false,
}: AvatarPickerProps) {
  const [open, setOpen] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [tab, setTab] = useState<'emoji' | 'image'>('emoji')

  const currentAvatar = value || DEFAULT_AVATAR

  // 处理 emoji 选择
  const handleEmojiSelect = useCallback(
    (emoji: { emoji: string }) => {
      onChange?.({
        type: 'emoji',
        value: emoji.emoji,
      })
      setOpen(false)
    },
    [onChange]
  )

  // 处理图片上传
  const handleFileChange = useCallback(
    async (e: React.ChangeEvent<HTMLInputElement>) => {
      const file = e.target.files?.[0]
      if (!file || !onUpload) return

      // 验证文件类型
      if (!file.type.startsWith('image/')) {
        return
      }

      // 验证文件大小 (最大 2MB)
      if (file.size > 2 * 1024 * 1024) {
        return
      }

      setUploading(true)
      try {
        const url = await onUpload(file)
        onChange?.({
          type: 'image',
          value: url,
        })
        setOpen(false)
      } catch (error) {
        console.error('Upload failed:', error)
      } finally {
        setUploading(false)
      }
    },
    [onChange, onUpload]
  )

  // 重置为默认头像
  const handleReset = useCallback(() => {
    onChange?.(DEFAULT_AVATAR)
  }, [onChange])

  // 渲染头像预览
  const renderAvatar = () => {
    if (currentAvatar.type === 'image') {
      return (
        <img
          src={currentAvatar.value}
          alt="Avatar"
          className="h-full w-full object-cover"
        />
      )
    }
    return <span>{currentAvatar.value}</span>
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          disabled={disabled}
          className={cn(
            'relative rounded-full p-0 overflow-hidden',
            'hover:ring-2 hover:ring-primary hover:ring-offset-2',
            'focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2',
            sizeMap[size],
            className
          )}
        >
          {renderAvatar()}
          {/* 编辑提示 */}
          <div className="absolute inset-0 bg-black/50 opacity-0 hover:opacity-100 transition-opacity flex items-center justify-center">
            <span className="text-white text-xs">编辑</span>
          </div>
        </Button>
      </PopoverTrigger>

      <PopoverContent
        className={cn('p-0', popoverSizeMap[size])}
        align="start"
        sideOffset={8}
      >
        <Tabs value={tab} onValueChange={(v) => setTab(v as 'emoji' | 'image')}>
          <div className="flex items-center justify-between border-b px-3 py-2">
            <TabsList className="h-8">
              <TabsTrigger value="emoji" className="text-xs px-3 h-7">
                <span className="mr-1">😀</span> 表情符号
              </TabsTrigger>
              <TabsTrigger value="image" className="text-xs px-3 h-7">
                <ImagePlus className="h-3 w-3 mr-1" /> 图片
              </TabsTrigger>
            </TabsList>
            {/* 重置按钮 */}
            {currentAvatar.type !== 'default' && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-7 px-2 text-xs text-muted-foreground"
                onClick={handleReset}
              >
                <Bot className="h-3 w-3 mr-1" />
                默认
              </Button>
            )}
          </div>

          <TabsContent value="emoji" className="m-0">
            <EmojiPicker
              className="h-[280px] w-full border-0 rounded-none overflow-hidden"
              onEmojiSelect={handleEmojiSelect}
            >
              <EmojiPickerSearch placeholder="搜索表情..." />
              <EmojiPickerContent className="overflow-y-auto" />
              <EmojiPickerFooter />
            </EmojiPicker>
          </TabsContent>

          <TabsContent value="image" className="m-0 p-4">
            <div className="space-y-4">
              {/* 当前图片预览 */}
              {currentAvatar.type === 'image' && (
                <div className="relative w-32 mx-auto">
                  <img
                    src={currentAvatar.value}
                    alt="Current avatar"
                    className="w-32 h-32 rounded-lg object-cover"
                  />
                  <Button
                    type="button"
                    variant="destructive"
                    size="icon"
                    className="absolute -top-2 -right-2 h-6 w-6 rounded-full"
                    onClick={handleReset}
                  >
                    <X className="h-3 w-3" />
                  </Button>
                </div>
              )}

              {/* 上传区域 - 方形 */}
              <label
                className={cn(
                  'flex flex-col items-center justify-center mx-auto',
                  'w-32 h-32 aspect-square border-2 border-dashed rounded-lg cursor-pointer',
                  'hover:bg-muted/50 transition-colors',
                  uploading && 'pointer-events-none opacity-50'
                )}
              >
                <ImagePlus className="h-8 w-8 text-muted-foreground mb-2" />
                <span className="text-xs text-muted-foreground text-center px-2">
                  {uploading ? '上传中...' : '点击上传'}
                </span>
                <input
                  type="file"
                  accept="image/*"
                  className="hidden"
                  onChange={handleFileChange}
                  disabled={uploading || disabled}
                />
              </label>
              <p className="text-xs text-muted-foreground text-center">
                支持 JPG、PNG，最大 2MB
              </p>
            </div>
          </TabsContent>
        </Tabs>
      </PopoverContent>
    </Popover>
  )
}

// 头像展示组件 (只读)
interface AvatarDisplayProps {
  avatar?: AvatarData
  size?: 'xs' | 'sm' | 'md' | 'lg'
  className?: string
}

const displaySizeMap = {
  xs: 'h-6 w-6 text-sm',
  sm: 'h-8 w-8 text-base',
  md: 'h-10 w-10 text-lg',
  lg: 'h-14 w-14 text-2xl',
}

export function AvatarDisplay({
  avatar,
  size = 'md',
  className,
}: AvatarDisplayProps) {
  const currentAvatar = avatar || DEFAULT_AVATAR

  return (
    <div
      className={cn(
        'rounded-full flex items-center justify-center overflow-hidden',
        'bg-muted',
        displaySizeMap[size],
        className
      )}
    >
      {currentAvatar.type === 'image' ? (
        <img
          src={currentAvatar.value}
          alt="Avatar"
          className="h-full w-full object-cover"
        />
      ) : (
        <span>{currentAvatar.value}</span>
      )}
    </div>
  )
}

// 导出默认头像常量
export { DEFAULT_AVATAR }
