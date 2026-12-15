import React, { useState } from 'react'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Badge } from '@/components/ui/badge'
import { toast } from 'sonner'
import { MenuPermissions } from './MenuPermissions'
import { DataPermissions } from './DataPermissions'
import { ApiPermissions } from './ApiPermissions'
import * as roleApi from '../api'
import type { Role, RoleApi, CasbinInfo } from '../types'

interface PermissionAssignmentProps {
  role: Role | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function PermissionAssignment({ role, open, onOpenChange }: PermissionAssignmentProps) {
  const [loading, setLoading] = useState(false)
  const [activeTab, setActiveTab] = useState('menu')

  if (!role) return null

  // 保存菜单权限
  const handleSaveMenuPermissions = async (menuIds: number[]) => {
    setLoading(true)
    try {
      // 构建菜单数据结构
      const menus = menuIds.map((id) => ({ ID: id }))
      const res = await roleApi.setRoleMenus({
        authorityId: role.authorityId,
        menus: menus as any,
      })

      toast.success('菜单权限设置成功')
      return true
    } catch (error) {
      console.error('保存菜单权限失败:', error)
      toast.error('菜单权限设置失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  // 保存数据权限
  const handleSaveDataPermissions = async (dataAuthorityIds: number[]) => {
    setLoading(true)
    try {
      const res = await roleApi.setRoleDataAuthority({
        authorityId: role.authorityId,
        dataAuthorityId: dataAuthorityIds,
      })

      toast.success('资源权限设置成功')
      return true
    } catch (error) {
      console.error('保存资源权限失败:', error)
      toast.error('资源权限设置失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  // 保存API权限
  const handleSaveApiPermissions = async (apis: RoleApi[]) => {
    setLoading(true)
    try {
      const casbinInfos: CasbinInfo[] = apis.map((api) => ({
        path: api.path,
        method: api.method,
      }))

      await roleApi.setRoleApis({
        authorityId: role.authorityId,
        casbinInfos,
      })

      toast.success('API权限设置成功')
      return true
    } catch (error) {
      console.error('保存API权限失败:', error)
      toast.error('API权限设置失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="overflow-y-auto">
        <SheetHeader>
          <SheetTitle className="flex items-center gap-2">
            权限分配
            <Badge variant="outline">{role.authorityName}</Badge>
          </SheetTitle>
          <SheetDescription>为角色分配菜单权限、API权限和资源权限，设置后立即生效</SheetDescription>
        </SheetHeader>

        <div className="mt-6 px-2 sm:px-6">
          <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
            <TabsList className="grid w-full grid-cols-3 h-auto">
              <TabsTrigger value="menu" className="text-xs sm:text-sm px-2 sm:px-4 py-2">
                菜单权限
              </TabsTrigger>
              <TabsTrigger value="api" className="text-xs sm:text-sm px-2 sm:px-4 py-2">
                API权限
              </TabsTrigger>
              <TabsTrigger value="data" className="text-xs sm:text-sm px-2 sm:px-4 py-2">
                资源权限
              </TabsTrigger>
            </TabsList>

            <TabsContent value="menu" className="space-y-4 mt-4">
              <MenuPermissions
                role={role}
                onSave={handleSaveMenuPermissions}
                isLoading={loading}
              />
            </TabsContent>

            <TabsContent value="api" className="space-y-4 mt-4">
              <ApiPermissions
                role={role}
                onSave={handleSaveApiPermissions}
                isLoading={loading}
              />
            </TabsContent>

            <TabsContent value="data" className="space-y-4 mt-4">
              <DataPermissions
                role={role}
                onSave={handleSaveDataPermissions}
                isLoading={loading}
              />
            </TabsContent>
          </Tabs>
        </div>
      </SheetContent>
    </Sheet>
  )
}
