import React, { useState, useEffect } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import {
  ChevronDown,
  ChevronRight,
  Search,
  Menu,
  CheckSquare,
  Square,
  Minus,
  Folder,
  FileText,
  Layout,
} from 'lucide-react'

interface MenuItem {
  ID: number
  meta: {
    title: string
  }
  component: string
}

interface MenuGroup {
  name: string
  path: string
  menus: MenuItem[]
}

interface MenuTreeSelectorProps {
  menus: MenuItem[]
  selectedMenus: number[]
  onSelectionChange: (selectedIds: number[]) => void
  loading?: boolean
}

interface MenuGroupItemProps {
  group: MenuGroup
  level: number
  selectedMenus: Set<number>
  expandedGroups: Set<string>
  onToggleMenu: (menuId: number, checked: boolean) => void
  onToggleExpand: (groupName: string) => void
  onToggleGroup: (groupMenus: MenuItem[]) => void
}

function MenuGroupItem({
  group,
  level,
  selectedMenus,
  expandedGroups,
  onToggleMenu,
  onToggleExpand,
  onToggleGroup,
}: MenuGroupItemProps) {
  const isExpanded = expandedGroups.has(group.name)
  const groupMenuIds = group.menus.map((menu) => menu.ID)
  const selectedCount = groupMenuIds.filter((id) => selectedMenus.has(id)).length

  const isAllSelected = selectedCount === groupMenuIds.length && groupMenuIds.length > 0
  const isPartialSelected = selectedCount > 0 && selectedCount < groupMenuIds.length

  return (
    <div>
      <div
        className="flex items-center space-x-2 py-2 px-2 hover:bg-muted/50 rounded"
        style={{ paddingLeft: `${level * 20 + 8}px` }}
      >
        <Button
          variant="ghost"
          size="sm"
          className="h-6 w-6 p-0"
          onClick={() => onToggleExpand(group.name)}
        >
          {isExpanded ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
        </Button>

        <Checkbox
          checked={isAllSelected}
          ref={(el) => {
            if (el && 'indeterminate' in el) {
              ;(el as any).indeterminate = isPartialSelected
            }
          }}
          onCheckedChange={() => onToggleGroup(group.menus)}
        />

        <Folder className="h-4 w-4 text-primary" />

        <span className="flex-1 text-sm font-medium">{group.name}</span>

        <Badge variant="outline" className="text-xs">
          {group.menus.length}
        </Badge>
      </div>

      {isExpanded && (
        <div>
          {group.menus.map((menu) => (
            <div
              key={menu.ID}
              className="flex items-center space-x-2 py-2 px-2 hover:bg-muted/50 rounded text-sm"
              style={{ paddingLeft: `${(level + 1) * 20 + 8}px` }}
            >
              <div className="w-6" />

              <Checkbox
                checked={selectedMenus.has(menu.ID)}
                onCheckedChange={(checked) => onToggleMenu(menu.ID, checked as boolean)}
              />

              <FileText className="h-3.5 w-3.5 text-muted-foreground" />

              <div className="flex-1 min-w-0 space-y-1">
                <div className="font-medium truncate">{menu.meta.title}</div>
                <div className="text-muted-foreground text-xs truncate font-mono">
                  {menu.component}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export const MenuTreeSelector: React.FC<MenuTreeSelectorProps> = ({
  menus,
  selectedMenus,
  onSelectionChange,
  loading = false,
}) => {
  const [searchTerm, setSearchTerm] = useState('')
  const [menuGroups, setMenuGroups] = useState<MenuGroup[]>([])
  const [filteredGroups, setFilteredGroups] = useState<MenuGroup[]>([])
  const [selectedMenusSet, setSelectedMenusSet] = useState<Set<number>>(new Set())
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())

  // 同步选中状态
  useEffect(() => {
    setSelectedMenusSet(new Set(selectedMenus))
  }, [selectedMenus])

  // 将菜单按路径分组
  useEffect(() => {
    const groups: { [key: string]: MenuItem[] } = {}

    menus.forEach((menu) => {
      // 从component路径中提取分组信息
      let groupName = '其他'
      let groupPath = ''

      if (menu.component) {
        const pathParts = menu.component.split('/')
        if (pathParts.length >= 2) {
          // 例如: "features/user/pages/UserPage.tsx" -> "user"
          // 或者: "view/system/user/index.vue" -> "system"
          if (pathParts[0] === 'features' && pathParts.length >= 3) {
            groupName = pathParts[1]
            groupPath = pathParts.slice(0, 2).join('/')
          } else if (pathParts[0] === 'view' && pathParts.length >= 3) {
            groupName = pathParts[1]
            groupPath = pathParts.slice(0, 2).join('/')
          } else if (pathParts[0] === 'plugin' || pathParts[0] === 'plugins') {
            groupName = pathParts.length >= 2 ? pathParts[1] : '插件'
            groupPath = pathParts.slice(0, 2).join('/')
          } else {
            groupName = pathParts[0]
            groupPath = pathParts[0]
          }
        }
      }

      // 美化分组名称
      const beautifiedGroupName = beautifyGroupName(groupName)
      const groupKey = `${beautifiedGroupName}|${groupPath}`

      if (!groups[groupKey]) {
        groups[groupKey] = []
      }
      groups[groupKey].push(menu)
    })

    const groupArray = Object.entries(groups).map(([key, menus]) => {
      const [name, path] = key.split('|')
      return {
        name,
        path,
        menus: menus.sort((a, b) => a.meta.title.localeCompare(b.meta.title)),
      }
    })

    groupArray.sort((a, b) => a.name.localeCompare(b.name))
    setMenuGroups(groupArray)

    // 默认展开所有组
    setExpandedGroups(new Set(groupArray.map((g) => g.name)))
  }, [menus])

  // 美化分组名称
  const beautifyGroupName = (groupName: string): string => {
    const nameMap: { [key: string]: string } = {
      system: '系统管理',
      user: '用户管理',
      role: '角色管理',
      menu: '菜单管理',
      api: 'API管理',
      dict: '字典管理',
      log: '日志管理',
      monitor: '系统监控',
      tool: '系统工具',
      plugin: '插件管理',
      plugins: '插件管理',
      dashboard: '仪表板',
      profile: '个人中心',
      setting: '系统设置',
      settings: '系统设置',
      auth: '权限管理',
      file: '文件管理',
      upload: '文件上传',
      example: '示例页面',
      test: '测试页面',
    }

    return nameMap[groupName.toLowerCase()] || groupName
  }

  // 过滤菜单组
  useEffect(() => {
    if (!searchTerm) {
      setFilteredGroups(menuGroups)
      return
    }

    const filtered = menuGroups
      .map((group) => ({
        ...group,
        menus: group.menus.filter(
          (menu) =>
            menu.meta.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
            menu.component.toLowerCase().includes(searchTerm.toLowerCase())
        ),
      }))
      .filter((group) => group.menus.length > 0)

    setFilteredGroups(filtered)
  }, [menuGroups, searchTerm])

  // 处理菜单选择
  const handleMenuToggle = (menuId: number, checked: boolean) => {
    const newSelection = checked
      ? [...selectedMenus, menuId]
      : selectedMenus.filter((id) => id !== menuId)
    onSelectionChange(newSelection)
  }

  // 处理组选择
  const handleGroupToggle = (groupMenus: MenuItem[]) => {
    const groupMenuIds = groupMenus.map((menu) => menu.ID)
    const allSelected = groupMenuIds.every((id) => selectedMenus.includes(id))

    let newSelection: number[]
    if (allSelected) {
      // 取消选择所有组内菜单
      newSelection = selectedMenus.filter((id) => !groupMenuIds.includes(id))
    } else {
      // 选择所有组内菜单
      newSelection = [...new Set([...selectedMenus, ...groupMenuIds])]
    }
    onSelectionChange(newSelection)
  }

  // 处理展开/折叠
  const handleToggleExpand = (groupName: string) => {
    const newExpandedGroups = new Set(expandedGroups)

    if (newExpandedGroups.has(groupName)) {
      newExpandedGroups.delete(groupName)
    } else {
      newExpandedGroups.add(groupName)
    }

    setExpandedGroups(newExpandedGroups)
  }

  // 全选/取消全选
  const handleSelectAll = () => {
    const allMenuIds = menus.map((menu) => menu.ID)
    const allSelected = allMenuIds.every((id) => selectedMenus.includes(id))

    if (allSelected) {
      onSelectionChange([])
    } else {
      onSelectionChange(allMenuIds)
    }
  }

  // 展开所有
  const expandAll = () => {
    setExpandedGroups(new Set(menuGroups.map((g) => g.name)))
  }

  // 折叠所有
  const collapseAll = () => {
    setExpandedGroups(new Set())
  }

  const allSelected = menus.length > 0 && menus.every((menu) => selectedMenus.includes(menu.ID))
  const someSelected = selectedMenus.length > 0 && !allSelected

  if (loading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Menu className="h-5 w-5 text-primary" />
            菜单配置
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-center h-32">
            <div className="text-center">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
              <p>加载菜单数据中...</p>
            </div>
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Menu className="h-5 w-5 text-primary" />
          菜单配置
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* 搜索框 */}
        <div className="space-y-2">
          <Label className="text-sm font-medium">搜索菜单</Label>
          <div className="relative">
            <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索菜单名称或组件路径..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-10"
            />
          </div>
        </div>

        {/* 操作按钮 */}
        <div className="flex items-center justify-between">
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={handleSelectAll}
              className="flex items-center gap-2"
            >
              {allSelected ? (
                <CheckSquare className="h-4 w-4" />
              ) : someSelected ? (
                <Minus className="h-4 w-4" />
              ) : (
                <Square className="h-4 w-4" />
              )}
              {allSelected ? '取消全选' : '全选'}
            </Button>
            <Button variant="outline" size="sm" onClick={expandAll}>
              展开所有
            </Button>
            <Button variant="outline" size="sm" onClick={collapseAll}>
              折叠所有
            </Button>
          </div>
          <Badge variant="secondary">
            已选择 {selectedMenus.length} / {menus.length} 个菜单
          </Badge>
        </div>

        {/* 菜单树 */}
        <Card>
          <CardContent className="p-4">
            <div className="space-y-1 max-h-96 overflow-y-auto">
              {filteredGroups.length === 0 ? (
                <div className="text-center text-muted-foreground py-8">
                  <Layout className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
                  <div>{searchTerm ? '未找到匹配的菜单' : '暂无菜单数据'}</div>
                </div>
              ) : (
                filteredGroups.map((group) => (
                  <MenuGroupItem
                    key={group.name}
                    group={group}
                    level={0}
                    selectedMenus={selectedMenusSet}
                    expandedGroups={expandedGroups}
                    onToggleMenu={handleMenuToggle}
                    onToggleExpand={handleToggleExpand}
                    onToggleGroup={handleGroupToggle}
                  />
                ))
              )}
            </div>
          </CardContent>
        </Card>
      </CardContent>
    </Card>
  )
}

export default MenuTreeSelector
