import { useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { useCreateSKU, useSKUConfig, useSKUIdentity, errorText } from '../hooks'
import {
  ProductInput,
  RequirementsForm,
  TaskResult,
  TaskHistory,
  defaultRequirements,
  requirementsSchema,
  compositionError,
} from '../components'
import type { Requirements } from '../components'
import type { SKUComponent, SKUTask } from '../types'
function Workspace() {
  const config = useSKUConfig()
  const create = useCreateSKU()
  const [items, setItems] = useState<SKUComponent[]>([])
  const [uploading, setUploading] = useState(false)
  const [taskId, setTaskId] = useState<number | null>(null)
  const [page, setPage] = useState(1)
  const form = useForm<Requirements>({
    resolver: zodResolver(requirementsSchema),
    defaultValues: defaultRequirements,
  })
  const submission = useRef<{ fingerprint: string; key: string } | null>(null)
  const submit = form.handleSubmit(async (values) => {
    const error = compositionError(items)
    if (error) {
      toast.error(error)
      return
    }
    const input = { ...values, components: items }
    const fingerprint = JSON.stringify(input)
    if (!submission.current || submission.current.fingerprint !== fingerprint)
      submission.current = { fingerprint, key: crypto.randomUUID() }
    try {
      const task = await create.mutateAsync({ ...input, requestKey: submission.current.key })
      setTaskId(task.ID)
      setPage(1)
      submission.current = null
    } catch (error) {
      console.warn('[sku-image-generator] submission failed', error)
    }
  })
  const reuse = (task: SKUTask) => {
    setItems(task.input.components.map((c) => ({ ...c })))
    form.reset({
      name: task.input.name,
      specification: task.input.specification,
      aspectRatio: task.input.aspectRatio,
      platform: task.input.platform,
      theme: task.input.theme,
      style: task.input.style,
      includeText: task.input.includeText,
      requirements: task.input.requirements,
    })
    submission.current = null
    toast.success('已载入原要求，可修改后点击生成')
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
  const invalid = compositionError(items)
  return (
    <div className="w-full space-y-8">
      <PageHeader
        title="SKU 图生成"
        description="上传产品图，一次生成一张清楚、准确的商品规格图。"
      />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(320px,0.8fr)_minmax(0,1.2fr)]">
        <form onSubmit={submit} className="space-y-5 rounded-xl border bg-card p-4 sm:p-5">
          <ProductInput
            items={items}
            onChange={setItems}
            disabled={create.isPending}
            onBusyChange={setUploading}
          />
          <div className="border-t pt-5">
            <RequirementsForm form={form} />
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
          {items.length > 0 && invalid && (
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
            {create.isPending ? '正在提交…' : '生成 1 张 SKU 图'}
          </Button>
          <p className="text-xs leading-relaxed text-muted-foreground">
            未填写的视觉要求会自动补齐；无法确认的商品规格不会自动编造。
          </p>
        </form>
        <TaskResult id={taskId} onReuse={reuse} />
      </div>
      <TaskHistory page={page} onPage={setPage} selected={taskId} onSelect={setTaskId} />
    </div>
  )
}
export function SKUImagePage() {
  const identity = useSKUIdentity()
  return <Workspace key={identity ?? 'anonymous'} />
}
export default SKUImagePage
