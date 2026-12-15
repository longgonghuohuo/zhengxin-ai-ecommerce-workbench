/**
 * 插件事件总线
 * 用于插件间通信和系统事件分发
 */

import type { PluginEvent } from './types'

export class EventBus {
  private listeners: Map<string, Set<Function>> = new Map()
  private onceListeners: Map<string, Set<Function>> = new Map()
  private eventHistory: PluginEvent[] = []
  private maxHistorySize = 1000

  /**
   * 监听事件
   */
  on(event: string, handler: Function): void {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, new Set())
    }
    this.listeners.get(event)!.add(handler)
  }

  /**
   * 一次性监听事件
   */
  once(event: string, handler: Function): void {
    if (!this.onceListeners.has(event)) {
      this.onceListeners.set(event, new Set())
    }
    this.onceListeners.get(event)!.add(handler)
  }

  /**
   * 取消监听事件
   */
  off(event: string, handler?: Function): void {
    if (handler) {
      // 移除特定处理器
      this.listeners.get(event)?.delete(handler)
      this.onceListeners.get(event)?.delete(handler)
    } else {
      // 移除所有处理器
      this.listeners.delete(event)
      this.onceListeners.delete(event)
    }
  }

  /**
   * 触发事件
   */
  emit(event: string, data?: any, source?: string): void {
    const eventObj: PluginEvent = {
      name: event,
      data,
      timestamp: Date.now(),
      source,
    }

    // 记录事件历史
    this.addToHistory(eventObj)

    // 触发普通监听器
    const listeners = this.listeners.get(event)
    if (listeners) {
      listeners.forEach((handler) => {
        try {
          handler(data, eventObj)
        } catch (error) {
          console.error(`Error in event handler for ${event}:`, error)
        }
      })
    }

    // 触发一次性监听器
    const onceListeners = this.onceListeners.get(event)
    if (onceListeners) {
      onceListeners.forEach((handler) => {
        try {
          handler(data, eventObj)
        } catch (error) {
          console.error(`Error in once event handler for ${event}:`, error)
        }
      })
      // 清除一次性监听器
      this.onceListeners.delete(event)
    }
  }

  /**
   * 获取事件监听器数量
   */
  listenerCount(event: string): number {
    const normalCount = this.listeners.get(event)?.size || 0
    const onceCount = this.onceListeners.get(event)?.size || 0
    return normalCount + onceCount
  }

  /**
   * 获取所有事件名称
   */
  eventNames(): string[] {
    const events = new Set<string>()
    this.listeners.forEach((_, event) => events.add(event))
    this.onceListeners.forEach((_, event) => events.add(event))
    return Array.from(events)
  }

  /**
   * 清除所有监听器
   */
  removeAllListeners(event?: string): void {
    if (event) {
      this.listeners.delete(event)
      this.onceListeners.delete(event)
    } else {
      this.listeners.clear()
      this.onceListeners.clear()
    }
  }

  /**
   * 获取事件历史
   */
  getEventHistory(event?: string, limit?: number): PluginEvent[] {
    let history = this.eventHistory

    if (event) {
      history = history.filter((e) => e.name === event)
    }

    if (limit) {
      history = history.slice(-limit)
    }

    return history
  }

  /**
   * 清除事件历史
   */
  clearHistory(): void {
    this.eventHistory = []
  }

  /**
   * 添加事件到历史记录
   */
  private addToHistory(event: PluginEvent): void {
    this.eventHistory.push(event)

    // 限制历史记录大小
    if (this.eventHistory.length > this.maxHistorySize) {
      this.eventHistory = this.eventHistory.slice(-this.maxHistorySize)
    }
  }

  /**
   * 设置最大历史记录大小
   */
  setMaxHistorySize(size: number): void {
    this.maxHistorySize = size
    if (this.eventHistory.length > size) {
      this.eventHistory = this.eventHistory.slice(-size)
    }
  }

  /**
   * 销毁事件总线
   */
  destroy(): void {
    this.removeAllListeners()
    this.clearHistory()
  }
}
