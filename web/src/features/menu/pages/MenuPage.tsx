import { useState, useEffect, useRef, useCallback } from 'react'
import { MenuTreeTable, MenuTreeTableRef } from '../components/MenuTreeTable'
import { MenuForm } from '../components/MenuForm'
import * as menuApi from '../api'
import type { MenuResponse, CreateMenuRequest, UpdateMenuRequest } from '../types'

import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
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
import { PlusIcon, ChevronDownIcon, ChevronRightIcon } from 'lucide-react'
import { toast } from 'sonner'

/**
 * 菜单管理页面
 */
export default function MenuPage() {
  // 本地状态
  const [menuList, setMenuList] = useState<MenuResponse[]>([])
  const [loading, setLoading] = useState(false)
  const menuTreeTableRef = useRef<MenuTreeTableRef>(null)

  // 菜单统计数据
  const [menuStats, setMenuStats] = useState({
    topLevel: 0,
    total: 0,
    visible: 0,
    expanded: 0,
    totalExpandable: 0, // 可展开的菜单总数
  })

  // 更新菜单统计数据
  const updateMenuStats = useCallback(() => {
    // 使用较短的延迟确保渲染完成
    setTimeout(() => {
      if (menuTreeTableRef.current) {
        const totalExpandable = getTotalExpandableMenus(menuList)
        setMenuStats({
          topLevel: menuTreeTableRef.current.getTopLevelMenusSize(),
          total: menuTreeTableRef.current.getTotalMenusWithChildren(),
          visible: menuTreeTableRef.current.getVisibleMenusSize(),
          expanded: menuTreeTableRef.current.getExpandedMenusSize(),
          totalExpandable,
        })
      }
    }, 10) // 减少延迟时间，因为现在状态更新更及时
  }, [menuList])

  // 递归计算有子菜单的菜单总数（可展开的菜单）
  const getTotalExpandableMenus = (menus: MenuResponse[]): number => {
    let count = 0
    menus.forEach((menu) => {
      if (menu.children && menu.children.length > 0) {
        count += 1
        count += getTotalExpandableMenus(menu.children)
      }
    })
    return count
  }

  // 判断展开状态
  const isAllExpanded =
    menuStats.totalExpandable > 0 && menuStats.expanded === menuStats.totalExpandable
  const isAllCollapsed = menuStats.expanded === 0
  const hasExpandableMenus = menuStats.totalExpandable > 0

  // 对话框状态
  const [menuFormOpen, setMenuFormOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  // 当前操作的菜单
  const [currentMenu, setCurrentMenu] = useState<MenuResponse | null>(null)
  const [isEdit, setIsEdit] = useState(false)
  const [deleteMenuId, setDeleteMenuId] = useState<number | null>(null)

  // 获取菜单列表（使用树形结构）；silent 模式不置 loading，避免拖拽后整表闪 skeleton
  const fetchMenuList = async (silent = false) => {
    try {
      if (!silent) setLoading(true)
      const res = await menuApi.getAllMenuTree()

      // 根据API响应结构，getBaseMenuTree返回的数据在res.menus中
      const menuData = res.menus || []

      // 确保menuData是数组
      if (!Array.isArray(menuData)) {
        toast.error('菜单数据格式错误')
        return
      }

      setMenuList(menuData)
      // 延迟更新统计数据，确保 ref 已经初始化
      setTimeout(updateMenuStats, 0)
    } catch (error) {
      console.warn('获取菜单列表失败:', error)
      toast.error('获取菜单列表失败，请稍后重试')
    } finally {
      if (!silent) setLoading(false)
    }
  }

  // 菜单操作函数
  const addMenu = async (data: CreateMenuRequest): Promise<boolean> => {
    try {
      setLoading(true)
      await menuApi.addBaseMenu(data)
      toast.success('添加菜单成功')
      fetchMenuList() // 刷新数据
      return true
    } catch (error) {
      console.error('添加菜单失败:', error)
      toast.error('添加菜单失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  const updateMenu = async (data: UpdateMenuRequest): Promise<boolean> => {
    try {
      setLoading(true)
      await menuApi.updateBaseMenu(data)
      toast.success('更新菜单成功')
      fetchMenuList() // 刷新数据
      return true
    } catch (error) {
      console.error('更新菜单失败:', error)
      toast.error('更新菜单失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  const deleteMenu = async (id: number): Promise<boolean> => {
    try {
      setLoading(true)
      await menuApi.deleteBaseMenu(id)
      toast.success('删除菜单成功')
      fetchMenuList() // 刷新数据
      return true
    } catch (error) {
      console.error('删除菜单失败:', error)
      toast.error('删除菜单失败，请稍后重试')
      return false
    } finally {
      setLoading(false)
    }
  }

  // 处理菜单拖拽移动（同级排序 / 拖入其它菜单变子菜单）
  const handleMenuReorder = async (reorderedMenus: MenuResponse[]) => {
    // 扁平化成 id -> 菜单 的映射，便于和原始数据对比
    const flattenToMap = (
      menus: MenuResponse[],
      map: Map<number, MenuResponse> = new Map()
    ): Map<number, MenuResponse> => {
      menus.forEach((menu) => {
        if (menu.ID) map.set(menu.ID, menu)
        if (menu.children) flattenToMap(menu.children, map)
      })
      return map
    }

    const originalMap = flattenToMap(menuList)
    const changedMenus: MenuResponse[] = []
    flattenToMap(reorderedMenus).forEach((menu, id) => {
      const original = originalMap.get(id)
      if (original && (original.parentId !== menu.parentId || original.sort !== menu.sort)) {
        changedMenus.push(menu)
      }
    })

    if (changedMenus.length === 0) return

    // 乐观更新：先更新本地状态
    setMenuList(reorderedMenus)

    // 只更新 parentId / sort 有变化的菜单
    const results = await Promise.allSettled(
      changedMenus.map((menu) => {
        const updateData: UpdateMenuRequest = {
          ID: menu.ID!,
          parentId: menu.parentId,
          path: menu.path,
          name: menu.name,
          hidden: menu.hidden,
          component: menu.component,
          sort: menu.sort,
          meta: menu.meta,
          // updateBaseMenu 会整体重建参数和按钮，必须原样带回，否则会被清空
          parameters: menu.parameters,
          menuBtn: menu.menuBtn,
        }
        return menuApi.updateBaseMenu(updateData)
      })
    )

    const failed = changedMenus
      .map((menu, i) => ({ menu, result: results[i] }))
      .filter(({ result }) => result.status === 'rejected')
    if (failed.length > 0) {
      console.error(
        '更新菜单位置部分失败:',
        failed
          .map(
            ({ menu, result }) =>
              `menuID=${menu.ID}: ${String((result as PromiseRejectedResult).reason)}`
          )
          .join('; ')
      )
      toast.error(`有 ${failed.length} 个菜单更新失败，已按服务端数据还原`)
    } else {
      toast.success('菜单位置已更新')
    }
    // 无论成败都以服务端为准静默刷新，不打断可能正在进行的下一次拖拽
    fetchMenuList(true)
  }

  // 初始化数据
  useEffect(() => {
    fetchMenuList()
  }, [])

  // 监听菜单数据变化，更新统计信息
  useEffect(() => {
    if (menuList.length > 0) {
      // 延迟更新统计数据，确保组件已经渲染完成
      setTimeout(updateMenuStats, 100)
    }
  }, [menuList])

  // 新增菜单
  const handleAddMenu = (parentId?: number) => {
    setCurrentMenu(parentId ? ({ ID: 0, name: '', parentId } as MenuResponse) : null)
    setIsEdit(false)
    setMenuFormOpen(true)
  }

  // 编辑菜单
  const handleEditMenu = async (menu: MenuResponse) => {
    try {
      setLoading(true)
      // 调用接口获取完整的菜单信息
      const response = await menuApi.getMenuById(menu.ID!)

      console.log('获取到的完整菜单数据:', response)

      // 使用响应中的 menu 字段
      setCurrentMenu(response.menu)
      setIsEdit(true)
      setMenuFormOpen(true)
    } catch (error) {
      console.error('获取菜单详情失败:', error)
      toast.error('获取菜单详情失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 删除菜单
  const handleDeleteMenu = (id: number) => {
    setDeleteMenuId(id)
    setDeleteDialogOpen(true)
  }

  const expandAll = () => {
    menuTreeTableRef.current?.expandAll()
  }

  const collapseAll = () => {
    menuTreeTableRef.current?.collapseAll()
  }

  // 智能切换展开/折叠
  const toggleExpansion = () => {
    if (isAllExpanded) {
      collapseAll()
    } else {
      expandAll()
    }
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!deleteMenuId) return

    try {
      setLoading(true)
      const res = await deleteMenu(deleteMenuId)

      if (res) {
        setDeleteDialogOpen(false)
        setDeleteMenuId(null)
      }
    } catch (error) {
      console.error('删除菜单失败:', error)
      toast.error('删除菜单失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 提交菜单表单
  const handleMenuSubmit = async (data: CreateMenuRequest | UpdateMenuRequest) => {
    try {
      setLoading(true)
      let success = false

      if (isEdit && currentMenu) {
        // 更新菜单
        const res = await updateMenu({
          ...data,
          ID: currentMenu.ID!,
        } as UpdateMenuRequest)
        success = res
      } else {
        // 新增菜单
        const res = await addMenu(data)
        success = res
      }

      if (success) {
        setMenuFormOpen(false)
        setCurrentMenu(null)
      }
    } catch (error) {
      console.error('菜单操作失败:', error)
      toast.error('操作失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 生成菜单选项（用于父级菜单选择）
  const getMenuOptions = () => {
    const buildOptions = (menus: MenuResponse[]): any[] => {
      return menus.map((menu) => ({
        label: menu.meta?.title || menu.name || '未命名',
        value: menu.ID || 0,
        children: menu.children ? buildOptions(menu.children) : undefined,
      }))
    }

    return [
      {
        label: '根菜单',
        value: 0,
      },
      ...buildOptions(menuList),
    ].filter((option) => option.value !== currentMenu?.ID)
  }

  return (
    <div className="space-y-6">
      {/* 页面标题和操作 */}
      <PageHeader title="菜单管理" description="管理系统菜单和权限">
        <Button onClick={() => handleAddMenu()}>
          <PlusIcon className="h-4 w-4 mr-2" />
          新增菜单
        </Button>
      </PageHeader>

      {/* 菜单列表 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex justify-between items-center">
            菜单列表
            <div className="flex justify-between items-center">
              <div className="flex gap-2">
                {/* 智能切换按钮 */}
                <Button
                  variant="outline"
                  size="sm"
                  onClick={toggleExpansion}
                  disabled={!hasExpandableMenus}
                  className="min-w-[100px]"
                >
                  {isAllExpanded ? (
                    <>
                      <ChevronRightIcon className="h-4 w-4 mr-2" />
                      折叠全部
                    </>
                  ) : isAllCollapsed ? (
                    <>
                      <ChevronDownIcon className="h-4 w-4 mr-2" />
                      展开全部
                    </>
                  ) : (
                    <>
                      <ChevronDownIcon className="h-4 w-4 mr-2" />
                      展开全部
                    </>
                  )}
                </Button>
              </div>

              <div className="text-sm text-muted-foreground space-y-1  ml-4">
                <div>共 {menuStats.topLevel} 个菜单</div>
                <div className="text-xs font-normal">
                  拖到行的上/下边缘可排序，拖到行中间可移入为其子菜单
                </div>
              </div>
            </div>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <MenuTreeTable
            ref={menuTreeTableRef}
            menus={menuList}
            isLoading={loading}
            onEdit={handleEditMenu}
            onDelete={handleDeleteMenu}
            onAddChild={handleAddMenu}
            onReorder={handleMenuReorder}
            onExpandChange={updateMenuStats}
          />
        </CardContent>
      </Card>

      {/* 菜单表单抽屉 */}
      <Sheet open={menuFormOpen} onOpenChange={setMenuFormOpen}>
        <SheetContent className="overflow-y-auto !px-4 sm:!px-8">
          <SheetHeader>
            <SheetTitle>{isEdit ? '编辑菜单' : '新增菜单'}</SheetTitle>
            <SheetDescription>
              {isEdit
                ? '修改菜单信息，菜单ID创建后不可修改'
                : '创建新的系统菜单，请填写完整的菜单信息'}
            </SheetDescription>
          </SheetHeader>

          <div className="mt-6">
            <MenuForm
              menu={currentMenu || undefined}
              menuOptions={getMenuOptions()}
              isLoading={loading}
              onSubmit={handleMenuSubmit}
            />
          </div>
        </SheetContent>
      </Sheet>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              此操作将永久删除该菜单，删除后无法恢复。请确认是否继续？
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
