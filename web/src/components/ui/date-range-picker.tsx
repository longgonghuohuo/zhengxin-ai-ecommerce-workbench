import * as React from 'react'
import { format, subDays, subMonths, startOfMonth, endOfMonth, isSameDay } from 'date-fns'
import { Calendar as CalendarIcon } from 'lucide-react'
import { DateRange } from 'react-day-picker'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

interface DatePickerWithRangeProps {
  className?: string
  date?: DateRange
  onDateChange?: (date: DateRange | undefined) => void
}

// 全局日期区间快捷键：所有用到 DatePickerWithRange 的页面自动生效
const PRESETS: Array<{ label: string; range: () => DateRange }> = [
  { label: '昨天', range: () => ({ from: subDays(new Date(), 1), to: subDays(new Date(), 1) }) },
  { label: '最近7天', range: () => ({ from: subDays(new Date(), 6), to: new Date() }) },
  { label: '最近14天', range: () => ({ from: subDays(new Date(), 13), to: new Date() }) },
  { label: '最近30天', range: () => ({ from: subDays(new Date(), 29), to: new Date() }) },
  { label: '最近90天', range: () => ({ from: subDays(new Date(), 89), to: new Date() }) },
  {
    label: '上个月',
    range: () => ({ from: startOfMonth(subMonths(new Date(), 1)), to: endOfMonth(subMonths(new Date(), 1)) }),
  },
]

export function DatePickerWithRange({ className, date, onDateChange }: DatePickerWithRangeProps) {
  const [open, setOpen] = React.useState(false)

  const matchPreset = (p: (typeof PRESETS)[number]) => {
    if (!date?.from || !date?.to) return false
    const r = p.range()
    return isSameDay(date.from, r.from!) && isSameDay(date.to, r.to!)
  }

  return (
    <div className={cn('grid gap-2', className)}>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            id="date"
            variant={'outline'}
            className={cn(
              'w-full justify-start text-left font-normal',
              !date && 'text-muted-foreground'
            )}
          >
            <CalendarIcon className="mr-2 h-4 w-4" />
            {date?.from ? (
              date.to ? (
                <>
                  {format(date.from, 'yyyy-MM-dd')} - {format(date.to, 'yyyy-MM-dd')}
                </>
              ) : (
                format(date.from, 'yyyy-MM-dd')
              )
            ) : (
              <span>选择日期范围</span>
            )}
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-0" align="start">
          <Calendar
            initialFocus
            mode="range"
            defaultMonth={date?.from}
            selected={date}
            onSelect={onDateChange}
            numberOfMonths={2}
          />
          <div className="flex flex-wrap items-center gap-1 border-t px-3 py-2">
            {PRESETS.map((p) => (
              <Button
                key={p.label}
                variant="ghost"
                size="sm"
                className={cn(
                  'h-7 px-2.5 text-xs text-primary hover:bg-primary/10',
                  matchPreset(p) && 'bg-primary/10 font-medium'
                )}
                onClick={() => {
                  onDateChange?.(p.range())
                  setOpen(false)
                }}
              >
                {p.label}
              </Button>
            ))}
          </div>
        </PopoverContent>
      </Popover>
    </div>
  )
}
