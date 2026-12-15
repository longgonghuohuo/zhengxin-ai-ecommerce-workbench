import { create } from 'zustand'
import React from 'react'
import { RouteObject } from 'react-router-dom'
import { getAsyncMenus } from '@/features/menu/api'
import type { MenuResponse } from '@/features/menu/types'
import type { RouterState, NuwaRouteObject } from '@/lib/router/types'
import { toast } from 'sonner'

type RouteModule = Record<string, unknown> & { default?: React.ComponentType }
type RouteModuleLoader = () => Promise<RouteModule>
const isReactComponent = (value: unknown): value is React.ComponentType =>
  typeof value === 'function'

const featureModules = import.meta.glob<RouteModule>(
  [
    '@/features/**/*.tsx',
    '!@/features/**/*.test.tsx',
    '!@/features/**/*.spec.tsx',
    '!@/features/**/*.stories.tsx',
  ],
  { eager: false }
)
const componentModules = import.meta.glob<RouteModule>(
  [
    '@/components/**/*.tsx',
    '!@/components/**/*.test.tsx',
    '!@/components/**/*.spec.tsx',
    '!@/components/**/*.stories.tsx',
  ],
  { eager: false }
)
const pluginModules = import.meta.glob<RouteModule>(
  [
    '@/plugins/**/*.tsx',
    '!@/plugins/recruitment/**/*.tsx', // Retired: never bundle or resolve old recruitment pages.
    '!@/plugins/**/*.test.tsx',
    '!@/plugins/**/*.spec.tsx',
    '!@/plugins/**/*.stories.tsx',
  ],
  { eager: false }
)

function dynamicImport(dynamicModules: Record<string, RouteModuleLoader>, componentPath: string) {
  const keys = Object.keys(dynamicModules)
  const cleanPath = componentPath.startsWith('plugin:')
    ? componentPath.replace('plugin:', '')
    : componentPath

  const possiblePaths = [
    `@/${cleanPath}`,
    `@/${cleanPath.replace(/\.tsx$/, '')}`,
    `@/${cleanPath.replace(/\.tsx$/, '.tsx')}`,
    cleanPath.startsWith('@/') ? cleanPath : `@/${cleanPath}`,
  ]

  for (const possiblePath of possiblePaths) {
    const matchKeys = keys.filter((key) => {
      return key === possiblePath || key.endsWith(possiblePath.replace('@/', '/'))
    })

    if (matchKeys.length > 0) {
      return dynamicModules[matchKeys[0]]
    }
  }

  return null
}

export const asyncRouterHandle = (asyncRouter: MenuResponse[]) => {
  asyncRouter.forEach((item) => {
    if (item.component && typeof item.component === 'string') {
      const componentLoader =
        dynamicImport(featureModules, item.component) ||
        dynamicImport(componentModules, item.component) ||
        dynamicImport(pluginModules, item.component)

      item.componentLoader =
        componentLoader || (() => import('@/components/common/PlaceholderPage'))
    }

    if (item.children) {
      asyncRouterHandle(item.children)
    }
  })
}

export const generateBreadcrumbs = (
  currentPath: string,
  menus: MenuResponse[]
): Array<{
  title: string
  path?: string
  icon?: string
  clickable: boolean
}> => {
  const breadcrumbs: Array<{
    title: string
    path?: string
    icon?: string
    clickable: boolean
  }> = []

  if (!currentPath || !Array.isArray(menus) || menus.length === 0) {
    return breadcrumbs
  }

  const findMenuPath = (
    menus: MenuResponse[],
    targetPath: string,
    path: MenuResponse[] = [],
    parentPath: string = ''
  ): MenuResponse[] | null => {
    if (!Array.isArray(menus)) return null

    for (const menu of menus) {
      if (!menu) continue

      const currentMenuPath = menu.path ? joinRoutePath(parentPath, menu.path) : parentPath
      const currentPathMenus = [...path, menu]

      if (`/${currentMenuPath}` === targetPath) {
        return currentPathMenus
      }

      if (menu.children && menu.children.length > 0) {
        const result = findMenuPath(menu.children, targetPath, currentPathMenus, currentMenuPath)
        if (result) return result
      }
    }
    return null
  }

  const menuPath = findMenuPath(menus, currentPath)
  if (menuPath) {
    let parentPath = ''
    breadcrumbs.push(
      ...menuPath.map((menu, index) => {
        parentPath = menu.path ? joinRoutePath(parentPath, menu.path) : parentPath
        const breadcrumbPath =
          index === menuPath.length - 1 ? undefined : resolveBreadcrumbTargetPath(menu, parentPath)

        return {
          title: menu.meta?.title || menu.name || '',
          path: breadcrumbPath,
          icon: menu.meta?.icon || '',
          clickable: Boolean(breadcrumbPath),
        }
      })
    )
  }

  return breadcrumbs
}

