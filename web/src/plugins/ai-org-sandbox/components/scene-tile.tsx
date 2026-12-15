import { cn } from '@/lib/utils'
import type { Scene } from '../types'
import { tierClass } from '../utils'

interface SceneTileProps {
  scene: Scene
  active?: boolean
  dimmed?: boolean
  /** 接力播放时的当前棒，会亮成高光 */
  running?: boolean
  size?: 'sm' | 'md'
  onSelect?: (scene: Scene) => void
}

/**
 * 一个业务动作的方块。业务流 / 前后对比 / 组织 三个视图共用。
 *
 * 颜色是硅碳分工 —— 这页的主坐标。冷色归机器，暖色归人，不看文字也能分出来。
 *
 * 用 <button> 而不是 <div>：投屏时讲师常用键盘走位，Tab + Enter 必须能点开。
 */
export function SceneTile({
  scene,
  active,
  dimmed,
  running,
  size = 'md',
  onSelect,
}: SceneTileProps) {
  return (
    <button
      type="button"
      title={`${scene.code} · ${scene.name}`}
      aria-label={`业务动作 ${scene.code}：${scene.name}`}
      data-active={active || running ? 'true' : 'false'}
      data-dimmed={dimmed ? 'true' : 'false'}
      onClick={() => onSelect?.(scene)}
      className={cn(
        'sbx-tile relative flex shrink-0 items-center justify-center rounded-[5px] font-medium tabular-nums',
        size === 'md' ? 'h-11 w-11 text-xs' : 'h-6 w-6 text-[9px]',
        running && 'sbx-running',
        tierClass(scene.split)
      )}
    >
      {scene.code}
    </button>
  )
}

export default SceneTile
