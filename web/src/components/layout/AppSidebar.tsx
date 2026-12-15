import * as React from 'react'
import { Link } from 'react-router-dom'

import { NavMain } from '@/components/layout/NavMain'
import { useOrgBranding } from '@/plugins/organizational/hooks/use-org-branding'
import { NavUser } from '@/components/layout/NavUser'
import { createIconComponent } from '@/lib/icons/IconRenderer'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from '@/components/ui/sidebar'
import { useMenus } from '@/store/router.store'
import { useAuthStore } from '@/store/auth.store'
import type { MenuResponse } from '@/features/menu/types/menu'
import { Avatar, AvatarFallback, AvatarImage } from '../ui/avatar'
import { BotIcon } from 'lucide-react'

const isExternalLink = (menu: MenuResponse) => {
  return (
    menu.component === '/' &&
    (menu.path?.startsWith('http://') || menu.path?.startsWith('https://'))
  )
}

const isBlankLayoutMenu = (menu: MenuResponse) => menu.meta?.layoutMode === 'blank'

const normalizePath = (path: string) => path.replace(/^\/+|\/+$/g, '')

const joinMenuPath = (parentPath: string, currentPath: string) => {
  const normalizedParent = normalizePath(parentPath)
  const normalizedCurrent = normalizePath(currentPath)

  if (!normalizedParent) {
    return normalizedCurrent
  }
  if (!normalizedCurrent) {
    return normalizedParent
  }

  return `${normalizedParent}/${normalizedCurrent}`
}

type NavMenuItem = {
  title: string
  url: string
  icon?: React.ComponentType<{ className?: string }>
  isExternal?: boolean
  openInNewWindow?: boolean
  items?: NavMenuItem[]
}

const convertMenusToNavItems = (menus: MenuResponse[]) => {
  const mapMenu = (menu: MenuResponse, parentPath = ''): NavMenuItem => {
    const IconComponent = menu.meta?.icon ? createIconComponent(menu.meta.icon) : undefined

    if (isExternalLink(menu)) {
      return {
        title: menu.meta?.title || menu.name || '',
        url: menu.path || '',
        icon: IconComponent,
        isExternal: true,
        openInNewWindow: true,
      }
    }

    const currentPath = joinMenuPath(parentPath, menu.path || '')
    const baseItem = {
      title: menu.meta?.title || menu.name || '',
      url: `/${currentPath}`,
      icon: IconComponent,
      // blank 布局菜单默认新窗口打开，但默认首页(defaultMenu)豁免：首页应当本页跳转，
      // 否则「回到首页再点回来」会不断堆新窗口。
      openInNewWindow: isBlankLayoutMenu(menu) && !menu.meta?.defaultMenu,
    }

    const visibleChildren = menu.children?.filter((child) => !child.hidden) || []
    if (visibleChildren.length > 0) {
      return {
        ...baseItem,
        items: visibleChildren.map((child) => mapMenu(child, currentPath)),
      }
    }

    return baseItem
  }

  return menus
    .filter((menu) => !menu.hidden)
    .map((menu) => mapMenu(menu))
}

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const menus = useMenus()
  const user = useAuthStore((state) => state.user)
  const getUserInfo = useAuthStore((state) => state.getUserInfo)
  // 按当前登录组织展示品牌(组织未配置时回落顶级公司,再回落系统默认 BRAND)
  const branding = useOrgBranding()

  React.useEffect(() => {
    if (!user) {
      getUserInfo()
    }
  }, [user, getUserInfo])

  const navMainItems = convertMenusToNavItems(menus)

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton asChild size="lg" className="data-[slot=sidebar-menu-button]:!p-1.5">
              <Link to="/">
                <Avatar className="h-6 w-6 rounded-sm">
                  <AvatarImage src={branding.logo} />
                  <AvatarFallback>
                    <BotIcon className="h-5 w-5" />
                  </AvatarFallback>
                </Avatar>
                <span className="text-base font-semibold">{branding.name}</span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent className="text-sidebar-foreground/70">
        <NavMain items={navMainItems} />
      </SidebarContent>

      <SidebarFooter>{user && <NavUser user={user} />}</SidebarFooter>
    </Sidebar>
  )
}