/**
 * 获取默认首页路径
 * 优先返回标记为 defaultMenu 的菜单路径，否则返回第一个可访问的菜单路径。
 * 一律返回带前导斜杠的绝对路径：消费点有 <Navigate>、navigate() 和 window.location.href，
 * 相对路径在 404 页 / 带尾斜杠的 /login/ 下会按当前 URL 目录解析，叠出回不了家的死链。
 */
export const getDefaultHomePath = (menus: MenuResponse[]): string | null => {
  if (!Array.isArray(menus) || menus.length === 0) {
    return null
  }

  const toAbsolutePath = (path: string | null) => (path ? `/${path.replace(/^\/+/, '')}` : null)

  const findDefaultMenu = (menuList: MenuResponse[], parentPath: string = ''): string | null => {
    for (const menu of menuList) {
      if (!menu || menu.hidden || !menu.path) continue

      const currentPath = joinRoutePath(parentPath, menu.path)

      if (menu.meta?.defaultMenu) {
        if (menu.children && menu.children.length > 0) {
          const firstVisibleChild = menu.children.find((child) => !child.hidden && child.path)
          if (firstVisibleChild?.path) {
            return joinRoutePath(currentPath, firstVisibleChild.path)
          }
        }
        return currentPath
      }

      if (menu.children && menu.children.length > 0) {
        const found = findDefaultMenu(menu.children, currentPath)
        if (found) return found
      }
    }
    return null
  }

  const defaultMenuPath = findDefaultMenu(menus)
  if (defaultMenuPath) {
    return toAbsolutePath(defaultMenuPath)
  }

  const findFirstAccessiblePath = (
    menuList: MenuResponse[],
    parentPath: string = ''
  ): string | null => {
    for (const menu of menuList) {
      if (!menu || menu.hidden || !menu.path) continue

      const currentPath = joinRoutePath(parentPath, menu.path)

      if (menu.children && menu.children.length > 0) {
        const found = findFirstAccessiblePath(menu.children, currentPath)
        if (found) return found
      } else if (menu.component) {
        return currentPath
      }
    }
    return null
  }

  return toAbsolutePath(findFirstAccessiblePath(menus))
}

const isExternalMenuPath = (path: string) =>
  path.startsWith('http://') || path.startsWith('https://') || path === '/'

const isBlankLayoutMenu = (menu: MenuResponse) => menu.meta?.layoutMode === 'blank'
const isRouterHolderComponent = (component?: string) =>
  typeof component === 'string' && component.includes('components/layout/RouterHolder')
// 「容器组件」约定：以 -outlet.tsx 结尾的组件自带 <Outlet/>，作为父菜单的布局壳包裹子路由渲染
// （插件想在整棵子树上挂门禁/横幅时用，例如 plugins/<name>/components/<name>-outlet.tsx）。
// 与 RouterHolder 同属容器：不可直接导航，父菜单仍重定向到第一个可见子菜单。
const isOutletContainerComponent = (component?: string) =>
  typeof component === 'string' && /-outlet\.tsx$/.test(component)
const isDynamicPathSegment = (path?: string) => typeof path === 'string' && path.startsWith(':')

const isMenuDirectlyNavigable = (menu: MenuResponse) =>
  typeof menu.component === 'string' &&
  !isExternalMenuPath(menu.component) &&
  !isRouterHolderComponent(menu.component) &&
  !isOutletContainerComponent(menu.component)

const resolveFirstReachableChildPath = (
  menus: MenuResponse[],
  parentPath: string
): string | undefined => {
  for (const menu of menus) {
    if (!menu || menu.hidden) {
      continue
    }

    const currentPath = menu.path ? joinRoutePath(parentPath, menu.path) : parentPath

    if (isMenuDirectlyNavigable(menu)) {
      return `/${currentPath}`
    }

    if (menu.children?.length) {
      const childPath = resolveFirstReachableChildPath(menu.children, currentPath)
      if (childPath) {
        return childPath
      }
    }
  }

  return undefined
}

const resolveBreadcrumbTargetPath = (menu: MenuResponse, currentPath: string): string | undefined => {
  if (isMenuDirectlyNavigable(menu)) {
    return `/${currentPath}`
  }

  if (menu.children?.length) {
    return resolveFirstReachableChildPath(menu.children, currentPath)
  }

  return undefined
}

