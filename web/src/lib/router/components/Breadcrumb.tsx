import { useLocation, Link } from 'react-router-dom'
import { ChevronRight, Home } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useMenus, generateBreadcrumbs } from '@/store/router.store'
import type { BreadcrumbItem } from '../types'

interface BreadcrumbProps {
  /** 自定义面包屑项 */
  items?: BreadcrumbItem[]
  /** 是否显示首页链接 */
  showHome?: boolean
  /** 首页路径 */
  homePath?: string
  /** 分隔符 */
  separator?: React.ReactNode
  /** 自定义样式类名 */
  className?: string
}

/**
 * 面包屑导航组件
 */
export function Breadcrumb({
  items,
  showHome = false,
  homePath = '/',
  separator = <ChevronRight className="h-4 w-4" />,
  className,
}: BreadcrumbProps) {
  const location = useLocation()
  const menus = useMenus()

  // 如果没有传入自定义面包屑，则根据当前路径生成
  const breadcrumbItems = items || generateBreadcrumbs(location.pathname, menus || [])

  // 如果需要显示首页且当前不在首页
  const finalItems =
    showHome && location.pathname !== homePath
      ? [
          {
            title: '首页',
            path: homePath,
            icon: 'Home',
            clickable: true,
          },
          ...breadcrumbItems,
        ]
      : breadcrumbItems

  if (finalItems.length === 0) {
    return null
  }

  return (
    <nav
      className={cn(
        'flex items-center space-x-1 text-sm text-muted-foreground min-w-0 overflow-hidden',
        className
      )}
      aria-label="面包屑导航"
    >
      {finalItems.map((item, index) => {
        const isLast = index === finalItems.length - 1
        return (
          <div
            key={index}
            // 移动端仅保留当前页(最后一项),祖先层级折叠,避免窄屏逐字换行
            className={cn('items-center min-w-0', isLast ? 'flex' : 'hidden sm:flex')}
          >
            {index > 0 && (
              <span className="mx-2 hidden shrink-0 text-muted-foreground/50 sm:inline-flex">
                {separator}
              </span>
            )}

            <BreadcrumbItem item={item} isLast={isLast} />
          </div>
        )
      })}
    </nav>
  )
}

/**
 * 面包屑项组件
 */
function BreadcrumbItem({ item, isLast }: { item: BreadcrumbItem; isLast: boolean }) {
  const IconComponent = item.icon === 'Home' ? Home : null

  const content = (
    <span
      className={cn(
        'flex items-center gap-1 whitespace-nowrap',
        isLast
          ? 'text-foreground font-medium min-w-0 truncate'
          : 'hover:text-foreground transition-colors'
      )}
    >
      {IconComponent && <IconComponent className="h-4 w-4 shrink-0" />}
      {isLast ? <span className="truncate">{item.title}</span> : item.title}
    </span>
  )

  // 如果是最后一项或不可点击，直接显示文本
  if (isLast || !item.clickable || !item.path) {
    return content
  }

  // 可点击的面包屑项
  return (
    <Link to={item.path} className="hover:text-foreground transition-colors">
      {content}
    </Link>
  )
}

/**
 * 简化版面包屑组件
 * 自动根据当前路径生成面包屑
 */
export function AutoBreadcrumb(props: Omit<BreadcrumbProps, 'items'>) {
  return <Breadcrumb {...props} />
}
