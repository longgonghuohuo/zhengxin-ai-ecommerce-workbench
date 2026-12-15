'use client'

import * as React from 'react'
import { Check, ChevronsUpDown } from 'lucide-react'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

interface ComboboxOption {
  value: string
  label: string
}

interface ComboboxProps {
  options: ComboboxOption[]
  value?: string
  onValueChange?: (value: string) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  ariaLabel?: string
  searchPlaceholder?: string
  emptyText?: string
  allowCustomValue?: boolean
}

function Combobox({
  options,
  value,
  onValueChange,
  placeholder = '选择选项...',
  className,
  disabled = false,
  ariaLabel,
  searchPlaceholder = '搜索或输入新分组...',
  emptyText = '未找到分组',
  allowCustomValue = true,
}: ComboboxProps) {
  const [open, setOpen] = React.useState(false)
  const [searchValue, setSearchValue] = React.useState('')

  const handleSelect = (currentValue: string) => {
    onValueChange?.(currentValue === value ? '' : currentValue)
    setOpen(false)
  }

  const handleInputKeyDown = (e: React.KeyboardEvent) => {
    if (allowCustomValue && e.key === 'Enter' && searchValue.trim()) {
      e.preventDefault()
      onValueChange?.(searchValue.trim())
      setOpen(false)
      setSearchValue('')
    }
  }

  const displayValue = value
    ? options.find((option) => option.value === value)?.label || value
    : placeholder

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-label={ariaLabel}
          aria-expanded={open}
          className={cn('justify-between', className)}
          disabled={disabled}
        >
          {displayValue}
          <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[200px] p-0">
        <Command>
          <CommandInput
            placeholder={searchPlaceholder}
            value={searchValue}
            onValueChange={setSearchValue}
            onKeyDown={handleInputKeyDown}
          />
          <CommandList>
            <CommandEmpty>
              {allowCustomValue && searchValue.trim() ? (
                <div className="py-2 text-center">
                  <div className="text-sm">{emptyText}</div>
                  <div className="text-xs text-muted-foreground mt-1">
                    按 Enter 键创建 "{searchValue.trim()}"
                  </div>
                </div>
              ) : (
                emptyText
              )}
            </CommandEmpty>
            <CommandGroup>
              {options.map((option) => (
                <CommandItem key={option.value} value={option.value} onSelect={handleSelect}>
                  <Check
                    className={cn(
                      'mr-2 h-4 w-4',
                      value === option.value ? 'opacity-100' : 'opacity-0'
                    )}
                  />
                  {option.label}
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}

export { Combobox }
