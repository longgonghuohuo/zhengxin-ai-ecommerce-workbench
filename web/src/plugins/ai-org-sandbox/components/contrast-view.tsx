import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import { cn } from '@/lib/utils'
import {
  SCENES,
  SCENES_BY_LEGACY_DEPT,
  SCENES_BY_STAGE,
  STAGE_BY_KEY,
  STRUCTURAL_SHIFTS,
} from '../data'
import type { Scene } from '../types'
import { tierClass } from '../utils'

type GroupMode = 'legacy' | 'flow'

/** 画布逻辑尺寸。所有坐标按它算，再整体缩放去适配容器。 */
const CANVAS_W = 1120
const CANVAS_H = 560
const TILE = 26
const TILE_GAP = 5

const LAYOUT = {
  legacy: { cols: 3, colW: 340, rowH: 172, perRow: 9 },
  flow: { cols: 4, colW: 262, rowH: 172, perRow: 7 },
} as const

interface GroupLayout {
  id: string
  title: string
  subtitle: string
  x: number
  y: number
}

interface ContrastViewProps {
  selected: Scene | null
  onSelect: (scene: Scene) => void
}

/**
 * 前后对比 —— 「流程重构」这条核心理念的正面表达。
 *
 * 同一批 60 个业务动作，只换一种摆法：
 *   部门制：切成九个盒子，每个盒子之间要靠开会和群消息缝起来。老板那一格里的几件事
 *           来自四个互不相邻的业务段落 —— 部门制根本看不见一条流。
 *   业务流：排成一条线，上一段的产出就是下一段的输入，谁接谁一目了然。
 *
 * 方块用绝对定位 + transform 过渡，切换时是真的飞过去而不是重排 ——
 * 观众能盯住任意一块，看清它从哪个盒子飞到了哪一段。
 */
export function ContrastView({ selected, onSelect }: ContrastViewProps) {
  const [mode, setMode] = useState<GroupMode>('legacy')
  const containerRef = useRef<HTMLDivElement | null>(null)
  const [scale, setScale] = useState(1)

  // 挂载时同步量一次，再交给 ResizeObserver / window resize 跟进后续变化。
  // 不能只挂 ResizeObserver：它的首帧回调依赖 rAF，页面在后台标签页或被节流时不会触发，
  // 结果是 scale 一直停在初始值、画布按 1120px 铺出去被裁掉右边（踩过）。
  useLayoutEffect(() => {
    const el = containerRef.current
    if (!el) return

    const measure = () => {
      const { width, height } = el.getBoundingClientRect()
      if (width <= 0 || height <= 0) return
      // 上限放到 1.35：投屏常是 2K/4K，卡在 1 倍会让方块在大屏上显得又小又远
      setScale(Math.min(width / CANVAS_W, height / CANVAS_H, 1.35))
    }

    measure()

    const observer = new ResizeObserver(measure)
    observer.observe(el)
    window.addEventListener('resize', measure)
    return () => {
      observer.disconnect()
      window.removeEventListener('resize', measure)
    }
  }, [])

  const { groups, positions } = useMemo(() => buildLayout(mode), [mode])

  return (
    <div className="flex h-full flex-col px-5 py-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="max-w-3xl">
          <h2 className="text-lg font-semibold tracking-tight text-[var(--sbx-text)]">
            同样 60 件事，换一种摆法
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-[var(--sbx-text-dim)]">
            方块一个没变，变的只是「按谁管」还是「按流程走到哪一步」。
            按部门摆，一条业务流被切成九段，段与段之间要靠开会和群消息缝；
            按业务流摆，它就是一条线，每一棒自己知道上游给什么、下游要什么。
          </p>
        </div>

        <div className="flex shrink-0 rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] p-1">
          {[
            { key: 'legacy' as const, label: '部门制', hint: '过去的摆法' },
            { key: 'flow' as const, label: '业务流', hint: '未来的摆法' },
          ].map((item) => (
            <button
              key={item.key}
              type="button"
              onClick={() => setMode(item.key)}
              className={cn(
                'rounded-md px-4 py-2 text-left transition-colors duration-200',
                mode === item.key
                  ? 'bg-[color-mix(in_srgb,var(--sbx-accent)_16%,transparent)] text-[var(--sbx-accent)]'
                  : 'text-[var(--sbx-text-dim)] hover:text-[var(--sbx-text)]'
              )}
            >
              <span className="block text-xs font-medium">{item.label}</span>
              <span className="mt-0.5 block text-[10px] opacity-70">{item.hint}</span>
            </button>
          ))}
        </div>
      </div>

      <div ref={containerRef} className="relative mt-4 min-h-0 flex-1 overflow-hidden">
        {/*
          外层盒子的尺寸要等于缩放「之后」的视觉尺寸：transform 只改外观、不改布局盒，
          直接给内层 1120px 宽再 scale，布局上依然占 1120px，会把整页顶出横向溢出。
        */}
        <div
          className="relative mx-auto"
          style={{ width: CANVAS_W * scale, height: CANVAS_H * scale }}
        >
          <div
            className="absolute left-0 top-0 origin-top-left"
            style={{ width: CANVAS_W, height: CANVAS_H, transform: `scale(${scale})` }}
          >
            {groups.map((group) => (
              <div
                key={group.id}
                className="absolute transition-all duration-700 ease-[cubic-bezier(0.22,1,0.36,1)]"
                style={{ left: group.x, top: group.y - 34, width: LAYOUT[mode].colW }}
              >
                <p className="truncate text-xs font-medium text-[var(--sbx-text)]">{group.title}</p>
                <p className="truncate text-[10px] text-[var(--sbx-text-faint)]">
                  {group.subtitle}
                </p>
              </div>
            ))}

            {SCENES.map((scene) => {
              const pos = positions.get(scene.code)
              if (!pos) return null
              return (
                <button
                  key={scene.id}
                  type="button"
                  title={`${scene.code} · ${scene.name}`}
                  aria-label={`业务动作 ${scene.code}：${scene.name}`}
                  data-active={selected?.id === scene.id ? 'true' : 'false'}
                  onClick={() => onSelect(scene)}
                  className={cn(
                    'sbx-tile flex items-center justify-center rounded-[4px] text-[10px] font-medium tabular-nums',
                    tierClass(scene.split)
                  )}
                  style={{
                    // 必须用内联 position 压过 .sbx-tile 的 position:relative ——
                    // 两者同为单类选择器，靠 Tailwind 的 absolute 类会被样式表顺序决定输赢，
                    // 输了的表现是方块全部退回文档流、排成一条斜线（踩过）。
                    position: 'absolute',
                    left: 0,
                    top: 0,
                    width: TILE,
                    height: TILE,
                    transform: `translate3d(${pos.x}px, ${pos.y}px, 0)`,
                    transition:
                      'transform 700ms cubic-bezier(0.22,1,0.36,1), box-shadow 180ms ease, background 180ms ease',
                  }}
                >
                  {scene.code}
                </button>
              )
            })}
          </div>
        </div>
      </div>

      {/* 效率为什么会变：用结构性对照说，不用编造的数字说 */}
      <div className="mt-3 grid shrink-0 gap-2 sm:grid-cols-2 xl:grid-cols-4">
        {STRUCTURAL_SHIFTS.map((shift) => (
          <div
            key={shift.key}
            className="rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] px-3.5 py-2.5"
          >
            <p className="flex items-center gap-2 text-[11px]">
              <span className="text-[var(--sbx-text-faint)] line-through">{shift.before}</span>
              <span className="text-[var(--sbx-line)]">→</span>
              <span className="font-medium text-[var(--sbx-accent)]">{shift.after}</span>
            </p>
            <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-faint)]">
              {shift.body}
            </p>
          </div>
        ))}
      </div>
    </div>
  )
}

