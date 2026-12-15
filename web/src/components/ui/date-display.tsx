import React from 'react'
import { Calendar } from 'lucide-react'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from './tooltip'

interface DateDisplayProps {
  date: string | null | undefined
  className?: string
}

export const DateDisplay: React.FC<DateDisplayProps> = ({ date, className = '' }) => {
  if (!date) {
    return <span className={`text-muted-foreground ${className}`}>-</span>
  }

  // 格式化显示短日期时间 (MM-dd HH:mm)
  const formatShortDate = (dateStr: string) => {
    const d = new Date(dateStr)
    const month = (d.getMonth() + 1).toString().padStart(2, '0')
    const day = d.getDate().toString().padStart(2, '0')
    const hour = d.getHours().toString().padStart(2, '0')
    const minute = d.getMinutes().toString().padStart(2, '0')
    return `${month}-${day} ${hour}:${minute}`
  }

  // 格式化完整日期时间 (YYYY-MM-dd HH:mm:ss)
  const formatFullDate = (dateStr: string) => {
    const d = new Date(dateStr)
    const year = d.getFullYear()
    const month = (d.getMonth() + 1).toString().padStart(2, '0')
    const day = d.getDate().toString().padStart(2, '0')
    const hour = d.getHours().toString().padStart(2, '0')
    const minute = d.getMinutes().toString().padStart(2, '0')
    const second = d.getSeconds().toString().padStart(2, '0')
    return `${year}-${month}-${day} ${hour}:${minute}:${second}`
  }

  const shortDate = formatShortDate(date)
  const fullDate = formatFullDate(date)

  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <div className={`flex items-center gap-1 cursor-help ${className}`}>
            <Calendar className="h-3 w-3 text-muted-foreground" />
            <span>{shortDate}</span>
          </div>
        </TooltipTrigger>
        <TooltipContent>
          <p>{fullDate}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  )
}
