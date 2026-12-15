import React from 'react'
import { format, isAfter, addMinutes } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { Calendar } from '@/components/ui/calendar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { CalendarIcon, X } from 'lucide-react'
import { cn } from '@/lib/utils'

interface ScheduledDatePickerProps {
  value?: Date | null
  onChange: (date: Date | null) => void
  placeholder?: string
  disabled?: boolean
  className?: string
  /**
   * 最小可选时间偏移（分钟）
   * 默认为5分钟，即只能选择5分钟后的时间
   */
  minOffsetMinutes?: number
}

export const ScheduledDatePicker: React.FC<ScheduledDatePickerProps> = ({
  value,
  onChange,
  placeholder = '选择定时发送时间',
  disabled = false,
  className,
  minOffsetMinutes = 5,
}) => {
  const [open, setOpen] = React.useState(false)

  // 获取最小可选时间（当前时间 + 偏移分钟）
  const getMinDateTime = () => {
    return addMinutes(new Date(), minOffsetMinutes)
  }

  // 初始化时间值
  const [timeValue, setTimeValue] = React.useState(() => {
    if (value && value instanceof Date && !isNaN(value.getTime())) {
      return format(value, 'HH:mm')
    }
    // 默认设置为当前时间 + 偏移分钟
    const defaultTime = getMinDateTime()
    return format(defaultTime, 'HH:mm')
  })

  // 检查日期是否可选（必须是今天或未来的日期）
  const isDateDisabled = (date: Date) => {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const checkDate = new Date(date)
    checkDate.setHours(0, 0, 0, 0)
    return checkDate < today
  }

  // 检查时间是否有效（必须是未来时间）
  const isTimeValid = (date: Date) => {
    const minTime = getMinDateTime()
    return isAfter(date, minTime)
  }

  const handleDateSelect = (selectedDate: Date | undefined) => {
    if (!selectedDate) {
      onChange(null)
      setOpen(false)
      return
    }

    // 合并日期和时间
    const [hours, minutes] = timeValue.split(':').map(Number)
    const newDate = new Date(selectedDate)
    newDate.setHours(hours, minutes, 0, 0)

    // 检查合成的时间是否有效
    if (isTimeValid(newDate)) {
      onChange(newDate)
    } else {
      // 如果选择的时间不够未来，自动调整为最小可选时间
      const minTime = getMinDateTime()
      const adjustedDate = new Date(selectedDate)
      adjustedDate.setHours(minTime.getHours(), minTime.getMinutes(), 0, 0)

      // 如果调整后的时间还是在今天之前，说明选择的是今天，需要使用最小时间
      if (adjustedDate <= minTime) {
        onChange(minTime)
        setTimeValue(format(minTime, 'HH:mm'))
      } else {
        onChange(adjustedDate)
        setTimeValue(format(adjustedDate, 'HH:mm'))
      }
    }

    setOpen(false)
  }

  const handleTimeChange = (time: string) => {
    setTimeValue(time)
    if (value && value instanceof Date && !isNaN(value.getTime())) {
      const [hours, minutes] = time.split(':').map(Number)
      const newDate = new Date(value)
      newDate.setHours(hours, minutes, 0, 0)

      // 检查新时间是否有效
      if (isTimeValid(newDate)) {
        onChange(newDate)
      } else {
        // 时间无效，重置为最小可选时间
        const minTime = getMinDateTime()
        onChange(minTime)
        setTimeValue(format(minTime, 'HH:mm'))
      }
    }
  }

  const handleClear = (e: React.MouseEvent) => {
    e.preventDefault()
    e.stopPropagation()
    onChange(null)
  }

  const formatDisplayValue = (date: Date) => {
    try {
      if (!date || !(date instanceof Date) || isNaN(date.getTime())) {
        return null
      }
      return format(date, 'yyyy年MM月dd日 HH:mm', { locale: zhCN })
    } catch (error) {
      console.warn('Date formatting error:', error)
      return null
    }
  }

  const displayValue = value ? formatDisplayValue(value) : null

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          className={cn(
            'w-full justify-start text-left font-normal relative',
            !value && 'text-muted-foreground',
            className
          )}
          disabled={disabled}
        >
          <CalendarIcon className="mr-2 h-4 w-4" />
          {displayValue || placeholder}
          {value && !disabled && (
            <button
              onClick={handleClear}
              className="ml-auto h-4 w-4 opacity-50 hover:opacity-100"
              type="button"
            >
              <X className="h-3 w-3" />
            </button>
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-auto p-0" align="start">
        <Calendar
          mode="single"
          selected={value || undefined}
          onSelect={handleDateSelect}
          disabled={isDateDisabled}
          initialFocus
        />
        <div className="p-3 border-t">
          <div className="flex items-center gap-2 mb-2">
            <span className="text-sm font-medium">时间:</span>
            <Input
              type="time"
              value={timeValue}
              onChange={(e) => handleTimeChange(e.target.value)}
              className="w-24"
            />
          </div>
          <p className="text-xs text-muted-foreground">只能选择 {minOffsetMinutes} 分钟后的时间</p>
        </div>
      </PopoverContent>
    </Popover>
  )
}
