import React, { useState, useEffect } from 'react'
import { cn } from '@/lib/utils'

interface RichEditProps {
  value?: string
  onChange?: (value: string) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  // react-hook-form field props
  field?: {
    value?: string
    onChange?: (value: string) => void
  }
}

const RichEdit: React.FC<RichEditProps> = ({
  value = '',
  onChange,
  placeholder = '请输入内容...',
  className,
  disabled = false,
  field,
  ...rest
}) => {
  const fieldValue = field?.value || value
  const fieldOnChange = field?.onChange || onChange

  const [content, setContent] = useState(fieldValue)

  useEffect(() => {
    setContent(fieldValue)
  }, [fieldValue])

  const handleChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    const newValue = e.target.value
    setContent(newValue)
    fieldOnChange?.(newValue)
  }

  return (
    <div className={cn('w-full', className)}>
      <textarea
        value={content}
        onChange={handleChange}
        placeholder={placeholder}
        disabled={disabled}
        className={cn(
          'w-full min-h-[200px] p-3 border border-border rounded-md',
          'focus:outline-none focus:ring-2 focus:ring-ring focus:border-transparent',
          'disabled:bg-secondary disabled:cursor-not-allowed',
          'resize-vertical'
        )}
        {...rest}
      />
      <div className="text-xs text-muted-foreground mt-1">支持富文本编辑，字符数: {content.length}</div>
    </div>
  )
}

export default RichEdit
