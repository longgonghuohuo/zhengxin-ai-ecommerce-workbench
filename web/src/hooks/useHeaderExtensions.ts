import { useEffect, useState } from 'react'
import { HeaderExtension, HeaderExtensions } from '@/lib/header-extensions'

/**
 * 监听header扩展变化的hook
 * 用于在React组件中响应扩展的注册/卸载
 */
export function useHeaderExtensions() {
  const [extensions, setExtensions] = useState<HeaderExtension[]>([])

  useEffect(() => {
    // 订阅扩展变化
    const unsubscribe = HeaderExtensions.subscribe(setExtensions)

    // 清理订阅
    return unsubscribe
  }, [])

  return {
    extensions,
    leftExtensions: extensions.filter((ext) => ext.position === 'left'),
    breadcrumbExtensions: extensions.filter((ext) => ext.position === 'breadcrumb'),
    rightExtensions: extensions.filter((ext) => (ext.position || 'right') === 'right'),
  }
}

/**
 * 注册header扩展的hook
 * 提供简单的API来注册和自动清理扩展
 */
export function useHeaderExtension(extension: HeaderExtension & { enabled?: boolean }) {
  const { id, enabled, component, priority, position, pluginId } = extension

  useEffect(() => {
    if (enabled !== false) {
      HeaderExtensions.register({ id, component, priority, position, pluginId })
    }

    return () => {
      HeaderExtensions.unregister(id)
    }
  }, [component, enabled, id, pluginId, position, priority])

  return {
    register: () => HeaderExtensions.register(extension),
    unregister: () => HeaderExtensions.unregister(extension.id),
    isRegistered: () => HeaderExtensions.has(extension.id),
  }
}

/**
 * 插件级别的header扩展管理hook
 */
export function usePluginHeaderExtensions(pluginId: string) {
  useEffect(() => {
    // 插件卸载时自动清理所有相关扩展
    return () => {
      HeaderExtensions.unregisterPlugin(pluginId)
    }
  }, [pluginId])

  return {
    clearExtensions: () => HeaderExtensions.unregisterPlugin(pluginId),
  }
}
