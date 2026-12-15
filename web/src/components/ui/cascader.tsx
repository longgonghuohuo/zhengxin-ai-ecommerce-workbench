import React, { useState, useRef, useEffect } from 'react'
import { Check, ChevronDown, ChevronRight, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

export interface CascaderOption {
  value: number | string
  label: string
  children?: CascaderOption[]
  disabled?: boolean
}

interface CascaderProps {
  options: CascaderOption[]
  value?: (number | string)[]
  onChange?: (value: (number | string)[]) => void
  placeholder?: string
  disabled?: boolean
  multiple?: boolean
  className?: string
  maxTagCount?: number
}

export function Cascader({
  options,
  value = [],
  onChange,
  placeholder = '请选择...',
  disabled = false,
  multiple = false,
  className,
  maxTagCount = 3,
}: CascaderProps) {
  const [open, setOpen] = useState(false)
  const [activeLevel, setActiveLevel] = useState(0)
  const [levelOptions, setLevelOptions] = useState<CascaderOption[][]>([options])
  const [selectedPath, setSelectedPath] = useState<CascaderOption[]>([])

  // 根据value找到对应的选项标签
  const getSelectedLabels = () => {
    const labels: string[] = []

    const findLabel = (opts: CascaderOption[], targetValue: number | string): string | null => {
      for (const opt of opts) {
        if (opt.value === targetValue) {
          return opt.label
        }
        if (opt.children) {
          const childLabel = findLabel(opt.children, targetValue)
          if (childLabel) return childLabel
        }
      }
      return null
    }

    value.forEach((val) => {
      const label = findLabel(options, val)
      if (label) labels.push(label)
    })

    return labels
  }

  const selectedLabels = getSelectedLabels()

  // 处理选项点击
  const handleOptionClick = (option: CascaderOption, level: number) => {
    if (option.disabled) return

    // 在多选模式下，区分点击行为
    if (multiple) {
      if (option.children && option.children.length > 0) {
        // 有子选项：只展开子级，不自动选中
        const newLevelOptions = [...levelOptions.slice(0, level + 1), option.children]
        const newSelectedPath = [...selectedPath.slice(0, level), option]

        setLevelOptions(newLevelOptions)
        setSelectedPath(newSelectedPath)
        setActiveLevel(level + 1)
      } else {
        // 叶子节点：切换选中状态
        const newValue = value.includes(option.value)
          ? value.filter((v) => v !== option.value)
          : [...value, option.value]
        onChange?.(newValue)
      }
      return
    }

    // 单选模式的处理
    if (option.children && option.children.length > 0) {
      // 有子选项，展开下一级
      const newLevelOptions = [...levelOptions.slice(0, level + 1), option.children]
      const newSelectedPath = [...selectedPath.slice(0, level), option]

      setLevelOptions(newLevelOptions)
      setSelectedPath(newSelectedPath)
      setActiveLevel(level + 1)
    } else {
      // 叶子节点：选择并关闭
      onChange?.([option.value])
      setOpen(false)
      resetLevels()
    }
  }

  // 处理复选框点击（仅多选模式）
  const handleCheckboxClick = (option: CascaderOption, e: React.MouseEvent) => {
    e.stopPropagation()
    if (option.disabled) return

    const newValue = value.includes(option.value)
      ? value.filter((v) => v !== option.value)
      : [...value, option.value]
    onChange?.(newValue)
  }

  // 重置级联状态
  const resetLevels = () => {
    setLevelOptions([options])
    setSelectedPath([])
    setActiveLevel(0)
  }

  // 移除选中项
  const removeValue = (valueToRemove: number | string) => {
    const newValue = value.filter((v) => v !== valueToRemove)
    onChange?.(newValue)
  }

  // 清空所有选择
  const clearAll = () => {
    onChange?.([])
  }

  useEffect(() => {
    if (!open) {
      resetLevels()
    }
  }, [open])

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-expanded={open}
          className={cn(
            'w-full justify-between text-left font-normal',
            !value.length && 'text-muted-foreground',
            className
          )}
          disabled={disabled}
        >
          <div className="flex flex-wrap gap-1 flex-1 min-w-0">
            {value.length === 0 ? (
              <span>{placeholder}</span>
            ) : multiple ? (
              <>
                {selectedLabels.slice(0, maxTagCount).map((label, index) => (
                  <Badge
                    key={index}
                    variant="secondary"
                    className="text-xs flex items-center gap-1"
                  >
                    <span>{label}</span>
                    <div
                      role="button"
                      tabIndex={0}
                      className="flex items-center justify-center w-3 h-3 rounded hover:bg-muted-foreground/20 transition-colors cursor-pointer"
                      onClick={(e) => {
                        e.preventDefault()
                        e.stopPropagation()
                        removeValue(value[index])
                      }}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault()
                          e.stopPropagation()
                          removeValue(value[index])
                        }
                      }}
                      aria-label={`移除 ${label}`}
                    >
                      <X className="h-2 w-2" />
                    </div>
                  </Badge>
                ))}
                {selectedLabels.length > maxTagCount && (
                  <Badge variant="secondary" className="text-xs">
                    +{selectedLabels.length - maxTagCount}
                  </Badge>
                )}
              </>
            ) : (
              <span>{selectedLabels[0] || placeholder}</span>
            )}
          </div>
          <div className="flex items-center gap-1">
            {multiple && value.length > 0 && (
              <div
                role="button"
                tabIndex={0}
                className="flex items-center justify-center w-4 h-4 rounded hover:bg-muted transition-colors cursor-pointer"
                onClick={(e) => {
                  e.preventDefault()
                  e.stopPropagation()
                  clearAll()
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault()
                    e.stopPropagation()
                    clearAll()
                  }
                }}
                aria-label="清空所有选择"
              >
                <X className="h-3 w-3 opacity-70 hover:opacity-100" />
              </div>
            )}
            <ChevronDown className="h-4 w-4 opacity-50" />
          </div>
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-auto min-w-80 p-0" align="start">
        <div className="flex">
          {levelOptions.map((levelOpts, level) => (
            <div
              key={level}
              className={cn(
                'border-r last:border-r-0 max-h-60 overflow-y-auto',
                level === 0 ? 'min-w-48' : 'min-w-40'
              )}
            >
              {levelOpts.map((option) => (
                <div
                  key={option.value}
                  className={cn(
                    'flex items-center justify-between px-3 py-2 text-sm cursor-pointer hover:bg-accent',
                    option.disabled && 'opacity-50 cursor-not-allowed',
                    multiple && value.includes(option.value) && 'bg-accent',
                    !multiple && selectedPath[level]?.value === option.value && 'bg-accent'
                  )}
                  onClick={() => handleOptionClick(option, level)}
                >
                  <div className="flex items-center gap-2 flex-1 min-w-0">
                    {multiple && (
                      <div
                        className={cn(
                          'w-4 h-4 border rounded flex items-center justify-center',
                          value.includes(option.value) && 'bg-primary border-primary'
                        )}
                        onClick={(e) => handleCheckboxClick(option, e)}
                      >
                        {value.includes(option.value) && (
                          <Check className="w-3 h-3 text-primary-foreground" />
                        )}
                      </div>
                    )}
                    <span className="truncate">{option.label}</span>
                  </div>
                  {option.children && option.children.length > 0 && (
                    <ChevronRight className="w-4 h-4 opacity-50" />
                  )}
                </div>
              ))}
            </div>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  )
}
