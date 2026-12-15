/**
 * Element Plus 图标到 Lucide 图标的映射
 * 用于将后端返回的 Element Plus 图标名称转换为 Lucide 图标名称
 */
export const iconMapping: Record<string, string> = {
  // 基础图标
  odometer: 'gauge',
  'info-filled': 'info',
  user: 'user',
  message: 'message-circle',
  management: 'folder-open',
  tools: 'wrench',
  'customer-gva': 'external-link',
  cloudy: 'cloud',
  cherry: 'cherry',

  // 用户管理相关
  avatar: 'users',
  coordinate: 'user-check',

  // 菜单管理相关
  tickets: 'menu',
  platform: 'api',
  notebook: 'book-open',
  'pie-chart': 'pie-chart',
  compass: 'settings',

  // 系统工具相关
  cpu: 'cpu',
  'magic-stick': 'wand-2',
  operation: 'settings',
  folder: 'folder',
  reading: 'file-text',
  'picture-filled': 'image',
  magnet: 'magnet',
  'partly-cloudy': 'cloud-drizzle',

  // 插件相关
  shop: 'shopping-cart',
  box: 'package',
  files: 'files',
  scaleToOriginal: 'maximize',

  // 示例文件相关
  upload: 'upload',
  'upload-filled': 'upload-cloud',

  // 通用图标
  home: 'home',
  dashboard: 'layout-dashboard',
  setting: 'settings',
  menu: 'menu',
  api: 'code',
  database: 'database',
  monitor: 'monitor',
  file: 'file',
  'user-circle': 'user-circle',
  apps: 'grid-3x3',
  puzzle: 'puzzle',
  'shopping-cart': 'shopping-cart',

  // 默认图标
  default: 'circle',
}

/**
 * 获取 Lucide 图标名称
 * @param elementIcon Element Plus 图标名称
 * @returns Lucide 图标名称
 */
export function getLucideIcon(elementIcon: string): string {
  return iconMapping[elementIcon] || iconMapping.default
}

/**
 * 检查图标是否存在映射
 * @param elementIcon Element Plus 图标名称
 * @returns 是否存在映射
 */
export function hasIconMapping(elementIcon: string): boolean {
  return elementIcon in iconMapping
}
