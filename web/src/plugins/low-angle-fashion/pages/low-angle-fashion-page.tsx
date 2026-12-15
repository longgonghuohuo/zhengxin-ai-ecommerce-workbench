import { useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { History, Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { errorText, useCreateLowAngle, useLowAngleConfig, useLowAngleIdentity } from '../hooks'
import {
  ProductInput,
  RequirementsForm,
  TaskHistory,
  TaskResult,
  defaultRequirements,
  inputError,
  requirementsSchema,
} from '../components'
import { ExampleGallery } from '../components/example-gallery'
import type { Requirements } from '../components'
import type { LowAngleTask } from '../types'

function Workspace() {
  const config = useLowAngleConfig()
  const create = useCreateLowAngle()
  const [assetIds, setAssetIds] = useState<number[]>([])
  const [uploading, setUploading] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [count, setCount] = useState(1)
  const [taskIds, setTaskIds] = useState<number[]>([])
  const [page, setPage] = useState(1)
  const [batchError, setBatchError] = useState('')
  const form = useForm<Requirements>({
    resolver: zodResolver(requirementsSchema),
    defaultValues: defaultRequirements,
  })
  // Stable per-slot keys survive ambiguous network failures; retry cannot duplicate successful slots.
  const submission = useRef<{
    fingerprint: string
    key: string
    completed: Map<number, number>
  } | null>(null)
  const submitLock = useRef(false)
  const submit = form.handleSubmit(async (values) => {
    if (submitLock.current || uploading || !config.data?.available) return
    const invalid = inputError(assetIds)
    if (invalid) {
      toast.error(invalid)
      return
    }
    submitLock.current = true
    setSubmitting(true)
    setBatchError('')
    const input = { ...values, assetIds: [...assetIds] }
    const fingerprint = JSON.stringify({ input, count })
    if (!submission.current || submission.current.fingerprint !== fingerprint)
      submission.current = { fingerprint, key: crypto.randomUUID(), completed: new Map() }
    const batch = submission.current
    let failures = 0
    try {
      for (let i = 0; i < count; i++) {
        if (batch.completed.has(i)) continue
        try {
          const task = await create.mutateAsync({ ...input, requestKey: `${batch.key}-${i}` })
          batch.completed.set(i, task.ID)
          setTaskIds([...batch.completed.values()])
          setPage(1)
        } catch (error) {
          console.warn('[low-angle-fashion] batch slot submission failed', i, error)
          failures++
        }
      }
      if (failures)
        setBatchError(
          `已提交 ${batch.completed.size}/${count} 张，${failures} 张提交失败。再次点击生成可继续提交，已提交项不会重复创建。`
        )
      else submission.current = null
    } finally {
      submitLock.current = false
      setSubmitting(false)
    }
  })
  const reuse = (task: LowAngleTask) => {
    if (submitLock.current || uploading) return
    setAssetIds([...(task.input.assetIds ?? [])])
    form.reset({ ...defaultRequirements, ...task.input })
    setCount(1)
    submission.current = null
    setBatchError('')
    toast.success('已载入原要求，可修改后生成')
    document.getElementById('low-angle-form')?.scrollIntoView({ behavior: 'smooth' })
  }
  const invalid = inputError(assetIds)
  return (
    <div className="w-full min-w-0 space-y-8">
      <section className="relative overflow-hidden rounded-[32px] bg-gradient-to-br from-amber-50 via-orange-50/70 to-orange-100/80 p-5 text-stone-950 sm:p-8 xl:p-10 dark:from-stone-900 dark:via-stone-900 dark:to-stone-800 dark:text-stone-100">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex flex-wrap gap-2 text-xs font-semibold">
            <span className="rounded-full bg-stone-900 px-3 py-1 text-white dark:bg-stone-100 dark:text-stone-900">
              独立插件 · 角色按需授权
            </span>
            <span className="rounded-full bg-orange-600 px-3 py-1 text-white">
              低角度 · 时尚广告
            </span>
          </div>
          <Button
            variant="outline"
            onClick={() =>
              document.getElementById('low-angle-history')?.scrollIntoView({ behavior: 'smooth' })
            }
            className="rounded-xl bg-card/80"
          >
            <History className="mr-2 size-4" />
            我的生成记录
          </Button>
        </div>
        <p className="mt-9 text-xs font-semibold tracking-[0.24em] text-orange-600 dark:text-orange-400">
          LOW ANGLE FASHION
        </p>
        <h1
          className="mt-3 text-[clamp(2.3rem,4.7vw,5rem)] font-black leading-[1.12] tracking-tight"
          style={{ fontFamily: '"Noto Serif SC", "Songti SC", serif' }}
        >
          上传一张产品图，
          <br />
          让产品成为<span className="text-orange-600 dark:text-orange-400">镜头主角</span>
        </h1>
        <p className="mt-6 max-w-3xl text-sm leading-7 text-stone-600 sm:text-base dark:text-stone-300">
          低机位仰拍，放大近景张力。产品靠近镜头，模特姿态舒展，在纯白影棚中拍出鲜明的时尚广告感。
        </p>
        <ol className="mt-8 grid gap-3 md:grid-cols-3">
          {[
            ['01', '上传真实产品', '1–4 张同款产品图'],
            ['02', '设定时尚表达', '模特、服装与拍摄姿态'],
            ['03', '生成广告照片', '独立出图，逐张核对与下载'],
          ].map(([n, title, sub]) => (
            <li
              key={n}
              className="flex items-center gap-4 rounded-2xl border border-white/70 bg-white/85 p-5 shadow-sm dark:border-stone-700 dark:bg-stone-800"
            >
              <span className="text-xl font-semibold text-orange-600 dark:text-orange-400">
                {n}
              </span>
              <div>
                <p className="font-semibold">{title}</p>
                <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">{sub}</p>
              </div>
            </li>
          ))}
        </ol>
        <form
          id="low-angle-form"
          onSubmit={submit}
          className="mt-6 grid items-stretch gap-5 lg:grid-cols-2"
        >
          <fieldset
            disabled={submitting}
            className="min-w-0 space-y-5 rounded-[28px] border bg-card p-5 text-card-foreground sm:p-7"
          >
            <legend className="sr-only">产品图片</legend>
            <div className="flex items-center gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-full bg-stone-900 font-semibold text-white">
                A
              </span>
              <div>
                <h2 className="text-xl font-semibold">上传商品真身</h2>
                <p className="mt-1 text-xs text-muted-foreground">产品外观与细节的唯一依据</p>
              </div>
            </div>
            <ProductInput
              assetIds={assetIds}
              onChange={setAssetIds}
              disabled={submitting}
              onBusyChange={setUploading}
            />
            <p className="text-xs leading-6 text-muted-foreground">
              建议上传清晰的正面、侧面与标签细节。示例只展示摄影方法，不会作为你的商品参考。
            </p>
          </fieldset>
          <fieldset
            disabled={submitting}
            className="min-w-0 space-y-5 rounded-[28px] border bg-card p-5 text-card-foreground sm:p-7"
          >
            <legend className="sr-only">摄影设置</legend>
            <div className="flex items-center gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-full bg-orange-600 font-semibold text-white">
                B
              </span>
              <div>
                <h2 className="text-xl font-semibold">定义广告气质</h2>
                <p className="mt-1 text-xs text-muted-foreground">
                  低角度、白色影棚与产品保真默认开启
                </p>
              </div>
            </div>
            <RequirementsForm form={form} count={count} onCount={setCount} />
            {config.isLoading ? (
              <Skeleton className="h-8 w-full" />
            ) : config.isError || !config.data?.available ? (
              <div role="alert" className="text-sm text-destructive">
                {config.isError
                  ? errorText(config.error)
                  : config.data?.reason || '生图服务暂不可用'}
                <Button type="button" variant="ghost" onClick={() => void config.refetch()}>
                  重新检查
                </Button>
              </div>
            ) : null}
            {batchError && (
              <p role="alert" className="text-sm text-destructive">
                {batchError}
              </p>
            )}
            <Button
              type="submit"
              disabled={!!invalid || uploading || submitting || !config.data?.available}
              className="h-12 w-full rounded-xl bg-orange-600 text-white hover:bg-orange-700"
            >
              <Sparkles className="mr-2 size-4" />
              {submitting ? '正在提交任务…' : `生成 ${count} 张时尚广告照片`}
            </Button>
            <p className="text-xs leading-5 text-muted-foreground">
              AI 会改变摄影角度与场景。生成后请对照原图核对商品结构、文字及持握细节。
            </p>
          </fieldset>
        </form>
      </section>
      <ExampleGallery />
      <section aria-label="本次生成结果" className="space-y-4">
        {taskIds.length ? (
          taskIds.map((id) => <TaskResult key={id} id={id} onReuse={reuse} />)
        ) : (
          <TaskResult id={null} onReuse={reuse} />
        )}
      </section>
      <div id="low-angle-history">
        <TaskHistory
          page={page}
          onPage={setPage}
          selected={taskIds.length === 1 ? taskIds[0] : null}
          onSelect={(id) => setTaskIds([id])}
        />
      </div>
    </div>
  )
}
export function LowAngleFashionPage() {
  const identity = useLowAngleIdentity()
  return <Workspace key={identity ?? 'anonymous'} />
}
export default LowAngleFashionPage
