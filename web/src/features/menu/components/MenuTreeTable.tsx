import React from 'react'
import {
  DndContext,
  pointerWithin,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
  DragMoveEvent,
  DragOverlay,
  DragStartEvent,
  useDraggable,
  useDroppable,
} from '@dnd-kit/core'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  PencilIcon,
  TrashIcon,
  PlusIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  MoreHorizontal,
  CheckIcon,
  XIcon,
  GripVerticalIcon,
} from 'lucide-react'
import { IconRenderer } from '@/lib/icons/IconRenderer'
import type { MenuResponse } from '../types'

export type MenuDropPosition = 'before' | 'after' | 'inside'

interface DropIndicator {
  id: number
  position: MenuDropPosition
}

interface MenuTreeTableProps {
  menus: MenuResponse[]
  isLoading?: boolean
  onEdit: (menu: MenuResponse) => void
  onDelete: (id: number) => void
  onAddChild: (parentId: number) => void
  onReorder?: (reorderedMenus: MenuResponse[]) => void
  onExpandChange?: () => void
}

interface MenuRowProps {
  menu: MenuResponse
  level: number
  isExpanded: boolean
  expandedMenus: Set<number>
  dropIndicator: DropIndicator | null
  onToggleExpand: (menuId: number) => void
  onEdit: (menu: MenuResponse) => void
  onDelete: (id: number) => void
  onAddChild: (parentId: number) => void
}

interface DraggableMenuRowProps extends MenuRowProps {
  isDragOverlay?: boolean
}

// 使用通用图标渲染器
function renderIcon(iconName?: string) {
  return (
    <IconRenderer iconName={iconName} className="h-4 w-4" fallback={<div className="w-4 h-4" />} />
  )
}

// 在树里按 ID 查找菜单（含子孙）
function findMenuById(menuList: MenuResponse[], id: number): MenuResponse | null {
  for (const menu of menuList) {
    if (menu.ID === id) return menu
    if (menu.children) {
      const found = findMenuById(menu.children, id)
      if (found) return found
    }
  }
  return null
}

