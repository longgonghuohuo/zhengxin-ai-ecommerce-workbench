import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { useCopyProject } from '../hooks'
import type { AnalysisProject, TeamScope } from '../types'

const schema = z.object({
  name: z.string().trim().min(1, '请输入项目名称').max(100, '名称不能超过 100 字'),
  description: z.string().max(2000, '描述不能超过 2000 字'),
})

type Values = z.infer<typeof schema>

function defaultCopyName(name: string) {
  return `${Array.from(name).slice(0, 95).join('')} - 副本`
}

export function ProjectCopySheet({
  scope,
  source,
  open,
  onOpenChange,
  onCopied,
}: {
  scope: TeamScope
  source: AnalysisProject
  open: boolean
  onOpenChange: (open: boolean) => void
  onCopied: (project: AnalysisProject) => void
}) {
  const copy = useCopyProject(scope)
  const {
    register,
    reset,
    handleSubmit,
    formState: { errors },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: defaultCopyName(source.name), description: source.description },
  })

  useEffect(() => {
    if (open) {
      reset({ name: defaultCopyName(source.name), description: source.description })
    }
  }, [open, reset, source.description, source.name])

  const submit = handleSubmit(async (values) => {
    try {
      const project = await copy.mutateAsync({ sourceProjectID: source.ID, ...values })
      onCopied(project)
      onOpenChange(false)
    } catch (error) {
      console.warn('[operations-analysis] 项目副本未创建，保留表单', {
        sourceProjectID: source.ID,
        error,
      })
    }
  })

  return (
    <Sheet
      open={open}
      onOpenChange={(value) => {
        if (!copy.isPending) onOpenChange(value)
      }}
    >
      <SheetContent className="w-full overflow-y-auto sm:w-[480px] sm:max-w-[480px]">
        <SheetHeader>
          <SheetTitle>创建项目副本</SheetTitle>
          <SheetDescription>
            复制全部成员、提示词和模型配置，不复制聊天记录。
          </SheetDescription>
        </SheetHeader>
        <form className="flex flex-1 flex-col gap-5 px-4 pb-4" onSubmit={submit}>
          <div className="space-y-2">
            <Label htmlFor="copy-project-name">项目名称</Label>
            <Input
              id="copy-project-name"
              {...register('name')}
              disabled={copy.isPending}
            />
            {errors.name && (
              <p role="alert" className="text-sm text-destructive">
                {errors.name.message}
              </p>
            )}
          </div>
          <div className="space-y-2">
            <Label htmlFor="copy-project-description">项目说明</Label>
            <Textarea
              id="copy-project-description"
              {...register('description')}
              className="min-h-40"
              disabled={copy.isPending}
            />
            {errors.description && (
              <p role="alert" className="text-sm text-destructive">
                {errors.description.message}
              </p>
            )}
          </div>
          <div className="mt-auto flex justify-end gap-2 border-t pt-4">
            <Button
              type="button"
              variant="outline"
              disabled={copy.isPending}
              onClick={() => onOpenChange(false)}
            >
              取消
            </Button>
            <Button type="submit" disabled={copy.isPending}>
              {copy.isPending ? '正在复制…' : '创建副本'}
            </Button>
          </div>
        </form>
      </SheetContent>
    </Sheet>
  )
}
