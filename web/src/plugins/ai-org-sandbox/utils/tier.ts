import type { MaturityLevel, SplitTier } from '../types'

/**
 * 硅碳分工 → 作用域样式类。这是全页主坐标：冷色归硅基，暖色归碳基。
 * 类里只做一件事：把 --sbx-c 指向该档位的颜色变量，后续所有 .sbx-* 样式都吃这个变量。
 */
const TIER_CLASS: Record<SplitTier, string> = {
  'agent-solo': 'sbx-tier-solo',
  'agent-human': 'sbx-tier-lead',
  'human-agent': 'sbx-tier-assist',
  'human-only': 'sbx-tier-human',
}

export const tierClass = (tier: SplitTier) => TIER_CLASS[tier]

/** 前两档为硅基接手。接力播放靠它判断什么时候发生了硅碳交接。 */
export const isSilicon = (tier: SplitTier) => tier === 'agent-solo' || tier === 'agent-human'

/** M 级 → 作用域样式类。这页里只在路径条与详情注脚出现。 */
const LEVEL_CLASS: Record<MaturityLevel, string> = {
  M0: 'sbx-lv-m0',
  M1: 'sbx-lv-m1',
  M2: 'sbx-lv-m2',
  M3: 'sbx-lv-m3',
  M4: 'sbx-lv-m4',
}

export const levelClass = (level: MaturityLevel) => LEVEL_CLASS[level]

/** M 级的数值序，用于比较现状与目标。 */
export const levelOrder = (level: MaturityLevel) => Number(level.slice(1))
