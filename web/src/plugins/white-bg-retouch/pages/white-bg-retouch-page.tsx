import { useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { ShowcaseGallery } from '@/plugins/visual-showcase'
import { PLUGIN_KEY, errorText, useCreateWhiteBg, useWhiteBgConfig, useWhiteBgIdentity } from '../hooks'
import {
  ProductInput,
  RequirementsForm,
  TaskHistory,
  TaskResult,
  categoryLabel,
  defaultRequirements,
  inputError,
  requirementsSchema,
} from '../components'
import type { Requirements } from '../components'
import type { WhiteBgTask } from '../types'

function ShowcaseEmptyHint() {
  return (
    <div className="grid items-center gap-4 sm:grid-cols-[auto_1fr]">
      <div className="flex items-center gap-2" aria-hidden>
        <div className="grid size-16 place-items-center rounded-md bg-[radial-gradient(circle_at_30%_30%,#bcbcbc,#6b6b6b)]">
          <div className="size-7 rounded-sm bg-amber-700/80 shadow" />
        </div>
        <span className="text-muted-foreground">→</span>
        <div className="grid size-16 place-items-center rounded-md border bg-white">
          <div className="size-7 rounded-sm bg-amber-700 shadow-sm" />
        </div>
      </div>
      <p className="text-sm leading-relaxed text-muted-foreground">
        这里会展示真实任务的「实拍原图 → 纯白底精修图」对比。还没有案例：生成一张满意的结果后，
        超级管理员在结果区点「设为效果案例」即可展示给所有组织。
      </p>
    </div>
  )
}

function Workspace() {
  const config = useWhiteBgConfig()
  const create = useCreateWhiteBg()
  const [assetIds, setAssetIds] = useState<number[]>([])
  const [uploading, setUploading] = useState(false)
  const [taskId, setTaskId] = useState<number | null>(null)
  const [page, setPage] = useState(1)
  const form = useForm<Requirements>({
    resolver: zodResolver(requirementsSchema),
    defaultValues: defaultRequirements,
  })
  const submission = useRef<{ fingerprint: string; key: string } | null>(null)
  const submit = form.handleSubmit(async (values) => {
    const error = inputError(assetIds)
    if (error) {
      toast.error(error)
      return
    }
    const input = { ...values, assetIds }
    const fingerprint = JSON.stringify(input)
    if (!submission.current || submission.current.fingerprint !== fingerprint)
      submission.current = { fingerprint, key: crypto.randomUUID() }
    try {
      const task = await create.mutateAsync({ ...input, requestKey: submission.current.key })
      setTaskId(task.ID)
      setPage(1)
      submission.current = null
    } catch (error) {
      console.warn('[white-bg-retouch] submission failed', error)
    }
  })
  const reuse = (task: WhiteBgTask) => {
    setAssetIds([...(task.input.assetIds ?? [])])
    form.reset({
      category: task.input.category,
      aspectRatio: task.input.aspectRatio,
      shadow: task.input.shadow,
      requirements: task.input.requirements,
    })
    submission.current = null
    toast.success('已载入原要求，可修改后点击生成')
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
  const invalid = inputError(assetIds)
  return (
    <div className="w-full space-y-8">
      <PageHeader
        title="精修白底图"
        description="上传商品实拍图，一次生成一张纯白背景、无瑕疵的商业级精修图，并核对产品未被改动。"
      />
      <ShowcaseGallery
        pluginKey={PLUGIN_KEY}
        description="真实任务的实拍原图与白底成品对比，拖动分界线查看。"
        emptyHint={<ShowcaseEmptyHint />}
        categoryLabel={categoryLabel}
      />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(320px,0.8fr)_minmax(0,1.2fr)]">
        <form onSubmit={submit} className="space-y-5 rounded-xl border bg-card p-4 sm:p-5">
          <ProductInput
            assetIds={assetIds}
            onChange={setAssetIds}
            disabled={create.isPending}
            onBusyChange={setUploading}
          />
          <div className="border-t pt-5">
            <RequirementsForm form={form} categories={config.data?.categories} />
          </div>
          {config.isLoading ? (
            <p className="text-xs text-muted-foreground">正在检查生图服务…</p>
          ) : config.isError ? (
            <div role="alert" className="text-sm text-destructive">
              {errorText(config.error)}
              <Button type="button" variant="ghost" onClick={() => void config.refetch()}>
                重新检查
              </Button>
            </div>
          ) : !config.data?.available ? (
            <div role="alert" className="text-sm text-destructive">
              {config.data?.reason || '生图服务暂不可用'}
              <Button type="button" variant="ghost" onClick={() => void config.refetch()}>
                重新检查
              </Button>
            </div>
          ) : null}
          {assetIds.length > 0 && invalid && (
            <p role="alert" className="text-sm text-destructive">
              {invalid}
            </p>
          )}
          <Button
            type="submit"
            className="w-full"
            disabled={!!invalid || uploading || create.isPending || !config.data?.available}
          >
            <Sparkles className="mr-2 size-4" />
            {create.isPending ? '正在提交…' : '生成 1 张白底精修图'}
          </Button>
          <p className="text-xs leading-relaxed text-muted-foreground">
            只清除瑕疵、优化光影和背景，不会重新设计产品；无法确认的文字或细节会标为待核对。
          </p>
        </form>
        <TaskResult id={taskId} onReuse={reuse} />
      </div>
      <TaskHistory page={page} onPage={setPage} selected={taskId} onSelect={setTaskId} />
    </div>
  )
}
export function WhiteBgRetouchPage() {
  const identity = useWhiteBgIdentity()
  return <Workspace key={identity ?? 'anonymous'} />
}
export default WhiteBgRetouchPage