/** 按当前摆法算出每个分组的落位与每个场景的坐标。 */
function buildLayout(mode: GroupMode): {
  groups: GroupLayout[]
  positions: Map<number, { x: number; y: number }>
} {
  const cfg = LAYOUT[mode]

  const clusters =
    mode === 'legacy'
      ? SCENES_BY_LEGACY_DEPT.map((item) => ({
          id: item.id,
          title: item.name,
          subtitle: item.note,
          scenes: item.scenes,
        }))
      : SCENES_BY_STAGE.map((item, index) => {
          const meta = STAGE_BY_KEY.get(item.stage)
          return {
            id: item.stage,
            title: `0${index + 1} ${meta?.label ?? item.stage}`,
            subtitle: meta?.caption ?? '',
            scenes: item.scenes,
          }
        })

  const rows = Math.ceil(clusters.length / cfg.cols)
  const gridW = cfg.cols * cfg.colW
  const gridH = rows * cfg.rowH
  const offsetX = (CANVAS_W - gridW) / 2
  const offsetY = (CANVAS_H - gridH) / 2 + 20

  const groups: GroupLayout[] = []
  const positions = new Map<number, { x: number; y: number }>()

  clusters.forEach((cluster, index) => {
    const gx = offsetX + (index % cfg.cols) * cfg.colW
    const gy = offsetY + Math.floor(index / cfg.cols) * cfg.rowH
    groups.push({ id: cluster.id, title: cluster.title, subtitle: cluster.subtitle, x: gx, y: gy })

    cluster.scenes.forEach((scene, sceneIndex) => {
      positions.set(scene.code, {
        x: gx + (sceneIndex % cfg.perRow) * (TILE + TILE_GAP),
        y: gy + Math.floor(sceneIndex / cfg.perRow) * (TILE + TILE_GAP),
      })
    })
  })

  return { groups, positions }
}

export default ContrastView
