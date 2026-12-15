'use client'

import * as React from 'react'
import { Check, ChevronsUpDown, X } from 'lucide-react'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

interface MultiSelectOption {
  label: string
  value: string | number
}

interface MultiSelectProps {
  options: MultiSelectOption[]
  defaultValue?: (string | number)[]
  value?: (string | number)[]
  onValueChange?: (value: (string | number)[]) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  /** 紧凑触发器：固定 h-8 按钮 + 选中计数徽章，适合筛选条；默认触发器平铺选中徽章，适合表单 */
  compact?: boolean
  ariaLabel?: string
}

function MultiSelect({
  options,
  defaultValue = [],
  value,
  onValueChange,
  placeholder = '请选择...',
  className,
  disabled = false,
  compact = false,
  ariaLabel,
}: MultiSelectProps) {
  const [open, setOpen] = React.useState(false)
  const [search, setSearch] = React.useState('')

  // 使用受控模式时使用 value，否则使用内部状态
  const [internalValue, setInternalValue] = React.useState<(string | number)[]>(defaultValue)
  const isControlled = value !== undefined
  const currentValue = isControlled ? value : internalValue

  const commitValue = (next: (string | number)[]) => {
    if (!isControlled) setInternalValue(next)
    onValueChange?.(next)
  }

  const toggleValue = (optionValue: string | number) => {
    if (currentValue.includes(optionValue)) {
      commitValue(currentValue.filter((v) => v !== optionValue))
    } else {
      commitValue([...currentValue, optionValue])
    }
  }

  const selectedOptions = options.filter((option) => currentValue.includes(option.value))

  const handleOpenChange = (nextOpen: boolean) => {
    if (disabled) return
    setOpen(nextOpen)
    if (!nextOpen) setSearch('')
  }

  // 搜索框为空时按 Backspace 移除最后一个已选项（多选组件通行约定）
  const handleInputKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Backspace' && !search && currentValue.length > 0) {
      commitValue(currentValue.slice(0, -1))
    }
  }

  return (
    <Popover open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger asChild>
        {compact ? (
          <button
            type="button"
            aria-label={ariaLabel}
            disabled={disabled}
            className={cn(
              'flex h-8 w-full items-center justify-between gap-1 rounded-md border border-input bg-transparent px-3 text-sm shadow-xs outline-none focus-visible:ring-2 focus-visible:ring-ring',
              selectedOptions.length === 0 && 'text-muted-foreground',
              disabled && 'cursor-not-allowed opacity-50',
              className
            )}
          >
            <span className="truncate">{placeholder}</span>
            <span className="flex shrink-0 items-center gap-1">
              {selectedOptions.length > 0 && (
                <Badge
                  variant="secondary"
                  className="h-5 px-1.5 text-[11px] font-normal tabular-nums"
                >
                  {selectedOptions.length}
                </Badge>
              )}
              <ChevronsUpDown className="h-3.5 w-3.5 opacity-50" />
            </span>
          </button>
        ) : (
          <div
            role="combobox"
            aria-label={ariaLabel}
            aria-expanded={open}
            tabIndex={disabled ? -1 : 0}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault()
                handleOpenChange(!open)
              }
            }}
            className={cn(
              'flex min-h-9 w-full cursor-pointer items-center justify-between gap-1 rounded-md border border-input bg-transparent px-3 py-1.5 text-sm shadow-xs outline-none focus-visible:ring-2 focus-visible:ring-ring',
              disabled && 'cursor-not-allowed opacity-50',
              className
            )}
          >
            <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1">
              {selectedOptions.length === 0 && (
                <span className="text-muted-foreground">{placeholder}</span>
              )}
              {selectedOptions.map((option) => (
                <Badge key={option.value} variant="secondary" className="font-normal">
                  {option.label}
                  {!disabled && (
                    <span
                      role="button"
                      tabIndex={-1}
                      className="ml-1 rounded-full outline-none"
                      onPointerDown={(e) => {
                        e.preventDefault()
                        e.stopPropagation()
                      }}
                      onClick={(e) => {
                        e.stopPropagation()
                        toggleValue(option.value)
                      }}
                    >
                      <X className="h-3 w-3 text-muted-foreground hover:text-foreground" />
                    </span>
                  )}
                </Badge>
              ))}
            </div>
            <ChevronsUpDown className="h-3.5 w-3.5 shrink-0 opacity-50" />
          </div>
        )}
      </PopoverTrigger>
      <PopoverContent
        className="w-[var(--radix-popover-trigger-width)] min-w-[160px] p-0"
        align="start"
      >
        <Command>
          <CommandInput
            value={search}
            onValueChange={setSearch}
            onKeyDown={handleInputKeyDown}
            placeholder="搜索..."
            className="h-8"
          />
          <CommandList>
            <CommandEmpty>未找到选项</CommandEmpty>
            <CommandGroup className="max-h-64 overflow-auto">
              {options.map((option) => {
                const selected = currentValue.includes(option.value)
                return (
                  <CommandItem
                    key={option.value}
                    value={option.label}
                    onSelect={() => toggleValue(option.value)}
                    className="cursor-pointer"
                  >
                    <Check className={cn('mr-2 h-4 w-4', selected ? 'opacity-100' : 'opacity-0')} />
                    {option.label}
                  </CommandItem>
                )
              })}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}

export { MultiSelect }
