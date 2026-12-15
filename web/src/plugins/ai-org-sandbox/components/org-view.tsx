import { useState } from 'react'
import { Cpu, User } from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  AGENT_SCENES,
  CARRIER_LADDER,
  HUMAN_ONLY_SCENES,
  HUMAN_SCENES,
  SCENES,
  STAGE_BY_KEY,
} from '../data'
import type { Scene } from '../types'
import { tierClass } from '../utils'

interface OrgViewProps {
  selected: Scene | null
  onSelect: (scene: Scene) => void
}

/**
 * 组织 —— 「智能体与硅基/碳基员工的逻辑对比」这条核心理念的主场。
 *
 * 左边是硅基同事。每一张卡强制回答三件事：**它固化的是谁的判断 / 装在什么载体里 / 边界在哪**。
 * 第一条答不上来的，就不是把高手的判断复制出去，只是有人在用 AI。
 * 右边是碳基同事，只写「过去每天在做什么 → 现在该做什么」，一个人数都不写 ——
 * 未来公司的变化不是人少了，是人被从重复动作里拔出来了。
 */
export function OrgView({ selected, onSelect }: OrgViewProps) {
  const [highlight, setHighlight] = useState<number[] | null>(null)

  return (
    <div className="sbx-scroll h-full overflow-y-auto px-5 py-5">
      <div>
        <h2 className="text-lg font-semibold tracking-tight text-[var(--sbx-text)]">
          这家公司的同事，一半不是人
        </h2>
        <p className="mt-1 max-w-4xl text-xs leading-relaxed text-[var(--sbx-text-dim)]">
          硅基同事不下班、不请假、出错会重试，但每一个都有明确的边界；
          碳基同事人数没怎么变，变的是他们每天在做什么。
          悬停任一张卡，看它在这条业务流上覆盖了哪几棒。
        </p>
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-2 text-[11px] text-[var(--sbx-text-faint)]">
        <span>能力装在哪</span>
        {CARRIER_LADDER.map((item, index) => (
          <span key={item} className="flex items-center gap-2">
            {index > 0 && <span className="text-[var(--sbx-line)]">→</span>}
            <span className="rounded border border-[var(--sbx-line)] px-2 py-0.5 text-[var(--sbx-text-dim)]">
              {item}
            </span>
          </span>
        ))}
        <span className="ml-2">智能体解决单点，Skill 固化方法，工作流负责把结果交付出来。</span>
      </div>

      <div className="mt-6 grid gap-6 xl:grid-cols-[1.25fr_1fr]">
        <section>
          <div className="mb-3 flex items-center gap-2">
            <Cpu className="h-3.5 w-3.5 text-[var(--sbx-tier-solo)]" />
            <h3 className="text-sm font-medium text-[var(--sbx-text)]">硅基同事</h3>
            <span className="text-[11px] text-[var(--sbx-text-faint)]">
              7×24 在岗，每一个都有交代得出的边界
            </span>
          </div>

          <div className="grid gap-2 sm:grid-cols-2">
            {AGENT_SCENES.map((agent, index) => (
              <article
                key={agent.id}
                onMouseEnter={() => setHighlight(agent.sceneCodes)}
                onMouseLeave={() => setHighlight(null)}
                // 错峰起拍：卡片同步呼吸会变成整片闪烁，错开之后才像各自在跑各自的活
                style={{ animationDelay: `${index * 330}ms` }}
                className="sbx-tier-solo sbx-sweep sbx-breathe relative overflow-hidden rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] p-3.5 transition-colors duration-200 hover:border-[color-mix(in_srgb,var(--sbx-c)_55%,transparent)]"
              >
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-sm font-medium text-[var(--sbx-text)]">{agent.name}</span>
                  <span className="text-[10px] font-medium uppercase tracking-wider text-[var(--sbx-c)]">
                    {agent.codename}
                  </span>
                </div>
                <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
                  <span className="text-[var(--sbx-text-faint)]">固化的是：</span>
                  {agent.extracts}
                </p>
                <p className="mt-2 text-[10px] leading-relaxed text-[var(--sbx-text-faint)]">
                  <span className="text-[var(--sbx-c)]">载体</span> {agent.carrier}
                </p>
                <p className="mt-1 text-[10px] leading-relaxed text-[var(--sbx-text-faint)]">
                  <span className="text-[var(--sbx-tier-human)]">边界</span> {agent.boundary}
                </p>
                <p className="mt-2 text-[10px] tabular-nums text-[var(--sbx-c)]">
                  接手 {agent.sceneCodes.length} 棒 · {agent.sceneCodes.join(' / ')}
                </p>
              </article>
            ))}
          </div>
        </section>

        <section>
          <div className="mb-3 flex items-center gap-2">
            <User className="h-3.5 w-3.5 text-[var(--sbx-tier-human)]" />
            <h3 className="text-sm font-medium text-[var(--sbx-text)]">碳基同事</h3>
            <span className="text-[11px] text-[var(--sbx-text-faint)]">职责变了，不是人数变了</span>
          </div>

          <div className="space-y-2">
            {HUMAN_SCENES.map((role) => (
              <article
                key={role.id}
                onMouseEnter={() => setHighlight(role.sceneCodes)}
                onMouseLeave={() => setHighlight(null)}
                className="sbx-tier-human rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] p-3.5 transition-colors duration-200 hover:border-[color-mix(in_srgb,var(--sbx-c)_55%,transparent)]"
              >
                <div className="flex items-baseline justify-between gap-3">
                  <span className="text-sm font-medium text-[var(--sbx-text)]">{role.title}</span>
                  <span className="shrink-0 text-[10px] text-[var(--sbx-text-faint)]">
                    {STAGE_BY_KEY.get(role.stage)?.label}
                  </span>
                </div>
                <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-faint)] line-through decoration-[var(--sbx-line)]">
                  {role.before}
                </p>
                <p className="mt-1 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
                  {role.after}
                </p>
              </article>
            ))}
          </div>
        </section>
      </div>

      <section className="mt-7">
        <h3 className="text-xs font-medium text-[var(--sbx-text-dim)]">
          整条业务流
          <span className="ml-2 text-[11px] text-[var(--sbx-text-faint)]">
            {highlight ? `已点亮 ${highlight.length} 棒` : '悬停上方任一张卡查看覆盖范围'}
          </span>
        </h3>
        <div className="mt-2.5 flex flex-wrap gap-1">
          {SCENES.map((scene) => (
            <button
              key={scene.id}
              type="button"
              title={`${scene.code} · ${scene.name}`}
              aria-label={`业务动作 ${scene.code}：${scene.name}`}
              onClick={() => onSelect(scene)}
              data-active={selected?.id === scene.id ? 'true' : 'false'}
              data-dimmed={highlight && !highlight.includes(scene.code) ? 'true' : 'false'}
              className={cn(
                'sbx-tile flex h-6 w-6 items-center justify-center rounded-[4px] text-[9px] font-medium tabular-nums',
                tierClass(scene.split)
              )}
            >
              {scene.code}
            </button>
          ))}
        </div>
        <p className="mt-3 max-w-4xl text-[11px] leading-relaxed text-[var(--sbx-text-faint)]">
          暖色那几棒是这张图上最该被讲的部分：
          {HUMAN_ONLY_SCENES.map((s) => s.name).join('、')}。 它们要担责、要面谈、要到现场、要下注
          —— 未来公司里人的价值，全部集中在这里。
        </p>
      </section>
    </div>
  )
}

export default OrgView
