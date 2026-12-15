import React, { useState } from 'react'
import { UserForm } from '../components/UserForm'
import { ResetPasswordDialog } from '../components/ResetPasswordDialog'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Plus, Search, RotateCcw, MoreHorizontal, Edit, Trash2, KeyRound } from 'lucide-react'
import {
  useUserList,
  useCreateUser,
  useUpdateUser,
  useDeleteUser,
  useResetPassword,
} from '../hooks/useUserQuery'
import { useAuthorityCascaderOptions } from '@/features/auth/hooks/useAuthority'
import type {
  NuwaUser,
  NuwaUserRequest,
  ResetPasswordRequest,
  NuwaUserListParams,
} from '../types/user'
import type { CascaderOption } from '@/components/ui/cascader'
import { formatDate } from '@/utils/format'

export default function UserPage() {
  // 搜索和分页状态
  const [searchParams, setSearchParams] = useState<NuwaUserListParams>({
    page: 1,
    pageSize: 10,
  })

  // 对话框状态
  const [userFormOpen, setUserFormOpen] = useState(false)
  const [resetPasswordOpen, setResetPasswordOpen] = useState(false)
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false)

  // 当前操作的用户
  const [selectedUser, setSelectedUser] = useState<NuwaUser | null>(null)
  const [isEdit, setIsEdit] = useState(false)

  // 使用hooks获取数据和操作方法
  const { data: userListData, isLoading, error } = useUserList(searchParams)
  const {
    data: authoritiesData,
    isLoading: authoritiesLoading,
    error: authoritiesError,
  } = useAuthorityCascaderOptions()
  const createUserMutation = useCreateUser()
  const updateUserMutation = useUpdateUser()
  const deleteUserMutation = useDeleteUser()

  const resetPasswordMutation = useResetPassword()

  // 确保authorities是数组类型
  const authorities: CascaderOption[] = Array.isArray(authoritiesData) ? authoritiesData : []

  // 搜索处理
  const handleSearch = () => {
    // 触发重新查询
    setSearchParams({ ...searchParams })
  }

  // 重置搜索
  const handleResetSearch = () => {
    setSearchParams({
      page: 1,
      pageSize: 10,
    })
  }

  // 分页处理
  const handlePageChange = (page: number) => {
    setSearchParams({ ...searchParams, page })
  }

  // 新增用户
  const handleAddUser = () => {
    setSelectedUser(null)
    setIsEdit(false)
    setUserFormOpen(true)
  }

  // 编辑用户
  const handleEditUser = (user: NuwaUser) => {
    setSelectedUser(user)
    setIsEdit(true)
    setUserFormOpen(true)
  }

  // 删除用户
  const handleDeleteUser = (user: NuwaUser) => {
    setSelectedUser(user)
    setDeleteConfirmOpen(true)
  }

  // 重置密码
  const handleResetPassword = (user: NuwaUser) => {
    setSelectedUser(user)
    setResetPasswordOpen(true)
  }

  // 表单提交
  const handleFormSubmit = async (data: any) => {
    try {
      if (isEdit && selectedUser) {
        // 编辑模式：直接使用表单传来的数据，不要覆盖
        await updateUserMutation.mutateAsync(data)
      } else {
        // 创建模式：使用表单传来的数据
        await createUserMutation.mutateAsync(data)
      }
      setUserFormOpen(false)
      setSelectedUser(null)
    } catch (error) {
      // 错误已在hook中处理
    }
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!selectedUser) return

    try {
      await deleteUserMutation.mutateAsync(selectedUser.ID)
      setDeleteConfirmOpen(false)
      setSelectedUser(null)
    } catch (error) {
      // 错误已在hook中处理
    }
  }

  // 重置密码提交
  const handleResetPasswordSubmit = async (data: ResetPasswordRequest) => {
    try {
      await resetPasswordMutation.mutateAsync(data)
      setResetPasswordOpen(false)
      setSelectedUser(null)
    } catch (error) {
      // 错误已在hook中处理
    }
  }

  // 错误状态
  if (error) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <h1 className="text-3xl font-bold tracking-tight">用户管理</h1>
        </div>
        <Card>
          <CardContent className="p-6">
            <div className="text-center py-8">
              <p className="text-muted-foreground mb-4">加载用户列表失败</p>
              <Button onClick={() => window.location.reload()}>重试</Button>
            </div>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* 页面标题和操作 */}
      <PageHeader title="用户管理" description="管理系统用户账户、角色权限和访问控制">
        <Button onClick={handleAddUser}>
          <Plus className="mr-2 h-4 w-4" />
          新增用户
        </Button>
      </PageHeader>

      {/* 用户数据表格 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>用户列表</CardTitle>
            <div className="flex items-center gap-2">
              <Badge variant="outline">共 {userListData?.total || 0} 个用户</Badge>
              {isLoading && <Badge variant="secondary">加载中...</Badge>}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {/* 搜索工具栏 */}
          <div className="flex items-center justify-between space-y-2 py-4">
            <div className="flex flex-1 items-center space-x-2">
              <Input
                placeholder="搜索用户名..."
                value={searchParams.username || ''}
                onChange={(e) => setSearchParams({ ...searchParams, username: e.target.value })}
                className="h-8 w-[150px] lg:w-[250px]"
              />
              <Input
                placeholder="搜索昵称..."
                value={searchParams.nickname || ''}
                onChange={(e) => setSearchParams({ ...searchParams, nickname: e.target.value })}
                className="h-8 w-[150px] lg:w-[200px]"
              />
              <Button variant="outline" size="sm" onClick={handleSearch}>
                <Search className="h-4 w-4 mr-2" />
                搜索
              </Button>
              <Button variant="outline" size="sm" onClick={handleResetSearch}>
                <RotateCcw className="h-4 w-4 mr-2" />
                重置
              </Button>
            </div>
          </div>

          {/* 数据表格 */}
          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>头像</TableHead>
                  <TableHead>用户名</TableHead>
                  <TableHead>昵称</TableHead>
                  <TableHead>邮箱</TableHead>
                  <TableHead>手机号</TableHead>
                  <TableHead>角色</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead>创建时间</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={9} className="h-24 text-center">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : userListData?.list?.length ? (
                  userListData.list.map((user: NuwaUser) => (
                    <TableRow key={user.ID}>
                      <TableCell>
                        <Avatar className="h-8 w-8">
                          <AvatarImage src={user.headerImg} alt={user.nickName} />
                          <AvatarFallback>
                            {user.nickName?.charAt(0) || user.userName?.charAt(0) || 'U'}
                          </AvatarFallback>
                        </Avatar>
                      </TableCell>
                      <TableCell className="font-medium">{user.userName}</TableCell>
                      <TableCell>{user.nickName}</TableCell>
                      <TableCell>{user.email || '-'}</TableCell>
                      <TableCell>{user.phone || '-'}</TableCell>
                      <TableCell>
                        <div className="flex flex-wrap gap-1">
                          {user.authorities && user.authorities.length > 0 ? (
                            user.authorities.map((auth, index) => (
                              <Badge key={`${user.ID}-${auth.authorityId}-${index}`} variant="secondary" className="text-xs">
                                {auth.authorityName}
                              </Badge>
                            ))
                          ) : (
                            <Badge variant="outline" className="text-xs">
                              {user.authority?.authorityName || '未知角色'}
                            </Badge>
                          )}
                        </div>
                      </TableCell>
                      <TableCell>
                        <Badge variant={user.enable === 1 ? 'default' : 'secondary'}>
                          {user.enable === 1 ? '正常' : '禁用'}
                        </Badge>
                      </TableCell>
                      <TableCell>{formatDate(user.CreatedAt)}</TableCell>
                      <TableCell className="text-right">
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" className="h-8 w-8 p-0">
                              <span className="sr-only">打开菜单</span>
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuLabel>操作</DropdownMenuLabel>
                            <DropdownMenuItem onClick={() => handleEditUser(user)}>
                              <Edit className="mr-2 h-4 w-4" />
                              编辑
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => handleResetPassword(user)}>
                              <KeyRound className="mr-2 h-4 w-4" />
                              重置密码
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              onClick={() => handleDeleteUser(user)}
                              className="text-red-600"
                            >
                              <Trash2 className="mr-2 h-4 w-4" />
                              删除
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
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
          </div>

          {/* 分页 */}
          {userListData && userListData.total > 0 && (
            <div className="flex items-center justify-between space-x-2 py-4">
              <div className="text-sm text-muted-foreground">
                共 {userListData.total} 条记录，第 {searchParams.page} 页，每页{' '}
                {searchParams.pageSize} 条
              </div>
              <div className="flex items-center space-x-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange((searchParams.page || 1) - 1)}
                  disabled={!searchParams.page || searchParams.page <= 1}
                >
                  上一页
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange((searchParams.page || 1) + 1)}
                  disabled={
                    !userListData.total ||
                    (searchParams.page || 1) >=
                      Math.ceil(userListData.total / (searchParams.pageSize || 10))
                  }
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 用户表单对话框 */}
      <Dialog open={userFormOpen} onOpenChange={setUserFormOpen}>
        <DialogContent className="max-w-4xl w-[95vw] sm:max-w-4xl max-h-[85vh] overflow-y-auto">
          <DialogHeader className="pb-4">
            <DialogTitle>{isEdit ? '编辑用户' : '新增用户'}</DialogTitle>
            <DialogDescription>
              {isEdit
                ? `编辑用户 ${selectedUser?.userName} 的基本信息和权限设置`
                : '创建新用户账户并分配相应的角色权限'}
            </DialogDescription>
          </DialogHeader>

          <UserForm
            user={isEdit && selectedUser ? selectedUser : undefined}
            authorities={authorities}
            isLoading={
              createUserMutation.isPending || updateUserMutation.isPending || authoritiesLoading
            }
            isEdit={isEdit}
            onSubmit={handleFormSubmit}
            onCancel={() => setUserFormOpen(false)}
          />
        </DialogContent>
      </Dialog>

      {/* 重置密码对话框 */}
      <ResetPasswordDialog
        user={selectedUser}
        open={resetPasswordOpen}
        isLoading={resetPasswordMutation.isPending}
        onClose={() => setResetPasswordOpen(false)}
        onSubmit={handleResetPasswordSubmit}
      />

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteConfirmOpen} onOpenChange={setDeleteConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除用户</AlertDialogTitle>
            <AlertDialogDescription>
              您确定要删除用户 <span className="font-semibold">{selectedUser?.userName}</span> (
              {selectedUser?.nickName}) 吗？
              <br />
              <span className="text-red-600">此操作不可撤销，用户的所有数据将被永久删除。</span>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteUserMutation.isPending}
            >
              {deleteUserMutation.isPending ? '删除中...' : '确认删除'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
