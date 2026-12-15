import { AlertTriangle } from 'lucide-react'
import {
  BOTTLENECK_WARNING,
  DELIVERY_STEPS,
  FIRST_BATTLE_MAP,
  HUMAN_ONLY_SCENES,
  LEVELS,
  LEVEL_COUNTS,
  LOOP_STEPS,
  SILICON_SCENE_COUNT,
  TENX_MULTIPLIERS,
  TOTAL_SCENE_COUNT,
} from '../data'
import { levelClass } from '../utils'

/**
 * 十倍从哪来 —— 这页的收口。
 *
 * 顺序是有意的：先说十倍不是一个营收数字而是四个乘数；
 * 再说每一棒内部靠「找拆改测留」持续变准；
 * 再给一条从 M0 到 M4 的路（说明未来态是走出来的，不是买来的）；
 * 最后落在一张能带走的首战图。中间夹一条必须说出口的提醒：上游变快，下游会堵。
 */
export function TenxView() {
  return (
    <div className="sbx-scroll h-full overflow-y-auto px-5 py-5">
      <div>
        <h2 className="text-lg font-semibold tracking-tight text-[var(--sbx-text)]">
          效率为什么会是十倍，而不是十个百分点
        </h2>
        <p className="mt-1 max-w-4xl text-xs leading-relaxed text-[var(--sbx-text-dim)]">
          十倍不是某一步变快了十倍，是下面四件事{' '}
          <strong className="font-medium text-[var(--sbx-text)]">同时</strong>变好，然后相乘。
          这也是这页从头到尾不写金额、人数和百分比的原因 ——
          没有被真实业务数据验证过的数字，不该出现在一张用来做决定的图上。
        </p>
      </div>

      <section className="mt-5 grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
        {TENX_MULTIPLIERS.map((item, index) => (
          <article
            key={item.label}
            className="sbx-rise rounded-lg border border-[color-mix(in_srgb,var(--sbx-accent)_30%,transparent)] bg-[color-mix(in_srgb,var(--sbx-accent)_6%,transparent)] p-4"
            style={{ animationDelay: `${index * 70}ms` }}
          >
            <p className="text-sm font-medium text-[var(--sbx-accent)]">{item.label}</p>
            <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
              {item.desc}
            </p>
          </article>
        ))}
      </section>

      <section className="mt-7">
        <h3 className="text-sm font-medium text-[var(--sbx-text)]">
          每一棒内部怎么越跑越准：找 · 拆 · 改 · 测 · 留
        </h3>
        <p className="mt-1 text-[11px] text-[var(--sbx-text-faint)]">
          没有「留」，前面四步就是一次性消耗 —— 这也是绝大多数公司用了 AI 却没变强的地方。
        </p>
        <div className="mt-3 flex flex-wrap items-stretch gap-2">
          {LOOP_STEPS.map((step, index) => (
            <div key={step.key} className="flex flex-1 items-stretch gap-2">
              {index > 0 && (
                <span className="self-center text-[var(--sbx-line)]" aria-hidden>
                  →
                </span>
              )}
              <article className="min-w-[150px] flex-1 rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] px-4 py-3">
                <span className="text-xl font-semibold text-[var(--sbx-accent)]">{step.label}</span>
                <p className="mt-1 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
                  {step.desc}
                </p>
              </article>
            </div>
          ))}
        </div>
      </section>

      <div className="mt-7 grid gap-4 xl:grid-cols-[1.3fr_1fr]">
        <section className="rounded-lg border border-[var(--sbx-line)] bg-[var(--sbx-panel)] p-5">
          <h3 className="text-sm font-medium text-[var(--sbx-text)]">
            这个状态是走出来的，不是买来的
          </h3>
          <p className="mt-1.5 text-[11px] leading-relaxed text-[var(--sbx-text-dim)]">
            没有哪家公司一次性跳到终点。一条业务流上的每一棒，各自处在不同的位置，
            往上走一级，靠的是把一个场景真正跑通并沉淀下来。
          </p>
          <div className="mt-4 flex flex-wrap gap-2">
            {LEVELS.map((level, index) => (
              <div
                key={level.key}
                className={`flex flex-1 items-stretch gap-2 ${levelClass(level.key)}`}
              >
                {index > 0 && (
                  <span className="self-center text-[var(--sbx-line)]" aria-hidden>
                    →
                  </span>
                )}
                <div className="min-w-[128px] flex-1 rounded-md border border-[color-mix(in_srgb,var(--sbx-c)_40%,transparent)] bg-[color-mix(in_srgb,var(--sbx-c)_8%,transparent)] px-3 py-2.5">
                  <div className="flex items-baseline justify-between gap-1">
                    <span className="text-xs font-semibold text-[var(--sbx-c)]">{level.key}</span>
                    <span className="text-[10px] tabular-nums text-[var(--sbx-text-faint)]">
                      {LEVEL_COUNTS[level.key]} 棒
                    </span>
                  </div>
                  <p className="mt-1 text-[10px] text-[var(--sbx-text-dim)]">{level.stage}</p>
                  <p className="mt-1 text-[10px] leading-relaxed text-[var(--sbx-text-faint)]">
                    {level.label}
                  </p>
                </div>
              </div>
            ))}
          </div>

          <div className="mt-4 flex flex-wrap items-center gap-x-3 gap-y-2 border-t border-[var(--sbx-line)] pt-3">
            <span className="text-[11px] text-[var(--sbx-text-faint)]">怎么推</span>
            {DELIVERY_STEPS.map((step, index) => (
              <span key={step.key} className="flex items-center gap-3">
                {index > 0 && <span className="text-[var(--sbx-line)]">→</span>}
                <span className="text-[11px]">
                  <span className="text-[var(--sbx-text)]">{step.title}</span>
                  <span className="ml-1.5 text-[var(--sbx-text-faint)]">{step.lever}</span>
                </span>
              </span>
            ))}
          </div>
        </section>

        <section className="rounded-lg border border-[color-mix(in_srgb,var(--sbx-tier-human)_35%,transparent)] bg-[color-mix(in_srgb,var(--sbx-tier-human)_7%,transparent)] p-5">
          <p className="flex items-center gap-2 text-sm font-medium text-[var(--sbx-tier-human)]">
            <AlertTriangle className="h-4 w-4" />
            {BOTTLENECK_WARNING.title}
          </p>
          <p className="mt-2 text-[12px] leading-relaxed text-[var(--sbx-text-dim)]">
            {BOTTLENECK_WARNING.body}
          </p>
          <p className="mt-4 border-t border-[color-mix(in_srgb,var(--sbx-tier-human)_25%,transparent)] pt-3 text-[12px] leading-relaxed text-[var(--sbx-text-dim)]">
            还有一件事这张图不会变：{TOTAL_SCENE_COUNT} 棒里有 {SILICON_SCENE_COUNT} 棒交给了硅基，
            但 {HUMAN_ONLY_SCENES.length} 棒永远不会 ——
            <span className="text-[var(--sbx-tier-human)]">
              {HUMAN_ONLY_SCENES.map((s) => s.name).join('、')}
            </span>
            。公司越自动化，这几棒的分量越重。
          </p>
        </section>
      </div>

      <section className="mt-7 rounded-lg border border-[color-mix(in_srgb,var(--sbx-accent)_35%,transparent)] bg-[color-mix(in_srgb,var(--sbx-accent)_7%,transparent)] p-5">
        <h3 className="text-sm font-medium text-[var(--sbx-accent)]">{FIRST_BATTLE_MAP.title}</h3>
        <p className="mt-1.5 text-[11px] text-[var(--sbx-text-dim)]">
          看完这张沙盘，该带走的不是「AI 很厉害」，而是下面这四样能立刻动手的东西。
        </p>
        <div className="mt-3 grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
          {FIRST_BATTLE_MAP.items.map((item, index) => (
            <div
              key={item}
              className="rounded-md border border-[var(--sbx-line)] bg-[var(--sbx-panel)] px-3.5 py-3"
            >
              <span className="text-[10px] tabular-nums text-[var(--sbx-text-faint)]">
                0{index + 1}
              </span>
              <p className="mt-1 text-[12px] leading-relaxed text-[var(--sbx-text)]">{item}</p>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}

export default TenxView
