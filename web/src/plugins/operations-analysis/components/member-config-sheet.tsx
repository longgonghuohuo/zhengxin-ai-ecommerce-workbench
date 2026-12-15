import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { Loader2 } from 'lucide-react'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useMemberConfig, useModelOptions, useSaveMemberConfig } from '../hooks'
import type { TeamMember, TeamScope } from '../types'

const schema = z.object({
  systemPrompt: z.string().max(100000, '指令不能超过 100000 字'),
  model: z.string(),
})
type Values = z.infer<typeof schema>
export function MemberConfigSheet({
  scope,
  member,
  open,
  onOpenChange,
}: {
  scope: TeamScope
  member: TeamMember
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const config = useMemberConfig(scope, member.memberKey, open)
  const models = useModelOptions(scope, open)
  const save = useSaveMemberConfig(scope, member.agentUUID)
  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors, isDirty },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { systemPrompt: '', model: 'none' },
  })
  useEffect(() => {
    if (open && config.data)
      reset({
        systemPrompt: config.data.systemPrompt,
        model: config.data.modelID ? String(config.data.modelID) : 'none',
      })
  }, [open, config.data, reset])
  const options = (models.data ?? []).filter((option) => !member.requiresVision || option.vision)
  const selected = watch('model')
  const missingSelected =
    selected !== 'none' && !options.some((option) => String(option.ID) === selected)
  const submit = handleSubmit(async (values) => {
    try {
      await save.mutateAsync({
        memberKey: member.memberKey,
        systemPrompt: values.systemPrompt,
        modelID: values.model === 'none' ? null : Number(values.model),
      })
      onOpenChange(false)
    } catch (error) {
      console.warn('[operations-analysis] 配置未保存，保留编辑内容', error)
    }
  })
  return (
    <Sheet
      open={open}
      onOpenChange={(value) => {
        if (!save.isPending) onOpenChange(value)
      }}
    >
      <SheetContent className="w-full sm:w-[540px] sm:max-w-[540px]">
        <SheetHeader className="px-4">
          <SheetTitle>{member.name} · 配置指令</SheetTitle>
          <SheetDescription>
            {member.memberKey === 'leader'
              ? '组长已内置任务协调流程。专属业务指令可先留空，之后补充。'
              : '保存你为这位分析员准备的指令。留空时保持待配置状态。'}
          </SheetDescription>
        </SheetHeader>
        {config.isPending ? (
          <div className="px-4 text-sm text-muted-foreground" role="status">
            正在读取配置…
          </div>
        ) : config.isError ? (
          <div className="space-y-3 px-4" role="alert">
            <p>配置读取失败，请重试。</p>
            <Button variant="outline" onClick={() => void config.refetch()}>
              重新读取
            </Button>
          </div>
        ) : (
          <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col gap-5 px-4 pb-4">
            <div className="space-y-2">
              <Label htmlFor="analysis-model">分析模型</Label>
              <Select
                value={selected}
                onValueChange={(value) => setValue('model', value, { shouldDirty: true })}
                disabled={save.isPending || models.isPending}
              >
                <SelectTrigger id="analysis-model" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">暂不选择，保存为草稿</SelectItem>
                  {missingSelected && (
                    <SelectItem value={selected} disabled>
                      当前模型不可用，请重新选择
                    </SelectItem>
                  )}
                  {options.map((option) => (
                    <SelectItem key={option.ID} value={String(option.ID)}>
                      {option.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <p className="text-xs leading-5 text-muted-foreground">
                {member.requiresVision
                  ? '使用站内已接入的视觉模型，支持图片分析。'
                  : '使用站内已接入的对话模型。'}{' '}
                无需填写 API Key。
              </p>
              {models.isError && (
                <div className="text-sm" role="alert">
                  模型列表读取失败。
                  <Button type="button" variant="link" onClick={() => void models.refetch()}>
                    重试
                  </Button>
                </div>
              )}
              {!models.isPending && !models.isError && options.length === 0 && (
                <p className="text-sm text-muted-foreground">
                  暂无可选模型，可先保存指令，再由管理员配置模型管理。
                </p>
              )}
            </div>
            <div className="flex min-h-0 flex-1 flex-col gap-2">
              <Label htmlFor="analysis-instructions">智能体指令</Label>
              <Textarea
                id="analysis-instructions"
                {...register('systemPrompt')}
                placeholder="在这里粘贴你准备的提示词…"
                className="min-h-60 flex-1 resize-none leading-7"
                disabled={save.isPending}
              />
              {errors.systemPrompt && (
                <p className="text-sm text-destructive" role="alert">
                  {errors.systemPrompt.message}
                </p>
              )}
              <p className="text-xs text-muted-foreground">
                只影响当前项目的{member.name}，其他项目与成员的指令保持独立。
              </p>
            </div>
            <div className="flex justify-end gap-2 border-t pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={save.isPending}
              >
                取消
              </Button>
              <Button type="submit" disabled={save.isPending || !isDirty}>
                {save.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}保存配置
              </Button>
            </div>
          </form>
        )}
      </SheetContent>
    </Sheet>
  )
}
