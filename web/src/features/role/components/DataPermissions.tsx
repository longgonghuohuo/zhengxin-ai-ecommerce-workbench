import React, { useState, useEffect, useImperativeHandle, forwardRef } from 'react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { toast } from 'sonner'
import type { Role } from '../types'

interface DataPermissionsProps {
  role: Role
  onSave: (dataAuthorityIds: number[]) => Promise<boolean>
  isLoading?: boolean
}

export const DataPermissions = forwardRef<{ save: () => Promise<boolean> }, DataPermissionsProps>(
  ({ role, onSave, isLoading = false }, ref) => {
    const [checkedRoles, setCheckedRoles] = useState<Set<number>>(new Set())

    // 初始化已选择的数据权限
    useEffect(() => {
      if (role.dataAuthorityId) {
        const dataIds = new Set<number>()
        role.dataAuthorityId.forEach((dataRole) => {
          dataIds.add(dataRole.authorityId)
        })
        setCheckedRoles(dataIds)
      }
    }, [role])

    // 处理角色选中状态变化
    const handleToggleCheck = (authorityId: number, checked: boolean) => {
      const newCheckedRoles = new Set(checkedRoles)

      if (checked) {
        newCheckedRoles.add(authorityId)
      } else {
        newCheckedRoles.delete(authorityId)
      }

      setCheckedRoles(newCheckedRoles)
    }

    // 全选
    const selectAll = () => {
      const allIds = new Set<number>()
      if (role.dataAuthorityId) {
        role.dataAuthorityId.forEach((dataRole) => {
          allIds.add(dataRole.authorityId)
        })
      }
      setCheckedRoles(allIds)
    }

    // 取消全选
    const deselectAll = () => {
      setCheckedRoles(new Set())
    }

    // 保存权限
    const handleSave = async () => {
      try {
        const dataAuthorityIds = Array.from(checkedRoles)
        const result = await onSave(dataAuthorityIds)
        return result
      } catch (error) {
        console.error('保存资源权限失败:', error)
        toast.error('保存资源权限失败，请稍后重试')
        return false
      }
    }

    // 暴露save方法给父组件
    useImperativeHandle(
      ref,
      () => ({
        save: handleSave,
      }),
      [checkedRoles, onSave]
    )

    // 渲染角色项
    const renderRoleItem = (dataRole: Role) => {
      const isChecked = checkedRoles.has(dataRole.authorityId)

      return (
        <div
          key={dataRole.authorityId}
          className="flex items-center space-x-3 p-3 border rounded-lg hover:bg-muted/50"
        >
          <Checkbox
            id={`role-${dataRole.authorityId}`}
            checked={isChecked}
            onCheckedChange={(checked) =>
              handleToggleCheck(dataRole.authorityId, checked as boolean)
            }
          />

          <label htmlFor={`role-${dataRole.authorityId}`} className="flex-1 cursor-pointer">
            <div className="flex items-center gap-2">
              <Badge variant="outline">{dataRole.authorityId}</Badge>
              <span className="font-medium">{dataRole.authorityName}</span>
            </div>
            {dataRole.defaultRouter && (
              <div className="text-xs text-muted-foreground mt-1">
                默认路由: {dataRole.defaultRouter}
              </div>
            )}
          </label>
        </div>
      )
    }

    return (
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-medium">资源权限</h3>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={selectAll}>
              全选
            </Button>
            <Button variant="outline" size="sm" onClick={deselectAll}>
              取消全选
            </Button>
          </div>
        </div>

        <Card>
          <CardContent className="p-4">
            <div className="space-y-3 max-h-[500px] overflow-y-auto">
              {role.dataAuthorityId && role.dataAuthorityId.length > 0 ? (
                role.dataAuthorityId.map(renderRoleItem)
              ) : (
                <div className="text-center py-8 text-muted-foreground">暂无可分配的资源权限</div>
              )}
            </div>
          </CardContent>
        </Card>

        <div className="flex justify-between items-center pt-4 border-t">
          <div className="text-sm text-muted-foreground">已选择 {checkedRoles.size} 个角色</div>
          <Button onClick={handleSave} disabled={isLoading}>
            {isLoading ? '保存中...' : '保存权限'}
          </Button>
        </div>
      </div>
    )
  }
)

DataPermissions.displayName = 'DataPermissions'
