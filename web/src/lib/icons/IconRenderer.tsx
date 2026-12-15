import React from 'react'
import * as LucideIcons from 'lucide-react'
import { SvgIcon, hasIcon } from './SvgIcon'
import { cn } from '@/lib/utils'

interface IconRendererProps {
  iconName?: string
  className?: string
  size?: number | string
  fallback?: React.ReactNode
}

/**
 * 通用图标渲染组件
 * 自动判断是SVG图标还是Lucide图标并渲染
 *
 * @param iconName 图标名称
 * @param className CSS类名
 * @param size 图标尺寸
 * @param fallback 当图标不存在时的备用内容
 */
export const IconRenderer: React.FC<IconRendererProps> = ({
  iconName,
  className = 'h-4 w-4',
  size,
  fallback,
}) => {
  if (!iconName) {
    return fallback || <LucideIcons.Circle className={className} />
  }

  // 首先检查是否为SVG图标
  if (hasIcon(iconName)) {
    return <SvgIcon name={iconName} className={className} size={size} />
  }

  // 尝试渲染Lucide图标
  const lucideIcon = renderLucideIcon(iconName, className)
  if (lucideIcon) {
    return lucideIcon
  }

  // 如果都找不到，返回备用内容
  return fallback || <LucideIcons.Circle className={className} />
}

/**
 * 渲染Lucide图标
 */
function renderLucideIcon(iconName: string, className: string) {
  // 将kebab-case转换为PascalCase
  const formatIconName = (name: string) => {
    return name
      .split('-')
      .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
      .join('')
  }

  // 特殊情况处理
  const iconNameMap: Record<string, string> = {
    gauge: 'Gauge',
    'user-check': 'UserCheck',
    'file-text': 'FileText',
    'folder-open': 'FolderOpen',
    'book-open': 'BookOpen',
    'hard-drive': 'HardDrive',
    'upload-cloud': 'UploadCloud',
    'shopping-cart': 'ShoppingCart',
    'credit-card': 'CreditCard',
    'dollar-sign': 'DollarSign',
    'trending-up': 'TrendingUp',
    'bar-chart': 'BarChart3',
    'pie-chart': 'PieChart',
    'message-circle': 'MessageCircle',
    'message-square': 'MessageSquare',
    'eye-off': 'EyeOff',
    'alert-circle': 'AlertCircle',
    'alert-triangle': 'AlertTriangle',
    'help-circle': 'HelpCircle',
    'chevron-up': 'ChevronUp',
    'chevron-down': 'ChevronDown',
    'chevron-left': 'ChevronLeft',
    'chevron-right': 'ChevronRight',
    'arrow-up': 'ArrowUp',
    'arrow-down': 'ArrowDown',
    'arrow-left': 'ArrowLeft',
    'arrow-right': 'ArrowRight',
    'map-pin': 'MapPin',
    'external-link': 'ExternalLink',
    'cloud-drizzle': 'CloudDrizzle',
    'wand-2': 'Wand2',
    package2: 'Package2',
    'layout-dashboard': 'LayoutDashboard',
    'grid-3x3': 'Grid3X3',
    'user-circle': 'UserCircle',
  }

  const finalIconName = iconNameMap[iconName] || formatIconName(iconName)

  // 从LucideIcons中获取图标组件
  const IconComponent = (LucideIcons as any)[finalIconName]

  return IconComponent ? <IconComponent className={className} /> : null
}

/**
 * 创建图标组件工厂函数
 * 用于在需要React组件类型的地方使用
 */
export const createIconComponent = (iconName: string) => {
  return ({ className }: { className?: string }) => (
    <IconRenderer iconName={iconName} className={className} />
  )
}

export default IconRenderer
