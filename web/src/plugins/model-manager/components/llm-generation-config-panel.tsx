import React from 'react'
import { BrainCircuit, Info, Sparkles } from 'lucide-react'
import { Slider } from '@/components/ui/slider'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'
import type {
  AllModelInfo,
  LLMGenerationCapableModel,
  LLMGenerationConfig,
  LLMReasoningEffort,
  LLMThinkingType,
} from '../types'
import {
  CLAUDE_EFFORT_OPTIONS,
  REASONING_EFFORT_OPTIONS,
  THINKING_TYPE_OPTIONS,
  sanitizeLLMGenerationConfigForModel,
  supportsClaudeEffort,
  supportsReasoningEffort,
  supportsThinkingType,
} from '../types'
import { LLMModelSelector } from './llm-model-selector'

interface LLMGenerationConfigDefaults {
  temperature?: number
  topP?: number
  maxCompletionTokens?: number
  thinkingType?: LLMThinkingType
  reasoningEffort?: LLMReasoningEffort
}

interface LLMGenerationConfigPanelProps {
  modelId?: number
  model?: LLMGenerationCapableModel | null
  fallbackModel?: AllModelInfo | null
  value: LLMGenerationConfig
  onChange: (config: LLMGenerationConfig) => void
  onModelChange?: (modelId: number) => void
  onSanitized?: (
    clearedFields: Array<'thinkingType' | 'reasoningEffort'>,
    model?: LLMGenerationCapableModel | null
  ) => void
  defaults?: LLMGenerationConfigDefaults
  showModelSelector?: boolean
  modelSelectorPlaceholder?: string
  /** 是否提供「使用默认模型(0)」选项，默认 true；模型必选的场景（如 Agent 编排）传 false */
  allowDefaultModel?: boolean
  className?: string
  footer?: React.ReactNode
}

const DEFAULT_VALUES: Required<LLMGenerationConfigDefaults> = {
  temperature: 0.7,
  topP: 1,
  maxCompletionTokens: 512,
  thinkingType: 'enabled',
  reasoningEffort: 'medium',
}

const roundToStep = (value: number, step: number) => {
  const precision = String(step).split('.')[1]?.length ?? 0
  const rounded = Math.round(value / step) * step
  return Number(rounded.toFixed(precision))
}

const formatNumber = (value: number, digits = 2) => {
  return Number(value.toFixed(digits)).toString()
}

const supportHint = (model?: LLMGenerationCapableModel | null) => {
  const modelName = model?.displayName || model?.name || '当前模型'
  const hasExplicitModel = Boolean(model?.name)
  const thinkingSupported = supportsThinkingType(model)
  const reasoningEffortSupported = supportsReasoningEffort(model)
  const claudeEffortSupported = supportsClaudeEffort(model)

  if (!hasExplicitModel) {
    return '未指定模型时，会在默认模型支持对应参数的情况下透传这些配置。'
  }

  if (claudeEffortSupported) {
    return `${modelName} 支持 Claude 思考力度(低~最大)，开启后自动启用 adaptive thinking。`
  }
  if (thinkingSupported && reasoningEffortSupported) {
    return `${modelName} 支持深度思考模式和思考强度配置。`
  }
  if (thinkingSupported) {
    return `${modelName} 支持通过 thinking.type 控制深度思考。`
  }
  if (reasoningEffortSupported) {
    return `${modelName} 支持通过 reasoning_effort 调整思考强度。`
  }
  return `${modelName} 暂不支持这些推理参数，将继续使用模型默认行为。`
}

interface NumberRowProps {
  label: string
  tooltip: string
  enabled: boolean
  value?: number
  min: number
  max: number
  step: number
  defaultValue: number
  digits?: number
  onToggle: (enabled: boolean) => void
  onValueChange: (value: number) => void
}

