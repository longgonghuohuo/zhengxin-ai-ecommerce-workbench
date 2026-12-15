/**
 * 路由模块类型定义
 */

import { RouteObject } from 'react-router-dom'
import type { MenuLayoutMode, MenuResponse } from '@/features/menu/types'

/**
 * 路由元数据
 */
export interface RouteMeta {
  /** 页面标题 */
  title?: string
  /** 图标 */
  icon?: string
  /** 是否隐藏 */
  hidden?: boolean
  /** 是否缓存 */
  keepAlive?: boolean
  /** 是否默认首页 */
  defaultMenu?: boolean
  /** 激活菜单名称 */
  activeName?: string
  /** 是否关闭标签页 */
  closeTab?: boolean
  /** 权限标识 */
  permission?: string | string[]
  /** 角色权限 */
  roles?: string[]
  /** 是否需要认证 */
  requiresAuth?: boolean
  /** 外部链接 */
  externalLink?: string
  /** 页面布局模式 */
  layoutMode?: MenuLayoutMode
}

/**
 * 扩展的路由对象
 */
export interface NuwaRouteObject extends Omit<RouteObject, 'children'> {
  /** 路由路径 */
  path?: string
  /** 路由名称 */
  name?: string
  /** 路由元数据 */
  meta?: RouteMeta
  /** 子路由 */
  children?: NuwaRouteObject[]
  /** 重定向路径 */
  redirect?: string
}

/**
 * 路由配置
 */
export interface RouteConfig {
  /** 路由对象 */
  routes: NuwaRouteObject[]
  /** 基础路径 */
  basePath?: string
  /** 是否启用动态路由 */
  enableDynamicRoutes?: boolean
}

/**
 * 动态路由状态
 */
export interface DynamicRouteState {
  /** 主布局动态路由列表 */
  routes: RouteObject[]
  /** 独立页面动态路由列表 */
  blankRoutes: RouteObject[]
  /** 菜单列表 */
  menus: MenuResponse[]
  /** 是否已加载 */
  isLoaded: boolean
  /** 加载状态 */
  loading: boolean
  /** 错误信息 */
  error: string | null
}

/**
 * 路由守卫配置
 */
export interface RouteGuardConfig {
  /** 是否需要认证 */
  requiresAuth?: boolean
  /** 需要的权限 */
  permissions?: string[]
  /** 需要的角色 */
  roles?: string[]
  /** 守卫失败时的重定向路径 */
  redirectTo?: string
  /** 自定义守卫函数 */
  guard?: (route: NuwaRouteObject) => boolean | Promise<boolean>
}

/**
 * 路由导航钩子参数
 */
export interface NavigationHookParams {
  /** 目标路由 */
  to: NuwaRouteObject
  /** 来源路由 */
  from?: NuwaRouteObject
  /** 导航类型 */
  type: 'push' | 'replace' | 'back' | 'forward'
}

/**
 * 路由导航钩子
 */
export type NavigationHook = (params: NavigationHookParams) => void | Promise<void>

/**
 * 路由状态管理接口
 */
export interface RouterState extends DynamicRouteState {
  // Actions
  /** 设置动态路由 */
  setDynamicRoutes: () => Promise<void>
  /** 重置路由 */
  resetRoutes: () => void
  /** 添加路由 */
  addRoute: (route: NuwaRouteObject) => void
  /** 移除路由 */
  removeRoute: (name: string) => void
  /** 获取路由 */
  getRoute: (name: string) => NuwaRouteObject | undefined
  /** 检查路由权限 */
  hasRoutePermission: (route: NuwaRouteObject) => boolean
}

/**
 * 面包屑项
 */
export interface BreadcrumbItem {
  /** 标题 */
  title: string
  /** 路径 */
  path?: string
  /** 图标 */
  icon?: string
  /** 是否可点击 */
  clickable?: boolean
}

/**
 * 标签页项
 */
export interface TabItem {
  /** 唯一标识 */
  key: string
  /** 标题 */
  title: string
  /** 路径 */
  path: string
  /** 图标 */
  icon?: string
  /** 是否可关闭 */
  closable?: boolean
  /** 是否固定 */
  pinned?: boolean
}

/**
 * 路由工具函数接口
 */
export interface RouteUtils {
  /** 菜单转路由 */
  menuToRoutes: (menus: MenuResponse[], parentPath?: string) => RouteObject[]
  /** 生成面包屑 */
  generateBreadcrumbs: (currentPath: string, menus: MenuResponse[]) => BreadcrumbItem[]
  /** 查找路由 */
  findRoute: (path: string, routes: NuwaRouteObject[]) => NuwaRouteObject | null
  /** 获取路由层级 */
  getRouteLevel: (path: string, routes: NuwaRouteObject[]) => number
  /** 检查路由权限 */
  checkRoutePermission: (route: NuwaRouteObject, userPermissions: string[]) => boolean
}
