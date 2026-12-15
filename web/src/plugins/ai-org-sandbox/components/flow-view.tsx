import { useEffect, useRef, useState } from 'react'
import { Pause, Play, RotateCcw } from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  AGENT_BY_ID,
  FLOW_ORDER,
  HANDOFF_COUNT,
  SCENES_BY_STAGE,
  STAGE_BY_KEY,
  TOTAL_SCENE_COUNT,
} from '../data'
import type { Scene, SplitTier } from '../types'
import { isSilicon, tierClass } from '../utils'
import { SceneTile } from './scene-tile'
import { SplitLegend } from './split-legend'

/** 接力播放每一棒停留的毫秒数。太快看不清交接，太慢讲师会等得尴尬。 */
const STEP_MS = 420

interface FlowViewProps {
  selected: Scene | null
  isolatedTier: SplitTier | null
  onSelect: (scene: Scene) => void
  onIsolateTier: (tier: SplitTier | null) => void
}

/**
 * 业务流全景 —— 这页的主屏。
 *
 * 60 个业务动作按业务流的八段铺开，**不是按部门**：
 * 上一段的产出就是下一段的输入，所以它是一条线，不是九个盒子。
 *
 * 核心交互是「接力播放」：一件新品从选品走到组织复盘，逐棒点亮，
 * 底部实时显示这一棒在谁手里、以及硅碳之间什么时候发生了交接。
 * 这是整页最该被看见的动作 —— 未来的公司不是「人少了」，是**接力棒换手的方式变了**。
 */
