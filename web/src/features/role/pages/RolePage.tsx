import React, { useState, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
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
import { PlusIcon } from 'lucide-react'
import { toast } from 'sonner'
import { RoleTable } from '../components/RoleTable'
import { RoleForm } from '../components/RoleForm'
import { PermissionAssignment } from '../components/PermissionAssignment'
import * as roleApi from '../api'
import type { Role, CreateRoleRequest, CopyRoleRequest, RoleOption } from '../types'

export function RolePage() {
  // 本地状态
  const [roleList, setRoleList] = useState<Role[]>([])
  const [loading, setLoading] = useState(false)

  // 对话框状态
  const [roleFormOpen, setRoleFormOpen] = useState(false)
  const [permissionOpen, setPermissionOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  // 当前操作的角色
  const [currentRole, setCurrentRole] = useState<Role | null>(null)
  const [isEdit, setIsEdit] = useState(false)
  const [isCopy, setIsCopy] = useState(false)
  const [originalRoleId, setOriginalRoleId] = useState<number | null>(null)
  const [deleteRoleId, setDeleteRoleId] = useState<number | null>(null)

  // 获取角色列表
  const fetchRoleList = async () => {
    try {
      setLoading(true)
      // axios拦截器已自动解包，直接返回角色数组
      const roleData = await roleApi.getRoleList()

      // 数据转换：确保数据结构正确
      const processRoleData = (roles: any[]): Role[] => {
        return roles.map((role) => ({
          ...role,
          // 确保children是数组
          children: Array.isArray(role.children) ? processRoleData(role.children) : [],
          // 确保dataAuthorityId是数组
          dataAuthorityId: Array.isArray(role.dataAuthorityId) ? role.dataAuthorityId : [],
        }))
      }

      const processedData = processRoleData(roleData)
      setRoleList(processedData)
    } catch (error: any) {
      console.error('获取角色列表失败:', error)
      if (error?.response?.status === 403) {
        toast.error('没有权限访问角色列表')
      } else if (error?.msg) {
        // 如果是业务错误，显示服务端返回的错误信息
        toast.error(error.msg)
      } else {
        toast.error('获取角色列表失败，请稍后重试')
      }
    } finally {
      setLoading(false)
    }
  }

  // 获取角色选项（用于级联选择器）
  const getRoleOptions = (): RoleOption[] => {
    const buildOptions = (roles: Role[]): RoleOption[] => {
      return roles.map((role) => ({
        authorityId: role.authorityId,
        authorityName: role.authorityName,
        children: role.children ? buildOptions(role.children) : undefined,
      }))
    }

    return [
      {
        authorityId: 0,
        authorityName: '根角色(严格模式下为当前用户角色)',
      },
      ...buildOptions(roleList),
    ]
  }

  // 初始化数据
  useEffect(() => {
    fetchRoleList()
  }, [])

  // 新增角色
  const handleAddRole = (parentId?: number) => {
    setCurrentRole(parentId ? ({ authorityId: 0, authorityName: '', parentId } as Role) : null)
    setIsEdit(false)
    setIsCopy(false)
    setOriginalRoleId(null)
    setRoleFormOpen(true)
  }

  // 编辑角色
  const handleEditRole = (role: Role) => {
    setCurrentRole(role)
    setIsEdit(true)
    setIsCopy(false)
    setOriginalRoleId(null)
    setRoleFormOpen(true)
  }

  // 拷贝角色
  const handleCopyRole = (role: Role) => {
    const newRole = {
      ...role,
      authorityId: 0,
      authorityName: `${role.authorityName}_copy`,
    }
    setCurrentRole(newRole)
    setOriginalRoleId(role.authorityId)
    setIsEdit(false)
    setIsCopy(true)
    setRoleFormOpen(true)
  }

  // 删除角色
  const handleDeleteRole = (authorityId: number) => {
    setDeleteRoleId(authorityId)
    setDeleteDialogOpen(true)
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!deleteRoleId) return

    try {
      setLoading(true)
      await roleApi.deleteRole(deleteRoleId)

      toast.success('删除角色成功')
      setDeleteDialogOpen(false)
      setDeleteRoleId(null)
      fetchRoleList() // 刷新列表
    } catch (error) {
      console.error('删除角色失败:', error)
      toast.error('删除角色失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 设置权限
  const handleSetPermissions = (role: Role) => {
    setCurrentRole(role)
    setPermissionOpen(true)
  }

  // 提交角色表单
  const handleRoleSubmit = async (data: CreateRoleRequest) => {
    try {
      setLoading(true)
      const success = false

      if (isEdit && currentRole) {
        // 更新角色
        const res = await roleApi.updateRole({
          ...data,
          authorityId: currentRole.authorityId,
        })
        toast.success('更新角色成功')
      } else if (isCopy && currentRole && originalRoleId) {
        // 拷贝角色
        const copyData: CopyRoleRequest = {
          authority: data,
          oldAuthorityId: originalRoleId,
        }
        await roleApi.copyRole(copyData)
        toast.success('拷贝角色成功')
      } else {
        // 新增角色
        const res = await roleApi.createRole(data)
        toast.success('添加角色成功')
      }

      setRoleFormOpen(false)
      setCurrentRole(null)
      setIsCopy(false)
      setOriginalRoleId(null)
      fetchRoleList() // 刷新列表
    } catch (error) {
      console.error('角色操作失败:', error)
      toast.error('操作失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* 页面标题和操作 */}
      <PageHeader title="角色管理" description="管理系统角色，分配权限和数据访问范围">
        <Button onClick={() => handleAddRole()}>
          <PlusIcon className="h-4 w-4 mr-2" />
          新增角色
        </Button>
      </PageHeader>

      {/* 角色列表 */}
      <Card>
        <CardHeader>
          <CardTitle>角色列表</CardTitle>
        </CardHeader>
        <CardContent>
          <RoleTable
            roles={roleList}
            isLoading={loading}
            onEdit={handleEditRole}
            onDelete={handleDeleteRole}
            onCopy={handleCopyRole}
            onAddChild={handleAddRole}
            onSetPermissions={handleSetPermissions}
          />
        </CardContent>
      </Card>

      {/* 角色表单对话框 */}
      <Dialog open={roleFormOpen} onOpenChange={setRoleFormOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isEdit ? '编辑角色' : '新增角色'}</DialogTitle>
            <DialogDescription>
              {isEdit
                ? '修改角色信息，角色ID创建后不可修改'
                : '创建新的系统角色，请填写完整的角色信息'}
            </DialogDescription>
          </DialogHeader>

          <RoleForm
            role={currentRole || undefined}
            roleOptions={getRoleOptions()}
            isLoading={loading}
            isEdit={isEdit}
            onSubmit={handleRoleSubmit}
            onCancel={() => setRoleFormOpen(false)}
          />
        </DialogContent>
      </Dialog>

      {/* 权限分配对话框 */}
      <PermissionAssignment
        key={currentRole?.authorityId ?? 'no-role'}
        role={currentRole}
        open={permissionOpen}
        onOpenChange={setPermissionOpen}
      />

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              此操作将永久删除该角色，删除后无法恢复。请确认是否继续？
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
