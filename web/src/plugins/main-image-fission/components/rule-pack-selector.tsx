import { CheckCircle2, ChevronDown } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { RulePack } from '../types'

interface RulePackSelectorProps {
  rulePacks: RulePack[]
  value: string
  disabled?: boolean
  onChange: (rulePackId: string) => void
}

export const RulePackSelector = ({ rulePacks, value, disabled, onChange }: RulePackSelectorProps) => (
  <section className="bg-card rounded-2xl border p-4">
    <div>
      <h2 className="font-semibold">规则包</h2>
      <p className="text-muted-foreground mt-1 text-sm">选择适合产品的模板，后续方案会自动遵循对应规则。</p>
    </div>
    <div className="mt-4 grid gap-3 lg:grid-cols-2">
      {(rulePacks ?? []).map((pack) => {
        const selected = pack.id === value
        return (
          <button
            key={pack.id}
            type="button"
            disabled={disabled}
            onClick={() => onChange(pack.id)}
            className={cn(
              'rounded-xl border p-4 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-60',
              selected ? 'bg-muted' : 'hover:bg-muted/50'
            )}
          >
            <div className="flex items-start justify-between gap-3">
              <span className="font-medium">{pack.name}</span>
              {selected && <CheckCircle2 className="h-5 w-5 shrink-0" />}
            </div>
            <p className="text-muted-foreground mt-2 text-xs leading-5">{pack.description}</p>
            <div className="mt-3 flex flex-wrap gap-2">
              <Badge variant="outline">单块 ≤ {pack.maxBlockChars} 字</Badge>
              <Badge variant="outline">{pack.directions.length} 个方向</Badge>
              <Badge variant="outline">{pack.bannedTerms.length} 个违禁词</Badge>
            </div>
          </button>
        )
      })}
    </div>
    {rulePacks.find((pack) => pack.id === value) && (
      <details className="group mt-4 border-t pt-3"><summary className="text-muted-foreground flex cursor-pointer list-none items-center gap-2 text-sm [&::-webkit-details-marker]:hidden"><ChevronDown className="size-4 group-open:rotate-180" />查看文案与视觉规则</summary><div className="bg-muted/40 mt-3 grid gap-4 rounded-xl p-4 lg:grid-cols-3">
        {[
          ['文案约束', rulePacks.find((pack) => pack.id === value)?.copyRules ?? []],
          ['视觉约束', rulePacks.find((pack) => pack.id === value)?.visualRules ?? []],
          ['素材保真', rulePacks.find((pack) => pack.id === value)?.fidelityRules ?? []],
        ].map(([title, items]) => (
          <div key={title as string}>
            <p className="text-sm font-medium">{title as string}</p>
            <ul className="text-muted-foreground mt-2 list-disc space-y-1 pl-4 text-xs leading-5">
              {(items as string[]).map((item) => <li key={item}>{item}</li>)}
            </ul>
          </div>
        ))}
      </div></details>
    )}
  </section>
)
