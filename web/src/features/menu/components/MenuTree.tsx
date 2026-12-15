import { useState } from 'react'
import {
  ChevronDownIcon,
  ChevronRightIcon,
  FolderIcon,
  FileIcon,
  MoreHorizontalIcon,
  PencilIcon,
  TrashIcon,
  PlusCircleIcon,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { MenuResponse } from '../types'

interface MenuTreeProps {
  menus: MenuResponse[]
  onAddChild?: (parentId: number) => void
  onEdit?: (menu: MenuResponse) => void
  onDelete?: (id: number) => void
  onSelect?: (menu: MenuResponse) => void
  selectedId?: number
  className?: string
}

export function MenuTree({
  menus,
  onAddChild,
  onEdit,
  onDelete,
  onSelect,
  selectedId,
  className,
}: MenuTreeProps) {
  return (
    <div className={cn('rounded-md border p-2', className)}>
      <h3 className="mb-2 font-medium">菜单树</h3>
      <div className="space-y-1">
        {menus.map((menu) => (
          <MenuTreeNode
            key={menu.ID}
            menu={menu}
            level={0}
            onAddChild={onAddChild}
            onEdit={onEdit}
            onDelete={onDelete}
            onSelect={onSelect}
            selectedId={selectedId}
          />
        ))}
      </div>
    </div>
  )
}

interface MenuTreeNodeProps {
  menu: MenuResponse
  level: number
  onAddChild?: (parentId: number) => void
  onEdit?: (menu: MenuResponse) => void
  onDelete?: (id: number) => void
  onSelect?: (menu: MenuResponse) => void
  selectedId?: number
}

function MenuTreeNode({
  menu,
  level,
  onAddChild,
  onEdit,
  onDelete,
  onSelect,
  selectedId,
}: MenuTreeNodeProps) {
  const [expanded, setExpanded] = useState(false)
  const hasChildren = menu.children && menu.children.length > 0
  const isSelected = selectedId === menu.ID

  return (
    <div className="select-none">
      <div
        className={cn(
          'flex items-center rounded-md px-2 py-1 hover:bg-muted/50',
          isSelected && 'bg-muted font-medium'
        )}
      >
        <button
          type="button"
          className={cn('mr-1 h-4 w-4 shrink-0', hasChildren ? 'opacity-100' : 'opacity-0')}
          onClick={() => setExpanded(!expanded)}
        >
          {hasChildren &&
            (expanded ? (
              <ChevronDownIcon className="h-4 w-4" />
            ) : (
              <ChevronRightIcon className="h-4 w-4" />
            ))}
        </button>

        <div className="flex flex-1 items-center truncate" onClick={() => onSelect?.(menu)}>
          {hasChildren ? (
            <FolderIcon className="mr-2 h-4 w-4 text-primary" />
          ) : (
            <FileIcon className="mr-2 h-4 w-4 text-muted-foreground" />
          )}
          <span className="truncate">
            {menu.meta?.title || menu.name}
            <span className="ml-1 text-xs text-muted-foreground">({menu.path})</span>
          </span>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              className="h-7 w-7 opacity-0 group-hover:opacity-100"
            >
              <MoreHorizontalIcon className="h-4 w-4" />
              <span className="sr-only">操作</span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={() => onAddChild?.(menu.ID || 0)}>
              <PlusCircleIcon className="mr-2 h-4 w-4" />
              <span>添加子菜单</span>
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => onEdit?.(menu)}>
              <PencilIcon className="mr-2 h-4 w-4" />
              <span>编辑</span>
            </DropdownMenuItem>
            <DropdownMenuItem
              onClick={() => onDelete?.(menu.ID || 0)}
              className="text-destructive focus:text-destructive"
            >
              <TrashIcon className="mr-2 h-4 w-4" />
              <span>删除</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {hasChildren && expanded && (
        <div className={cn('ml-4 pl-2 border-l border-border/50')}>
          {menu.children?.map((child) => (
            <MenuTreeNode
              key={child.ID}
              menu={child}
              level={level + 1}
              onAddChild={onAddChild}
              onEdit={onEdit}
              onDelete={onDelete}
              onSelect={onSelect}
              selectedId={selectedId}
            />
          ))}
        </div>
      )}
    </div>
  )
}
