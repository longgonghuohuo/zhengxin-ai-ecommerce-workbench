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
import { AssetSelector, ResultGallery, SceneSelector } from '../components'
import {
  useCreateBuyerShowPhotographerTask,
  useBuyerShowPhotographerConfig,
  useBuyerShowPhotographerTask,
  useBuyerShowPhotographerTasks,
  useRetryBuyerShowPhotographerTask,
} from '../hooks'
import type { BuyerShowAssetSummary, BuyerShowScene } from '../types'
import {
  BUYER_SHOW_OUTPUT_COUNT,
  FALLBACK_SCENE_OPTIONS,
  getSceneLabel,
  TASK_STATUS_META,
} from '../utils'

const FALLBACK_MAX_PRODUCT_IMAGES = 5

export const BuyerShowPhotographerPage = () => {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const rawTaskID = Number(searchParams.get('taskId'))
  const taskID = Number.isFinite(rawTaskID) && rawTaskID > 0 ? rawTaskID : null
  const [products, setProducts] = useState<BuyerShowAssetSummary[]>([])
  const [scene, setScene] = useState<BuyerShowScene>('home_lifestyle')
  const [productDescription, setProductDescription] = useState('')
  const [styleInstruction, setStyleInstruction] = useState('')
  const configQuery = useBuyerShowPhotographerConfig()
  const taskQuery = useBuyerShowPhotographerTask(taskID)
  const recentQuery = useBuyerShowPhotographerTasks({ page: 1, pageSize: 4 })
  const createTask = useCreateBuyerShowPhotographerTask()
  const retryTask = useRetryBuyerShowPhotographerTask()

  const maxProductImages = configQuery.data?.maxProductImages ?? FALLBACK_MAX_PRODUCT_IMAGES
  const outputCount = configQuery.data?.outputCount ?? BUYER_SHOW_OUTPUT_COUNT
  const sceneOptions = configQuery.data?.scenes?.length
    ? configQuery.data.scenes
    : FALLBACK_SCENE_OPTIONS
  const activeProducts = taskID ? (taskQuery.data?.products ?? []) : products
  const activeScene = taskID ? taskQuery.data?.task.scene : scene
  const modelsReady = configQuery.data?.generationAvailable === true
  const canSubmit = !taskID && products.length > 0 && modelsReady && !createTask.isPending

  const submit = async () => {
    if (products.length === 0) {
      toast.error('请至少上传 1 张商品图')
      return
    }
    try {
      const task = await createTask.mutateAsync({
        productAssetIds: products.map((asset) => asset.ID),
        scene,
        productDescription: productDescription.trim(),
        styleInstruction: styleInstruction.trim(),
      })
      startTransition(() => setSearchParams({ taskId: String(task.ID) }))
    } catch (error) {
      console.warn('[buyer-show-photographer] create task rejected:', error)
    }
  }

  const resetWorkspace = () => {
    startTransition(() => setSearchParams({}))
    setProducts([])
    setScene('home_lifestyle')
    setProductDescription('')
    setStyleInstruction('')
  }

  return (
    <div className="w-full [--bsp-cream:oklch(0.965_0.022_78)] [--bsp-ink:oklch(0.22_0.018_48)] [--bsp-orange:oklch(0.67_0.205_40)]">
      <div className="relative overflow-hidden rounded-[32px] bg-[var(--bsp-cream)] p-4 text-stone-950 sm:p-7 lg:p-9 dark:bg-card dark:text-foreground">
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
                固定输出 {outputCount} 张
              </Badge>
            </div>
            <p className="mt-7 text-xs font-black tracking-[0.26em] text-orange-600">
              BUYER SHOW STUDIO
            </p>
            <h1 className="mt-2 max-w-5xl text-4xl leading-[1.05] font-black tracking-[-0.04em] sm:text-6xl lg:text-7xl">
              给一组商品图，
              <br />
              生成一组<span className="text-orange-600">真实买家秀</span>
            </h1>
            <p className="mt-5 max-w-3xl text-base leading-7 text-stone-600 dark:text-muted-foreground">
              商品图是唯一真实性来源。选定一个拍摄场景后，系统按生活方式全景、手持展示、使用细节和自然随拍四个镜头角色，生成
              {outputCount} 张可直接使用的买家秀成品图。
            </p>
          </div>
          <div className="flex shrink-0 flex-wrap gap-2">
            <Button
              variant="outline"
              className="bg-white/70 dark:bg-background/50"
              onClick={() => navigate('/buyerShowPhotographer/history')}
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
            ['01', '上传商品真身', `1-${maxProductImages} 张同款商品图`],
            ['02', '选择拍摄场景', '决定人物、环境与光线语境'],
            ['03', '生成完整图组', `${outputCount} 个差异化买家秀镜头`],
          ].map(([number, title, description]) => (
            <div
              key={number}
              className="flex items-center gap-3 rounded-2xl border border-white/80 bg-white/75 p-4 shadow-sm backdrop-blur dark:border-border dark:bg-background/45"
            >
              <span className="text-xl font-black text-orange-600">{number}</span>
              <span>
                <span className="block text-sm font-black">{title}</span>
                <span className="text-muted-foreground mt-0.5 block text-xs">{description}</span>
              </span>
            </div>
          ))}
        </div>

        {configQuery.data && !configQuery.data.generationAvailable && (
          <Alert className="relative mt-5 border-orange-300 bg-white/75 dark:bg-background/60">
            <Sparkles className="h-4 w-4" />
            <AlertTitle>生成模型尚未就绪</AlertTitle>
            <AlertDescription>{configQuery.data.generationUnavailableReason}</AlertDescription>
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

        <div className="relative mt-7 grid gap-4">
          <AssetSelector
            number="A"
            title="商品图片"
            description="上传同一个商品的正面、侧面或细节图，模型只从这里识别真实商品。"
            badge="商品真实性来源"
            assets={activeProducts}
            maxCount={maxProductImages}
            tone="ink"
            disabled={taskID !== null}
            onChange={setProducts}
          />
        </div>

        <div className="relative mt-5">
          <SceneSelector
            number="B"
            options={sceneOptions}
            value={activeScene}
            disabled={taskID !== null}
            onChange={setScene}
          />
        </div>

        <div className="relative mt-5 grid gap-4 rounded-[26px] border border-white/80 bg-white/75 p-4 shadow-sm backdrop-blur sm:p-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_300px] dark:border-border dark:bg-background/45">
          <div>
            <label htmlFor="bsp-product-description" className="text-sm font-black">
              商品真实信息 <span className="text-muted-foreground font-normal">（建议填写）</span>
            </label>
            <Textarea
              id="bsp-product-description"
              value={taskID ? (taskQuery.data?.task.productDescription ?? '') : productDescription}
              onChange={(event) => setProductDescription(event.target.value)}
              disabled={taskID !== null}
              maxLength={2000}
              placeholder="品类、材质、适用人群、真实卖点；不要填写无法验证的参数。"
              className="mt-2 min-h-28 resize-none bg-white dark:bg-card"
            />
          </div>
          <div>
            <label htmlFor="bsp-style-instruction" className="text-sm font-black">
              补充拍摄要求 <span className="text-muted-foreground font-normal">（可选）</span>
            </label>
            <Textarea
              id="bsp-style-instruction"
              value={taskID ? (taskQuery.data?.task.styleInstruction ?? '') : styleInstruction}
              onChange={(event) => setStyleInstruction(event.target.value)}
              disabled={taskID !== null}
              maxLength={1000}
              placeholder="例如：暖调傍晚光线、镜头再近一点、画面里只出现手部。"
              className="mt-2 min-h-28 resize-none bg-white dark:bg-card"
            />
          </div>
          <div className="flex flex-col justify-end rounded-2xl bg-stone-950 p-4 text-white">
            <div className="flex items-end justify-between">
              <span className="text-xs font-bold tracking-[0.16em] text-orange-300">OUTPUT</span>
              <span className="text-5xl font-black text-orange-500">{outputCount}</span>
            </div>
            <p className="mt-1 text-sm font-bold">
              张{getSceneLabel(activeScene)}买家秀 · 一键整套输出
            </p>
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
              {taskID ? '任务已提交' : `生成 ${outputCount} 张买家秀`}
            </Button>
            <p className="mt-2 text-center text-[11px] text-stone-400">
              {configQuery.data
                ? configQuery.data.imageModel || '尚未配置默认图片模型'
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
            <Button variant="ghost" onClick={() => navigate('/buyerShowPhotographer/history')}>
              查看全部记录
              <ArrowRight className="ml-2 h-4 w-4" />
            </Button>
          </div>
          <div className="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
            {(recentQuery.data?.list ?? []).map((task) => {
              const meta = TASK_STATUS_META[task.status]
              const running = ['queued', 'generating'].includes(task.status)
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
                    <span className="block truncate text-sm font-black">
                      任务 #{task.ID} · {getSceneLabel(task.scene)}
                    </span>
                    <span className="text-muted-foreground mt-1 block text-xs">
                      {meta.label} · {task.resultCount}/{task.outputCount} 张 ·{' '}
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

export default BuyerShowPhotographerPage