function DraggableMenuRow({
  menu,
  level,
  isExpanded,
  expandedMenus,
  dropIndicator,
  onToggleExpand,
  onEdit,
  onDelete,
  onAddChild,
  isDragOverlay = false,
}: DraggableMenuRowProps) {
  const hasChildren = menu.children && menu.children.length > 0

  // overlay 行必须用独立 id：dnd-kit 的注册表按 id 覆盖，同 id 注册会在
  // overlay 卸载时把真实行一并驱逐，导致该行此后无法拖拽/被拖入
  const dndId = isDragOverlay ? `overlay-${menu.ID}` : menu.ID!
  const {
    attributes,
    listeners,
    setNodeRef: setDragRef,
    isDragging,
  } = useDraggable({
    id: dndId,
    disabled: isDragOverlay,
  })
  const { setNodeRef: setDropRef } = useDroppable({
    id: dndId,
    disabled: isDragOverlay,
  })

  const setRowRef = (node: HTMLTableRowElement | null) => {
    setDragRef(node)
    setDropRef(node)
  }

  // 拖拽悬停指示：上/下边缘 = 同级排序，中间 = 移入为子菜单
  const dropPosition = dropIndicator && dropIndicator.id === menu.ID ? dropIndicator.position : null
  const dropClass =
    dropPosition === 'before'
      ? 'shadow-[inset_0_2px_0_0_var(--primary)]'
      : dropPosition === 'after'
        ? 'shadow-[inset_0_-2px_0_0_var(--primary)]'
        : dropPosition === 'inside'
          ? 'bg-primary/15'
          : ''

  const rowContent = (
    <>
      <TableCell>
        <div className="flex items-center" style={{ paddingLeft: `${level * 20}px` }}>
          {!isDragOverlay && (
            <div
              className="mr-2 cursor-grab active:cursor-grabbing opacity-0 group-hover:opacity-100"
              {...attributes}
              {...listeners}
            >
              <GripVerticalIcon className="h-4 w-4 text-muted-foreground" />
            </div>
          )}
          {hasChildren ? (
            <Button
              variant="ghost"
              size="sm"
              className="h-6 w-6 p-0 mr-2"
              onClick={() => onToggleExpand(menu.ID!)}
            >
              {isExpanded ? (
                <ChevronDownIcon className="h-4 w-4" />
              ) : (
                <ChevronRightIcon className="h-4 w-4" />
              )}
            </Button>
          ) : (
            <div className="w-6 mr-2" />
          )}
          <Badge variant="outline">{menu.ID}</Badge>
        </div>
      </TableCell>
      <TableCell>
        <div className="flex items-center gap-2">
          {renderIcon(menu.meta?.icon)}
          <span className="font-medium">{menu.meta?.title || menu.name}</span>
        </div>
      </TableCell>
      <TableCell>
        <div className="flex items-center justify-center">{renderIcon(menu.meta?.icon)}</div>
      </TableCell>
      <TableCell>{menu.name}</TableCell>
      <TableCell>{menu.path}</TableCell>
      <TableCell className="hidden md:table-cell max-w-[200px] truncate">
        {menu.component}
      </TableCell>
      <TableCell>
        <Badge variant="secondary">{menu.sort}</Badge>
      </TableCell>
      <TableCell className="text-center">
        {menu.hidden ? (
          <CheckIcon className="mx-auto h-4 w-4 text-green-500" />
        ) : (
          <XIcon className="mx-auto h-4 w-4 text-muted-foreground" />
        )}
      </TableCell>
      <TableCell className="text-center">
        {menu.meta?.keepAlive ? (
          <CheckIcon className="mx-auto h-4 w-4 text-green-500" />
        ) : (
          <XIcon className="mx-auto h-4 w-4 text-muted-foreground" />
        )}
      </TableCell>
      <TableCell>
        {!isDragOverlay && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" className="h-8 w-8 p-0">
                <span className="sr-only">打开菜单</span>
                <MoreHorizontal className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-48">
              <DropdownMenuLabel>操作</DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => onAddChild(menu.ID!)}>
                <PlusIcon className="h-4 w-4 mr-2" />
                新增子菜单
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => onEdit(menu)}>
                <PencilIcon className="h-4 w-4 mr-2" />
                编辑菜单
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={() => onDelete(menu.ID!)}
                className="text-destructive focus:text-destructive"
              >
                <TrashIcon className="h-4 w-4 mr-2" />
                删除菜单
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </TableCell>
    </>
  )

  if (isDragOverlay) {
    return <TableRow className="bg-background border shadow-lg">{rowContent}</TableRow>
  }

  return (
    <>
      <TableRow
        ref={setRowRef}
        className={`group ${isDragging ? 'opacity-50' : ''} ${dropClass}`}
      >
        {rowContent}
      </TableRow>

      {/* 递归渲染子菜单 */}
      {hasChildren &&
        isExpanded &&
        menu.children?.map((childMenu) => (
          <DraggableMenuRow
            key={childMenu.ID}
            menu={childMenu}
            level={level + 1}
            isExpanded={expandedMenus.has(childMenu.ID!)}
            expandedMenus={expandedMenus}
            dropIndicator={dropIndicator}
            onToggleExpand={onToggleExpand}
            onEdit={onEdit}
            onDelete={onDelete}
            onAddChild={onAddChild}
          />
        ))}
    </>
  )
}

export interface MenuTreeTableRef {
  expandAll: () => void
  collapseAll: () => void
  toggleExpand: (menuId: number) => void
  getExpandedMenus: () => Set<number>
  getMenusSize: () => number
  getTopLevelMenusSize: () => number
  getExpandedMenusSize: () => number
  getVisibleMenusSize: () => number
  getTotalMenusWithChildren: () => number
}

// 把 activeId 菜单（连同其子树）移动到 targetId 的前/后/内部，返回新树；非法移动返回 null
function moveMenuInTree(
  menuList: MenuResponse[],
  activeId: number,
  targetId: number,
  position: MenuDropPosition
): MenuResponse[] | null {
  const tree: MenuResponse[] = structuredClone(menuList)

  const activeNode = findMenuById(tree, activeId)
  const targetNode = findMenuById(tree, targetId)
  if (!activeNode || !targetNode) return null
  // 不能拖到自己或自己的子孙里
  if (findMenuById([activeNode], targetId)) return null

  const removeNode = (items: MenuResponse[]): boolean => {
    const index = items.findIndex((item) => item.ID === activeId)
    if (index !== -1) {
      items.splice(index, 1)
      return true
    }
    return items.some((item) => (item.children ? removeNode(item.children) : false))
  }
  removeNode(tree)

  // 目标兄弟列表统一重排为 10 的倍数，便于后续插入
  const renumber = (items: MenuResponse[]) => {
    items.forEach((item, index) => {
      item.sort = (index + 1) * 10
    })
  }

  if (position === 'inside') {
    activeNode.parentId = targetNode.ID
    targetNode.children = [...(targetNode.children ?? []), activeNode]
    renumber(targetNode.children)
  } else {
    const siblings = targetNode.parentId ? findMenuById(tree, targetNode.parentId)?.children : tree
    if (!siblings) return null
    const targetIndex = siblings.findIndex((item) => item.ID === targetId)
    if (targetIndex === -1) return null
    activeNode.parentId = targetNode.parentId ?? 0
    siblings.splice(position === 'before' ? targetIndex : targetIndex + 1, 0, activeNode)
    renumber(siblings)
  }

  return tree
}

