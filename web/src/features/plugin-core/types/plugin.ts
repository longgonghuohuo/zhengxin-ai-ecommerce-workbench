/**
 * 插件基础类型定义
 */

import type { ReactNode } from 'react'

/**
 * 插件清单
 */
export interface PluginManifest {
  /** 插件唯一标识 */
  id: string
  /** 插件名称 */
  name: string
  /** 插件版本 */
  version: string
  /** 插件描述 */
  description: string
  /** 作者信息 */
  author: string | PluginAuthor
  /** 主页地址 */
  homepage?: string
  /** 代码仓库 */
  repository?: string
  /** 许可证 */
  license?: string
  /** 插件标签 */
  tags?: string[]
  /** 插件分类 */
  category?: string
  /** 插件图标 */
  icon?: string
  /** 插件截图 */
  screenshots?: string[]
  /** 依赖插件 */
  dependencies?: PluginDependency[]
  /** 所需权限 */
  permissions?: PluginPermission[]
  /** 插件入口文件 */
  main: string
  /** 最低系统版本 */
  minSystemVersion?: string
  /** 最高系统版本 */
  maxSystemVersion?: string
  /** 插件配置模式 */
  configSchema?: PluginConfigSchema
}

/**
 * 插件作者信息
 */
export interface PluginAuthor {
  /** 作者姓名 */
  name: string
  /** 作者邮箱 */
  email?: string
  /** 作者网站 */
  url?: string
}

/**
 * 插件依赖
 */
export interface PluginDependency {
  /** 依赖插件ID */
  id: string
  /** 依赖版本范围 */
  version: string
  /** 是否可选依赖 */
  optional?: boolean
}

/**
 * 插件权限
 */
export interface PluginPermission {
  /** 权限资源 */
  resource: string
  /** 允许的操作 */
  actions: string[]
  /** 权限描述 */
  description?: string
}

/**
 * 插件配置模式
 */
export interface PluginConfigSchema {
  /** 配置类型 */
  type: 'object'
  /** 配置属性 */
  properties: Record<string, PluginConfigProperty>
  /** 必需属性 */
  required?: string[]
}

/**
 * 插件配置属性
 */
export interface PluginConfigProperty {
  /** 属性类型 */
  type: 'string' | 'number' | 'boolean' | 'array' | 'object'
  /** 属性标题 */
  title?: string
  /** 属性描述 */
  description?: string
  /** 默认值 */
  default?: any
  /** 枚举值 */
  enum?: any[]
  /** 最小值 */
  minimum?: number
  /** 最大值 */
  maximum?: number
  /** 最小长度 */
  minLength?: number
  /** 最大长度 */
  maxLength?: number
  /** 正则模式 */
  pattern?: string
}

/**
 * 插件菜单项
 */
export interface PluginMenuItem {
  /** 菜单ID */
  id: string
  /** 菜单名称 */
  name: string
  /** 菜单路径 */
  path?: string
  /** 菜单图标 */
  icon?: ReactNode
  /** 菜单组件 */
  component?: React.ComponentType
  /** 子菜单 */
  children?: PluginMenuItem[]
  /** 所需权限 */
  permission?: string
  /** 是否隐藏 */
  hidden?: boolean
  /** 排序权重 */
  order?: number
  /** 菜单元数据 */
  meta?: Record<string, any>
}

/**
 * 插件路由
 */
export interface PluginRoute {
  /** 路由路径 */
  path?: string
  /** 路由元素 */
  element?: React.ReactNode
  /** 子路由 */
  children?: PluginRoute[]
  /** 路由名称 */
  name?: string
  /** 路由元数据 */
  meta?: {
    /** 页面标题 */
    title?: string
    /** 页面图标 */
    icon?: string
    /** 是否需要认证 */
    requiresAuth?: boolean
    /** 所需权限 */
    permissions?: string[]
    /** 所需角色 */
    roles?: string[]
    /** 是否缓存 */
    keepAlive?: boolean
  }
  /** 其他路由属性 */
  [key: string]: any
}

/**
 * 插件组件
 */
export interface PluginComponent {
  /** 组件名称 */
  name: string
  /** 组件实例 */
  component: React.ComponentType
  /** 组件属性 */
  props?: Record<string, any>
  /** 组件描述 */
  description?: string
}

/**
 * 插件服务
 */
export interface PluginService {
  /** 服务名称 */
  name: string
  /** 服务实例 */
  service: any
  /** 服务描述 */
  description?: string
  /** 服务版本 */
  version?: string
}

/**
 * 插件钩子
 */
export interface PluginHook {
  /** 钩子名称 */
  name: string
  /** 钩子函数 */
  hook: Function
  /** 钩子优先级 */
  priority?: number
  /** 钩子描述 */
  description?: string
}

/**
 * 插件事件
 */
export interface PluginEvent {
  /** 事件名称 */
  name: string
  /** 事件数据 */
  data?: any
  /** 事件时间戳 */
  timestamp: number
  /** 事件来源插件 */
  source?: string
}

/**
 * 插件状态
 */
export enum PluginStatus {
  /** 未安装 */
  NotInstalled = 'not-installed',
  /** 已安装 */
  Installed = 'installed',
  /** 已激活 */
  Activated = 'activated',
  /** 已停用 */
  Deactivated = 'deactivated',
  /** 加载中 */
  Loading = 'loading',
  /** 错误 */
  Error = 'error',
}

/**
 * 插件事件类型
 */
export type PluginEventType =
  | 'plugin:installed'
  | 'plugin:uninstalled'
  | 'plugin:activated'
  | 'plugin:deactivated'
  | 'plugin:updated'
  | 'plugin:error'
  | 'plugin:loaded'
  | 'plugin:unloaded'
