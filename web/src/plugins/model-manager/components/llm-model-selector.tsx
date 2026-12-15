import React from 'react'
import { useQuery } from '@tanstack/react-query'
import { cn } from '@/lib/utils'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Bot } from 'lucide-react'
import { getAllModels } from '../api/model-new'
import { getDefaults } from '../api/default'
import { ProviderAvatar } from './provider-avatar'
import type { AllModelInfo, ModelType, DefaultsConfig } from '../types'

// 触发器只显示干净的模型名：去掉末尾的「(...)」补充说明（半/全角），保持紧凑
const cleanTriggerName = (s: string) => s.replace(/\s*[（(][^（）()]*[）)]\s*$/, '')

interface LLMModelSelectorProps {
  /** 选中的模型ID，0或undefined表示使用默认模型 */
  value?: number
  /** 选中变化回调 */
  onChange: (modelId: number) => void
  /** 模型类型，决定可选模型范围(llm/embedding/image/video/music/asr)，默认 'llm' */
  modelType?: ModelType
  /** 使用默认模型时，展示当前实际生效的模型 */
  fallbackModel?: AllModelInfo | null
  /** 占位文本 */
  placeholder?: string
  /** 是否禁用 */
  disabled?: boolean
  /** 自定义className */
  className?: string
  /** 是否提供「使用默认模型(0)」选项，默认 true；必选场景传 false */
  allowDefault?: boolean
  /** 仅展示已配置网关(base_url)的模型，默认 false */
  onlyConfigured?: boolean
  /**
   * 触发器在「未显式选择(默认)」时，直接按普通模型样式展示生效模型(头像+名字)，
   * 不显示「默认 ·」前缀与机器人图标。用于聊天输入框等「展示当前实际用的模型」的场景。
   */
  defaultAsModel?: boolean
  /** 触发器不显示服务商头像/图标，只显示模型名字(且不截断)。用于聊天输入框等只想要文字的场景。 */
  hideTriggerAvatar?: boolean
}

export const LLMModelSelector: React.FC<LLMModelSelectorProps> = ({
  value,
  onChange,
  modelType = 'llm',
  fallbackModel,
  placeholder = '使用默认模型',
  disabled = false,
  className,
  allowDefault = true,
  onlyConfigured = false,
  defaultAsModel = false,
  hideTriggerAvatar = false,
}) => {
  const { data: allModels = [] } = useQuery({
    queryKey: ['all-models', modelType],
    queryFn: () => getAllModels(modelType),
  })

  // 拉取默认配置：让「使用默认模型」能显示当前实际生效的模型（仅在提供默认项时）
  const { data: defaults } = useQuery({
    queryKey: ['model-defaults'],
    queryFn: getDefaults,
    enabled: allowDefault,
  })

  // 调用方显式传入的 fallbackModel 优先；否则取该类型的默认模型
  const effectiveFallback =
    fallbackModel ?? defaults?.[modelType as keyof DefaultsConfig]?.model ?? null

  // 过滤未配置网关地址的模型（无法调用）
  const models = React.useMemo(
    () => (onlyConfigured ? allModels.filter((m) => (m.baseUrl ?? '').trim() !== '') : allModels),
    [allModels, onlyConfigured]
  )

  // 按服务商分组
  const grouped = React.useMemo(() => {
    const map: Record<
      string,
      { providerName: string; providerType: string; models: AllModelInfo[] }
    > = {}
    for (const m of models) {
      if (!map[m.providerName]) {
        map[m.providerName] = {
          providerName: m.providerName,
          providerType: m.providerType,
          models: [],
        }
      }
      map[m.providerName].models.push(m)
    }
    return Object.values(map)
  }, [models])

  const selectedModel = models.find((m) => m.id === value)

  return (
    <Select
      value={value ? String(value) : '0'}
      onValueChange={(v) => onChange(Number(v))}
      disabled={disabled}
    >
      <SelectTrigger className={cn('h-8 text-xs', className)}>
        <SelectValue placeholder={placeholder}>
          {selectedModel ? (
            // 触发器只显示干净模型名：不展示服务商图标、去掉末尾「(...)」
            <span className="flex items-center">
              <span className={hideTriggerAvatar ? 'whitespace-nowrap' : 'truncate'}>
                {cleanTriggerName(selectedModel.displayName || selectedModel.name)}
              </span>
            </span>
          ) : defaultAsModel && effectiveFallback ? (
            <span className="flex items-center">
              <span className={hideTriggerAvatar ? 'whitespace-nowrap' : 'truncate'}>
                {cleanTriggerName(effectiveFallback.displayName || effectiveFallback.name)}
              </span>
            </span>
          ) : allowDefault && effectiveFallback ? (
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <Bot className="h-3.5 w-3.5" />
              <span className="truncate">
                默认 · {cleanTriggerName(effectiveFallback.displayName || effectiveFallback.name)}
              </span>
            </span>
          ) : (
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <Bot className="h-3.5 w-3.5" />
              {placeholder}
            </span>
          )}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        {allowDefault && (
          <SelectGroup>
            <SelectItem value="0">
              <span className="flex items-center gap-1.5">
                <Bot className="h-3.5 w-3.5 text-muted-foreground" />
                {effectiveFallback
                  ? `使用默认模型（当前：${effectiveFallback.displayName || effectiveFallback.name}）`
                  : '使用默认模型'}
              </span>
            </SelectItem>
          </SelectGroup>
        )}
        {grouped.map((group) => (
          <SelectGroup key={group.providerName}>
            <SelectLabel className="flex items-center gap-1.5 text-[10px]">
              <ProviderAvatar provider={group.providerType} size="xs" />
              {group.providerName}
            </SelectLabel>
            {group.models.map((m) => (
              <SelectItem key={m.id} value={String(m.id)}>
                <span className="truncate">{m.displayName || m.name}</span>
              </SelectItem>
            ))}
          </SelectGroup>
        ))}
      </SelectContent>
    </Select>
  )
}

/**
 * 通用模型选择器(语义别名)。
 * 与 LLMModelSelector 完全相同,用于非 LLM 场景时让调用方更直观:
 *   <ModelSelector modelType="image" .../>  <ModelSelector modelType="music" .../>
 */
export const ModelSelector = LLMModelSelector
