import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { Loader2 } from 'lucide-react'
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
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { useCreateMember, useModelOptions } from '../hooks'
import type { TeamMember, TeamScope } from '../types'

const schema = z.object({
  name: z.string().trim().min(1, '请输入成员名称').max(100, '名称不能超过 100 字'),
  description: z.string().trim().min(1, '请输入职责说明').max(2000, '职责说明不能超过 2000 字'),
  systemPrompt: z.string().max(100000, '指令不能超过 100000 字'),
  model: z.string(),
})
type Values = z.infer<typeof schema>

function isClaudeOpus47(name: string) {
  return /claude[\s_-]*opus[\s_-]*4[.\s_-]*7/i.test(name)
}

export function MemberCreateSheet({
  scope,
  open,
  onOpenChange,
  onCreated,
}: {
  scope: TeamScope
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (member: TeamMember) => void
}) {
  const create = useCreateMember(scope)
  const models = useModelOptions(scope, open)
  const options = useMemo(
    () => (models.data ?? []).filter((option) => option.vision),
    [models.data]
  )
  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: '', description: '', systemPrompt: '', model: 'none' },
  })
  useEffect(() => {
    if (!open) return
    const preferred = options.find((option) => isClaudeOpus47(option.name))
    setValue('model', preferred ? String(preferred.ID) : 'none')
  }, [open, options, setValue])
  const selectedModel = watch('model')
  const submit = handleSubmit(async (values) => {
    try {
      const member = await create.mutateAsync({
        name: values.name.trim(),
        description: values.description.trim(),
        systemPrompt: values.systemPrompt,
        modelID: values.model === 'none' ? null : Number(values.model),
      })
      onCreated(member)
      reset()
      onOpenChange(false)
    } catch (error) {
      console.warn('[operations-analysis] 组员未添加，保留表单', error)
    }
  })
  return (
    <Sheet
      open={open}
      onOpenChange={(value) => {
        if (!create.isPending) onOpenChange(value)
      }}
    >
      <SheetContent className="w-full overflow-y-auto sm:w-[540px] sm:max-w-[540px]">
        <SheetHeader className="px-4">
          <SheetTitle>添加项目组员</SheetTitle>
          <SheetDescription>
            创建当前项目专属的 AI 组员。组长会根据职责说明把合适的任务交给它。
          </SheetDescription>
        </SheetHeader>
        <form className="flex flex-1 flex-col gap-5 px-4 pb-4" onSubmit={submit}>
          <div className="space-y-2">
            <Label htmlFor="member-name">成员名称</Label>
            <Input id="member-name" {...register('name')} placeholder="例如：价格策略分析" />
            {errors.name && (
              <p className="text-sm text-destructive" role="alert">
                {errors.name.message}
              </p>
            )}
          </div>
          <div className="space-y-2">
            <Label htmlFor="member-description">职责说明</Label>
            <Textarea
              id="member-description"
              {...register('description')}
              placeholder="说明它负责分析什么，以及组长何时应该把任务交给它。"
              className="min-h-28"
            />
            {errors.description && (
              <p className="text-sm text-destructive" role="alert">
                {errors.description.message}
              </p>
            )}
          </div>
          <div className="space-y-2">
            <Label htmlFor="member-model">分析模型</Label>
            <Select value={selectedModel} onValueChange={(value) => setValue('model', value)}>
              <SelectTrigger id="member-model" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="none">暂不选择，保存为草稿</SelectItem>
                {options.map((option) => (
                  <SelectItem key={option.ID} value={String(option.ID)}>
                    {option.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className="text-xs leading-5 text-muted-foreground">
              默认选择站内 Claude Opus 4.7；只显示支持图片分析的模型，无需填写 API Key。
            </p>
          </div>
          <div className="space-y-2">
            <Label htmlFor="member-instructions">智能体指令</Label>
            <Textarea
              id="member-instructions"
              {...register('systemPrompt')}
              placeholder="可先留空，之后在成员配置中补充提示词。"
              className="min-h-48 leading-7"
            />
            {errors.systemPrompt && (
              <p className="text-sm text-destructive" role="alert">
                {errors.systemPrompt.message}
              </p>
            )}
          </div>
          <div className="mt-auto flex justify-end gap-2 border-t pt-4">
            <Button
              type="button"
              variant="outline"
              disabled={create.isPending}
              onClick={() => onOpenChange(false)}
            >
              取消
            </Button>
            <Button type="submit" disabled={create.isPending}>
              {create.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}
              添加组员
            </Button>
          </div>
        </form>
      </SheetContent>
    </Sheet>
  )
}
