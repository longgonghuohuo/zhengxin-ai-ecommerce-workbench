import React from 'react'
import { Card } from '@/components/ui/card'
import { Plus } from 'lucide-react'

interface AddServerCardProps {
  onClick: () => void
}

export function AddServerCard({ onClick }: AddServerCardProps) {
  return (
    <Card
      className="h-[260px] border-2 border-dashed border-muted-foreground/25 hover:border-primary/50 hover:bg-muted/50 transition-colors duration-300 flex flex-col items-center justify-center cursor-pointer"
      onClick={onClick}
    >
      <div className="flex flex-col items-center justify-center p-6">
        <Plus className="h-12 w-12 text-muted-foreground/50 mb-3" />
        <p className="text-base font-medium text-muted-foreground">
          新增服务器
        </p>
      </div>
    </Card>
  )
}