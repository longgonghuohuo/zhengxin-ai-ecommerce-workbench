import type { CSSProperties } from 'react'

/**
 * Skill 图标配色：按名字哈希从项目 chart token 里取一组色，
 * 用 color-mix 打淡做底色——全部派生自项目级 token，不写死色值。
 */
const TONE_VARS = ['--primary', '--chart-3', '--chart-5', '--chart-2'] as const

export function skillToneStyle(name: string): CSSProperties {
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) | 0
  }
  const tone = TONE_VARS[Math.abs(hash) % TONE_VARS.length]
  return {
    backgroundColor: `color-mix(in srgb, var(${tone}) 14%, transparent)`,
    color: `var(${tone})`,
  }
}