const NumberRow = ({
  label,
  tooltip,
  enabled,
  value,
  min,
  max,
  step,
  defaultValue,
  digits = 2,
  onToggle,
  onValueChange,
}: NumberRowProps) => {
  const displayValue = value ?? defaultValue

  return (
    <div className="grid grid-cols-[auto_minmax(4.5rem,auto)_1fr_auto] items-center gap-2 py-1.5">
      <Switch checked={enabled} onCheckedChange={onToggle} />
      <div className="flex items-center gap-1 text-xs text-muted-foreground">
        <span>{label}</span>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <button type="button" className="text-muted-foreground/70 transition-colors hover:text-muted-foreground">
                <Info className="h-3.5 w-3.5" />
              </button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{tooltip}</p>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
      <Slider
        value={[displayValue]}
        min={min}
        max={max}
        step={step}
        disabled={!enabled}
        onValueChange={(nextValue) => {
          if (!enabled || nextValue.length === 0) {
            return
          }
          onValueChange(roundToStep(nextValue[0], step))
        }}
        className="py-1"
      />
      <div
        className={cn(
          'w-14 rounded-md border border-border/70 bg-background px-1.5 py-0.5 text-center text-xs tabular-nums text-foreground',
          !enabled && 'text-muted-foreground'
        )}
      >
        {enabled ? formatNumber(displayValue, digits) : '-'}
      </div>
    </div>
  )
}

interface SelectRowProps {
  icon: React.ReactNode
  label: string
  tooltip: string
  enabled: boolean
  supported: boolean
  value: string
  placeholder: string
  options: ReadonlyArray<{ value: string; label: string }>
  onToggle: (enabled: boolean) => void
  onValueChange: (value: string) => void
}

