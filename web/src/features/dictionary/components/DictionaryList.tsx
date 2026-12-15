import React from 'react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import { PlusIcon, PencilIcon, TrashIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { NuwaDictionary } from '../types'

interface DictionaryListProps {
  dictionaries: NuwaDictionary[]
  selectedId: number
  isLoading?: boolean
  onSelect: (dictionary: NuwaDictionary) => void
  onAdd: () => void
  onEdit: (dictionary: NuwaDictionary) => void
  onDelete: (dictionary: NuwaDictionary) => void
}

export function DictionaryList({
  dictionaries,
  selectedId,
  isLoading = false,
  onSelect,
  onAdd,
  onEdit,
  onDelete,
}: DictionaryListProps) {
  if (isLoading) {
    return (
      <div className="flex-none w-80 bg-white dark:bg-foreground rounded-lg border p-4">
        <div className="flex justify-between items-center mb-4">
          <span className="text-lg font-bold">字典列表</span>
          <Button size="sm" disabled>
            <PlusIcon className="h-4 w-4 mr-2" />
            新增
          </Button>
        </div>
        <div className="space-y-2">
          {Array(5)
            .fill(0)
            .map((_, i) => (
              <div key={i} className="h-16 bg-muted animate-pulse rounded" />
            ))}
        </div>
      </div>
    )
  }

  return (
    <div className="flex-none w-80 bg-white dark:bg-foreground rounded-lg border p-4">
      <div className="flex justify-between items-center mb-4">
        <span className="text-lg font-bold">字典列表</span>
        <Button size="sm" onClick={onAdd}>
          <PlusIcon className="h-4 w-4 mr-2" />
          新增
        </Button>
      </div>

      <ScrollArea className="h-[calc(100vh-300px)] pr-4">
        <div className="space-y-2 pr-2">
          {dictionaries.length > 0 ? (
            dictionaries.map((dictionary) => (
              <div
                key={dictionary.ID}
                className={cn(
                  'rounded-lg flex justify-between items-center p-3 cursor-pointer transition-colors',
                  'hover:bg-primary/10 dark:hover:bg-primary',
                  selectedId === dictionary.ID
                    ? 'bg-primary/10 dark:bg-primary border-primary/30 dark:border-primary border'
                    : 'bg-secondary dark:bg-foreground'
                )}
                onClick={() => onSelect(dictionary)}
              >
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <span className="font-medium truncate">{dictionary.name}</span>
                    <Badge
                      variant={dictionary.status ? 'default' : 'secondary'}
                      className="text-xs"
                    >
                      {dictionary.status ? '启用' : '停用'}
                    </Badge>
                  </div>
                  <div className="text-sm text-muted-foreground truncate">{dictionary.type}</div>
                  {dictionary.desc && (
                    <div className="text-xs text-muted-foreground truncate mt-1">
                      {dictionary.desc}
                    </div>
                  )}
                </div>

                <div className="flex gap-1 ml-2">
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-8 w-8 p-0"
                    onClick={(e) => {
                      e.stopPropagation()
                      onEdit(dictionary)
                    }}
                  >
                    <PencilIcon className="h-4 w-4 text-primary" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-8 w-8 p-0"
                    onClick={(e) => {
                      e.stopPropagation()
                      onDelete(dictionary)
                    }}
                  >
                    <TrashIcon className="h-4 w-4 text-red-500" />
                  </Button>
                </div>
              </div>
            ))
          ) : (
            <div className="text-center py-8 text-muted-foreground">暂无字典数据</div>
          )}
        </div>
      </ScrollArea>
    </div>
  )
}