const normalizeRoutePath = (path: string) => path.replace(/^\/+|\/+$/g, '')

const joinRoutePath = (parentPath: string, childPath: string) => {
  const normalizedParent = normalizeRoutePath(parentPath)
  const normalizedChild = normalizeRoutePath(childPath)

  if (!normalizedParent) {
    return normalizedChild
  }

  if (!normalizedChild) {
    return normalizedParent
  }

  return `${normalizedParent}/${normalizedChild}`
}

const createRouteHandle = (menu: MenuResponse) => ({
  id: menu.ID,
  name: menu.name,
  title: menu.meta?.title || menu.name || '',
  icon: menu.meta?.icon || '',
  hidden: Boolean(menu.hidden),
  meta: menu.meta || {},
})

const createMenuRouteLazyLoader = (menu: MenuResponse) => async () => {
  if (menu.componentLoader) {
    try {
      const module = await menu.componentLoader()
      let Component: unknown = module.default || module

      if (!isReactComponent(Component)) {
        const exportedComponents = Object.values(module).filter(isReactComponent)
        if (exportedComponents.length > 0) {
          Component = exportedComponents[0]
        }
      }

      if (!isReactComponent(Component)) {
        throw new Error(`Component is not a function: ${menu.component}`)
      }

      return { Component }
    } catch (error) {
      console.log('🔤 加载组件失败:', error)
      const PlaceholderModule = await import('@/components/common/PlaceholderPage')
      return { Component: PlaceholderModule.default }
    }
  }

  const PlaceholderModule = await import('@/components/common/PlaceholderPage')
  return { Component: PlaceholderModule.default }
}

const createOutletRouteLazyLoader = async () => {
  const { Outlet } = await import('react-router-dom')
  return {
    Component: () => React.createElement(Outlet),
  }
}

const createMenuRouteVariants = (menu: MenuResponse, routePath: string): RouteObject[] => {
  const routes: RouteObject[] = []

  if (routePath.includes(':')) {
    const basePath = routePath.replace(/\/:[^/]*$/g, '')

    if (basePath) {
      const baseRoute: RouteObject = {
        path: basePath,
        handle: createRouteHandle(menu),
      }

      if (
        menu.component &&
        typeof menu.component === 'string' &&
        !isExternalMenuPath(menu.component)
      ) {
        baseRoute.lazy = createMenuRouteLazyLoader(menu)
      }

      routes.push(baseRoute)
    }
  }

  const route: RouteObject = {
    path: routePath,
    handle: createRouteHandle(menu),
  }

  if (menu.component && typeof menu.component === 'string' && !isExternalMenuPath(menu.component)) {
    route.lazy = createMenuRouteLazyLoader(menu)
  }

  routes.push(route)
  return routes
}

const collectBlankLayoutRoutes = (
  menus: MenuResponse[],
  parentPath: string = '',
  inheritedBlank: boolean = false
): RouteObject[] => {
  return menus.flatMap((menu) => {
    const path = typeof menu.path === 'string' ? menu.path : String(menu.path || '')

    if (!path || isExternalMenuPath(path)) {
      return []
    }

    const currentFullPath = joinRoutePath(parentPath, path)
    const currentIsBlank = inheritedBlank || isBlankLayoutMenu(menu)
    const routes: RouteObject[] = []

    if (
      currentIsBlank &&
      menu.component &&
      typeof menu.component === 'string' &&
      !isExternalMenuPath(menu.component)
    ) {
      routes.push(...createMenuRouteVariants(menu, currentFullPath))
    }

    if (menu.children && menu.children.length > 0) {
      routes.push(...collectBlankLayoutRoutes(menu.children, currentFullPath, currentIsBlank))
    }

    return routes
  })
}

