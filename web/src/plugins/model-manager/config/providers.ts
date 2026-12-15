/**
 * Provider Logo 和配置整合
 *
 * 职责分离：
 * - provider-data.ts: 纯数据（Provider 配置、推荐模型）
 * - providers.ts: Logo 资源 + 整合导出
 */

// Logo 资源导入
import anthropicLogo from '../assets/providers/anthropic.png'
import baiduCloudLogo from '../assets/providers/baidu-cloud.svg'
import deepseekLogo from '../assets/providers/deepseek.png'
import doubaoLogo from '../assets/providers/doubao.png'
import googleLogo from '../assets/providers/google.png'
import grokLogo from '../assets/providers/grok.png'
import groqLogo from '../assets/providers/groq.png'
import minimaxLogo from '../assets/providers/minimax.png'
import ollamaLogo from '../assets/providers/ollama.png'
import openaiLogo from '../assets/providers/openai.jpeg'
import openrouterLogo from '../assets/providers/openrouter.png'
import volcengineLogo from '../assets/providers/volcengine.png'
import zhipuLogo from '../assets/providers/zhipu.png'
import siliconflowLogo from '../assets/providers/siliconflow.svg'
import moonshotLogo from '../assets/providers/moonshot.svg'
import yiLogo from '../assets/providers/yi.svg'
import kieLogo from '../assets/providers/kie.svg'
import sunoLogo from '../assets/providers/suno.svg'

// 导出数据模块的所有内容
export * from './provider-data'
export type { ProviderConfig, RecommendedModel, ProviderId, ModelType } from './provider-data'

import {
  type ProviderConfig,
  PROVIDERS,
  getProvider,
  getSystemProviders,
} from './provider-data'

// ==================== Logo 映射 ====================

export const PROVIDER_LOGOS: Record<string, string> = {
  openai: openaiLogo,
  anthropic: anthropicLogo,
  google: googleLogo,
  deepseek: deepseekLogo,
  zhipu: zhipuLogo,
  doubao: doubaoLogo,
  minimax: minimaxLogo,
  metaso_h3: minimaxLogo,
  baidu: baiduCloudLogo,
  volcengine: volcengineLogo,
  volcengine_asr: volcengineLogo,
  volcengine_rerank: volcengineLogo,
  ollama: ollamaLogo,
  groq: groqLogo,
  grok: grokLogo,
  openrouter: openrouterLogo,
  siliconflow: siliconflowLogo,
  moonshot: moonshotLogo,
  yi: yiLogo,
  // 媒体生成平台
  kie: kieLogo,
  suno: sunoLogo,
  custom: '',
}

// ==================== Logo 工具函数 ====================

/** 获取 Provider Logo */
export function getProviderLogo(providerId: string): string {
  return PROVIDER_LOGOS[providerId] || ''
}

/** 根据名称生成颜色（用于无 Logo 的 Provider） */
export function generateColorFromName(name: string): string {
  const colors = [
    '#c96442', // terracotta (was blue)
    '#10B981', // green
    '#F59E0B', // amber
    '#EF4444', // red
    '#b86b4f', // warm bronze (was violet)
    '#EC4899', // pink
    '#d9a055', // muted amber-brown (was cyan)
    '#F97316', // orange
    '#d97757', // coral (was indigo)
    '#8a8a6e', // muted warm olive (was teal)
  ]
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash)
  }
  return colors[Math.abs(hash) % colors.length]
}

/** 获取名称首字母 */
export function getInitials(name: string): string {
  return name.charAt(0).toUpperCase()
}

// ==================== 兼容性导出（保持旧 API 可用） ====================

/** @deprecated 使用 getSystemProviders() 代替 */
export const SYSTEM_PROVIDERS: ProviderConfig[] = getSystemProviders()

/** @deprecated 使用 getProvider() 代替 */
export function getProviderConfig(providerId: string): ProviderConfig | undefined {
  return getProvider(providerId)
}

/** @deprecated 使用 matchProvider() 代替 */
export function matchProviderByName(name: string): ProviderConfig | undefined {
  const lower = name.toLowerCase()
  return Object.values(PROVIDERS).find(
    (p) =>
      p.id === lower ||
      p.name.toLowerCase() === lower ||
      p.name.toLowerCase().includes(lower) ||
      lower.includes(p.id)
  )
}

/** 获取 Provider 名称 */
export function getProviderName(providerId: string): string {
  const provider = getProvider(providerId)
  return provider?.name || providerId
}
