/**
 * 布局模块导出
 */

// 主要组件
export { BlankLayout } from './blank-layout'
export { MainLayout } from './MainLayout'
export { Header } from './Header'
export { Sidebar } from './Sidebar'
export { AppSidebar } from './AppSidebar'
export { SiteHeader } from './SiteHeader'
export { NavMain } from './NavMain'
export { NavSecondary } from './NavSecondary'
export { NavUser } from './NavUser'
export { PageContainer, SimplePageContainer, CardPageContainer } from './PageContainer'

// 类型定义
export type {
  Theme,
  SidebarState,
  LayoutConfig,
  PageContainerProps,
  HeaderProps,
  SidebarProps,
  MenuItem,
  NotificationItem,
  LayoutState,
} from './types'

// Store
export {
  useLayoutStore,
  useSidebar,
  useTheme,
  useLayoutConfig,
  useNotifications,
  useFullscreen,
} from '@/store/layout.store'
