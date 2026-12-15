import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

/**
 * 创作台各模式的统一三栏骨架：左配置(定宽) / 中结果(自适应) / 右历史(可选定宽)。
 * 各模式面板复用它以保持一致的视觉与布局。
 */
export const StudioLayout = ({
  configTitle = '创作配置',
  config,
  main,
  history,
  className,
}: {
  configTitle?: string
  config: ReactNode
  main: ReactNode
  history?: ReactNode
  className?: string
}) => {
  return (
    <div className={cn('flex h-full min-h-0 w-full overflow-hidden', className)}>
      {/* 左：配置 */}
      <div className="flex w-80 shrink-0 flex-col border-r">
        <div className="flex h-12 shrink-0 items-center border-b px-4">
          <span className="text-sm font-medium">{configTitle}</span>
        </div>
        <div className="flex-1 space-y-4 overflow-y-auto p-4">{config}</div>
      </div>

      {/* 中：结果 */}
      <div className="min-w-0 flex-1 overflow-y-auto bg-muted/20">{main}</div>

      {/* 右：历史(可选) */}
      {history ? (
        <div className="flex w-72 shrink-0 flex-col border-l">
          <div className="flex h-12 shrink-0 items-center border-b px-4">
            <span className="text-sm font-medium">历史</span>
          </div>
          <div className="flex-1 overflow-y-auto p-3">{history}</div>
        </div>
      ) : null}
    </div>
  )
}

/** 模态未接入时的占位（动作模仿等）。 */
export const StudioComingSoon = ({
  title,
  description,
  icon,
}: {
  title: string
  description: string
  icon?: ReactNode
}) => {
  return (
    <div className="flex h-full w-full flex-col items-center justify-center gap-3 p-8 text-center">
      {icon ? (
        <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-muted/60 text-muted-foreground/60">
          {icon}
        </div>
      ) : null}
      <div className="text-lg font-medium">{title}</div>
      <p className="max-w-md text-sm text-muted-foreground">{description}</p>
    </div>
  )
}
