import type { PromptSubType } from '../types'

export interface SubTypeMeta {
  value: PromptSubType
  label: string
  /** 词条 chip 的配色（边框 + 背景 + 文字） */
  chip: string
  /** 词典面板里小标签的配色 */
  badge: string
  /** 圆点配色 */
  dot: string
}

// 配色沿用 OpenPromptStudio 的四类语义：普通/风格/质量/命令
export const SUBTYPE_META: Record<PromptSubType, SubTypeMeta> = {
  normal: {
    value: 'normal',
    label: '普通',
    chip: 'border-slate-300 bg-slate-50 text-slate-700 dark:border-slate-600 dark:bg-slate-800/60 dark:text-slate-200',
    badge: 'bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-200',
    dot: 'bg-slate-400',
  },
  style: {
    value: 'style',
    label: '风格',
    chip: 'border-indigo-300 bg-indigo-50 text-indigo-700 dark:border-indigo-500 dark:bg-indigo-950/50 dark:text-indigo-200',
    badge: 'bg-indigo-100 text-indigo-600 dark:bg-indigo-900 dark:text-indigo-200',
    dot: 'bg-indigo-500',
  },
  quality: {
    value: 'quality',
    label: '质量',
    chip: 'border-emerald-300 bg-emerald-50 text-emerald-700 dark:border-emerald-500 dark:bg-emerald-950/50 dark:text-emerald-200',
    badge: 'bg-emerald-100 text-emerald-600 dark:bg-emerald-900 dark:text-emerald-200',
    dot: 'bg-emerald-500',
  },
  command: {
    value: 'command',
    label: '命令',
    chip: 'border-amber-300 bg-amber-50 text-amber-700 dark:border-amber-500 dark:bg-amber-950/50 dark:text-amber-200',
    badge: 'bg-amber-100 text-amber-600 dark:bg-amber-900 dark:text-amber-200',
    dot: 'bg-amber-500',
  },
}

export const SUBTYPE_OPTIONS = Object.values(SUBTYPE_META)

export const getSubTypeMeta = (subType?: string): SubTypeMeta =>
  SUBTYPE_META[(subType as PromptSubType) ?? 'normal'] ?? SUBTYPE_META.normal
