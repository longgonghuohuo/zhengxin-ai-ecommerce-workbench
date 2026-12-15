import type { UseFormReturn } from 'react-hook-form'
import type { Requirements } from './requirements'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
export function RequirementsForm({ form }: { form: UseFormReturn<Requirements> }) {
  const {
    register,
    formState: { errors },
  } = form
  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="sku-name">SKU 名称</Label>
        <Input
          id="sku-name"
          maxLength={120}
          placeholder="留空自动识别，如：紫色款 / 双瓶组合"
          {...register('name')}
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="sku-spec">规格或套装明细</Label>
        <Input
          id="sku-spec"
          maxLength={500}
          placeholder="如：500ml + 300ml；不清楚可留空"
          {...register('specification')}
        />
      </div>
      <div className="grid grid-cols-2 items-end gap-4">
        <div className="space-y-2">
          <Label htmlFor="sku-ratio">图片比例</Label>
          <select
            id="sku-ratio"
            className="h-9 w-full rounded-md border bg-background px-3 text-sm"
            {...register('aspectRatio')}
          >
            <option value="1:1">1:1 正方形</option>
            <option value="2:3">2:3 竖图</option>
            <option value="3:2">3:2 横图</option>
          </select>
        </div>
        <label className="flex h-9 items-center gap-2 text-sm">
          <input type="checkbox" {...register('includeText')} />
          添加简洁名称与规格
        </label>
      </div>
      <details className="rounded-lg border p-3">
        <summary className="cursor-pointer text-sm font-medium">更多要求（可选）</summary>
        <div className="mt-4 space-y-4">
          <div className="space-y-2">
            <Label htmlFor="sku-platform">目标平台</Label>
            <Input
              id="sku-platform"
              maxLength={80}
              {...register('platform')}
              placeholder="默认通用电商平台"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="sku-theme">节日或营销主题</Label>
            <Input
              id="sku-theme"
              maxLength={120}
              {...register('theme')}
              placeholder="默认日常销售主题"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="sku-style">视觉风格</Label>
            <Input
              id="sku-style"
              maxLength={300}
              {...register('style')}
              placeholder="自动匹配，可填写极简 / 品牌色等"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="sku-requirements">其他要求</Label>
            <Textarea
              id="sku-requirements"
              rows={3}
              maxLength={2000}
              {...register('requirements')}
              placeholder="补充布局、背景或需要保留的细节"
            />
          </div>
        </div>
      </details>
      {Object.keys(errors).length > 0 && (
        <p role="alert" className="text-sm text-destructive">
          请检查填写内容是否超过长度限制。
        </p>
      )}
    </div>
  )
}
