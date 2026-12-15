import { useEffect } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { useCreateProject, useUpdateProject } from '../hooks'
import type { AnalysisProject, BuiltinAnalystKey, TeamScope } from '../types'

const analysts: Array<{
  key: BuiltinAnalystKey
  name: string
  description: string
}> = [
  { key: 'market', name: '市场分析', description: '类目、竞品、流量与价格带' },
  { key: 'main_image', name: '主图分析', description: '商品主图与视觉卖点' },
  { key: 'detail', name: '详情分析', description: '详情页内容与信息结构' },
  { key: 'sku', name: 'SKU 分析', description: '规格、价格与选购信息' },
  { key: 'review', name: '评价分析', description: '用户反馈与购买顾虑' },
]
const defaultMemberKeys = analysts.map((analyst) => analyst.key)

const schema = z.object({
  name: z.string().trim().min(1, '请输入项目名称').max(100, '名称不能超过 100 字'),
  description: z.string().max(2000, '描述不能超过 2000 字'),
  memberKeys: z.array(z.enum(['market', 'main_image', 'detail', 'sku', 'review'])),
})
type Values = z.infer<typeof schema>
export function ProjectFormSheet({
  scope,
  project,
  open,
  onOpenChange,
  onCreated,
}: {
  scope: TeamScope
  project?: AnalysisProject
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (project: AnalysisProject) => void
}) {
  const create = useCreateProject(scope)
  const update = useUpdateProject(scope)
  const pending = create.isPending || update.isPending
  const {
    register,
    control,
    reset,
    handleSubmit,
    formState: { errors },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: '', description: '', memberKeys: defaultMemberKeys },
  })
  useEffect(() => {
    if (open)
      reset({
        name: project?.name ?? '',
        description: project?.description ?? '',
        memberKeys: defaultMemberKeys,
      })
  }, [open, project, reset])
  const submit = handleSubmit(async (values) => {
    try {
      if (project) {
        await update.mutateAsync({
          name: values.name,
          description: values.description,
          projectID: project.ID,
          status: project.status,
        })
      }
      else onCreated(await create.mutateAsync(values))
      onOpenChange(false)
    } catch (error) {
      console.warn('[operations-analysis] 项目未保存，保留表单', error)
    }
  })
  return (
    <Sheet
      open={open}
      onOpenChange={(value) => {
        if (!pending) onOpenChange(value)
      }}
    >
      <SheetContent className="w-full overflow-y-auto sm:w-[480px] sm:max-w-[480px]">
        <SheetHeader>
          <SheetTitle>{project ? '编辑项目' : '新建项目'}</SheetTitle>
          <SheetDescription>
            每个项目固定拥有一位组长，可按需选择分析员，资料与对话按项目管理。
          </SheetDescription>
        </SheetHeader>
        <form className="flex flex-1 flex-col gap-5 px-4 pb-4" onSubmit={submit}>
          <div className="space-y-2">
            <Label htmlFor="project-name">项目名称</Label>
            <Input
              id="project-name"
              placeholder="例如：洗发水新品上市"
              {...register('name')}
              disabled={pending}
            />
            {errors.name && (
              <p role="alert" className="text-sm text-destructive">
                {errors.name.message}
              </p>
            )}
          </div>
          <div className="space-y-2">
            <Label htmlFor="project-description">项目说明</Label>
            <Textarea
              id="project-description"
              placeholder="记录产品、目标或本次分析背景（可选）"
              {...register('description')}
              className="min-h-40"
              disabled={pending}
            />
            {errors.description && (
              <p role="alert" className="text-sm text-destructive">
                {errors.description.message}
              </p>
            )}
          </div>
          {!project && (
            <fieldset className="space-y-3 rounded-xl border p-4">
              <div>
                <legend className="text-sm font-medium">初始小组成员</legend>
                <p className="mt-1 text-xs leading-5 text-muted-foreground">
                  组长必选；分析员可按当前项目需要配置，后续仍可添加或移除。
                </p>
              </div>
              <label className="flex items-start gap-3 rounded-lg border bg-muted/20 p-3">
                <Checkbox aria-label="组长（必选）" checked disabled />
                <span>
                  <span className="block text-sm font-medium">组长（必选）</span>
                  <span className="mt-0.5 block text-xs text-muted-foreground">负责主对话、任务分配与结果汇总</span>
                </span>
              </label>
              <Controller
                name="memberKeys"
                control={control}
                render={({ field }) => (
                  <div className="grid gap-2 sm:grid-cols-2">
                    {analysts.map((analyst) => {
                      const checked = field.value.includes(analyst.key)
                      return (
                        <label
                          key={analyst.key}
                          className="flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors hover:bg-muted/30"
                        >
                          <Checkbox
                            aria-label={analyst.name}
                            checked={checked}
                            disabled={pending}
                            onCheckedChange={(next) =>
                              field.onChange(
                                next
                                  ? [...field.value, analyst.key]
                                  : field.value.filter((key) => key !== analyst.key)
                              )
                            }
                          />
                          <span className="min-w-0">
                            <span className="block text-sm font-medium">{analyst.name}</span>
                            <span className="mt-0.5 block text-xs leading-5 text-muted-foreground">
                              {analyst.description}
                            </span>
                          </span>
                        </label>
                      )
                    })}
                  </div>
                )}
              />
            </fieldset>
          )}
          <div className="mt-auto flex justify-end gap-2 border-t pt-4">
            <Button
              type="button"
              variant="outline"
              disabled={pending}
              onClick={() => onOpenChange(false)}
            >
              取消
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? '正在保存…' : project ? '保存项目' : '创建项目'}
            </Button>
          </div>
        </form>
      </SheetContent>
    </Sheet>
  )
}
