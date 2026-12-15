import React from 'react'
import { AlertTriangle } from 'lucide-react'
import { cn } from '@/lib/utils'

interface WarningBarProps {
  title: string
  href?: string
  className?: string
}

const WarningBar: React.FC<WarningBarProps> = ({ title, href, className }) => {
  const handleClick = () => {
    if (href) {
      window.open(href, '_blank')
    }
  }

  return (
    <div
      className={cn(
        'px-4 flex items-center rounded-sm bg-amber-50 gap-2 text-amber-500 dark:bg-amber-700 dark:text-muted-foreground',
        href && 'cursor-pointer hover:bg-amber-100 dark:hover:bg-amber-600 transition-colors',
        className
      )}
      onClick={handleClick}
    >
      <AlertTriangle className="text-xl w-5 h-5" />
      <span>{title}</span>
    </div>
  )
}

export default WarningBar
