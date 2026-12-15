export type LLMThinkingType = 'enabled' | 'disabled' | 'auto'
export type LLMReasoningEffort = 'minimal' | 'low' | 'medium' | 'high' | 'xhigh' | 'max'

export interface LLMGenerationConfig {
  temperature?: number
  topP?: number
  maxCompletionTokens?: number
  thinkingType?: LLMThinkingType
  reasoningEffort?: LLMReasoningEffort
}

export interface LLMGenerationCapableModel {
  name?: string | null
  displayName?: string | null
  reasoning?: boolean | null
  reasoningEffortSupported?: boolean | null
  thinkingTypeSupported?: boolean | null
  claudeEffortSupported?: boolean | null
}

export const THINKING_TYPE_OPTIONS = [
  {
    value: 'inherit',
    label: '跟随模型默认',
    description: '不额外透传 thinking.type，由模型自己决定',
  },
  {
    value: 'enabled',
    label: '强制开启',
    description: '显式要求模型开启深度思考',
  },
  {
    value: 'disabled',
    label: '强制关闭',
    description: '显式关闭深度思考，优先快速回答',
  },
  {
    value: 'auto',
    label: '自动判断',
    description: '交给模型自行决定是否进入深度思考',
  },
] as const

export const REASONING_EFFORT_OPTIONS = [
  {
    value: 'inherit',
    label: '跟随模型默认',
    description: '不额外传 reasoning_effort，保持模型默认思考强度',
  },
  {
    value: 'minimal',
    label: '极短思考',
    description: '更低延迟，尽量减少推理开销',
  },
  {
    value: 'low',
    label: '较短思考',
    description: '在速度和推理质量之间偏向速度',
  },
  {
    value: 'medium',
    label: '标准思考',
    description: '更均衡的默认推理强度',
  },
  {
    value: 'high',
    label: '深入思考',
    description: '更高推理强度，通常更慢但更稳',
  },
] as const

// Claude(Anthropic output_config.effort)思考力度档位，对应 low/medium/high/xhigh/max
export const CLAUDE_EFFORT_OPTIONS = [
  {
    value: 'inherit',
    label: '跟随模型默认',
    description: '不额外传 effort，保持模型默认思考力度',
  },
  {
    value: 'low',
    label: '低',
    description: '更快更省，适合简单任务',
  },
  {
    value: 'medium',
    label: '中',
    description: '均衡的思考力度',
  },
  {
    value: 'high',
    label: '高',
    description: '更充分的思考(Claude 官方默认档)',
  },
  {
    value: 'xhigh',
    label: '超高',
    description: '编码/复杂智能体任务推荐档',
  },
  {
    value: 'max',
    label: '最大',
    description: '不计成本追求最高质量，可能明显变慢',
  },
] as const

const normalizeModelName = (model?: LLMGenerationCapableModel | null) =>
  (model?.name || model?.displayName || '').trim().toLowerCase()

export const supportsThinkingType = (model?: LLMGenerationCapableModel | null) => {
  if (!model) {
    return true
  }

  if (typeof model.thinkingTypeSupported === 'boolean') {
    return model.thinkingTypeSupported
  }

  const lowerName = normalizeModelName(model)
  if (!lowerName) {
    return false
  }

  return (
    lowerName.includes('doubao-2.0') ||
    lowerName.includes('doubao-2-0') ||
    lowerName.includes('doubao-seed-2-0-') ||
    lowerName.includes('doubao-seed-1-8') ||
    lowerName.startsWith('glm-4-7')
  )
}

export const supportsReasoningEffort = (model?: LLMGenerationCapableModel | null) => {
  if (!model) {
    return true
  }

  if (typeof model.reasoningEffortSupported === 'boolean') {
    return model.reasoningEffortSupported
  }

  if (!model.reasoning) {
    return false
  }

  const lowerName = normalizeModelName(model)
  if (!lowerName) {
    return false
  }

  if (lowerName.includes('deepseek-reasoner') || lowerName.includes('deepseek-r1')) {
    return false
  }

  return (
    lowerName.startsWith('gpt-5') ||
    lowerName.startsWith('o1') ||
    lowerName.startsWith('o3') ||
    lowerName.startsWith('o4')
  )
}

// Claude effort：优先信后端算好的 claudeEffortSupported，缺失时按模型名兜底
export const supportsClaudeEffort = (model?: LLMGenerationCapableModel | null) => {
  if (!model) {
    return false
  }

  if (typeof model.claudeEffortSupported === 'boolean') {
    return model.claudeEffortSupported
  }

  if (!model.reasoning) {
    return false
  }

  const lowerName = normalizeModelName(model)
  if (!lowerName.includes('claude')) {
    return false
  }

  return (
    lowerName.includes('fable') ||
    lowerName.includes('mythos') ||
    /opus-4[-.]?[5-9]/.test(lowerName) ||
    /sonnet-4[-.]?6/.test(lowerName) ||
    lowerName.includes('sonnet-5') ||
    lowerName.includes('opus-5')
  )
}

export const sanitizeLLMGenerationConfigForModel = (
  config: LLMGenerationConfig,
  model?: LLMGenerationCapableModel | null
) => {
  const clearedFields: Array<'thinkingType' | 'reasoningEffort'> = []
  const nextConfig: LLMGenerationConfig = { ...config }

  if (!supportsThinkingType(model) && nextConfig.thinkingType) {
    delete nextConfig.thinkingType
    clearedFields.push('thinkingType')
  }

  if (
    !supportsReasoningEffort(model) &&
    !supportsClaudeEffort(model) &&
    nextConfig.reasoningEffort
  ) {
    delete nextConfig.reasoningEffort
    clearedFields.push('reasoningEffort')
  }

  return {
    nextConfig,
    clearedFields,
  }
}
