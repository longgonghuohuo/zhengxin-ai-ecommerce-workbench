import React from 'react'
import { cn } from '@/lib/utils'

interface RichViewProps {
  content?: string
  className?: string
  maxHeight?: string
}

const RichView: React.FC<RichViewProps> = ({ content = '', className, maxHeight = '200px' }) => {
  if (!content) {
    return <div className={cn('text-muted-foreground italic', className)}>暂无内容</div>
  }

  return (
    <div
      className={cn(
        'prose prose-sm max-w-none',
        'p-3 border border-border rounded-md bg-secondary',
        'overflow-auto',
        className
      )}
      style={{ maxHeight }}
    >
      <div
        dangerouslySetInnerHTML={{ __html: content }}
        className="whitespace-pre-wrap break-words"
      />
    </div>
  )
}

export default RichView
