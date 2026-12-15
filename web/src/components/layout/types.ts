/**
 * 布局模块类型定义
 */

import { ReactNode } from 'react'

/**
 * 主题类型
 */
export type Theme = 'light' | 'dark' | 'system'

/**
 * 侧边栏状态
 */
export interface SidebarState {
  /** 是否折叠（桌面端） */
  collapsed: boolean
  /** 是否打开（移动端） */
  open: boolean
}

/**
 * 布局配置
 */
export interface LayoutConfig {
  /** 是否显示面包屑 */
  showBreadcrumb?: boolean
  /** 是否显示页面标题 */
  showPageTitle?: boolean
  /** 是否显示用户信息 */
  showUserInfo?: boolean
  /** 是否显示通知 */
  showNotifications?: boolean
  /** 是否显示主题切换 */
  showThemeToggle?: boolean
  /** 是否显示全屏按钮 */
  showFullscreen?: boolean
  /** 侧边栏默认状态 */
  sidebarDefaultCollapsed?: boolean
}

/**
 * 页面容器属性
 */
export interface PageContainerProps {
  /** 页面标题 */
  title?: string
  /** 页面描述 */
  description?: string
  /** 是否显示面包屑 */
  showBreadcrumb?: boolean
  /** 自定义面包屑项 */
  breadcrumbItems?: Array<{
    title: string
    path?: string
    clickable?: boolean
  }>
  /** 页面操作按钮 */
  actions?: ReactNode
  /** 页面内容 */
  children: ReactNode
  /** 自定义样式类名 */
  className?: string
  /** 是否使用卡片容器 */
  useCard?: boolean
  /** 是否显示返回按钮 */
  showBack?: boolean
  /** 返回按钮点击事件 */
  onBack?: () => void
}

/**
 * 头部组件属性
 */
export interface HeaderProps {
  /** 切换侧边栏回调 */
  onToggleSidebar: () => void
  /** 切换移动端侧边栏回调 */
  onToggleMobileSidebar: () => void
  /** 布局配置 */
  config?: LayoutConfig
}

/**
 * 侧边栏组件属性
 */
export interface SidebarProps {
  /** 是否折叠 */
  collapsed: boolean
  /** 是否打开（移动端） */
  open: boolean
  /** 打开状态变化回调 */
  onOpenChange: (open: boolean) => void
  /** 自定义菜单项 */
  menuItems?: MenuItem[]
}

/**
 * 菜单项
 */
export interface MenuItem {
  /** 唯一标识 */
  id: string
  /** 显示标题 */
  title: string
  /** 图标 */
  icon?: ReactNode
  /** 路径 */
  path?: string
  /** 子菜单 */
  children?: MenuItem[]
  /** 是否隐藏 */
  hidden?: boolean
  /** 权限要求 */
  permission?: string | string[]
  /** 角色要求 */
  roles?: string[]
  /** 是否禁用 */
  disabled?: boolean
  /** 外部链接 */
  external?: boolean
  /** 目标窗口 */
  target?: '_blank' | '_self'
}

/**
 * 通知项
 */
export interface NotificationItem {
  /** 唯一标识 */
  id: string
  /** 标题 */
  title: string
  /** 内容 */
  content?: string
  /** 类型 */
  type: 'info' | 'success' | 'warning' | 'error'
  /** 是否已读 */
  read: boolean
  /** 创建时间 */
  createdAt: string
  /** 点击事件 */
  onClick?: () => void
}

/**
 * 布局状态
 */
export interface LayoutState {
  /** 侧边栏状态 */
  sidebar: SidebarState
  /** 当前主题 */
  theme: Theme
  /** 是否全屏 */
  fullscreen: boolean
  /** 布局配置 */
  config: LayoutConfig
  /** 通知列表 */
  notifications: NotificationItem[]

  // Actions
  /** 切换侧边栏 */
  toggleSidebar: () => void
  /** 设置侧边栏状态 */
  setSidebarCollapsed: (collapsed: boolean) => void
  /** 设置移动端侧边栏状态 */
  setMobileSidebarOpen: (open: boolean) => void
  /** 切换主题 */
  toggleTheme: () => void
  /** 设置主题 */
  setTheme: (theme: Theme) => void
  /** 切换全屏 */
  toggleFullscreen: () => void
  /** 更新配置 */
  updateConfig: (config: Partial<LayoutConfig>) => void
  /** 添加通知 */
  addNotification: (notification: Omit<NotificationItem, 'id'>) => void
  /** 标记通知为已读 */
  markNotificationRead: (id: string) => void
  /** 清除所有通知 */
  clearNotifications: () => void
}
