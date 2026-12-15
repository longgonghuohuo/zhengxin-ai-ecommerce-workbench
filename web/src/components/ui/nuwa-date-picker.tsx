import React from 'react'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { Calendar } from '@/components/ui/calendar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { CalendarIcon } from 'lucide-react'
import { cn } from '@/lib/utils'

interface NuwaDatePickerProps {
  value?: Date | null
  onChange: (date: Date | null) => void
  placeholder?: string
  disabled?: boolean
  showTime?: boolean
  className?: string
}

export const NuwaDatePicker: React.FC<NuwaDatePickerProps> = ({
  value,
  onChange,
  placeholder = '选择日期',
  disabled = false,
  showTime = true,
  className,
}) => {
  const [timeValue, setTimeValue] = React.useState(() => {
    if (value) {
      return format(value, 'HH:mm')
    }
    return '00:00'
  })

  const handleDateSelect = (selectedDate: Date | undefined) => {
    if (!selectedDate) {
      onChange(null)
      return
    }

    // 如果显示时间选择，则合并日期和时间
    if (showTime) {
      const [hours, minutes] = (timeValue || '00:00').split(':').map(Number)
      const newDate = new Date(selectedDate)
      newDate.setHours(hours, minutes, 0, 0)
      onChange(newDate)
    } else {
      onChange(selectedDate)
    }
  }

  const handleTimeChange = (time: string) => {
    setTimeValue(time)
    if (value) {
      const [hours, minutes] = (time || '00:00').split(':').map(Number)
      const newDate = new Date(value)
      newDate.setHours(hours, minutes, 0, 0)
      onChange(newDate)
    }
  }

  const formatDisplayValue = (date: Date) => {
    if (showTime) {
      return format(date, 'yyyy-MM-dd HH:mm', { locale: zhCN })
    }
    return format(date, 'yyyy-MM-dd', { locale: zhCN })
  }

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          className={cn(
            'w-full justify-start text-left font-normal',
            !value && 'text-muted-foreground',
            className
          )}
          disabled={disabled}
        >
          <CalendarIcon className="mr-2 h-4 w-4" />
          {value ? formatDisplayValue(value) : placeholder}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-auto p-0" align="start">
        <Calendar
          mode="single"
          selected={value || undefined}
          onSelect={handleDateSelect}
          initialFocus
        />
        {showTime && (
          <div className="p-3 border-t">
            <div className="flex items-center gap-2">
              <span className="text-sm font-medium">时间:</span>
              <Input
                type="time"
                value={timeValue}
                onChange={(e) => handleTimeChange(e.target.value)}
                className="w-24"
              />
            </div>
          </div>
        )}
      </PopoverContent>
    </Popover>
  )
}
