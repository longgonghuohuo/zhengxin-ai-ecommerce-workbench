import { Brain } from 'lucide-react'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

/**
 * 思考模式取值：
 * - off/standard/deep：OpenAI 推理系(gpt-5/o系列)的三档语义
 * - low/medium/high/xhigh/max：Claude(4.6+/Fable) output_config.effort 力度档
 */
export type ReasoningMode =
  | 'off'
  | 'standard'
  | 'deep'
  | 'low'
  | 'medium'
  | 'high'
  | 'xhigh'
  | 'max'

interface ReasoningModeSelectorProps {
  value: ReasoningMode
  onChange: (value: ReasoningMode) => void
  reasoningSupported?: boolean | null
  reasoningEffortSupported?: boolean | null
  /** Claude effort 档位(低~最大)支持：优先于 OpenAI 三档展示 */
  claudeEffortSupported?: boolean | null
  disabled?: boolean
}

const CLAUDE_EFFORT_ITEMS: Array<{ value: ReasoningMode; label: string }> = [
  { value: 'off', label: '普通' },
  { value: 'low', label: '低' },
  { value: 'medium', label: '中' },
  { value: 'high', label: '高' },
  { value: 'xhigh', label: '超高' },
  { value: 'max', label: '最大' },
]

export function ReasoningModeSelector({
  value,
  onChange,
  reasoningSupported,
  reasoningEffortSupported,
  claudeEffortSupported,
  disabled,
}: ReasoningModeSelectorProps) {
  if (!reasoningSupported) {
    return null
  }

  // 模型原生支持思考但无可调强度时，无可调项，不再展示纯信息性徽标。
  if (!reasoningEffortSupported && !claudeEffortSupported) {
    return null
  }

  const isClaude = !!claudeEffortSupported

  return (
    <Select
      value={value}
      onValueChange={(nextValue) => onChange(nextValue as ReasoningMode)}
      disabled={disabled}
    >
      <SelectTrigger className="h-8 w-[132px] rounded-lg border-border/60 bg-muted/60 px-3 text-xs shadow-none">
        <div className="flex items-center gap-1.5 text-muted-foreground">
          <Brain className="h-3.5 w-3.5" />
          <SelectValue placeholder={isClaude ? '思考力度' : '思考模式'} />
        </div>
      </SelectTrigger>
      <SelectContent>
        {isClaude ? (
          CLAUDE_EFFORT_ITEMS.map((item) => (
            <SelectItem key={item.value} value={item.value}>
              {item.label}
            </SelectItem>
          ))
        ) : (
          <>
            <SelectItem value="off">普通</SelectItem>
            <SelectItem value="standard">思考</SelectItem>
            <SelectItem value="deep">深度思考</SelectItem>
          </>
        )}
      </SelectContent>
    </Select>
  )
}
