import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { cn } from '@/lib/utils'
import { ASPECT_RATIO_OPTIONS, type AspectRatio } from '../types'
import { nearestAspectPreset } from './aspect-ratio'

interface AspectRatioPickerProps {
  value: AspectRatio | 'auto'
  onChange: (value: AspectRatio | 'auto') => void
  /** 传入原图宽高比则展示「跟随原图」选项（编辑场景默认推荐，保持真实比例不裁切/拉伸） */
  sourceRatio?: number | null
  className?: string
}

export const AspectRatioPicker = ({ value, onChange, sourceRatio, className }: AspectRatioPickerProps) => {
  const showAuto = sourceRatio != null && isFinite(sourceRatio) && sourceRatio > 0
  const showAutoItem = showAuto || value === 'auto'
  return (
    <Select value={value} onValueChange={(v) => onChange(v as AspectRatio | 'auto')}>
      <SelectTrigger className={cn('h-9 w-full', className)}>
        <SelectValue placeholder="选择横纵比" />
      </SelectTrigger>
      <SelectContent>
        {showAutoItem && (
          <SelectItem value="auto">跟随原图{showAuto ? ` · ${nearestAspectPreset(sourceRatio!)}` : ''}</SelectItem>
        )}
        {ASPECT_RATIO_OPTIONS.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>
            {opt.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
