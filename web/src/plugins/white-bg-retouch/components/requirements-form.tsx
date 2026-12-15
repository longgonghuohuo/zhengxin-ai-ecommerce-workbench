import type { UseFormReturn } from 'react-hook-form'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import type { WhiteBgConfig } from '../types'
import { categoryLabels, categoryValues } from './requirements'
import type { Requirements } from './requirements'

export function RequirementsForm({
  form,
  categories,
}: {
  form: UseFormReturn<Requirements>
  categories?: WhiteBgConfig['categories']
}) {
  const {
    register,
    formState: { errors },
  } = form
  const options =
    categories?.length ? categories : categoryValues.map((v) => ({ value: v, label: categoryLabels[v] }))
  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="white-bg-category">商品品类</Label>
        <select
          id="white-bg-category"
          className="h-9 w-full rounded-md border bg-background px-3 text-sm"
          {...register('category')}
        >
          {options.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
        <p className="text-xs text-muted-foreground">
          品类决定精修侧重：珠宝强调火彩、鞋类强调鞋型、服装按平铺处理。拿不准选自动识别。
        </p>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div className="space-y-2">
          <Label htmlFor="white-bg-ratio">图片比例</Label>
          <select
            id="white-bg-ratio"
            className="h-9 w-full rounded-md border bg-background px-3 text-sm"
            {...register('aspectRatio')}
          >
            <option value="1:1">1:1 正方形</option>
            <option value="2:3">2:3 竖图</option>
            <option value="3:2">3:2 横图</option>
          </select>
        </div>
        <div className="space-y-2">
          <Label htmlFor="white-bg-shadow">阴影</Label>
          <select
            id="white-bg-shadow"
            className="h-9 w-full rounded-md border bg-background px-3 text-sm"
            {...register('shadow')}
          >
            <option value="none">无阴影（平台白底图标准）</option>
            <option value="soft">轻微接触投影</option>
          </select>
        </div>
      </div>
      <div className="space-y-2">
        <Label htmlFor="white-bg-requirements">补充要求（可选）</Label>
        <Textarea
          id="white-bg-requirements"
          rows={3}
          maxLength={2000}
          {...register('requirements')}
          placeholder="如：保留吊牌、把瓶盖拧正、去掉背景里的手"
        />
      </div>
      {Object.keys(errors).length > 0 && (
        <p role="alert" className="text-sm text-destructive">
          请检查填写内容是否超过长度限制。
        </p>
      )}
    </div>
  )
}
