import { ReactNode } from 'react'

export interface HeaderExtension {
  id: string
  component: ReactNode
  priority?: number // 优先级，数字越小越靠前
  position?: 'left' | 'breadcrumb' | 'right' // 显示位置
  pluginId?: string // 所属插件ID
}

export type HeaderExtensionEventType = 'register' | 'unregister' | 'clear'

export interface HeaderExtensionEvent {
  type: HeaderExtensionEventType
  extension?: HeaderExtension
  extensionId?: string
  pluginId?: string
}

class HeaderExtensionManager {
  private extensions: Map<string, HeaderExtension> = new Map()
  private listeners: Set<(extensions: HeaderExtension[]) => void> = new Set()

  // 注册扩展
  register(extension: HeaderExtension): void {
    this.extensions.set(extension.id, extension)
    this.notifyListeners()
  }

  // 卸载扩展
  unregister(id: string): void {
    if (this.extensions.delete(id)) {
      this.notifyListeners()
    }
  }

  // 卸载插件的所有扩展
  unregisterPlugin(pluginId: string): void {
    let hasChanges = false
    for (const [id, extension] of this.extensions.entries()) {
      if (extension.pluginId === pluginId) {
        this.extensions.delete(id)
        hasChanges = true
      }
    }
    if (hasChanges) {
      this.notifyListeners()
    }
  }

  // 清空所有扩展
  clear(): void {
    if (this.extensions.size > 0) {
      this.extensions.clear()
      this.notifyListeners()
    }
  }

  // 获取指定位置的扩展
  getExtensionsByPosition(position: 'left' | 'breadcrumb' | 'right'): HeaderExtension[] {
    const extensions = Array.from(this.extensions.values())
      .filter((ext) => (ext.position || 'right') === position)
      .sort((a, b) => (a.priority || 100) - (b.priority || 100))
    return extensions
  }

  // 获取所有扩展
  getAllExtensions(): HeaderExtension[] {
    return Array.from(this.extensions.values()).sort(
      (a, b) => (a.priority || 100) - (b.priority || 100)
    )
  }

  // 监听扩展变化
  subscribe(listener: (extensions: HeaderExtension[]) => void): () => void {
    this.listeners.add(listener)
    // 立即调用一次，提供当前状态
    listener(this.getAllExtensions())

    // 返回取消订阅的函数
    return () => {
      this.listeners.delete(listener)
    }
  }

  // 通知所有监听器
  private notifyListeners(): void {
    const extensions = this.getAllExtensions()
    this.listeners.forEach((listener) => {
      try {
        listener(extensions)
      } catch (error) {
        console.error('Header extension listener error:', error)
      }
    })
  }

  // 检查扩展是否存在
  has(id: string): boolean {
    return this.extensions.has(id)
  }

  // 获取扩展数量
  size(): number {
    return this.extensions.size
  }

  // 调试信息
  debug(): void {
    console.group('Header Extensions Debug')
    console.log('Total extensions:', this.extensions.size)
    console.log('Extensions:', Array.from(this.extensions.values()))
    console.log('Listeners:', this.listeners.size)
    console.groupEnd()
  }
}

// 创建全局单例
export const headerExtensionManager = new HeaderExtensionManager()

// 便捷的API函数
export const HeaderExtensions = {
  // 注册扩展
  register: (extension: HeaderExtension) => headerExtensionManager.register(extension),

  // 卸载扩展
  unregister: (id: string) => headerExtensionManager.unregister(id),

  // 卸载插件扩展
  unregisterPlugin: (pluginId: string) => headerExtensionManager.unregisterPlugin(pluginId),

  // 清空所有扩展
  clear: () => headerExtensionManager.clear(),

  // 获取指定位置的扩展
  getByPosition: (position: 'left' | 'breadcrumb' | 'right') =>
    headerExtensionManager.getExtensionsByPosition(position),

  // 监听变化
  subscribe: (listener: (extensions: HeaderExtension[]) => void) =>
    headerExtensionManager.subscribe(listener),

  // 检查是否存在
  has: (id: string) => headerExtensionManager.has(id),

  // 调试
  debug: () => headerExtensionManager.debug(),
}

// 类型导出
export type { HeaderExtensionManager }
export { headerExtensionManager as manager }
