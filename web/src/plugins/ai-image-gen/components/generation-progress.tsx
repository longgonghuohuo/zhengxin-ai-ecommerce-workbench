import { Loader2 } from 'lucide-react'
import { Progress } from '@/components/ui/progress'
import { cn } from '@/lib/utils'
import { useGenerationProgress } from '../hooks/use-generation-progress'

interface GenerationProgressProps {
  id?: number
  status?: string
  /** 服务端 CreatedAt(ISO 字符串)，作为进度起点 */
  createdAt?: string
  model?: string
  /** 覆盖典型耗时(秒)，视频等长任务用 */
  etaSeconds?: number
  className?: string
}

/** 生成中进度条：平台不回真实进度，按各平台典型耗时平滑预估，完成时跳 100% */
export const GenerationProgress = ({ id, status, createdAt, model, etaSeconds, className }: GenerationProgressProps) => {
  const { percent, label, elapsed } = useGenerationProgress({ id, status, createdAt, model, etaSeconds })
  return (
    <div className={cn('w-full space-y-2', className)}>
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <Loader2 className="h-3.5 w-3.5 animate-spin" />
          {label || '生成中'}…
        </span>
        <span className="tabular-nums">
          {percent}%{elapsed > 0 && ` · ${Math.floor(elapsed)}s`}
        </span>
      </div>
      <Progress value={percent} />
    </div>
  )
}
