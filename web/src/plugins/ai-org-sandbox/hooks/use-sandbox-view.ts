import { useCallback, useEffect, useState } from 'react'
import type { SandboxView, Scene, SplitTier } from '../types'

/**
 * 沙盘的客户端 UI 状态。
 *
 * 全是纯客户端状态（当前视图、选中的那一棒、硅碳筛选），没有任何服务端数据，
 * 所以不引 TanStack Query 也不上 Zustand —— 状态不跨路由存活，useState 就够。
 */
export function useSandboxView() {
  const [view, setView] = useState<SandboxView>('galaxy')
  const [selected, setSelected] = useState<Scene | null>(null)
  const [isolatedTier, setIsolatedTier] = useState<SplitTier | null>(null)

  const goTo = useCallback((next: SandboxView) => {
    setView(next)
    // 切视图时收起抽屉：上一个视图里选中的那一棒在新视图里未必还在视野内，
    // 抽屉挂着不关会挡住新视图右侧的内容。
    setSelected(null)
  }, [])

  const closeDetail = useCallback(() => setSelected(null), [])

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      // 输入框里打字时不要抢键
      const target = event.target as HTMLElement | null
      if (
        target &&
        (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)
      ) {
        return
      }

      if (event.key === 'g' || event.key === 'G') {
        goTo('galaxy')
        return
      }
      if (event.key === 'Enter' && view === 'galaxy') {
        goTo('flow')
      }
    }

    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [goTo, view])

  return { view, goTo, selected, setSelected, closeDetail, isolatedTier, setIsolatedTier }
}
