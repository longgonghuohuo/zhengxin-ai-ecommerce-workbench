import { useState } from 'react'
import {
  CheckIcon,
  XIcon,
  PencilIcon,
  TrashIcon,
  ChevronDownIcon,
  ArrowUpDownIcon,
} from 'lucide-react'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogClose,
} from '@/components/ui/dialog'
import { PaginationWrapper } from '@/components/common/PaginationWrapper'
import { toast } from 'sonner'

import type { MenuResponse } from '../types'

interface MenuTableProps {
  menus: MenuResponse[]
  total: number
  page: number
  pageSize: number
  onPageChange: (page: number) => void
  onEdit: (menu: MenuResponse) => void
  onDelete: (id: number) => void
  isLoading?: boolean
}

export function MenuTable({
  menus,
  total,
  page,
  pageSize,
  onPageChange,
  onEdit,
  onDelete,
  isLoading = false,
}: MenuTableProps) {
  const [sortBy, setSortBy] = useState<string>('sort')
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('asc')
  const [deleteConfirm, setDeleteConfirm] = useState<{
    open: boolean
    menuId: number | null
    menuName: string
  }>({
    open: false,
    menuId: null,
    menuName: '',
  })

  // 处理排序
  const handleSort = (column: string) => {
    if (sortBy === column) {
      setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc')
    } else {
      setSortBy(column)
      setSortOrder('asc')
    }
  }

  // 处理删除确认
  const handleDeleteConfirm = (menu: MenuResponse) => {
    setDeleteConfirm({
      open: true,
      menuId: menu.ID || null,
      menuName: menu.meta?.title || menu.name || '未命名菜单',
    })
  }

  // 执行删除
  const confirmDelete = () => {
    if (deleteConfirm.menuId !== null) {
      onDelete(deleteConfirm.menuId)
      setDeleteConfirm({ open: false, menuId: null, menuName: '' })
      toast.success('删除成功')
    }
  }

  return (
    <div className="w-full">
      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-[50px]">ID</TableHead>
              <TableHead>
                <div
                  className="flex cursor-pointer items-center"
                  onClick={() => handleSort('title')}
                >
                  标题
                  <ArrowUpDownIcon className="ml-2 h-4 w-4" />
                </div>
              </TableHead>
              <TableHead>
                <div
                  className="flex cursor-pointer items-center"
                  onClick={() => handleSort('name')}
                >
                  名称
                  <ArrowUpDownIcon className="ml-2 h-4 w-4" />
                </div>
              </TableHead>
              <TableHead>
                <div
                  className="flex cursor-pointer items-center"
                  onClick={() => handleSort('path')}
                >
                  路径
                  <ArrowUpDownIcon className="ml-2 h-4 w-4" />
                </div>
              </TableHead>
              <TableHead className="hidden md:table-cell">组件路径</TableHead>
              <TableHead>
                <div
                  className="flex cursor-pointer items-center"
                  onClick={() => handleSort('sort')}
                >
                  排序
                  <ChevronDownIcon
                    className={cn(
                      'ml-2 h-4 w-4 transition-transform',
                      sortBy === 'sort' && sortOrder === 'desc' && 'rotate-180'
                    )}
                  />
                </div>
              </TableHead>
              <TableHead className="w-[100px] text-center">隐藏</TableHead>
              <TableHead className="w-[100px] text-center">缓存</TableHead>
              <TableHead className="w-[100px] text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={9} className="h-24 text-center">
                  加载中...
                </TableCell>
              </TableRow>
            ) : menus.length === 0 ? (
              <TableRow>
                <TableCell colSpan={9} className="h-24 text-center">
                  暂无数据
                </TableCell>
              </TableRow>
            ) : (
              menus.map((menu) => (
                <TableRow key={menu.ID}>
                  <TableCell className="font-medium">{menu.ID}</TableCell>
                  <TableCell>{menu.meta?.title || '-'}</TableCell>
                  <TableCell>{menu.name}</TableCell>
                  <TableCell>{menu.path}</TableCell>
                  <TableCell className="hidden md:table-cell max-w-[200px] truncate">
                    {menu.component}
                  </TableCell>
                  <TableCell>{menu.sort}</TableCell>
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
                  <TableCell className="text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon">
                          <span className="sr-only">打开菜单</span>
                          <ChevronDownIcon className="h-4 w-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem onClick={() => onEdit(menu)}>
                          <PencilIcon className="mr-2 h-4 w-4" />
                          <span>编辑</span>
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onClick={() => handleDeleteConfirm(menu)}
                          className="text-destructive focus:text-destructive"
                        >
                          <TrashIcon className="mr-2 h-4 w-4" />
                          <span>删除</span>
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* 通用分页组件 */}
      <PaginationWrapper
        page={page}
        pageSize={pageSize}
        total={total}
        onPageChange={onPageChange}
        className="mt-4"
      />

      {/* 删除确认对话框 */}
      <Dialog
        open={deleteConfirm.open}
        onOpenChange={(open) => setDeleteConfirm((prev) => ({ ...prev, open }))}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              您确定要删除菜单 "{deleteConfirm.menuName}" 吗？此操作不可撤销。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <DialogClose asChild>
              <Button variant="outline">取消</Button>
            </DialogClose>
            <Button variant="destructive" onClick={confirmDelete}>
              确认删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
