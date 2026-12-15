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
import { Switch } from '@/components/ui/switch'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { MultiSelect } from '@/components/ui/multi-select'
import { Skeleton } from '@/components/ui/skeleton'
import { Badge } from '@/components/ui/badge'
import { PaginationWrapper } from '@/components/common/PaginationWrapper'
import { PencilIcon, TrashIcon, KeyIcon } from 'lucide-react'
import type { NuwaUser } from '../types'
import type { Authority } from '@/features/auth/types'

interface UserTableProps {
  users: NuwaUser[]
  authorities?: Authority[]
  total: number
  page: number
  pageSize: number
  isLoading?: boolean
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
  onEdit: (user: NuwaUser) => void
  onDelete: (id: number) => void
  onResetPassword: (user: NuwaUser) => void
  onStatusChange: (user: NuwaUser, status: number) => void
  onAuthorityChange: (user: NuwaUser, authorityIds: number[]) => void
}

export function UserTable({
  users,
  authorities = [],
  total,
  page,
  pageSize,
  isLoading = false,
  onPageChange,
  onPageSizeChange,
  onEdit,
  onDelete,
  onResetPassword,
  onStatusChange,
  onAuthorityChange,
}: UserTableProps) {
  // 处理用户状态切换
  const handleStatusChange = (user: NuwaUser) => {
    const newStatus = user.enable === 1 ? 2 : 1
    onStatusChange(user, newStatus)
  }

  // 获取用户头像的首字母
  const getInitials = (name: string) => {
    return name ? name.charAt(0).toUpperCase() : '?'
  }

  // 渲染加载骨架屏
  if (isLoading && users.length === 0) {
    return (
      <div className="w-full space-y-4">
        <div className="flex items-center justify-between">
          <Skeleton className="h-8 w-[250px]" />
          <Skeleton className="h-8 w-[120px]" />
        </div>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-[80px]">
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead>
                <Skeleton className="h-4 w-full" />
              </TableHead>
              <TableHead className="w-[180px]">
                <Skeleton className="h-4 w-full" />
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array(5)
              .fill(0)
              .map((_, i) => (
                <TableRow key={i}>
                  <TableCell>
                    <Skeleton className="h-10 w-10 rounded-full" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-[40px]" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-full" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-full" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-full" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-full" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-4 w-[80px]" />
                  </TableCell>
                  <TableCell>
                    <Skeleton className="h-8 w-full" />
                  </TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>

        <div className="flex items-center justify-end space-x-2">
          <Skeleton className="h-10 w-[300px]" />
        </div>
      </div>
    )
  }

  return (
    <div className="w-full space-y-4">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[80px]">头像</TableHead>
            <TableHead>ID</TableHead>
            <TableHead>用户名</TableHead>
            <TableHead>昵称</TableHead>
            <TableHead>手机号</TableHead>
            <TableHead>邮箱</TableHead>
            <TableHead>角色</TableHead>
            <TableHead>状态</TableHead>
            <TableHead className="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {users.length > 0 ? (
            users.map((user) => (
              <TableRow key={user.ID}>
                <TableCell>
                  <Avatar>
                    <AvatarImage src={user.headerImg} alt={user.nickName} />
                    <AvatarFallback>{getInitials(user.nickName)}</AvatarFallback>
                  </Avatar>
                </TableCell>
                <TableCell>{user.ID}</TableCell>
                <TableCell>{user.userName}</TableCell>
                <TableCell>{user.nickName}</TableCell>
                <TableCell>{user.phone || '-'}</TableCell>
                <TableCell>{user.email || '-'}</TableCell>
                <TableCell>
                  <div className="w-[250px]">
                    <MultiSelect
                      options={authorities.map((auth) => ({
                        label: auth.authorityName,
                        value: auth.authorityId,
                      }))}
                      value={
                        user.authorities?.map((auth) => auth.authorityId) ||
                        [user.authorityId].filter(Boolean)
                      }
                      onValueChange={(authorityIds) => {
                        onAuthorityChange(user, authorityIds as number[])
                      }}
                      placeholder="选择角色..."
                      className="min-h-8"
                    />
                  </div>
                </TableCell>
                <TableCell>
                  <div className="flex items-center space-x-2">
                    <Switch
                      checked={user.enable === 1}
                      onCheckedChange={() => handleStatusChange(user)}
                    />
                    <span>
                      {user.enable === 1 ? (
                        <Badge
                          variant="outline"
                          className="bg-green-50 text-green-700 border-green-200"
                        >
                          正常
                        </Badge>
                      ) : (
                        <Badge variant="outline" className="bg-red-50 text-red-700 border-red-200">
                          已冻结
                        </Badge>
                      )}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="text-right">
                  <div className="flex justify-end gap-2">
                    <Button variant="outline" size="sm" onClick={() => onEdit(user)}>
                      <PencilIcon className="h-4 w-4 mr-1" />
                      编辑
                    </Button>
                    <Button variant="outline" size="sm" onClick={() => onResetPassword(user)}>
                      <KeyIcon className="h-4 w-4 mr-1" />
                      重置密码
                    </Button>
                    <Button variant="destructive" size="sm" onClick={() => onDelete(user.ID)}>
                      <TrashIcon className="h-4 w-4 mr-1" />
                      删除
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={9} className="h-24 text-center">
                暂无数据
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>

      {/* 分页 */}
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-2">
          <p className="text-sm text-muted-foreground">每页显示</p>
          <Select
            value={String(pageSize)}
            onValueChange={(value) => onPageSizeChange(parseInt(value))}
          >
            <SelectTrigger className="h-8 w-[70px]">
              <SelectValue placeholder={String(pageSize)} />
            </SelectTrigger>
            <SelectContent side="top">
              {[10, 20, 30, 50, 100].map((size) => (
                <SelectItem key={size} value={String(size)}>
                  {size}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-sm text-muted-foreground">条记录</p>
        </div>

        {/* 通用分页组件 */}
        <PaginationWrapper
          page={page}
          pageSize={pageSize}
          total={total}
          onPageChange={onPageChange}
          showInfo={false}
        />
      </div>
    </div>
  )
}