const formatMenuToRoute = (menu: MenuResponse): RouteObject[] => {
  const path = typeof menu.path === 'string' ? menu.path : String(menu.path || '')

  if (!path || isExternalMenuPath(path) || isBlankLayoutMenu(menu)) {
    return []
  }

  const route: RouteObject = {
    path,
    handle: createRouteHandle(menu),
  }

  const hasChildren = menu.children && menu.children.length > 0

  if (hasChildren) {
    const childRoutes = menu
      .children!.map(formatMenuToRoute)
      .flat()
      .filter((childRoute): childRoute is RouteObject => childRoute !== null)

    if (childRoutes.length === 0) {
      return []
    }

    route.children = childRoutes
    const hasMenuComponent =
      menu.component &&
      typeof menu.component === 'string' &&
      !isExternalMenuPath(menu.component) &&
      !isRouterHolderComponent(menu.component) &&
      !isOutletContainerComponent(menu.component)
    // 容器组件（*-outlet.tsx）：不是"父菜单自己的页面"，而是包裹整棵子树的布局壳
    const isContainer = isOutletContainerComponent(menu.component)
    const visibleChildren = menu.children?.filter((child) => !child.hidden) || []
    const hasOnlyHiddenChildren = (menu.children?.length || 0) > 0 && visibleChildren.length === 0
    const hasDynamicChild = menu.children?.some((child) => isDynamicPathSegment(child.path)) || false
    const shouldRenderParentComponent = hasMenuComponent && (hasOnlyHiddenChildren || hasDynamicChild)

    if (shouldRenderParentComponent) {
      route.lazy = createOutletRouteLazyLoader
      route.children = [
        {
          index: true,
          lazy: createMenuRouteLazyLoader(menu),
        },
        ...(route.children || []),
      ]
    } else {
      // 容器组件自带 <Outlet/>，直接当布局壳；否则退回裸 Outlet（原行为）
      route.lazy = isContainer ? createMenuRouteLazyLoader(menu) : createOutletRouteLazyLoader

      const firstVisibleChild = childRoutes.find((child) => !child.handle?.hidden)
      if (firstVisibleChild?.path) {
        route.children.unshift({
          index: true,
          lazy: async () => {
            const { Navigate } = await import('react-router-dom')
            return {
              Component: () =>
                React.createElement(Navigate, {
                  to: firstVisibleChild.path || '/',
                  replace: true,
                }),
            }
          },
        })
      }
    }

    return [route]
  }

  if (
    menu.component &&
    typeof menu.component === 'string' &&
    !isExternalMenuPath(menu.component)
  ) {
    route.lazy = createMenuRouteLazyLoader(menu)
    return createMenuRouteVariants(menu, path)
  }

  return []
}

export const useRouterStore = create<RouterState>((set, get) => ({
  routes: [],
  blankRoutes: [],
  menus: [],
  isLoaded: false,
  loading: false,
  error: null,

  setDynamicRoutes: async () => {
    const state = get()

    if (state.loading) {
      return
    }

    set({ loading: true, error: null })

    try {
      const response = await getAsyncMenus()

      if (!response || !response.menus) {
        throw new Error('菜单数据格式错误')
      }

      const menus = response.menus || []

      asyncRouterHandle(menus)

      const dynamicRoutes = menus
        .map(formatMenuToRoute)
        .flat()
        .filter((route): route is RouteObject => route !== null)

      const standaloneRoutes = collectBlankLayoutRoutes(menus)

      set({
        routes: dynamicRoutes,
        blankRoutes: standaloneRoutes,
        menus,
        isLoaded: true,
        loading: false,
        error: null,
      })
    } catch (error: unknown) {
      console.error('动态路由加载失败:', error)
      const errorMessage = error instanceof Error ? error.message : '加载动态路由失败'
      toast.error('菜单加载失败，请检查网络连接或联系管理员')

      set({
        routes: [],
        blankRoutes: [],
        menus: [],
        isLoaded: false,
        loading: false,
        error: errorMessage,
      })
    }
  },

  resetRoutes: () => {
    set({
      routes: [],
      blankRoutes: [],
      menus: [],
      isLoaded: false,
      loading: false,
      error: null,
    })
  },

  addRoute: (route: NuwaRouteObject) => {
    const state = get()
    const newRoutes = [...state.routes, route as RouteObject]
    set({ routes: newRoutes })
  },

  removeRoute: (name: string) => {
    const state = get()
    const newRoutes = state.routes.filter((route) => route.handle?.name !== name)
    set({ routes: newRoutes })
  },

  getRoute: (name: string) => {
    const state = get()
    const findRoute = (routes: RouteObject[]): NuwaRouteObject | undefined => {
      for (const route of routes) {
        if (route.handle?.name === name) {
          return route as NuwaRouteObject
        }
        if (route.children) {
          const found = findRoute(route.children)
          if (found) return found
        }
      }
      return undefined
    }

    return findRoute([...state.routes, ...state.blankRoutes])
  },

  hasRoutePermission: () => {
    return true
  },
}))

export const useRoutes = () => useRouterStore((state) => state.routes)
export const useBlankRoutes = () => useRouterStore((state) => state.blankRoutes)
export const useMenus = () => useRouterStore((state) => state.menus)
export const useRouterLoading = () => useRouterStore((state) => state.loading)
export const useRouterError = () => useRouterStore((state) => state.error)
export const useIsRoutesLoaded = () => useRouterStore((state) => state.isLoaded)
