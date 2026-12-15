import { useState, useEffect, useImperativeHandle, forwardRef } from 'react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { ChevronRightIcon, ChevronDownIcon } from 'lucide-react'
import { toast } from 'sonner'
import * as roleApi from '../api'
import type { MenuResponse } from '@/features/menu/types'
import type { Role } from '../types'

interface MenuPermissionsProps {
  role: Role
  onSave: (menuIds: number[]) => Promise<boolean>
  isLoading?: boolean
}

interface MenuTreeItemProps {
  menu: MenuResponse
  level: number
  checkedMenus: Set<number>
  expandedMenus: Set<number>
  onToggleCheck: (menuId: number, checked: boolean) => void
  onToggleExpand: (menuId: number) => void
  getMenuCheckState: (menu: MenuResponse) => { checked: boolean; indeterminate: boolean }
  role: Role
  onSetAsHomepage: (menuName: string) => Promise<void>
}

function MenuTreeItem({
  menu,
  level,
  checkedMenus,
  expandedMenus,
  onToggleCheck,
  onToggleExpand,
  getMenuCheckState,
  role,
  onSetAsHomepage,
}: MenuTreeItemProps) {
  // 兼容处理：后端可能返回 id 或 ID
  const menuId = (menu.ID || (menu as any).id) as number
  const hasChildren = menu.children && menu.children.length > 0
  const isExpanded = expandedMenus.has(menuId)
  const { checked: isChecked, indeterminate } = getMenuCheckState(menu)

  // 根据状态确定 checkbox 的 checked 值
  // Radix UI 的 Checkbox 支持 checked 为 true | false | 'indeterminate'
  const checkboxChecked = indeterminate ? 'indeterminate' : isChecked

  return (
    <div>
      <div
        className="flex items-center space-x-2 py-2 px-2 hover:bg-muted/50 rounded"
        style={{ paddingLeft: `${level * 20 + 8}px` }}
      >
        {hasChildren ? (
          <Button
            variant="ghost"
            size="sm"
            className="h-6 w-6 p-0"
            onClick={() => onToggleExpand(menuId)}
          >
            {isExpanded ? (
              <ChevronDownIcon className="h-4 w-4" />
            ) : (
              <ChevronRightIcon className="h-4 w-4" />
            )}
          </Button>
        ) : (
          <div className="w-6" />
        )}

        <Checkbox
          id={`menu-${menuId}`}
          checked={checkboxChecked}
          onCheckedChange={(checked) => {
            // indeterminate 状态点击时视为选中
            const shouldCheck = checked === 'indeterminate' ? true : (checked as boolean)
            onToggleCheck(menuId, shouldCheck)
          }}
        />

        <label
          htmlFor={`menu-${menuId}`}
          className="flex-1 text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70 cursor-pointer"
        >
          {menu.meta?.title || menu.name}
          {menu.meta?.icon && (
            <span className="ml-2 text-xs text-muted-foreground">{menu.meta.icon}</span>
          )}
        </label>

        {/* 设为首页按钮 - 只在菜单被选中时显示 */}
        {menu.name && isChecked && (
          <Button
            variant="ghost"
            size="sm"
            className={`h-6 px-2 text-xs ${
              role.defaultRouter === menu.name
                ? 'text-orange-500 hover:text-orange-600'
                : 'text-green-500 hover:text-green-600'
            }`}
            onClick={() => onSetAsHomepage(menu.name!)}
            title={
              role.defaultRouter === menu.name
                ? `${menu.meta?.title || menu.name} 是当前首页`
                : `将 ${menu.meta?.title || menu.name} 设为首页`
            }
          >
            {role.defaultRouter === menu.name ? '首页' : '设为首页'}
          </Button>
        )}
      </div>

      {hasChildren && isExpanded && (
        <div>
          {menu.children!.map((childMenu) => {
            const childMenuId = (childMenu.ID || (childMenu as any).id) as number
            return (
              <MenuTreeItem
                key={childMenuId}
                menu={childMenu}
                level={level + 1}
                checkedMenus={checkedMenus}
                expandedMenus={expandedMenus}
                onToggleCheck={onToggleCheck}
                onToggleExpand={onToggleExpand}
                getMenuCheckState={getMenuCheckState}
                role={role}
                onSetAsHomepage={onSetAsHomepage}
              />
            )
          })}
        </div>
      )}
    </div>
  )
}