const SelectRow = ({
  icon,
  label,
  tooltip,
  enabled,
  supported,
  value,
  placeholder,
  options,
  onToggle,
  onValueChange,
}: SelectRowProps) => {
  return (
    <div className="grid grid-cols-[auto_1fr_auto] items-center gap-2 py-1.5">
      <Switch checked={enabled} onCheckedChange={onToggle} disabled={!supported} />
      <div className="flex items-center gap-1 text-xs text-muted-foreground">
        {icon}
        <span>{label}</span>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <button type="button" className="text-muted-foreground/70 transition-colors hover:text-muted-foreground">
                <Info className="h-3.5 w-3.5" />
              </button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{tooltip}</p>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
      <Select value={value} onValueChange={onValueChange} disabled={!enabled || !supported}>
        <SelectTrigger size="sm" className="w-[132px] rounded-md text-xs shadow-none">
          <SelectValue placeholder={placeholder} />
        </SelectTrigger>
        <SelectContent>
          {options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

export const LLMGenerationConfigPanel = ({
  modelId,
  model,
  fallbackModel,
  value,
  onChange,
  onModelChange,
  onSanitized,
  defaults,
  showModelSelector = false,
  modelSelectorPlaceholder = '使用默认模型',
  allowDefaultModel = true,
  className,
  footer,
}: LLMGenerationConfigPanelProps) => {
  const resolvedDefaults = {
    ...DEFAULT_VALUES,
    ...defaults,
  }
  const thinkingSupported = supportsThinkingType(model)
  const claudeEffortSupported = supportsClaudeEffort(model)
  const reasoningEffortSupported = supportsReasoningEffort(model) || claudeEffortSupported

  React.useEffect(() => {
    const { nextConfig, clearedFields } = sanitizeLLMGenerationConfigForModel(value, model)
    if (clearedFields.length === 0) {
      return
    }
    onChange(nextConfig)
    onSanitized?.(clearedFields, model)
  }, [model, onChange, onSanitized, value])

  const updateConfig = (patch: Partial<LLMGenerationConfig>) => {
    onChange({
      ...value,
      ...patch,
    })
  }

  const handleToggle = <K extends keyof LLMGenerationConfig>(
    key: K,
    enabled: boolean,
    defaultValue: NonNullable<LLMGenerationConfig[K]>
  ) => {
    updateConfig({
      [key]: enabled ? (value[key] ?? defaultValue) : undefined,
    } as Partial<LLMGenerationConfig>)
  }

  const thinkingValue = value.thinkingType ?? 'inherit'
  const reasoningEffortValue = value.reasoningEffort ?? 'inherit'

  return (
    <div className={cn('w-[320px] max-w-[calc(100vw-2rem)] space-y-3', className)}>
      {showModelSelector && onModelChange ? (
        <div className="space-y-1.5">
          <div className="text-xs font-medium text-muted-foreground">模型</div>
          <LLMModelSelector
            value={modelId}
            onChange={onModelChange}
            fallbackModel={fallbackModel}
            placeholder={modelSelectorPlaceholder}
            allowDefault={allowDefaultModel}
            className="h-8 rounded-md text-sm shadow-none"
          />
        </div>
      ) : null}

      <div className="space-y-1">
        <div className="text-xs font-medium text-muted-foreground">参数</div>

        <div>
          <NumberRow
            label="温度"
            tooltip="控制回答随机性，越高越发散。"
            enabled={value.temperature != null}
            value={value.temperature}
            min={0}
            max={2}
            step={0.1}
            defaultValue={resolvedDefaults.temperature}
            digits={1}
            onToggle={(enabled) =>
              handleToggle('temperature', enabled, resolvedDefaults.temperature)
            }
            onValueChange={(nextValue) => updateConfig({ temperature: nextValue })}
          />

          <NumberRow
            label="Top P"
            tooltip="控制候选词采样范围，越低越集中。"
            enabled={value.topP != null}
            value={value.topP}
            min={0}
            max={1}
            step={0.05}
            defaultValue={resolvedDefaults.topP}
            digits={2}
            onToggle={(enabled) => handleToggle('topP', enabled, resolvedDefaults.topP)}
            onValueChange={(nextValue) => updateConfig({ topP: nextValue })}
          />

          <NumberRow
            label="最大标记"
            tooltip="限制单次回答最多输出多少 Tokens。"
            enabled={value.maxCompletionTokens != null}
            value={value.maxCompletionTokens}
            min={64}
            max={4096}
            step={32}
            defaultValue={resolvedDefaults.maxCompletionTokens}
            digits={0}
            onToggle={(enabled) =>
              handleToggle('maxCompletionTokens', enabled, resolvedDefaults.maxCompletionTokens)
            }
            onValueChange={(nextValue) =>
              updateConfig({ maxCompletionTokens: Math.trunc(nextValue) })
            }
          />

          <SelectRow
            icon={<BrainCircuit className="h-3.5 w-3.5 text-muted-foreground" />}
            label="深度思考模式"
            tooltip="通过 thinking.type 控制模型是否进入深度思考。"
            enabled={value.thinkingType != null}
            supported={thinkingSupported}
            value={thinkingValue}
            placeholder="选择模式"
            options={THINKING_TYPE_OPTIONS}
            onToggle={(enabled) =>
              handleToggle('thinkingType', enabled, resolvedDefaults.thinkingType)
            }
            onValueChange={(nextValue) =>
              updateConfig({
                thinkingType: nextValue === 'inherit' ? undefined : (nextValue as LLMThinkingType),
              })
            }
          />

          <SelectRow
            icon={<Sparkles className="h-3.5 w-3.5 text-muted-foreground" />}
            label={claudeEffortSupported ? '思考力度' : '思考强度'}
            tooltip={
              claudeEffortSupported
                ? '通过 output_config.effort 控制 Claude 思考力度，开启后自动启用 adaptive thinking。'
                : '通过 reasoning_effort 控制推理深度。'
            }
            enabled={value.reasoningEffort != null}
            supported={reasoningEffortSupported}
            value={reasoningEffortValue}
            placeholder={claudeEffortSupported ? '选择力度' : '选择强度'}
            options={claudeEffortSupported ? CLAUDE_EFFORT_OPTIONS : REASONING_EFFORT_OPTIONS}
            onToggle={(enabled) =>
              handleToggle('reasoningEffort', enabled, resolvedDefaults.reasoningEffort)
            }
            onValueChange={(nextValue) =>
              updateConfig({
                reasoningEffort:
                  nextValue === 'inherit' ? undefined : (nextValue as LLMReasoningEffort),
              })
            }
          />
        </div>

        <div className="mt-1.5 rounded-md bg-muted/50 px-2.5 py-2 text-[11px] leading-4 text-muted-foreground">
          {supportHint(model)}
        </div>
      </div>

      {footer ? <div className="border-t border-border pt-3">{footer}</div> : null}
    </div>
  )
}
