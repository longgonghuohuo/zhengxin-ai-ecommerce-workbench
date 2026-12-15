'use client'

import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ChevronRight } from 'lucide-react'

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  SidebarGroup,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'

type NavSubItem = {
  title: string
  url: string
  isExternal?: boolean
  openInNewWindow?: boolean
  items?: NavSubItem[]
}

type NavItem = {
  title: string
  url: string
  icon?: React.ComponentType<{ className?: string }>
  isExternal?: boolean
  openInNewWindow?: boolean
  items?: NavSubItem[]
}

export function NavMain({ items }: { items: NavItem[] }) {
  const location = useLocation()
  const { isMobile, setOpenMobile } = useSidebar()
  const [openState, setOpenState] = useState<Record<string, boolean>>({})

  const getItemKey = (item: NavSubItem) => `${item.title}-${item.url}`

  const handleMenuItemClick = () => {
    if (isMobile) {
      setOpenMobile(false)
    }
  }

  const handleOpen = (url: string) => {
    window.open(url, '_blank', 'noopener,noreferrer')
    handleMenuItemClick()
  }

  const isItemActive = (item: NavSubItem): boolean => {
    if (!item.isExternal && !item.openInNewWindow && location.pathname === item.url) {
      return true
    }
    return item.items?.some(isItemActive) ?? false
  }

  const activeAncestorKeys = useMemo(() => {
    const collectKeys = (nodes: NavSubItem[], parents: string[] = []): string[] | null => {
      for (const node of nodes) {
        const currentKey = getItemKey(node)
        const nextParents = [...parents, currentKey]
        const selfActive =
          !node.isExternal && !node.openInNewWindow && location.pathname === node.url

        if (selfActive) {
          return nextParents
        }

        if (node.items?.length) {
          const matched = collectKeys(node.items, nextParents)
          if (matched) {
            return matched
          }
        }
      }
      return null
    }

    return collectKeys(items) ?? []
  }, [items, location.pathname])

  useEffect(() => {
    if (activeAncestorKeys.length === 0) return
    setOpenState((prev) => {
      const next = { ...prev }
      activeAncestorKeys.forEach((key) => {
        next[key] = true
      })
      return next
    })
  }, [activeAncestorKeys])

  const renderSubMenuNode = (item: NavSubItem) => {
    const isActive =
      !item.isExternal && !item.openInNewWindow && location.pathname === item.url
    const hasChildren = item.items && item.items.length > 0
    const hasActiveChild = item.items?.some(isItemActive) ?? false
    const itemKey = getItemKey(item)

    if (hasChildren) {
      return (
        <Collapsible
          key={itemKey}
          asChild
          open={openState[itemKey] ?? (isActive || hasActiveChild)}
          onOpenChange={(open) => {
            setOpenState((prev) => ({
              ...prev,
              [itemKey]: open,
            }))
          }}
          className="group/collapsible"
        >
          <SidebarMenuSubItem>
            <CollapsibleTrigger asChild>
              <SidebarMenuSubButton isActive={isActive} className="text-sidebar-foreground/70">
                <span>{item.title}</span>
                <ChevronRight className="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90" />
              </SidebarMenuSubButton>
            </CollapsibleTrigger>
            <CollapsibleContent>
              <SidebarMenuSub>
                {item.items?.map((child) => renderSubMenuNode(child))}
              </SidebarMenuSub>
            </CollapsibleContent>
          </SidebarMenuSubItem>
        </Collapsible>
      )
    }

    return (
      <SidebarMenuSubItem key={itemKey}>
        <SidebarMenuSubButton
          asChild={!item.isExternal && !item.openInNewWindow}
          isActive={isActive}
          className="text-sidebar-foreground/70"
        >
          {item.isExternal || item.openInNewWindow ? (
            <button onClick={() => handleOpen(item.url)} className="flex w-full items-center gap-2">
              <span>{item.title}</span>
            </button>
          ) : (
            <Link to={item.url} onClick={handleMenuItemClick}>
              <span>{item.title}</span>
            </Link>
          )}
        </SidebarMenuSubButton>
      </SidebarMenuSubItem>
    )
  }

  const renderMenuNode = (item: NavItem) => {
    const ItemIcon = item.icon
    const isActive =
      !item.isExternal && !item.openInNewWindow && location.pathname === item.url
    const hasChildren = item.items && item.items.length > 0
    const hasActiveChild = item.items?.some(isItemActive) ?? false
    const itemKey = getItemKey(item)

    if (hasChildren) {
      return (
        <Collapsible
          key={itemKey}
          asChild
          open={openState[itemKey] ?? (isActive || hasActiveChild)}
          onOpenChange={(open) => {
            setOpenState((prev) => ({
              ...prev,
              [itemKey]: open,
            }))
          }}
          className="group/collapsible"
        >
          <SidebarMenuItem>
            <CollapsibleTrigger asChild>
              <SidebarMenuButton tooltip={item.title} isActive={isActive}>
                {ItemIcon ? <ItemIcon /> : null}
                <span>{item.title}</span>
                <ChevronRight className="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90" />
              </SidebarMenuButton>
            </CollapsibleTrigger>
            <CollapsibleContent>
              <SidebarMenuSub>
                {item.items?.map((child) => renderSubMenuNode(child))}
              </SidebarMenuSub>
            </CollapsibleContent>
          </SidebarMenuItem>
        </Collapsible>
      )
    }

    return (
      <SidebarMenuItem key={itemKey}>
        <SidebarMenuButton
          asChild={!item.isExternal && !item.openInNewWindow}
          tooltip={item.title}
          isActive={!item.isExternal && !item.openInNewWindow && isActive}
        >
          {item.isExternal || item.openInNewWindow ? (
            <button onClick={() => handleOpen(item.url)} className="flex w-full items-center gap-2">
              {ItemIcon ? <ItemIcon className="h-4 w-4" /> : null}
              <span>{item.title}</span>
            </button>
          ) : (
            <Link to={item.url} onClick={handleMenuItemClick}>
              {ItemIcon ? <ItemIcon className="h-4 w-4" /> : null}
              <span>{item.title}</span>
            </Link>
          )}
        </SidebarMenuButton>
      </SidebarMenuItem>
    )
  }

  return (
    <SidebarGroup>
      <SidebarMenu>
        {items.map((item) => renderMenuNode(item))}
      </SidebarMenu>
    </SidebarGroup>
  )
}