export const MenuTreeTable = React.forwardRef<MenuTreeTableRef, MenuTreeTableProps>(
  ({ menus, isLoading = false, onEdit, onDelete, onAddChild, onReorder, onExpandChange }, ref) => {
    const [expandedMenus, setExpandedMenus] = React.useState<Set<number>>(new Set())
    const [draggedMenu, setDraggedMenu] = React.useState<MenuResponse | null>(null)
    const [dropIndicator, setDropIndicator] = React.useState<DropIndicator | null>(null)

    // 记录指针实时视口 Y 坐标。不能用 activatorEvent+delta 反推：delta 含拖拽期间的
    // 滚动增量，而 over.rect 换算到当前视口坐标，滚动后两者坐标系错位会导致误判
    const pointerYRef = React.useRef(0)
    React.useEffect(() => {
      const onPointerMove = (e: PointerEvent) => {
        pointerYRef.current = e.clientY
      }
      window.addEventListener('pointermove', onPointerMove)
      return () => window.removeEventListener('pointermove', onPointerMove)
    }, [])

    // 监听展开状态变化，在状态更新后触发回调
    React.useEffect(() => {
      onExpandChange?.()
    }, [expandedMenus, onExpandChange])

    const sensors = useSensors(
      useSensor(PointerSensor, {
        activationConstraint: {
          distance: 8,
        },
      })
    )

    // 处理展开/折叠
    const handleToggleExpand = (menuId: number) => {
      const newExpanded = new Set(expandedMenus)
      if (newExpanded.has(menuId)) {
        newExpanded.delete(menuId)
      } else {
        newExpanded.add(menuId)
      }
      setExpandedMenus(newExpanded)
    }

    // 展开所有菜单
    const expandAll = () => {
      const allIds = new Set<number>()

      const collectIds = (menuList: MenuResponse[]) => {
        menuList.forEach((menu) => {
          if (menu.children && menu.children.length > 0) {
            allIds.add(menu.ID!)
            collectIds(menu.children)
          }
        })
      }

      collectIds(menus)
      setExpandedMenus(allIds)
    }

    // 折叠所有菜单
    const collapseAll = () => {
      setExpandedMenus(new Set())
    }

    // 递归计算所有菜单总数（包括子菜单）
    const getTotalMenusCount = (menuList: MenuResponse[]): number => {
      let count = 0
      menuList.forEach((menu) => {
        count += 1 // 当前菜单
        if (menu.children && menu.children.length > 0) {
          count += getTotalMenusCount(menu.children) // 递归计算子菜单
        }
      })
      return count
    }

    // 计算当前可见的菜单数量（考虑展开状态）
    const getVisibleMenusCount = (menuList: MenuResponse[]): number => {
      let count = 0
      menuList.forEach((menu) => {
        count += 1 // 当前菜单总是可见
        if (menu.children && menu.children.length > 0 && expandedMenus.has(menu.ID!)) {
          count += getVisibleMenusCount(menu.children) // 只有展开时子菜单才可见
        }
      })
      return count
    }

    // 获取当前展开的菜单
    const getExpandedMenus = () => {
      return expandedMenus
    }

    // 暴露方法给父组件
    React.useImperativeHandle(ref, () => ({
      expandAll,
      collapseAll,
      toggleExpand: handleToggleExpand,
      getExpandedMenus,
      getMenusSize: () => menus.length, // 保持向后兼容，返回顶级菜单数量
      getTopLevelMenusSize: () => menus.length,
      getExpandedMenusSize: () => expandedMenus.size,
      getVisibleMenusSize: () => getVisibleMenusCount(menus),
      getTotalMenusWithChildren: () => getTotalMenusCount(menus),
    }))

    const handleDragStart = (event: DragStartEvent) => {
      setDraggedMenu(findMenuById(menus, Number(event.active.id)))
    }

    const handleDragMove = (event: DragMoveEvent) => {
      const { active, over } = event
      if (!over || over.id === active.id) {
        setDropIndicator(null)
        return
      }
      const overId = Number(over.id)
      // 悬停在被拖菜单自己的子孙上时不给指示，落下也无效
      if (draggedMenu && findMenuById([draggedMenu], overId)) {
        setDropIndicator(null)
        return
      }
      const ratio = (pointerYRef.current - over.rect.top) / over.rect.height
      const position: MenuDropPosition = ratio < 0.3 ? 'before' : ratio > 0.7 ? 'after' : 'inside'
      // 指示未变化时保持原引用，避免每次 pointermove 都触发全表重渲染
      setDropIndicator((prev) =>
        prev && prev.id === overId && prev.position === position ? prev : { id: overId, position }
      )
    }

    const handleDragEnd = (event: DragEndEvent) => {
      const indicator = dropIndicator
      setDraggedMenu(null)
      setDropIndicator(null)

      const { active, over } = event
      if (!over || !indicator || Number(over.id) !== indicator.id) return

      const activeMenuId = Number(active.id)
      if (activeMenuId === indicator.id) return

      const newTree = moveMenuInTree(menus, activeMenuId, indicator.id, indicator.position)
      if (!newTree) return

      // 移入子菜单时自动展开目标，让用户马上看到结果
      if (indicator.position === 'inside') {
        setExpandedMenus((prev) => new Set(prev).add(indicator.id))
      }
      onReorder?.(newTree)
    }

    const handleDragCancel = () => {
      setDraggedMenu(null)
      setDropIndicator(null)
    }

    if (isLoading) {
      return (
        <div className="w-full space-y-4">
          <div className="flex justify-between items-center">
            <div className="h-8 w-32 bg-muted animate-pulse rounded" />
            <div className="h-8 w-24 bg-muted animate-pulse rounded" />
          </div>

          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>菜单ID</TableHead>
                <TableHead>标题</TableHead>
                <TableHead>图标</TableHead>
                <TableHead>名称</TableHead>
                <TableHead>路径</TableHead>
                <TableHead>组件</TableHead>
                <TableHead>排序</TableHead>
                <TableHead>隐藏</TableHead>
                <TableHead>缓存</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {Array(5)
                .fill(0)
                .map((_, i) => (
                  <TableRow key={i}>
                    <TableCell>
                      <div className="h-6 w-16 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-32 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-8 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-24 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-32 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-40 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-12 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-8 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-6 w-8 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-8 w-8 bg-muted animate-pulse rounded" />
                    </TableCell>
                  </TableRow>
                ))}
            </TableBody>
          </Table>
        </div>
      )
    }

    return (
      <DndContext
        sensors={sensors}
        collisionDetection={pointerWithin}
        onDragStart={handleDragStart}
        onDragMove={handleDragMove}
        onDragEnd={handleDragEnd}
        onDragCancel={handleDragCancel}
      >
        <div className="w-full space-y-4">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[200px]">菜单ID</TableHead>
                <TableHead>标题</TableHead>
                <TableHead className="w-[80px] text-center">图标</TableHead>
                <TableHead>名称</TableHead>
                <TableHead>路径</TableHead>
                <TableHead className="hidden md:table-cell">组件</TableHead>
                <TableHead className="w-[80px]">排序</TableHead>
                <TableHead className="w-[80px] text-center">隐藏</TableHead>
                <TableHead className="w-[80px] text-center">缓存</TableHead>
                <TableHead className="w-[80px]">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {menus.length > 0 ? (
                menus.map((menu) => (
                  <DraggableMenuRow
                    key={menu.ID}
                    menu={menu}
                    level={0}
                    isExpanded={expandedMenus.has(menu.ID!)}
                    expandedMenus={expandedMenus}
                    dropIndicator={dropIndicator}
                    onToggleExpand={handleToggleExpand}
                    onEdit={onEdit}
                    onDelete={onDelete}
                    onAddChild={onAddChild}
                  />
                ))
              ) : (
                <TableRow>
                  <TableCell colSpan={10} className="h-24 text-center">
                    暂无菜单数据
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>

          <DragOverlay>
            {draggedMenu ? (
              <Table>
                <TableBody>
                  <DraggableMenuRow
                    menu={draggedMenu}
                    level={0}
                    isExpanded={false}
                    expandedMenus={new Set()}
                    dropIndicator={null}
                    onToggleExpand={() => {}}
                    onEdit={() => {}}
                    onDelete={() => {}}
                    onAddChild={() => {}}
                    isDragOverlay={true}
                  />
                </TableBody>
              </Table>
            ) : null}
          </DragOverlay>
        </div>
      </DndContext>
    )
  }
)

MenuTreeTable.displayName = 'MenuTreeTable'
