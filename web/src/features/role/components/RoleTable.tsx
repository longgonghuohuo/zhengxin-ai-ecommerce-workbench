import React from 'react'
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
  CopyIcon,
  PlusIcon,
  SettingsIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  MoreHorizontal,
} from 'lucide-react'
import type { Role } from '../types'

interface RoleTableProps {
  roles: Role[]
  isLoading?: boolean
  onEdit: (role: Role) => void
  onDelete: (authorityId: number) => void
  onCopy: (role: Role) => void
  onAddChild: (parentId: number) => void
  onSetPermissions: (role: Role) => void
}

interface RoleRowProps {
  role: Role
  level: number
  isExpanded: boolean
  expandedRoles: Set<number>
  onToggleExpand: (authorityId: number) => void
  onEdit: (role: Role) => void
  onDelete: (authorityId: number) => void
  onCopy: (role: Role) => void
  onAddChild: (parentId: number) => void
  onSetPermissions: (role: Role) => void
}

function RoleRow({
  role,
  level,
  isExpanded,
  expandedRoles,
  onToggleExpand,
  onEdit,
  onDelete,
  onCopy,
  onAddChild,
  onSetPermissions,
}: RoleRowProps) {
  const hasChildren = role.children && role.children.length > 0

  return (
    <>
      <TableRow>
        <TableCell>
          <div className="flex items-center" style={{ paddingLeft: `${level * 20}px` }}>
            {hasChildren ? (
              <Button
                variant="ghost"
                size="sm"
                className="h-6 w-6 p-0 mr-2"
                onClick={() => onToggleExpand(role.authorityId)}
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
            <Badge variant="outline">{role.authorityId}</Badge>
          </div>
        </TableCell>
        <TableCell>
          <span className="font-medium">{role.authorityName}</span>
        </TableCell>
        <TableCell>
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
              <DropdownMenuItem onClick={() => onSetPermissions(role)}>
                <SettingsIcon className="h-4 w-4 mr-2" />
                设置权限
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => onAddChild(role.authorityId)}>
                <PlusIcon className="h-4 w-4 mr-2" />
                新增子角色
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => onCopy(role)}>
                <CopyIcon className="h-4 w-4 mr-2" />
                拷贝角色
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => onEdit(role)}>
                <PencilIcon className="h-4 w-4 mr-2" />
                编辑角色
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={() => onDelete(role.authorityId)}
                className="text-destructive focus:text-destructive"
              >
                <TrashIcon className="h-4 w-4 mr-2" />
                删除角色
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </TableCell>
      </TableRow>

      {/* 递归渲染子角色 */}
      {hasChildren &&
        isExpanded &&
        role.children?.map((childRole) => (
          <RoleRow
            key={childRole.authorityId}
            role={childRole}
            level={level + 1}
            isExpanded={expandedRoles.has(childRole.authorityId)}
            expandedRoles={expandedRoles}
            onToggleExpand={onToggleExpand}
            onEdit={onEdit}
            onDelete={onDelete}
            onCopy={onCopy}
            onAddChild={onAddChild}
            onSetPermissions={onSetPermissions}
          />
        ))}
    </>
  )
}

export function RoleTable({
  roles,
  isLoading = false,
  onEdit,
  onDelete,
  onCopy,
  onAddChild,
  onSetPermissions,
}: RoleTableProps) {
  const [expandedRoles, setExpandedRoles] = React.useState<Set<number>>(new Set())

  // 处理展开/折叠
  const handleToggleExpand = (authorityId: number) => {
    const newExpanded = new Set(expandedRoles)
    if (newExpanded.has(authorityId)) {
      newExpanded.delete(authorityId)
    } else {
      newExpanded.add(authorityId)
    }
    setExpandedRoles(newExpanded)
  }

  // 展开所有角色
  const expandAll = () => {
    const allIds = new Set<number>()

    const collectIds = (roleList: Role[]) => {
      roleList.forEach((role) => {
        if (role.children && role.children.length > 0) {
          allIds.add(role.authorityId)
          collectIds(role.children)
        }
      })
    }

    collectIds(roles)
    setExpandedRoles(allIds)
  }

  // 折叠所有角色
  const collapseAll = () => {
    setExpandedRoles(new Set())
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
              <TableHead>角色ID</TableHead>
              <TableHead>角色名称</TableHead>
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
    <div className="w-full space-y-4">
      {/* 操作按钮 */}
      <div className="flex justify-between items-center">
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={expandAll}>
            展开所有
          </Button>
          <Button variant="outline" size="sm" onClick={collapseAll}>
            折叠所有
          </Button>
        </div>

        <div className="text-sm text-muted-foreground">共 {roles.length} 个角色</div>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[200px]">角色ID</TableHead>
            <TableHead>角色名称</TableHead>
            <TableHead className="w-[80px]">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {roles.length > 0 ? (
            roles.map((role) => (
              <RoleRow
                key={role.authorityId}
                role={role}
                level={0}
                isExpanded={expandedRoles.has(role.authorityId)}
                expandedRoles={expandedRoles}
                onToggleExpand={handleToggleExpand}
                onEdit={onEdit}
                onDelete={onDelete}
                onCopy={onCopy}
                onAddChild={onAddChild}
                onSetPermissions={onSetPermissions}
              />
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={3} className="h-24 text-center">
                暂无角色数据
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  )
}
