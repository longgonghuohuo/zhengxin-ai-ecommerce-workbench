import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'

interface OutputCountPickerProps {
  /** 上限由后端契约下发（= 该操作差异化取景指令的条数），前端不硬编码。 */
  max: number
  value: number
  disabled?: boolean
  onChange: (value: number) => void
}

/**
 * 出图数量选择器。上限只有个位数，按钮组比下拉少一次点击，且能一眼看到可选范围。
 * max <= 1 时调用方不应渲染它。
 */
export const OutputCountPicker = ({
  max,
  value,
  disabled = false,
  onChange,
}: OutputCountPickerProps) => {
  const options = Array.from({ length: Math.max(1, max) }, (_, index) => index + 1)

  return (
    <div className="space-y-2">
      <Label className="text-base font-semibold">出图数量</Label>
      <div className="flex flex-wrap gap-2">
        {options.map((option) => (
          <Button
            key={option}
            type="button"
            size="sm"
            variant={option === value ? 'default' : 'outline'}
            disabled={disabled}
            aria-pressed={option === value}
            onClick={() => onChange(option)}
            className="min-w-11"
          >
            {option}
          </Button>
        ))}
      </div>
      <p className="text-muted-foreground text-xs">
        每张会用不同的取景与姿态指令，最多 {max} 张；再多只会得到几乎一样的图。
      </p>
    </div>
  )
}
