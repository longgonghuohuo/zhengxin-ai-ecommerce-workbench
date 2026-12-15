import type { AgentCategoryTone } from '../types'

const toneClasses: Record<AgentCategoryTone, { active: string; idle: string }> = {
  blue: {
    active: 'border-blue-500/50 bg-blue-500/15 text-blue-700 dark:text-blue-300',
    idle: 'border-blue-500/20 bg-blue-500/5 hover:bg-blue-500/10',
  },
  cyan: {
    active: 'border-cyan-500/50 bg-cyan-500/15 text-cyan-700 dark:text-cyan-300',
    idle: 'border-cyan-500/20 bg-cyan-500/5 hover:bg-cyan-500/10',
  },
  green: {
    active: 'border-emerald-500/50 bg-emerald-500/15 text-emerald-700 dark:text-emerald-300',
    idle: 'border-emerald-500/20 bg-emerald-500/5 hover:bg-emerald-500/10',
  },
  amber: {
    active: 'border-amber-500/50 bg-amber-500/15 text-amber-700 dark:text-amber-300',
    idle: 'border-amber-500/20 bg-amber-500/5 hover:bg-amber-500/10',
  },
  rose: {
    active: 'border-rose-500/50 bg-rose-500/15 text-rose-700 dark:text-rose-300',
    idle: 'border-rose-500/20 bg-rose-500/5 hover:bg-rose-500/10',
  },
  slate: {
    active: 'border-slate-500/50 bg-slate-500/15 text-slate-700 dark:text-slate-300',
    idle: 'border-slate-500/20 bg-slate-500/5 hover:bg-slate-500/10',
  },
}

export function getAgentCategoryToneClass(tone: AgentCategoryTone, active: boolean) {
  return toneClasses[tone][active ? 'active' : 'idle']
}
