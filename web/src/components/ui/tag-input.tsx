'use client'

import * as React from 'react'
import { X } from 'lucide-react'
import { Badge } from './badge'
import { cn } from '../../lib/utils'

export interface TagInputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'value' | 'onChange'> {
  /** 标签数组 */
  value: string[]
  /** 标签变更回调 */
  onChange: (value: string[]) => void
  /** 是否禁用 */
  disabled?: boolean
  /** 最大标签数量 */
  maxTags?: number
  /** 验证函数 */
  validateTag?: (tag: string) => boolean
  /** 自定义标签渲染 */
  renderTag?: (tag: string, index: number, handleRemove: (tag: string) => void) => React.ReactNode
}

const TagInput = React.forwardRef<HTMLInputElement, TagInputProps>(
  (
    {
      className,
      value = [],
      onChange,
      disabled = false,
      maxTags,
      validateTag,
      renderTag,
      ...props
    },
    ref
  ) => {
    const [inputValue, setInputValue] = React.useState('')
    const inputRef = React.useRef<HTMLInputElement>(null)

    // 聚焦到输入框
    const focusInput = () => {
      inputRef.current?.focus()
    }

    // 处理键盘事件
    const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
      if ((e.key === 'Enter' || e.key === ',') && inputValue.trim()) {
        e.preventDefault()
        const newTag = inputValue.trim()

        // 如果有验证函数且验证失败，则不添加
        if (validateTag && !validateTag(newTag)) {
          return
        }

        // 检查是否已经达到最大标签数
        if (maxTags && value.length >= maxTags) {
          return
        }

        // 不允许重复标签
        if (!value.includes(newTag)) {
          onChange([...value, newTag])
        }

        setInputValue('')
      } else if (e.key === 'Backspace' && !inputValue && value.length > 0) {
        e.preventDefault()
        onChange(value.slice(0, -1))
      }
    }

    // 移除标签
    const removeTag = (tag: string) => {
      onChange(value.filter((t) => t !== tag))
      focusInput()
    }

    // 粘贴处理
    const handlePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
      const pastedText = e.clipboardData.getData('text')
      if (!pastedText.includes(',')) return

      e.preventDefault()

      const tags = pastedText
        .split(',')
        .map((tag) => tag.trim())
        .filter((tag) => tag && !value.includes(tag))

      if (tags.length > 0) {
        // 应用验证并处理最大标签数量限制
        let validTags = tags
        if (validateTag) {
          validTags = tags.filter(validateTag)
        }

        if (maxTags) {
          const remainingSlots = maxTags - value.length
          validTags = validTags.slice(0, Math.max(0, remainingSlots))
        }

        if (validTags.length > 0) {
          onChange([...value, ...validTags])
        }
      }

      setInputValue('')
    }

    return (
      <div
        className={cn(
          'flex min-h-10 w-full flex-wrap gap-2 rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background',
          'focus-within:outline-none focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2',
          disabled && 'cursor-not-allowed opacity-50',
          className
        )}
        onClick={focusInput}
      >
        {value.map((tag, index) =>
          renderTag ? (
            renderTag(tag, index, removeTag)
          ) : (
            <Badge key={tag} variant="secondary" className="flex items-center gap-1">
              {tag}
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  removeTag(tag)
                }}
                className="ml-1 rounded-full outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
                disabled={disabled}
              >
                <X className="h-3 w-3" />
              </button>
            </Badge>
          )
        )}
        <input
          ref={ref || inputRef}
          type="text"
          disabled={disabled || (maxTags !== undefined && value.length >= maxTags)}
          placeholder={value.length === 0 ? props.placeholder : ''}
          value={inputValue}
          onChange={(e) => setInputValue(e.target.value)}
          onKeyDown={handleKeyDown}
          onPaste={handlePaste}
          className="flex-1 bg-transparent outline-none placeholder:text-muted-foreground"
          {...props}
        />
      </div>
    )
  }
)

TagInput.displayName = 'TagInput'

export { TagInput }