// 辅助函数：获取菜单ID（兼容大小写）
const getMenuId = (menu: MenuResponse): number | undefined => {
  return menu.ID || (menu as any).id
}

export const MenuPermissions = forwardRef<{ save: () => Promise<boolean> }, MenuPermissionsProps>(
  ({ role, onSave, isLoading = false }, ref) => {
    const [baseMenuTree, setBaseMenuTree] = useState<MenuResponse[]>([])
    const [checkedMenus, setCheckedMenus] = useState<Set<number>>(new Set())
    const [expandedMenus, setExpandedMenus] = useState<Set<number>>(new Set())
    const [loading, setLoading] = useState(false)
    const [loadedAuthorityId, setLoadedAuthorityId] = useState<number | null>(null)

    // 初始化数据
    useEffect(() => {
      let active = true

      const initData = async () => {
        setLoading(true)
        setLoadedAuthorityId(null)
        setCheckedMenus(new Set())

        try {
          // 获取菜单树
          const menuTreeRes = await roleApi.getBaseMenuTree()
          if (!active) return
          if (menuTreeRes.menus) {
            setBaseMenuTree(menuTreeRes.menus)
          }

          // 获取角色已有的菜单权限
          const res = await roleApi.getRoleMenus({ authorityId: role.authorityId })
          if (!active) return

          const menuIds = new Set<number>()
          if (res.menus) {
            const collectMenuIds = (menus: MenuResponse[]) => {
              menus.forEach((menu) => {
                const menuId = getMenuId(menu)
                if (menuId) {
                  menuIds.add(menuId)
                  if (menu.children) {
                    collectMenuIds(menu.children)
                  }
                }
              })
            }
            collectMenuIds(res.menus)
          }
          setCheckedMenus(menuIds)
          setLoadedAuthorityId(role.authorityId)
        } catch (error) {
          if (!active) return
          console.error('获取菜单权限数据失败:', error)
          toast.error('获取菜单权限数据失败，请刷新重试')
        } finally {
          if (active) {
            setLoading(false)
          }
        }
      }

      initData()

      return () => {
        active = false
      }
    }, [role.authorityId])

    // 递归收集所有子菜单ID
    const collectChildrenIds = (menu: MenuResponse): number[] => {
      const ids: number[] = []
      if (menu.children) {
        menu.children.forEach((child) => {
          const childId = getMenuId(child)
          if (childId) {
            ids.push(childId)
            ids.push(...collectChildrenIds(child))
          }
        })
      }
      return ids
    }

    // 根据菜单ID查找菜单对象
    const findMenuById = (menus: MenuResponse[], targetId: number): MenuResponse | null => {
      for (const menu of menus) {
        const menuId = getMenuId(menu)
        if (menuId === targetId) {
          return menu
        }
        if (menu.children) {
          const found = findMenuById(menu.children, targetId)
          if (found) return found
        }
      }
      return null
    }

    // 查找菜单的父菜单
    const findParentMenu = (menus: MenuResponse[], targetId: number): MenuResponse | null => {
      for (const menu of menus) {
        if (menu.children) {
          for (const child of menu.children) {
            const childId = getMenuId(child)
            if (childId === targetId) {
              return menu
            }
          }
          const found = findParentMenu(menu.children, targetId)
          if (found) return found
        }
      }
      return null
    }

    // 检查父菜单是否有任意子菜单被选中
    const hasAnyChildChecked = (menu: MenuResponse, checkedSet: Set<number>): boolean => {
      if (!menu.children || menu.children.length === 0) {
        return false
      }
      return menu.children.some((child) => {
        const childId = getMenuId(child)
        return childId && checkedSet.has(childId)
      })
    }

    // 更新父菜单的选中状态
    const updateParentMenuStatus = (menuId: number, checkedSet: Set<number>) => {
      const parentMenu = findParentMenu(baseMenuTree, menuId)
      if (parentMenu) {
        const parentId = getMenuId(parentMenu)
        if (parentId) {
          // 检查是否有任意子菜单被选中
          const hasCheckedChild = hasAnyChildChecked(parentMenu, checkedSet)

          if (hasCheckedChild && !checkedSet.has(parentId)) {
            // 如果有任意子菜单被选中，父菜单就应该被包含（无论是全选还是半选）
            checkedSet.add(parentId)
            // 递归检查更上级的父菜单
            updateParentMenuStatus(parentId, checkedSet)
          } else if (!hasCheckedChild && checkedSet.has(parentId)) {
            // 如果没有任何子菜单被选中，父菜单应该被移除
            checkedSet.delete(parentId)
            // 递归检查更上级的父菜单
            updateParentMenuStatus(parentId, checkedSet)
          } else if (hasCheckedChild && checkedSet.has(parentId)) {
            // 如果有子菜单被选中且父菜单已经在集合中，仍需递归更新上级
            updateParentMenuStatus(parentId, checkedSet)
          }
        }
      }
    }

    // 获取菜单的选中状态（包括半选状态）
    const getMenuCheckState = (
      menu: MenuResponse
    ): { checked: boolean; indeterminate: boolean } => {
      const menuId = getMenuId(menu)
      if (!menuId) {
        return { checked: false, indeterminate: false }
      }

      const isInCheckedSet = checkedMenus.has(menuId)

      // 如果没有子菜单，直接返回选中状态
      if (!menu.children || menu.children.length === 0) {
        return { checked: isInCheckedSet, indeterminate: false }
      }

      // 检查子菜单的选中情况
      const checkedChildren = menu.children.filter((child) => {
        const childId = getMenuId(child)
        return childId && checkedMenus.has(childId)
      })
      const allChildrenChecked = checkedChildren.length === menu.children.length
      const someChildrenChecked = checkedChildren.length > 0 && checkedChildren.length < menu.children.length

      // 如果父菜单在选中集合中
      if (isInCheckedSet) {
        // 如果所有子菜单都被选中，显示为完全选中（对号）
        if (allChildrenChecked) {
          return { checked: true, indeterminate: false }
        }
        // 如果只有部分子菜单被选中，显示为半选状态（横杠）
        if (someChildrenChecked) {
          return { checked: false, indeterminate: true }
        }
      }

      // 如果父菜单不在选中集合中，或没有任何子菜单被选中
      return { checked: false, indeterminate: false }
    }

    // 处理菜单选中状态变化
    const handleToggleCheck = (menuId: number, checked: boolean) => {
      const newCheckedMenus = new Set(checkedMenus)

      // 查找当前菜单对象
      const currentMenu = findMenuById(baseMenuTree, menuId)

      if (checked) {
        // 勾选当前菜单
        newCheckedMenus.add(menuId)

        // 如果当前菜单有子菜单，也勾选所有子菜单
        if (currentMenu) {
          const childrenIds = collectChildrenIds(currentMenu)
          childrenIds.forEach((id) => newCheckedMenus.add(id))
        }
      } else {
        // 取消勾选当前菜单
        newCheckedMenus.delete(menuId)

        // 如果当前菜单有子菜单，也取消勾选所有子菜单
        if (currentMenu) {
          const childrenIds = collectChildrenIds(currentMenu)
          childrenIds.forEach((id) => newCheckedMenus.delete(id))
        }
      }

      // 更新父菜单的选中状态
      updateParentMenuStatus(menuId, newCheckedMenus)

      setCheckedMenus(newCheckedMenus)
    }

    // 处理展开/折叠
    const handleToggleExpand = (menuId: number) => {
      const newExpandedMenus = new Set(expandedMenus)

      if (newExpandedMenus.has(menuId)) {
        newExpandedMenus.delete(menuId)
      } else {
        newExpandedMenus.add(menuId)
      }

      setExpandedMenus(newExpandedMenus)
    }

    // 全选
    const selectAll = () => {
      const allIds = new Set<number>()
      const collectIds = (menus: MenuResponse[]) => {
        menus.forEach((menu: MenuResponse) => {
          const menuId = getMenuId(menu)
          if (menuId) {
            allIds.add(menuId)
            if (menu.children) {
              collectIds(menu.children)
            }
          }
        })
      }
      collectIds(baseMenuTree)
      setCheckedMenus(allIds)
    }

    // 取消全选
    const deselectAll = () => {
      setCheckedMenus(new Set())
    }

    // 展开所有
    const expandAll = () => {
      const allIds = new Set<number>()
      const collectIds = (menus: MenuResponse[]) => {
        menus.forEach((menu: MenuResponse) => {
          const menuId = getMenuId(menu)
          if (menuId && menu.children && menu.children.length > 0) {
            allIds.add(menuId)
            collectIds(menu.children)
          }
        })
      }
      collectIds(baseMenuTree)
      setExpandedMenus(allIds)
    }

    // 折叠所有
    const collapseAll = () => {
      setExpandedMenus(new Set())
    }

    // 保存权限
    const handleSave = async () => {
      if (loading || loadedAuthorityId !== role.authorityId) {
        toast.error('当前角色权限尚未加载完成，请稍后重试')
        return false
      }

      try {
        const menuIds = Array.from(checkedMenus)
        const result = await onSave(menuIds)
        return result
      } catch (error) {
        console.error('保存菜单权限失败:', error)
        toast.error('保存菜单权限失败，请稍后重试')
        return false
      }
    }

    // 设为首页处理函数
    const handleSetAsHomepage = async (menuName: string) => {
      try {
        await roleApi.updateRole({
          authorityId: role.authorityId,
          authorityName: role.authorityName,
          parentId: role.parentId,
          defaultRouter: menuName,
        })
        toast.success(`已将 ${menuName} 设为首页`)
      } catch (error) {
        console.error('设置首页失败:', error)
        toast.error('设置首页失败，请稍后重试')
      }
    }

    // 暴露save方法给父组件
    useImperativeHandle(
      ref,
      () => ({
        save: handleSave,
      }),
      [checkedMenus, onSave]
    )

    if (loading) {
      return (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-medium">菜单权限</h3>
          </div>
          <Card>
            <CardContent className="p-4">
              <div className="flex items-center justify-center h-32">
                <div className="text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
                  <p>加载菜单数据中...</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )
    }

    return (
      <div className="space-y-4">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <h3 className="text-lg font-medium">菜单权限</h3>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" size="sm" onClick={selectAll} className="text-xs sm:text-sm">
              全选
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={deselectAll}
              className="text-xs sm:text-sm"
            >
              取消全选
            </Button>
            <Button variant="outline" size="sm" onClick={expandAll} className="text-xs sm:text-sm">
              展开所有
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={collapseAll}
              className="text-xs sm:text-sm"
            >
              折叠所有
            </Button>
          </div>
        </div>

        <Card>
          <CardContent className="p-4">
            <div className="space-y-1 max-h-[500px] overflow-y-auto">
              {baseMenuTree.map((menu) => {
                const menuId = getMenuId(menu)
                return (
                  <MenuTreeItem
                    key={menuId}
                    menu={menu}
                    level={0}
                    checkedMenus={checkedMenus}
                    expandedMenus={expandedMenus}
                    onToggleCheck={handleToggleCheck}
                    onToggleExpand={handleToggleExpand}
                    getMenuCheckState={getMenuCheckState}
                    role={role}
                    onSetAsHomepage={handleSetAsHomepage}
                  />
                )
              })}
            </div>
          </CardContent>
        </Card>

        <div className="flex justify-between items-center pt-4 border-t">
          <div className="text-sm text-muted-foreground">
            已选择 {checkedMenus.size} 个菜单
            <span className="ml-2 text-xs">保存后自动开通对应功能接口；如需回收，请先取消菜单勾选，再到「API权限」页调整（菜单勾选期间对应接口会自动保持开通）</span>
          </div>
          <Button
            onClick={handleSave}
            disabled={isLoading || loading || loadedAuthorityId !== role.authorityId}
          >
            {isLoading ? '保存中...' : '保存权限'}
          </Button>
        </div>
      </div>
    )
  }
)

MenuPermissions.displayName = 'MenuPermissions'
