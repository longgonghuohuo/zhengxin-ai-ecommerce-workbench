import { startTransition, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import dayjs from 'dayjs'
import {
  ArrowRight,
  CheckCircle2,
  Clock3,
  History,
  Images,
  LoaderCircle,
  Plus,
  Sparkles,
  WandSparkles,
} from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { AssetSelector, ResultGallery } from '../components'
import {
  useCreateMainImageReplicatorTask,
  useMainImageReplicatorConfig,
  useMainImageReplicatorTask,
  useMainImageReplicatorTasks,
  useRetryMainImageReplicatorTask,
} from '../hooks'
import type { MainImageAssetSummary } from '../types'
import { MAIN_IMAGE_OUTPUT_COUNT, TASK_STATUS_META } from '../utils'

const fallbackLimits = { maxProductImages: 5, maxReferenceImages: 5 }

export const MainImageReplicatorPage = () => {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const rawTaskID = Number(searchParams.get('taskId'))
  const taskID = Number.isFinite(rawTaskID) && rawTaskID > 0 ? rawTaskID : null
  const [products, setProducts] = useState<MainImageAssetSummary[]>([])
  const [references, setReferences] = useState<MainImageAssetSummary[]>([])
  const [productDescription, setProductDescription] = useState('')
  const [styleInstruction, setStyleInstruction] = useState('')
  const configQuery = useMainImageReplicatorConfig()
  const taskQuery = useMainImageReplicatorTask(taskID)
  const recentQuery = useMainImageReplicatorTasks({ page: 1, pageSize: 4 })
  const createTask = useCreateMainImageReplicatorTask()
  const retryTask = useRetryMainImageReplicatorTask()

  const limits = configQuery.data ?? fallbackLimits
  const activeProducts = taskID ? (taskQuery.data?.products ?? []) : products
  const activeReferences = taskID ? (taskQuery.data?.references ?? []) : references
  const modelsReady =
    configQuery.data?.planningAvailable === true && configQuery.data?.generationAvailable === true
  const canSubmit =
    !taskID && products.length > 0 && references.length > 0 && modelsReady && !createTask.isPending

  const submit = async () => {
    if (products.length === 0 || references.length === 0) {
      toast.error('请至少上传 1 张产品图和 1 张爆款参考图')
      return
    }
    try {
      const task = await createTask.mutateAsync({
        productAssetIds: products.map((asset) => asset.ID),
        referenceAssetIds: references.map((asset) => asset.ID),
        productDescription: productDescription.trim(),
        styleInstruction: styleInstruction.trim(),
      })
      startTransition(() => setSearchParams({ taskId: String(task.ID) }))
    } catch (error) {
      console.warn('[main-image-replicator] create task rejected:', error)
    }
  }

  const resetWorkspace = () => {
    startTransition(() => setSearchParams({}))
    setProducts([])
    setReferences([])
    setProductDescription('')
    setStyleInstruction('')
  }

  return (
    <div className="w-full [--mir-cream:oklch(0.965_0.022_78)] [--mir-ink:oklch(0.22_0.018_48)] [--mir-orange:oklch(0.67_0.205_40)]">
      <div className="relative overflow-hidden rounded-[32px] bg-[var(--mir-cream)] p-4 text-stone-950 sm:p-7 lg:p-9 dark:bg-card dark:text-foreground">
        <div className="pointer-events-none absolute -top-32 -right-20 h-80 w-80 rounded-full bg-orange-400/20 blur-3xl" />
        <div className="pointer-events-none absolute top-64 -left-40 h-80 w-80 rounded-full bg-amber-200/35 blur-3xl" />
        <div className="pointer-events-none absolute inset-0 opacity-[0.045] [background-image:radial-gradient(#292524_1px,transparent_1px)] [background-size:18px_18px]" />

        <header className="relative flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
          <div>
            <div className="flex flex-wrap gap-2">
              <Badge className="rounded-full bg-stone-950 text-white hover:bg-stone-950">
                独立插件 · 角色按需授权
              </Badge>
              <Badge className="rounded-full bg-orange-600 text-white hover:bg-orange-600">
                固定输出 5 张
              </Badge>
            </div>
            <p className="mt-7 text-xs font-black tracking-[0.26em] text-orange-600">
              VISUAL REPLICATION
            </p>
            <h1 className="mt-2 max-w-5xl text-4xl leading-[1.05] font-black tracking-[-0.04em] sm:text-6xl lg:text-7xl">
              给一组产品图，
              <br />
              复刻一整套<span className="text-orange-600">爆款主图逻辑</span>
            </h1>
            <p className="mt-5 max-w-3xl text-base leading-7 text-stone-600 dark:text-muted-foreground">
              产品图负责商品真实性，参考图负责比例、镜头、构图与卖点层级。视觉模型先逐张拆解，再由图片模型按对应参考比例独立生成
              5 张主图。
            </p>
          </div>
          <div className="flex shrink-0 flex-wrap gap-2">
            <Button
              variant="outline"
              className="bg-white/70 dark:bg-background/50"
              onClick={() => navigate('/mainImageReplicator/history')}
            >
              <History className="mr-2 h-4 w-4" />
              我的生成记录
            </Button>
            {taskID && (
              <Button
                onClick={resetWorkspace}
                className="bg-stone-950 text-white hover:bg-stone-800"
              >
                <Plus className="mr-2 h-4 w-4" />
                新建一组
              </Button>
            )}
          </div>
        </header>

        <div className="relative mt-8 grid gap-3 sm:grid-cols-3">
          {[
            ['01', '上传商品真身', '1-5 张同款产品图'],
            ['02', '拆解爆款方法', '1-5 张自有参考图'],
            ['03', '生成完整图组', '5 个逐图对标方案'],
          ].map(([number, title, description], index) => (
            <div key={number} className="contents">
              <div className="flex items-center gap-3 rounded-2xl border border-white/80 bg-white/75 p-4 shadow-sm backdrop-blur dark:border-border dark:bg-background/45">
                <span className="text-xl font-black text-orange-600">{number}</span>
                <span>
                  <span className="block text-sm font-black">{title}</span>
                  <span className="text-muted-foreground mt-0.5 block text-xs">{description}</span>
                </span>
              </div>
              {index < 2 && <ArrowRight className="hidden" />}
            </div>
          ))}
        </div>

        {configQuery.data &&
          (!configQuery.data.planningAvailable || !configQuery.data.generationAvailable) && (
            <Alert className="relative mt-5 border-orange-300 bg-white/75 dark:bg-background/60">
              <Sparkles className="h-4 w-4" />
              <AlertTitle>生成模型尚未就绪</AlertTitle>
              <AlertDescription>
                {configQuery.data.planningUnavailableReason ||
                  configQuery.data.generationUnavailableReason}
              </AlertDescription>
            </Alert>
          )}

        {configQuery.isError && (
          <Alert variant="destructive" className="relative mt-5">
            <Sparkles className="h-4 w-4" />
            <AlertTitle>插件配置加载失败</AlertTitle>
            <AlertDescription>
              请检查该角色的插件 API 权限，或重启后端完成插件注册。
            </AlertDescription>
          </Alert>
        )}

        <div className="relative mt-7 grid gap-4 xl:grid-cols-2">
          <AssetSelector
            number="A"
            title="产品图片"
            description="上传同一个商品的正面、侧面或细节图，模型只从这里识别真实商品。"
            badge="商品真实性来源"
            assets={activeProducts}
            maxCount={limits.maxProductImages}
            tone="ink"
            disabled={taskID !== null}
            onChange={setProducts}
          />
          <AssetSelector
            number="B"
            title="爆款参考图"
            description="上传自家爆款或有权使用的参考图，逐张继承比例、镜头、构图与卖点布局。"
            badge="视觉方法来源"
            assets={activeReferences}
            maxCount={limits.maxReferenceImages}
            tone="orange"
            disabled={taskID !== null}
            onChange={setReferences}
          />
        </div>

        <div className="relative mt-5 grid gap-4 rounded-[26px] border border-white/80 bg-white/75 p-4 shadow-sm backdrop-blur sm:p-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_300px] dark:border-border dark:bg-background/45">
          <div>
            <label htmlFor="mir-product-description" className="text-sm font-black">
              商品真实信息 <span className="text-muted-foreground font-normal">（建议填写）</span>
            </label>
            <Textarea
              id="mir-product-description"
              value={taskID ? (taskQuery.data?.task.productDescription ?? '') : productDescription}
              onChange={(event) => setProductDescription(event.target.value)}
              disabled={taskID !== null}
              maxLength={2000}
              placeholder="品类、材质、适用人群、真实卖点；不要填写无法验证的参数。"
              className="mt-2 min-h-28 resize-none bg-white dark:bg-card"
            />
          </div>
          <div>
            <label htmlFor="mir-style-instruction" className="text-sm font-black">
              补充视觉要求 <span className="text-muted-foreground font-normal">（可选）</span>
            </label>
            <Textarea
              id="mir-style-instruction"
              value={taskID ? (taskQuery.data?.task.styleInstruction ?? '') : styleInstruction}
              onChange={(event) => setStyleInstruction(event.target.value)}
              disabled={taskID !== null}
              maxLength={1000}
              placeholder="例如：暖调居家场景、突出轻盈感、中文文字区留在左上方。"
              className="mt-2 min-h-28 resize-none bg-white dark:bg-card"
            />
          </div>
          <div className="flex flex-col justify-end rounded-2xl bg-stone-950 p-4 text-white">
            <div className="flex items-end justify-between">
              <span className="text-xs font-bold tracking-[0.16em] text-orange-300">OUTPUT</span>
              <span className="text-5xl font-black text-orange-500">5</span>
            </div>
            <p className="mt-1 text-sm font-bold">张差异化主图 · 一键整套输出</p>
            <Button
              size="lg"
              disabled={!canSubmit}
              onClick={() => void submit()}
              className="mt-4 h-13 rounded-xl bg-orange-600 text-white hover:bg-orange-500"
            >
              {createTask.isPending ? (
                <LoaderCircle className="mr-2 h-5 w-5 animate-spin" />
              ) : (
                <WandSparkles className="mr-2 h-5 w-5" />
              )}
              {taskID ? '任务已提交' : '开始生成 5 张主图'}
            </Button>
            <p className="mt-2 text-center text-[11px] text-stone-400">
              {configQuery.data
                ? `${configQuery.data.visionModel || '视觉模型'} + ${configQuery.data.imageModel || '图片模型'}`
                : '正在检查默认模型'}
            </p>
          </div>
        </div>

        <ResultGallery
          detail={taskQuery.data}
          isLoading={taskQuery.isLoading}
          isError={taskQuery.isError}
          retrying={retryTask.isPending}
          onRetry={() => taskID && retryTask.mutate(taskID)}
        />

        <section className="relative mt-10 border-t border-stone-300/70 pt-8 dark:border-border">
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <p className="text-xs font-black tracking-[0.2em] text-orange-600">RECENT RUNS</p>
              <h2 className="mt-1 text-2xl font-black tracking-tight">最近生成</h2>
            </div>
            <Button variant="ghost" onClick={() => navigate('/mainImageReplicator/history')}>
              查看全部记录
              <ArrowRight className="ml-2 h-4 w-4" />
            </Button>
          </div>
          <div className="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
            {(recentQuery.data?.list ?? []).map((task) => {
              const meta = TASK_STATUS_META[task.status]
              const running = ['queued', 'planning', 'generating'].includes(task.status)
              return (
                <button
                  key={task.ID}
                  type="button"
                  onClick={() =>
                    startTransition(() => setSearchParams({ taskId: String(task.ID) }))
                  }
                  className="flex items-center gap-3 rounded-2xl border bg-white/80 p-4 text-left transition hover:-translate-y-0.5 hover:shadow-md dark:bg-card"
                >
                  <span className="grid h-11 w-11 shrink-0 place-items-center rounded-xl bg-stone-950 text-white">
                    {task.status === 'succeeded' ? (
                      <CheckCircle2 className="h-5 w-5 text-emerald-400" />
                    ) : running ? (
                      <LoaderCircle className="h-5 w-5 animate-spin text-orange-400" />
                    ) : (
                      <Clock3 className="h-5 w-5" />
                    )}
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-black">任务 #{task.ID}</span>
                    <span className="text-muted-foreground mt-1 block text-xs">
                      {meta.label} · {task.resultCount}/{MAIN_IMAGE_OUTPUT_COUNT} 张 ·{' '}
                      {dayjs(task.CreatedAt).format('MM-DD HH:mm')}
                    </span>
                  </span>
                  <Images className="text-muted-foreground h-4 w-4" />
                </button>
              )
            })}
            {!recentQuery.isLoading && (recentQuery.data?.list ?? []).length === 0 && (
              <div className="text-muted-foreground col-span-full flex min-h-24 items-center justify-center rounded-2xl border border-dashed bg-white/40 text-sm dark:bg-card/30">
                暂无生成记录
              </div>
            )}
          </div>
        </section>
      </div>
    </div>
  )
}

export default MainImageReplicatorPage
