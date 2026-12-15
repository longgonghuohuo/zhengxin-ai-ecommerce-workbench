import type {
  PromoChangedElement,
  PromoGuardrail,
  PromoIssueKind,
  PromoVariant,
  PromoVerdict,
} from '../types'

export const VERDICT_LABELS: Record<PromoVerdict, string> = {
  pending: '待定',
  winner: '赢家',
  loser: '反例',
  no_conclusion: '无结论',
  invalid_test: '实验无效',
}

/** 判定徽章的视觉分级。无结论刻意用中性色——它既不是好消息也不是坏消息，是「还不知道」。 */
export const VERDICT_TONES: Record<PromoVerdict, string> = {
  pending: 'bg-muted text-muted-foreground',
  winner: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
  loser: 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-200',
  no_conclusion: 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200',
  invalid_test: 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-200',
}

export const GUARDRAIL_LABELS: Record<PromoGuardrail, string> = {
  pass: '守门指标通过',
  fail: '守门指标恶化',
  missing: '守门指标缺失',
}

export const CHANGED_ELEMENT_LABELS: Record<PromoChangedElement, string> = {
  audience: '人群',
  scene_painpoint: '痛点与场景',
  selling_point: '卖点',
  proof: '证明方式',
  visual_hierarchy: '视觉层级',
  copy: '文案表述',
  promo_position: '促销信息位置',
}

export const ISSUE_LABELS: Record<PromoIssueKind, string> = {
  uctr_mismatch: '点击率对不上',
  duplicate_snapshot: '重复快照',
  small_sample: '样本过小',
  missing_field: '缺关键字段',
  unmapped_image: '图片未对应',
}

/** 百分比展示统一两位小数，避免同一页里 12.3% 和 12.34% 混排。 */
export const formatPercent = (value: number): string =>
  Number.isFinite(value) ? `${(value * 100).toFixed(2)}%` : '—'

export const formatLiftPt = (value: number): string =>
  Number.isFinite(value) && value !== 0 ? `${value > 0 ? '+' : ''}${value.toFixed(2)}pt` : '—'

/** p 值太小时用科学计数法，否则 0.000063 会被读成 0.00。 */
export const formatPValue = (value: number): string => {
  if (!Number.isFinite(value) || value <= 0) return '—'
  return value < 0.0001 ? value.toExponential(2) : value.toFixed(4)
}

export const hasRealMetrics = (variant: PromoVariant): boolean => variant.impressionUv > 0

/** 一个版本是否已经具备结论资格：回填过真实数据就算。 */
export const isReadyForVerdict = (variant: PromoVariant): boolean => hasRealMetrics(variant)
