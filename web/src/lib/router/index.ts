/**
 * 路由模块导出
 */

// 守卫组件
export { AuthGuard } from './guards/AuthGuard'
export { PermissionGuard, withPermissionGuard, useRouteGuard } from './guards/PermissionGuard'

// 组件
export { Breadcrumb, AutoBreadcrumb } from './components/Breadcrumb'

// 工具函数 - 暂时移除，功能已集成到 router.store.ts 中
// export {
//   menuToRoutes,
//   generateBreadcrumbs,
//   findRoute,
//   getRouteLevel,
//   checkRoutePermission,
//   flattenRoutes,
//   getAllRoutePaths,
//   filterRoutesByPermission,
//   routeUtils
// } from './utils/routeUtils'

// 类型
export type {
  RouteMeta,
  NuwaRouteObject,
  RouteConfig,
  DynamicRouteState,
  RouteGuardConfig,
  NavigationHookParams,
  NavigationHook,
  RouterState,
  BreadcrumbItem,
  TabItem,
  RouteUtils,
} from './types'

// Store
export {
  useRouterStore,
  useRoutes,
  useMenus,
  useRouterLoading,
  useRouterError,
  useIsRoutesLoaded,
} from '@/store/router.store'
