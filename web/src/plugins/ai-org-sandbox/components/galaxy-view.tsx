import { useEffect, useRef } from 'react'
import { ArrowRight } from 'lucide-react'
import { COMPANY, HUMAN_ONLY_SCENES, SCENES, SILICON_SCENE_COUNT, TOTAL_SCENE_COUNT } from '../data'
import type { SplitTier } from '../types'

/** 硅碳四档 → styles/sandbox.css 里的变量名。canvas 只能吃数字，所以要先把变量读出来解析掉。 */
const TIER_VAR: Record<SplitTier, string> = {
  'agent-solo': '--sbx-tier-solo',
  'agent-human': '--sbx-tier-lead',
  'human-agent': '--sbx-tier-assist',
  'human-only': '--sbx-tier-human',
}

/** 读不到变量时的兜底（例如样式还没加载完）。只是防白屏，正常路径不会走到。 */
const FALLBACK_RGB: [number, number, number] = [120, 170, 230]

/** 把 #rgb / #rrggbb 解析成 [r,g,b]。canvas 画笔只认数字，CSS 那套 color-mix 在这里用不了。 */
function parseHex(value: string): [number, number, number] | null {
  const hex = value.trim().replace('#', '')
  if (hex.length === 3) {
    const [r, g, b] = hex.split('')
    return [parseInt(r + r, 16), parseInt(g + g, 16), parseInt(b + b, 16)]
  }
  if (hex.length === 6) {
    return [
      parseInt(hex.slice(0, 2), 16),
      parseInt(hex.slice(2, 4), 16),
      parseInt(hex.slice(4, 6), 16),
    ]
  }
  return null
}

/**
 * 从页面根上真实生效的 CSS 变量取四档颜色。
 * 不在这里硬写一份数值：颜色的唯一来源是 styles/sandbox.css，
 * 抄一份到 TS 里，下次改配色时必然漏掉其中一处，而且漏了不会报错。
 */
function readTierColors(el: Element): Record<SplitTier, [number, number, number]> {
  const styles = getComputedStyle(el)
  const entries = Object.entries(TIER_VAR) as [SplitTier, string][]
  return entries.reduce(
    (acc, [tier, varName]) => {
      const parsed = parseHex(styles.getPropertyValue(varName))
      if (!parsed) {
        console.warn(`[ai-org-sandbox] 读不到 CSS 变量 ${varName}，星系该档位用兜底色`)
      }
      acc[tier] = parsed ?? FALLBACK_RGB
      return acc
    },
    {} as Record<SplitTier, [number, number, number]>
  )
}

/** 背景尘埃粒子数上限。低端机 / 投影仪盒子上再多就开始掉帧。 */
const DUST_COUNT = 420

interface GalaxyViewProps {
  onEnter: () => void
}

/**
 * 开场 / 待机屏：60 个节点粒子聚成一个缓慢旋转的漩涡。
 *
 * 它同时承担两个作用：进场的仪式感，以及讲解间歇按 G 回来的氛围屏。
 * 粒子颜色沿用四档分工，所以哪怕还没进沙盘，观众已经看到了「冷色偏多」这个结论。
 */
