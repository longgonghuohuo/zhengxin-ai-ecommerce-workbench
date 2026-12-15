import { useEffect } from 'react'
import { X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { AGENT_BY_ID, STAGE_BY_KEY, LEVEL_BY_KEY, TIER_BY_KEY } from '../data'
import type { Scene } from '../types'
import { levelClass, tierClass } from '../utils'

interface SceneDetailDrawerProps {
  scene: Scene | null
  onClose: () => void
}

/**
 * 场景详情抽屉。
 *
 * 字段顺序是有意的，而且和课件严格对齐：
 *   上半部是课件对「场景」的定义 —— 岗位 × 业务情境 × 真实输入 × 明确输出 × 业务指标，五个缺一不可；
 *   下半部是课件贯穿所有案例的五列表 —— 关键指标 / 当前卡点 / 核心能力 / AI提效 / 验证结果。
 * 最后落在「怎么验证」，因为整套课的判据就是「指标有没有发生可证明的变化」。
 */
export function SceneDetailDrawer({ scene, onClose }: SceneDetailDrawerProps) {
  useEffect(() => {
    if (!scene) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [scene, onClose])

  const level = scene ? LEVEL_BY_KEY.get(scene.level) : undefined
  const stage = scene ? STAGE_BY_KEY.get(scene.stage) : undefined
  const tier = scene ? TIER_BY_KEY.get(scene.split) : undefined
  const agent = scene?.agentId ? AGENT_BY_ID.get(scene.agentId) : undefined

  return (
    // 外面这层 overflow-hidden 不是装饰：抽屉关闭时靠 translate-x-full 移出画面，
    // 而 transform 依然计入祖先的可滚动区域，页面会凭空多出一截横向溢出，
    // 之后随便点一个按钮触发 scrollIntoView 就会把整屏推偏（踩过，五个视图全中）。
    <div className="pointer-events-none absolute inset-0 z-30 overflow-hidden">
      <aside
        aria-hidden={!scene}
        className={cn(
          'absolute inset-y-0 right-0 w-full max-w-[460px] border-l border-[var(--sbx-line)] bg-[color-mix(in_srgb,var(--sbx-panel)_92%,transparent)] backdrop-blur-xl transition-transform duration-300 ease-out',
          scene ? 'pointer-events-auto translate-x-0' : 'translate-x-full'
        )}
      >
        {scene && (
          <div
            className={cn(
              'sbx-scroll flex h-full flex-col overflow-y-auto',
              levelClass(scene.level)
            )}
          >
            <div className="flex items-start justify-between gap-3 border-b border-[var(--sbx-line)] px-5 py-4">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="rounded bg-[color-mix(in_srgb,var(--sbx-c)_18%,transparent)] px-1.5 py-0.5 text-[11px] font-semibold tabular-nums text-[var(--sbx-c)]">
                    {String(scene.code).padStart(2, '0')}
                  </span>
                  <span className="text-[11px] text-[var(--sbx-text-faint)]">{stage?.label}</span>
                </div>
                <h3 className="mt-2 text-lg font-semibold tracking-tight text-[var(--sbx-text)]">
                  {scene.name}
                </h3>
                <div className="mt-2 flex flex-wrap items-center gap-2 text-[11px]">
                  <span className="rounded bg-[color-mix(in_srgb,var(--sbx-c)_16%,transparent)] px-2 py-0.5 font-medium text-[var(--sbx-c)]">
                    {tier?.label}
                  </span>
                  <span className={cn('text-[var(--sbx-text-faint)]', levelClass(scene.level))}>
                    成熟度 <span className="text-[var(--sbx-c)]">{scene.level}</span> ·{' '}
                    {level?.stage}
                  </span>
                </div>
              </div>
              <button
                type="button"
                onClick={onClose}
                aria-label="关闭详情"
                className="shrink-0 rounded-md p-1.5 text-[var(--sbx-text-faint)] transition-colors hover:bg-[var(--sbx-panel-hi)] hover:text-[var(--sbx-text)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="space-y-5 px-5 py-5">
              <section>
                <p className="text-[11px] font-medium tracking-wide text-[var(--sbx-text-faint)]">
                  场景五要素
                </p>
                <p className="mt-1 text-[10px] leading-relaxed text-[var(--sbx-text-faint)]">
                  岗位 × 业务情境 × 真实输入 × 明确输出 × 业务指标。五个都填得出来，才叫一个场景。
                </p>
                <dl className="mt-3 space-y-2.5">
                  <Row label="岗位">{scene.role}</Row>
                  <Row label="业务情境">{scene.context}</Row>
                  <Row label="真实输入">{scene.input}</Row>
                  <Row label="明确输出">{scene.output}</Row>
                  <Row label="业务指标" highlight>
                    {scene.metric}
                  </Row>
                </dl>
              </section>

              <section className="border-t border-[var(--sbx-line)] pt-4">
                <p className="text-[11px] font-medium tracking-wide text-[var(--sbx-text-faint)]">
                  改造五列
                </p>
                <dl className="mt-3 space-y-2.5">
                  <Row label="当前卡点">{scene.blocker}</Row>
                  <Row label="核心能力">{scene.capability}</Row>
                  <Row label="AI 提效">{scene.aiLift}</Row>
                </dl>
              </section>

              <section className={cn('rounded-lg border p-4', tierClass(scene.split))}>
                <p className="text-[11px] font-medium tracking-wide text-[var(--sbx-c)]">
                  人机责任
                </p>
                <p className="mt-1.5 text-[13px] font-medium text-[var(--sbx-text)]">
                  {tier?.label}
                </p>
                <p className="mt-1 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
                  {tier?.desc}
                </p>
                {agent && (
                  <div className="mt-3 border-t border-[color-mix(in_srgb,var(--sbx-c)_25%,transparent)] pt-3">
                    <p className="text-[11px] text-[var(--sbx-text-faint)]">
                      承接：
                      <span className="text-[var(--sbx-text)]">
                        {agent.name} · {agent.codename}
                      </span>
                    </p>
                    <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
                      固化的是：{agent.extracts}
                    </p>
                    <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-faint)]">
                      边界：{agent.boundary}
                    </p>
                  </div>
                )}
              </section>

              <section className="rounded-lg border border-[color-mix(in_srgb,var(--sbx-c)_35%,transparent)] bg-[color-mix(in_srgb,var(--sbx-c)_8%,transparent)] p-4">
                <p className="text-[11px] font-medium tracking-wide text-[var(--sbx-c)]">
                  怎么验证它真的变了
                </p>
                <p className="mt-2 text-[13px] leading-relaxed text-[var(--sbx-text)]">
                  {scene.verify}
                </p>
                <p className="mt-2.5 text-[10px] leading-relaxed text-[var(--sbx-text-faint)]">
                  判断标准不是「用了没有」，而是这条指标有没有发生可证明的变化。
                </p>
              </section>
            </div>
          </div>
        )}
      </aside>
    </div>
  )
}

function Row({
  label,
  children,
  highlight,
}: {
  label: string
  children: React.ReactNode
  highlight?: boolean
}) {
  return (
    <div className="flex gap-3">
      <dt className="w-16 shrink-0 text-[11px] text-[var(--sbx-text-faint)]">{label}</dt>
      <dd
        className={cn(
          'flex-1 text-[12px] leading-relaxed',
          highlight ? 'font-medium text-[var(--sbx-c)]' : 'text-[var(--sbx-text-dim)]'
        )}
      >
        {children}
      </dd>
    </div>
  )
}

export default SceneDetailDrawer
