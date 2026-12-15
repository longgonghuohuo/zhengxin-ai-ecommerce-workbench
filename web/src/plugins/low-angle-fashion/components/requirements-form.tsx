import type { UseFormReturn } from 'react-hook-form'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { categoryLabels, categoryValues } from './requirements'
import type { Requirements } from './requirements'
const fields = [
  {
    name: 'category',
    label: '商品品类',
    options: categoryValues.map((v) => [v, categoryLabels[v]]),
  },
  {
    name: 'modelStyle',
    label: '模特设定',
    options: [
      ['female', '成年女性'],
      ['male', '成年男性'],
      ['auto', '自动搭配'],
    ],
  },
  {
    name: 'outfit',
    label: '服装配色',
    options: [
      ['vivid', '鲜艳撞色'],
      ['red', '红色套装'],
      ['teal', '青绿 × 珊瑚橙'],
      ['monochrome', '简洁黑白'],
    ],
  },
  {
    name: 'pose',
    label: '模特姿态',
    options: [
      ['wide', '宽站 · 自信有力'],
      ['stride', '迈步 · 动感向前'],
      ['crouch', '低蹲 · 舒展姿态'],
    ],
  },
  {
    name: 'aspectRatio',
    label: '图片比例',
    options: [
      ['2:3', '2:3 竖版广告'],
      ['1:1', '1:1 方形'],
      ['3:2', '3:2 横版广告'],
    ],
  },
] as const
export function RequirementsForm({
  form,
  count,
  onCount,
}: {
  form: UseFormReturn<Requirements>
  count: number
  onCount: (count: number) => void
}) {
  return (
    <div className="space-y-5">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {fields.map((field) => (
          <div className="space-y-2" key={field.name}>
            <Label htmlFor={`low-angle-${field.name}`}>{field.label}</Label>
            <select
              id={`low-angle-${field.name}`}
              className="h-11 w-full rounded-xl border bg-background px-3 text-sm"
              {...form.register(field.name)}
            >
              {field.options.map(([value, label]) => (
                <option value={value} key={value}>
                  {label}
                </option>
              ))}
            </select>
          </div>
        ))}
        <div className="space-y-2">
          <Label htmlFor="low-angle-count">生成数量</Label>
          <select
            id="low-angle-count"
            value={count}
            onChange={(e) => onCount(Number(e.target.value))}
            className="h-11 w-full rounded-xl border bg-background px-3 text-sm"
          >
            {[1, 2, 3, 4].map((n) => (
              <option key={n} value={n}>
                {n} 张 · 独立生成
              </option>
            ))}
          </select>
        </div>
      </div>
      <div className="space-y-2">
        <Label htmlFor="low-angle-requirements">
          补充要求 <span className="font-normal text-muted-foreground">（可选）</span>
        </Label>
        <Textarea
          id="low-angle-requirements"
          rows={3}
          maxLength={2000}
          {...form.register('requirements')}
          placeholder="例如：模特穿红色西装，手持产品靠近镜头，保留包装文字清晰可读"
          className="rounded-xl"
        />
        <p className="text-xs text-muted-foreground">
          留空即可按默认方案拍摄，产品外观始终以你上传的图片为准。
        </p>
      </div>
      {Object.keys(form.formState.errors).length > 0 && (
        <p role="alert" className="text-sm text-destructive">
          请检查选项及补充要求长度。
        </p>
      )}
    </div>
  )
}