export function GalaxyView({ onEnter }: GalaxyViewProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null)

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) {
      console.warn('[ai-org-sandbox] 取不到 2d context，星系降级为纯背景')
      return
    }

    const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
    const tierColors = readTierColors(canvas.closest('.sbx-root') ?? document.documentElement)

    // 双臂螺旋：60 个节点按 code 顺序铺在两条臂上，越靠后的节点越外圈
    const nodes = SCENES.map((scene, index) => {
      const arm = index % 2
      const t = index / SCENES.length
      return {
        radius: 96 + t * 330,
        angle: t * Math.PI * 2.6 + arm * Math.PI,
        speed: 0.12 / (0.5 + t),
        size: 2.4 + (1 - t) * 2.2,
        rgb: tierColors[scene.split],
      }
    })

    const dust = Array.from({ length: DUST_COUNT }, () => {
      const t = Math.random()
      return {
        radius: 60 + t * 420 + (Math.random() - 0.5) * 60,
        angle: Math.random() * Math.PI * 2,
        speed: 0.1 / (0.5 + t),
        size: Math.random() * 1.3 + 0.3,
        alpha: Math.random() * 0.4 + 0.08,
      }
    })

    let width = 0
    let height = 0
    let raf: number | null = null

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2)
      const rect = canvas.getBoundingClientRect()
      width = rect.width
      height = rect.height
      canvas.width = Math.round(width * dpr)
      canvas.height = Math.round(height * dpr)
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    }

    resize()
    const observer = new ResizeObserver(resize)
    observer.observe(canvas)

    const draw = (elapsed: number) => {
      ctx.clearRect(0, 0, width, height)
      const cx = width / 2
      const cy = height / 2
      // 以宽高分别约束：投屏多是宽屏，只按较短边算会让整个星系缩成中间一小团
      const scale = Math.min(width / 1000, height / 640)

      ctx.globalCompositeOperation = 'lighter'

      for (const d of dust) {
        const angle = d.angle + elapsed * d.speed
        const x = cx + Math.cos(angle) * d.radius * scale
        const y = cy + Math.sin(angle) * d.radius * scale * 0.45
        ctx.beginPath()
        ctx.arc(x, y, d.size, 0, Math.PI * 2)
        ctx.fillStyle = `rgba(120, 170, 230, ${d.alpha})`
        ctx.fill()
      }

      for (const n of nodes) {
        const angle = n.angle + elapsed * n.speed
        const x = cx + Math.cos(angle) * n.radius * scale
        const y = cy + Math.sin(angle) * n.radius * scale * 0.45
        const [r, g, b] = n.rgb

        const glow = ctx.createRadialGradient(x, y, 0, x, y, n.size * 6)
        glow.addColorStop(0, `rgba(${r}, ${g}, ${b}, 0.55)`)
        glow.addColorStop(1, `rgba(${r}, ${g}, ${b}, 0)`)
        ctx.beginPath()
        ctx.arc(x, y, n.size * 6, 0, Math.PI * 2)
        ctx.fillStyle = glow
        ctx.fill()

        ctx.beginPath()
        ctx.arc(x, y, n.size, 0, Math.PI * 2)
        ctx.fillStyle = `rgba(${r}, ${g}, ${b}, 0.95)`
        ctx.fill()
      }

      // 核心：整张图的「公司本体」
      const core = ctx.createRadialGradient(cx, cy, 0, cx, cy, 90 * scale)
      core.addColorStop(0, 'rgba(210, 240, 255, 0.55)')
      core.addColorStop(0.35, 'rgba(90, 180, 230, 0.18)')
      core.addColorStop(1, 'rgba(90, 180, 230, 0)')
      ctx.beginPath()
      ctx.arc(cx, cy, 90 * scale, 0, Math.PI * 2)
      ctx.fillStyle = core
      ctx.fill()

      ctx.globalCompositeOperation = 'source-over'
    }

    if (reduced) {
      // 关掉动效时画一帧静态图，信息完全不丢
      draw(0)
    } else {
      const start = performance.now()
      const loop = (now: number) => {
        draw((now - start) / 1000)
        raf = requestAnimationFrame(loop)
      }
      raf = requestAnimationFrame(loop)
    }

    return () => {
      observer.disconnect()
      if (raf !== null) cancelAnimationFrame(raf)
    }
  }, [])

  return (
    <div className="relative flex h-full w-full items-center justify-center overflow-hidden">
      <canvas ref={canvasRef} className="absolute inset-0 h-full w-full" aria-hidden />

      {/* 文字底下的暗罩：粒子从标题后面穿过时会把字啃得毛毛躁躁，压一层径向渐变就干净了 */}
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0"
        style={{
          background:
            'radial-gradient(46% 38% at 50% 50%, color-mix(in srgb, var(--sbx-bg-deep) 88%, transparent) 0%, transparent 72%)',
        }}
      />

      <div className="relative z-10 flex flex-col items-center px-6 text-center">
        <p className="text-[11px] font-medium tracking-[0.35em] text-[var(--sbx-text-faint)]">
          {COMPANY.spine.join('  →  ')}
        </p>
        <h1 className="mt-5 text-4xl font-semibold tracking-tight text-[var(--sbx-text)] sm:text-6xl">
          未来的电商公司
          <span className="text-[var(--sbx-accent)]">长这样</span>
        </h1>
        <p className="mt-5 max-w-2xl text-sm leading-relaxed text-[var(--sbx-text-dim)] sm:text-base">
          没有部门，没有岗位表。只有 {TOTAL_SCENE_COUNT} 棒会被交接的业务动作 —— 其中{' '}
          {SILICON_SCENE_COUNT} 棒由硅基同事接手，{HUMAN_ONLY_SCENES.length} 棒永远留给人。
        </p>

        <button
          type="button"
          onClick={onEnter}
          className="group mt-10 inline-flex items-center gap-2.5 rounded-full border border-[color-mix(in_srgb,var(--sbx-accent)_45%,transparent)] bg-[color-mix(in_srgb,var(--sbx-accent)_12%,transparent)] px-7 py-3 text-sm font-medium text-[var(--sbx-accent)] transition-all duration-200 hover:bg-[color-mix(in_srgb,var(--sbx-accent)_22%,transparent)] hover:shadow-[0_0_40px_-8px_var(--sbx-accent)]"
        >
          散开，进入沙盘
          <ArrowRight className="h-4 w-4 transition-transform duration-200 group-hover:translate-x-1" />
        </button>

        <p className="mt-6 text-[11px] text-[var(--sbx-text-faint)]">
          回车进入 · 任意时刻按 G 回到这里
        </p>
      </div>
    </div>
  )
}

export default GalaxyView