export function FlowView({ selected, isolatedTier, onSelect, onIsolateTier }: FlowViewProps) {
  const [cursor, setCursor] = useState<number | null>(null)
  const [playing, setPlaying] = useState(false)
  const timerRef = useRef<number | null>(null)

  useEffect(() => {
    if (!playing) return

    const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
    if (reduced) {
      // 关掉动效时直接跳到终点，信息不丢，只是不再逐棒走
      setCursor(FLOW_ORDER.length - 1)
      setPlaying(false)
      return
    }

    timerRef.current = window.setInterval(() => {
      setCursor((prev) => {
        const next = prev === null ? 0 : prev + 1
        if (next >= FLOW_ORDER.length) {
          setPlaying(false)
          return FLOW_ORDER.length - 1
        }
        return next
      })
    }, STEP_MS)

    return () => {
      if (timerRef.current !== null) window.clearInterval(timerRef.current)
    }
  }, [playing])

  const current = cursor === null ? null : FLOW_ORDER[cursor]
  const previous = cursor !== null && cursor > 0 ? FLOW_ORDER[cursor - 1] : null
  // 交接时刻：上一棒和这一棒，一个在硅基手里一个在碳基手里
  const handoff =
    current && previous && isSilicon(previous.split) !== isSilicon(current.split)
      ? isSilicon(current.split)
        ? '碳基 → 硅基'
        : '硅基 → 碳基'
      : null

  const reset = () => {
    setPlaying(false)
    setCursor(null)
  }

  return (
    <div className="sbx-scroll flex h-full flex-col overflow-y-auto px-5 py-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="max-w-3xl">
          <h2 className="text-lg font-semibold tracking-tight text-[var(--sbx-text)]">
            一件新品，在这家公司里怎么走完全程
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-[var(--sbx-text-dim)]">
            这里没有部门，也没有岗位表。只有 {TOTAL_SCENE_COUNT} 棒会被交接的业务动作，排成一条从
            「该不该做」到「谁来接着做」的线。颜色是这一棒在谁手里 —— 冷色归硅基，暖色归碳基。
            走完全程，接力棒在硅碳之间换手 {HANDOFF_COUNT} 次 —— 未来公司真正变了的，是这个。
          </p>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <button
            type="button"
            onClick={() => setPlaying((p) => !p)}
            className="flex items-center gap-2 rounded-md border border-[color-mix(in_srgb,var(--sbx-accent)_45%,transparent)] bg-[color-mix(in_srgb,var(--sbx-accent)_12%,transparent)] px-4 py-2 text-xs font-medium text-[var(--sbx-accent)] transition-colors hover:bg-[color-mix(in_srgb,var(--sbx-accent)_22%,transparent)]"
          >
            {playing ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            {playing ? '暂停' : cursor === null ? '接力播放' : '继续'}
          </button>
          <button
            type="button"
            onClick={reset}
            disabled={cursor === null}
            className="flex items-center gap-2 rounded-md border border-[var(--sbx-line)] px-3 py-2 text-xs text-[var(--sbx-text-dim)] transition-colors hover:text-[var(--sbx-text)] disabled:opacity-40"
          >
            <RotateCcw className="h-3.5 w-3.5" />
            重来
          </button>
        </div>
      </div>

      <SplitLegend className="mt-5" isolated={isolatedTier} onIsolate={onIsolateTier} />

      <div className="mt-7 grid gap-x-8 gap-y-8 md:grid-cols-2 xl:grid-cols-4">
        {SCENES_BY_STAGE.map(({ stage, scenes }, index) => {
          const meta = STAGE_BY_KEY.get(stage)
          return (
            <section key={stage}>
              <div className="mb-2.5 flex items-baseline gap-2">
                <span className="text-[10px] tabular-nums text-[var(--sbx-text-faint)]">
                  0{index + 1}
                </span>
                <span className="text-sm font-medium text-[var(--sbx-text)]">{meta?.label}</span>
                <span className="text-[11px] tabular-nums text-[var(--sbx-text-faint)]">
                  {scenes.length}
                </span>
              </div>
              <p className="mb-2.5 text-[11px] text-[var(--sbx-text-faint)]">{meta?.caption}</p>

              <div className="flex flex-wrap gap-2">
                {scenes.map((scene) => (
                  <SceneTile
                    key={scene.id}
                    scene={scene}
                    active={selected?.id === scene.id}
                    running={current?.id === scene.id}
                    dimmed={
                      (isolatedTier !== null && scene.split !== isolatedTier) ||
                      (current !== null && scene.code > current.code)
                    }
                    onSelect={onSelect}
                  />
                ))}
              </div>
            </section>
          )
        })}
      </div>

      {/* 接力状态条：钉在底部，播放时讲师不用来回看 */}
      <div className="sticky bottom-0 mt-7 rounded-lg border border-[var(--sbx-line)] bg-[color-mix(in_srgb,var(--sbx-panel)_92%,transparent)] px-4 py-3 backdrop-blur-xl">
        {current ? (
          <div
            className={cn('flex flex-wrap items-center gap-x-5 gap-y-2', tierClass(current.split))}
          >
            <span className="text-[11px] tabular-nums text-[var(--sbx-text-faint)]">
              第 {current.code} / {TOTAL_SCENE_COUNT} 棒
            </span>
            <span className="text-sm font-medium text-[var(--sbx-text)]">{current.name}</span>
            <span className="rounded border border-[color-mix(in_srgb,var(--sbx-c)_45%,transparent)] bg-[color-mix(in_srgb,var(--sbx-c)_12%,transparent)] px-2 py-0.5 text-[11px] text-[var(--sbx-c)]">
              {describeHolder(current)}
            </span>
            {handoff && (
              <span className="sbx-rise rounded bg-[var(--sbx-accent)] px-2 py-0.5 text-[11px] font-medium text-[#05070f]">
                交接 {handoff}
              </span>
            )}
            <span className="min-w-0 flex-1 truncate text-[11px] text-[var(--sbx-text-faint)]">
              {current.metric}
            </span>
            <button
              type="button"
              onClick={() => onSelect(current)}
              className="shrink-0 text-[11px] text-[var(--sbx-accent)] underline-offset-4 hover:underline"
            >
              看这一棒的细节
            </button>
          </div>
        ) : (
          <p className="text-[11px] text-[var(--sbx-text-faint)]">
            点右上角「接力播放」，看这件新品从选品一路走到组织复盘，中间硅基和碳基换了多少次手。
          </p>
        )}

        <div className="mt-2.5 h-0.5 w-full overflow-hidden rounded-full bg-[var(--sbx-line-soft)]">
          <div
            className="h-full rounded-full bg-[var(--sbx-accent)] transition-[width] duration-300 ease-linear"
            style={{ width: `${cursor === null ? 0 : ((cursor + 1) / FLOW_ORDER.length) * 100}%` }}
          />
        </div>
      </div>
    </div>
  )
}

/**
 * 这一棒到底在谁手里。
 *
 * 不能只看有没有 agentId：人主导的场景同样挂着智能体（它只是外脑），
 * 直接写「某某智能体在跑」会把责任说反 —— 而这页讲的就是责任归属。
 */
function describeHolder(scene: Scene): string {
  const agentName = scene.agentId ? (AGENT_BY_ID.get(scene.agentId)?.name ?? '') : ''
  switch (scene.split) {
    case 'agent-solo':
      return `${agentName} 独立跑完`
    case 'agent-human':
      return `${agentName} 出活 · ${scene.role} 过一眼`
    case 'human-agent':
      return agentName ? `${scene.role} 拿主意 · ${agentName} 当外脑` : `${scene.role} 拿主意`
    case 'human-only':
    default:
      return `${scene.role} 亲自做`
  }
}

export default FlowView
