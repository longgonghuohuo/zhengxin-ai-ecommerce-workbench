import { useEffect } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useFieldArray, useForm } from 'react-hook-form'
import { Plus, Save, Trash2 } from 'lucide-react'
import { z } from 'zod'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type {
  FissionPlan,
  FissionPlanTextRole,
  FissionPlanTextZone,
  UpdateFissionPlanBriefRequest,
} from '../types'

const ROLE_OPTIONS: Array<{ value: FissionPlanTextRole; label: string }> = [
  { value: 'brand', label: '品牌' },
  { value: 'title', label: '标题' },
  { value: 'subtitle', label: '辅助' },
  { value: 'benefit', label: '卖点' },
  { value: 'footer', label: '底栏' },
  { value: 'badge', label: '标签' },
]

const ZONE_OPTIONS: FissionPlanTextZone[] = [
  '左上',
  '右上',
  '顶部',
  '中部',
  '底部',
  '底部左',
  '底部右',
]

const textBlockSchema = z.object({
  role: z.enum(['brand', 'title', 'subtitle', 'benefit', 'footer', 'badge']),
  content: z
    .string()
    .trim()
    .min(1, '请填写文案')
    .refine((value) => !/[\r\n"“”「」『』]/.test(value), '文案不能包含换行或引号'),
  zone: z.enum(['左上', '右上', '顶部', '中部', '底部', '底部左', '底部右']),
})

const briefSchema = z
  .object({
    textBlocks: z.array(textBlockSchema).min(1, '至少保留一个文字块').max(8, '最多 8 个文字块'),
    sceneDesc: z.string().trim().min(1, '请填写场景与材质'),
    subjectDesc: z.string().trim().min(1, '请填写商品主体'),
    composition: z.string().trim().min(1, '请填写构图'),
    atmosphere: z.string().trim().min(1, '请填写光线与质感'),
  })
  .refine((value) => value.textBlocks.some((block) => block.role === 'title'), {
    path: ['textBlocks'],
    message: '至少需要一个标题文字块',
  })

type BriefFormValues = z.infer<typeof briefSchema>

interface PlanBriefEditorProps {
  plan: FissionPlan
  disabled?: boolean
  onSaveBrief: (input: UpdateFissionPlanBriefRequest) => Promise<unknown>
  onSaved?: () => void
}

const valuesFromPlan = (plan: FissionPlan): BriefFormValues => ({
  textBlocks: (plan.textBlocks ?? []).map((block) => ({ ...block })),
  sceneDesc: plan.sceneDesc,
  subjectDesc: plan.subjectDesc,
  composition: plan.composition,
  atmosphere: plan.atmosphere,
})

export const PlanBriefEditor = ({
  plan,
  disabled = false,
  onSaveBrief,
  onSaved,
}: PlanBriefEditorProps) => {
  const {
    control,
    formState: { errors, isSubmitting },
    handleSubmit,
    register,
    reset,
  } = useForm<BriefFormValues>({
    resolver: zodResolver(briefSchema),
    defaultValues: valuesFromPlan(plan),
  })
  const { fields, append, remove } = useFieldArray({ control, name: 'textBlocks' })

  useEffect(() => reset(valuesFromPlan(plan)), [plan, reset])

  const save = handleSubmit(async (values) => {
    try {
      await onSaveBrief({ planId: plan.ID, ...values })
      onSaved?.()
    } catch (error) {
      console.warn('[main-image-fission] save brief rejected:', plan.ID, error)
    }
  })

  return (
    <form className="flex min-h-0 flex-1 flex-col" onSubmit={(event) => void save(event)}>
      <div className="min-h-0 flex-1 space-y-6 overflow-y-auto px-4 pb-6">
        <section className="space-y-3">
          <div className="flex items-center justify-between gap-3">
            <div>
              <h3 className="text-sm font-medium">图上文字</h3>
              <p className="text-muted-foreground mt-1 text-xs">保留 1–8 个文字块，且至少包含一个标题。</p>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={disabled || fields.length >= 8}
              onClick={() => append({ role: 'benefit', content: '', zone: '底部左' })}
            >
              <Plus className="mr-2 size-4" />添加文字块
            </Button>
          </div>
          {fields.map((field, index) => (
            <div key={field.id} className="grid gap-3 rounded-xl border p-3 sm:grid-cols-[120px_1fr_120px_auto]">
              <div className="space-y-2">
                <Label htmlFor={`plan-${plan.ID}-role-${index}`}>角色</Label>
                <Controller
                  control={control}
                  name={`textBlocks.${index}.role`}
                  render={({ field: roleField }) => (
                    <Select disabled={disabled} value={roleField.value} onValueChange={roleField.onChange}>
                      <SelectTrigger id={`plan-${plan.ID}-role-${index}`} className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {ROLE_OPTIONS.map((option) => (
                          <SelectItem key={option.value} value={option.value}>{option.label}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor={`plan-${plan.ID}-content-${index}`}>文案</Label>
                <Input
                  id={`plan-${plan.ID}-content-${index}`}
                  disabled={disabled}
                  aria-invalid={Boolean(errors.textBlocks?.[index]?.content)}
                  {...register(`textBlocks.${index}.content`)}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor={`plan-${plan.ID}-zone-${index}`}>区域</Label>
                <Controller
                  control={control}
                  name={`textBlocks.${index}.zone`}
                  render={({ field: zoneField }) => (
                    <Select disabled={disabled} value={zoneField.value} onValueChange={zoneField.onChange}>
                      <SelectTrigger id={`plan-${plan.ID}-zone-${index}`} className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {ZONE_OPTIONS.map((zone) => <SelectItem key={zone} value={zone}>{zone}</SelectItem>)}
                      </SelectContent>
                    </Select>
                  )}
                />
              </div>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="self-end"
                aria-label={`删除文字块 ${index + 1}`}
                disabled={disabled || fields.length <= 1}
                onClick={() => remove(index)}
              >
                <Trash2 className="size-4" />
              </Button>
            </div>
          ))}
          {errors.textBlocks?.root?.message && (
            <p role="alert" className="text-destructive text-xs">{errors.textBlocks.root.message}</p>
          )}
        </section>

        <section className="grid gap-4 sm:grid-cols-2">
          {([
            ['sceneDesc', '场景与材质'],
            ['subjectDesc', '商品主体'],
            ['composition', '构图与视线'],
            ['atmosphere', '光线与质感'],
          ] as const).map(([name, label]) => (
            <div key={name} className="space-y-2">
              <Label htmlFor={`plan-${plan.ID}-${name}`}>{label}</Label>
              <Textarea
                id={`plan-${plan.ID}-${name}`}
                disabled={disabled}
                className="min-h-28 resize-y"
                aria-invalid={Boolean(errors[name])}
                {...register(name)}
              />
              {errors[name]?.message && <p role="alert" className="text-destructive text-xs">{errors[name].message}</p>}
            </div>
          ))}
        </section>

        <div className="space-y-2">
          <Label htmlFor={`plan-${plan.ID}-prompt`}>拼装后的生图提示词</Label>
          <Textarea
            id={`plan-${plan.ID}-prompt`}
            aria-label="拼装后的生图提示词"
            value={plan.imagePrompt}
            readOnly
            className="bg-muted/40 min-h-48 resize-y font-mono text-xs leading-6"
          />
          <p className="text-muted-foreground text-xs">提示词由服务端根据简报和规则包重新拼装，不支持直接修改。</p>
        </div>
      </div>

      <div className="flex justify-end border-t p-4">
        <Button type="submit" disabled={disabled || isSubmitting}>
          <Save className="mr-2 size-4" />{isSubmitting ? '保存中…' : '保存方案简报'}
        </Button>
      </div>
    </form>
  )
}
