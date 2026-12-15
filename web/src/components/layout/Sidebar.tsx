import { Link, useLocation } from 'react-router-dom'
import { cn } from '@/lib/utils'
import { BRAND } from '@/config/brand'
import { Sheet, SheetContent } from '@/components/ui/sheet'
import { ScrollArea } from '@/components/ui/scroll-area'
import * as LucideIcons from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { useMenus } from '@/store/router.store'
import { PermissionGuard } from '@/lib/router'
import { IconRenderer } from '@/lib/icons/IconRenderer'
import type { SidebarProps } from './types'
import type { MenuResponse } from '@/features/menu/types/menu'

function SidebarContent({
  collapsed,
  onItemClick,
}: {
  collapsed: boolean
  onItemClick?: () => void
}) {
  const location = useLocation()
  const menus = useMenus()
  const [openMenus, setOpenMenus] = useState<string[]>(['system'])

  const toggleMenu = (menuId: string) => {
    setOpenMenus((prev) =>
      prev.includes(menuId) ? prev.filter((id) => id !== menuId) : [...prev, menuId]
    )
  }

  // 使用通用图标渲染器
  const renderIcon = (iconName?: string) => {
    return <IconRenderer iconName={iconName} className="h-4 w-4" />
  }

  const renderMenuItem = (menu: MenuResponse, parentPath = '') => {
    // 过滤隐藏的菜单项
    if (menu.hidden) return null

    // 检查是否是外部链接（component为"/"且path是完整URL）
    const isExternalLink =
      menu.component === '/' &&
      (menu.path?.startsWith('http://') || menu.path?.startsWith('https://'))

    // 构建完整路径（外部链接不需要构建路径）
    const fullPath = isExternalLink
      ? menu.path
      : parentPath
        ? `${parentPath}/${menu.path}`
        : `/${menu.path}`

    const isActive = !isExternalLink && location.pathname === fullPath
    const isOpen = openMenus.includes(menu.ID?.toString() || menu.name || '')

    // 检查是否有可见的子菜单
    const visibleChildren = menu.children?.filter((child) => !child.hidden) || []
    const hasVisibleChildren = visibleChildren.length > 0

    if (hasVisibleChildren) {
      return (
        <Collapsible key={menu.ID || menu.name} open={isOpen}>
          <CollapsibleTrigger asChild>
            <Button
              variant="ghost"
              className={cn('w-full justify-start', collapsed && 'justify-center')}
              onClick={() => toggleMenu(menu.ID?.toString() || menu.name || '')}
            >
              {renderIcon(menu.meta?.icon)}
              {!collapsed && (
                <>
                  <span className="ml-2 flex-1 text-left">{menu.meta?.title || menu.name}</span>
                  {isOpen ? (
                    <LucideIcons.ChevronDown className="h-4 w-4" />
                  ) : (
                    <LucideIcons.ChevronRight className="h-4 w-4" />
                  )}
                </>
              )}
            </Button>
          </CollapsibleTrigger>
          {!collapsed && (
            <CollapsibleContent className="pl-4">
              {visibleChildren.map((child) =>
                renderMenuItem(child, isExternalLink ? '' : fullPath)
              )}
            </CollapsibleContent>
          )}
        </Collapsible>
      )
    }

    // 叶子节点菜单项 - 外部链接
    if (isExternalLink) {
      return (
        <Button
          key={menu.ID || menu.name}
          variant="ghost"
          className={cn('w-full justify-start', collapsed && 'justify-center')}
          onClick={() => {
            window.open(menu.path, '_blank', 'noopener,noreferrer')
            onItemClick?.()
          }}
        >
          {renderIcon(menu.meta?.icon)}
          {!collapsed && <span className="ml-2">{menu.meta?.title || menu.name}</span>}
        </Button>
      )
    }

    // 叶子节点菜单项 - 内部路由
    return (
      <Link
        key={menu.ID || menu.name}
        to={fullPath || '/'}
        onClick={() => {
          onItemClick?.()
        }}
      >
        <Button
          variant={isActive ? 'secondary' : 'ghost'}
          className={cn('w-full justify-start', collapsed && 'justify-center')}
        >
          {renderIcon(menu.meta?.icon)}
          {!collapsed && <span className="ml-2">{menu.meta?.title || menu.name}</span>}
        </Button>
      </Link>
    )
  }

  // 过滤隐藏的顶级菜单
  const visibleMenus = menus.filter((menu) => !menu.hidden)

  return (
    <ScrollArea className="h-full">
      <div className="space-y-1 p-2">{visibleMenus.map((menu) => renderMenuItem(menu))}</div>
    </ScrollArea>
  )
}

export function Sidebar({ collapsed, open, onOpenChange }: SidebarProps) {
  return (
    <>
      {/* Desktop Sidebar */}
      <aside
        className={cn(
          'hidden md:flex flex-col border-r bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60 transition-all duration-300',
          collapsed ? 'w-16' : 'w-64'
        )}
      >
        <SidebarContent collapsed={collapsed} />
      </aside>

      {/* Mobile Sidebar */}
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent side="left" className="p-0 w-64">
          <div className="h-16 flex items-center px-4 border-b">
            <img src={BRAND.logo} alt={BRAND.name} className="h-8 w-8 mr-2" />
            <span className="font-bold text-lg">{BRAND.name}</span>
          </div>
          <SidebarContent collapsed={false} onItemClick={() => onOpenChange?.(false)} />
        </SheetContent>
      </Sheet>
    </>
  )
}
