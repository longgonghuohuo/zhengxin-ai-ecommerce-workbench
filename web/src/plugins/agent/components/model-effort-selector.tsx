import React from 'react'
import { useQuery } from '@tanstack/react-query'
import { Bot, Brain, Check, ChevronDown } from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuPortal,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Button } from '@/components/ui/button'
import { getAllModels } from '@/plugins/model-manager/api/model-new'
import { getDefaults } from '@/plugins/model-manager/api/default'
import { ProviderAvatar } from '@/plugins/model-manager/components/provider-avatar'
import type { AllModelInfo } from '@/plugins/model-manager/types'
import type { ReasoningMode } from './reasoning-mode-selector'

// 触发器只显示干净的模型名：去掉末尾的「(...)」补充说明（半/全角），保持紧凑
const cleanTriggerName = (s: string) => s.replace(/\s*[（(][^（）()]*[）)]\s*$/, '')

/** Claude effort 档位(仿 claude.ai：Low/Medium/High/Extra/Max) */
const CLAUDE_EFFORT_ITEMS: Array<{ value: ReasoningMode; label: string; hint?: string }> = [
  { value: 'off', label: '普通', hint: '不额外思考，响应最快' },
  { value: 'low', label: '低' },
  { value: 'medium', label: '中' },
  { value: 'high', label: '高', hint: 'Claude 官方默认档' },
  { value: 'xhigh', label: '超高', hint: '编码/复杂任务推荐' },
  { value: 'max', label: '最大', hint: '最强思考，可能明显变慢' },
]

/** OpenAI 推理系(gpt-5/o系列)三档 */
const OPENAI_EFFORT_ITEMS: Array<{ value: ReasoningMode; label: string; hint?: string }> = [
  { value: 'off', label: '普通' },
  { value: 'standard', label: '思考' },
  { value: 'deep', label: '深度思考' },
]

const effortLabelOf = (
  mode: ReasoningMode,
  items: Array<{ value: ReasoningMode; label: string }>
) => items.find((i) => i.value === mode)?.label

interface ModelEffortSelectorProps {
  /** 选中的模型ID，0或undefined表示使用默认模型 */
  value?: number
  onChange: (modelId: number) => void
  /** 使用默认模型时，展示当前实际生效的模型 */
  fallbackModel?: AllModelInfo | null
  /** 思考力度/模式(与消息一起下发的 reasoningMode) */
  reasoningMode: ReasoningMode
  onReasoningModeChange: (mode: ReasoningMode) => void
  /** 当前生效模型是否支持 OpenAI 三档(off/standard/deep) */
  reasoningEffortSupported?: boolean
  /** 当前生效模型是否支持 Claude 力度档(low~max)；优先于 OpenAI 三档 */
  claudeEffortSupported?: boolean
  disabled?: boolean
  className?: string
}

/**
 * 聊天输入框的「模型 + 思考力度」组合选择器（仿 Claude 客户端）：
 * 下拉里是模型列表，底部带「思考力度」子菜单；触发器显示「模型名 · 档位」。
 * 仅当当前生效模型支持对应档位体系时才出现子菜单。
 */
export function ModelEffortSelector({
  value,
  onChange,
  fallbackModel,
  reasoningMode,
  onReasoningModeChange,
  reasoningEffortSupported,
  claudeEffortSupported,
  disabled,
  className,
}: ModelEffortSelectorProps) {
  const { data: allModels = [] } = useQuery({
    queryKey: ['all-models', 'llm'],
    queryFn: () => getAllModels('llm'),
  })
  const { data: defaults } = useQuery({
    queryKey: ['model-defaults'],
    queryFn: getDefaults,
  })

  // 仅展示已配置网关(base_url)的模型（无法调用的不给选）
  const models = React.useMemo(
    () => allModels.filter((m) => (m.baseUrl ?? '').trim() !== ''),
    [allModels]
  )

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

  const effectiveFallback = fallbackModel ?? defaults?.llm?.model ?? null
  const selectedModel = models.find((m) => m.id === value)
  const displayModel = selectedModel ?? effectiveFallback

  const effortItems = claudeEffortSupported
    ? CLAUDE_EFFORT_ITEMS
    : reasoningEffortSupported
      ? OPENAI_EFFORT_ITEMS
      : null
  const currentEffortLabel = effortItems ? effortLabelOf(reasoningMode, effortItems) : undefined

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          disabled={disabled}
          className={cn(
            'h-8 gap-1 px-2 text-sm font-normal text-muted-foreground hover:bg-muted/60',
            className
          )}
        >
          <span className="whitespace-nowrap">
            {displayModel ? cleanTriggerName(displayModel.displayName || displayModel.name) : '选择模型'}
          </span>
          {effortItems && reasoningMode !== 'off' && (
            <span className="whitespace-nowrap text-xs text-muted-foreground/70">
              {currentEffortLabel}
            </span>
          )}
          <ChevronDown className="h-3.5 w-3.5 opacity-60" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-72">
        <div className="max-h-[55vh] overflow-y-auto">
          <DropdownMenuItem
            onSelect={() => onChange(0)}
            className="flex items-center gap-1.5"
          >
            <Bot className="h-3.5 w-3.5 text-muted-foreground" />
            <span className="flex-1 truncate">
              {effectiveFallback
                ? `使用默认模型（当前：${cleanTriggerName(effectiveFallback.displayName || effectiveFallback.name)}）`
                : '使用默认模型'}
            </span>
            {!selectedModel && <Check className="h-4 w-4 shrink-0" />}
          </DropdownMenuItem>
          {grouped.map((group) => (
            <React.Fragment key={group.providerName}>
              <DropdownMenuLabel className="flex items-center gap-1.5 text-[10px] text-muted-foreground">
                <ProviderAvatar provider={group.providerType} size="xs" />
                {group.providerName}
              </DropdownMenuLabel>
              {group.models.map((m) => (
                <DropdownMenuItem key={m.id} onSelect={() => onChange(m.id)}>
                  <span className="flex-1 truncate">{m.displayName || m.name}</span>
                  {m.id === value && <Check className="h-4 w-4 shrink-0" />}
                </DropdownMenuItem>
              ))}
            </React.Fragment>
          ))}
        </div>
        {effortItems && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuSub>
              <DropdownMenuSubTrigger className="gap-1.5">
                <Brain className="h-3.5 w-3.5 text-muted-foreground" />
                <span className="flex-1">{claudeEffortSupported ? '思考力度' : '思考模式'}</span>
                <span className="mr-1 text-xs text-muted-foreground">{currentEffortLabel}</span>
              </DropdownMenuSubTrigger>
              <DropdownMenuPortal>
                <DropdownMenuSubContent className="w-48">
                  {effortItems.map((item) => (
                    <DropdownMenuItem
                      key={item.value}
                      onSelect={() => onReasoningModeChange(item.value)}
                    >
                      <span className="flex-1">
                        {item.label}
                        {item.hint && (
                          <span className="block text-[11px] leading-4 text-muted-foreground">
                            {item.hint}
                          </span>
                        )}
                      </span>
                      {reasoningMode === item.value && <Check className="h-4 w-4 shrink-0" />}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuSubContent>
              </DropdownMenuPortal>
            </DropdownMenuSub>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
