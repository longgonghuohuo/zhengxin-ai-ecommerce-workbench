/**
 * 会话审计筛选器：可搜索的下拉选择（成员 / Agent）
 *
 * 与关键词搜索分离——关键词只做标题模糊匹配，成员和 Agent 走独立的
 * 精确筛选（后端 s.created_by / s.agent_uuid），避免同名歧义。
 */

import { useState } from 'react'
import { Check, ChevronsUpDown, X } from 'lucide-react'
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
import { cn } from '@/lib/utils'

export interface AuditFilterOption {
  value: string
  label: string
  /** 头像 URL（成员）或 emoji（Agent） */
  avatar?: string
}

interface AuditFilterPickerProps {
  options: AuditFilterOption[]
  value?: string
  onValueChange: (value: string) => void
  placeholder: string
  searchPlaceholder?: string
  emptyText?: string
  loading?: boolean
  disabled?: boolean
  className?: string
}

function OptionAvatar({ avatar, label }: { avatar?: string; label: string }) {
  if (!avatar) {
    return (
      <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-muted text-[10px] text-muted-foreground">
        {label.slice(0, 1) || '?'}
      </span>
    )
  }
  // 头像既可能是图片 URL，也可能是 emoji（Agent 头像）
  if (/^(https?:)?\//.test(avatar) || avatar.startsWith('data:')) {
    return <img src={avatar} alt="" className="size-5 shrink-0 rounded-full object-cover" />
  }
  return <span className="shrink-0 text-base leading-none">{avatar}</span>
}

export function AuditFilterPicker({
  options,
  value,
  onValueChange,
  placeholder,
  searchPlaceholder = '搜索…',
  emptyText = '无匹配项',
  loading = false,
  disabled = false,
  className,
}: AuditFilterPickerProps) {
  const [open, setOpen] = useState(false)
  const selected = options.find((option) => option.value === value)

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-expanded={open}
          disabled={disabled}
          className={cn('justify-between bg-background font-normal', className)}
        >
          <span className="flex min-w-0 items-center gap-2">
            {selected ? (
              <>
                <OptionAvatar avatar={selected.avatar} label={selected.label} />
                <span className="truncate">{selected.label}</span>
              </>
            ) : (
              <span className="text-muted-foreground">{placeholder}</span>
            )}
          </span>
          {selected ? (
            <span
              role="button"
              tabIndex={-1}
              aria-label="清除筛选"
              className="ml-2 shrink-0 rounded p-0.5 text-muted-foreground transition-colors hover:text-foreground"
              onPointerDown={(event) => {
                event.preventDefault()
                event.stopPropagation()
                onValueChange('')
              }}
            >
              <X className="h-3.5 w-3.5" />
            </span>
          ) : (
            <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[var(--radix-popover-trigger-width)] min-w-[220px] p-0" align="start">
        <Command>
          <CommandInput placeholder={searchPlaceholder} />
          <CommandList>
            <CommandEmpty>{loading ? '加载中…' : emptyText}</CommandEmpty>
            <CommandGroup>
              <CommandItem
                value="__all__"
                onSelect={() => {
                  onValueChange('')
                  setOpen(false)
                }}
              >
                <Check className={cn('mr-2 h-4 w-4', value ? 'opacity-0' : 'opacity-100')} />
                <span className="text-muted-foreground">全部</span>
              </CommandItem>
              {options.map((option) => (
                <CommandItem
                  key={option.value}
                  value={`${option.label} ${option.value}`}
                  onSelect={() => {
                    onValueChange(option.value === value ? '' : option.value)
                    setOpen(false)
                  }}
                >
                  <Check
                    className={cn(
                      'mr-2 h-4 w-4',
                      option.value === value ? 'opacity-100' : 'opacity-0'
                    )}
                  />
                  <span className="flex min-w-0 items-center gap-2">
                    <OptionAvatar avatar={option.avatar} label={option.label} />
                    <span className="truncate">{option.label}</span>
                  </span>
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}
