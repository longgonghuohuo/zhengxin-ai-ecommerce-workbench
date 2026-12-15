import { CheckCircle2 } from 'lucide-react'
import type { BuyerShowScene, BuyerShowSceneOption } from '../types'

interface SceneSelectorProps {
  number: string
  options: BuyerShowSceneOption[]
  value?: BuyerShowScene
  disabled?: boolean
  onChange: (scene: BuyerShowScene) => void
}

/**
 * 拍摄场景是用户唯一可选的语境维度：四个镜头角色都落在选中的场景内。
 * 选项来自后端 getConfig，页面只负责在 config 未就绪时传入兜底列表。
 */
export const SceneSelector = ({
  number,
  options,
  value,
  disabled = false,
  onChange,
}: SceneSelectorProps) => (
  <section className="relative rounded-[26px] border border-white/80 bg-white/75 p-4 shadow-sm backdrop-blur sm:p-5 dark:border-border dark:bg-background/45">
    <div className="flex items-start gap-3">
      <span
        className="grid h-10 w-10 shrink-0 place-items-center rounded-full text-sm font-black text-white"
        style={{ backgroundColor: 'var(--bsp-orange)' }}
      >
        {number}
      </span>
      <div>
        <h2 className="text-lg font-black tracking-tight">拍摄场景</h2>
        <p className="text-muted-foreground mt-1 text-sm leading-6">
          场景决定买家在什么环境里使用这件商品；四个镜头角色都会落在这个场景内。
        </p>
      </div>
    </div>
    <div className="mt-4 grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
      {options.map((option) => {
        const selected = value === option.value
        return (
          <button
            key={option.value}
            type="button"
            disabled={disabled}
            onClick={() => onChange(option.value)}
            aria-pressed={selected}
            className={`rounded-2xl border p-4 text-left transition disabled:cursor-not-allowed disabled:opacity-70 ${
              selected
                ? 'border-orange-500 bg-orange-50 shadow-sm dark:bg-orange-950/25'
                : 'bg-white/80 hover:-translate-y-0.5 hover:border-orange-300 hover:shadow-sm dark:bg-card'
            }`}
          >
            <span className="flex items-center justify-between gap-2">
              <span className="text-sm font-black">{option.label}</span>
              {selected && <CheckCircle2 className="h-4 w-4 shrink-0 text-orange-600" />}
            </span>
            <span className="text-muted-foreground mt-1 block text-xs leading-5">
              {option.description}
            </span>
          </button>
        )
      })}
    </div>
  </section>
)
