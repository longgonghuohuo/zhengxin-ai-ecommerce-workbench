import { startTransition, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { AlertCircle, ChevronDown, Clock3, History, LoaderCircle, Plus, Trash2, WandSparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { PageHeader } from '@/components/ui/page-header'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { AnalysisPanel, CopyOptionsForm, PlanCard, RetryTaskControls, SourceImageCard } from '../components'
import {
  useCreateFissionPlans,
  useCreateFissionTask,
  useDeleteFissionTask,
  useFissionConfig,
  useFissionTask,
  useFissionTasks,
  useGenerateAllFissionPlans,
  useGenerateFissionPlan,
  useRetryFissionPlan,
  useRetryFissionTask,
  useUpdateFissionPlanBrief,
} from '../hooks'
import type { FissionAssetSummary, FissionCopyOptions } from '../types'
import { EMPTY_FISSION_COPY_OPTIONS } from '../types'
import { FISSION_PAGE_DESCRIPTION, FISSION_PROCESSING_BANNER, getSourceAssetsError, getPlanRequestError, isTaskPolling, selectBatchGeneratablePlans, TASK_STATUS_LABELS } from '../utils'

const readTaskId = (value: string | null) => {
  const id = Number(value)
  return Number.isInteger(id) && id > 0 ? id : null
}

export const MainImageFissionPage = () => {
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [searchParams, setSearchParams] = useSearchParams()
  const taskId = readTaskId(searchParams.get('taskId'))
  const [product, setProduct] = useState<FissionAssetSummary | null>(null)
  const [reference, setReference] = useState<FissionAssetSummary | null>(null)
  const [spokesperson, setSpokesperson] = useState<FissionAssetSummary | null>(null)
  const [signature, setSignature] = useState<FissionAssetSummary | null>(null)
  const [analysisModelId, setAnalysisModelId] = useState<number | null>(null)
  const [rulePackId, setRulePackId] = useState('buv-xiaolvni')
  const [direction, setDirection] = useState('')
  const [count, setCount] = useState(3)
  const [copyOptions, setCopyOptions] = useState<FissionCopyOptions>(EMPTY_FISSION_COPY_OPTIONS)

  const configQuery = useFissionConfig()
  const taskQuery = useFissionTask(taskId)
  const recentQuery = useFissionTasks({ page: 1, pageSize: 8 })
  const createTask = useCreateFissionTask()
  const createPlans = useCreateFissionPlans()
  const updateBrief = useUpdateFissionPlanBrief()
  const generatePlan = useGenerateFissionPlan()
  const generateAll = useGenerateAllFissionPlans()
  const retryTask = useRetryFissionTask()
  const retryPlan = useRetryFissionPlan()
  const deleteTask = useDeleteFissionTask()

  const config = configQuery.data
  const detail = taskQuery.data
  const selectedAnalysisId = analysisModelId ?? config?.analysisModelId
  const sourceError = getSourceAssetsError(product?.ID, reference?.ID, spokesperson?.ID, signature?.ID)
  const legacyReferencePlan = Boolean(detail?.task.rulePack === 'buv-xiaolvni' && config?.promptVersion && detail.task.promptVersion !== config.promptVersion)
  const incompleteLegacyGroup = Boolean(detail?.spokesperson) !== Boolean(detail?.spokespersonSignature)
  const selectedPack = useMemo(
    () => config?.rulePacks.find((pack) => pack.id === (detail?.task.rulePack || rulePackId)),
    [config?.rulePacks, detail?.task.rulePack, rulePackId]
  )

  useEffect(() => {
    if (!config?.rulePacks.length || detail) return
    const nextPack = config.rulePacks.find((pack) => pack.id === rulePackId) ?? config.rulePacks[0]
    if (nextPack.id !== rulePackId) setRulePackId(nextPack.id)
    if (!nextPack.directions.some((item) => item.id === direction)) setDirection(nextPack.directions[0]?.id ?? '')
    if (!config.planCounts.includes(count)) setCount(config.planCounts[0] ?? 3)
  }, [config, count, detail, direction, rulePackId])

  useEffect(() => {
    if (!detail) return
    setRulePackId(detail.task.rulePack)
    setDirection(selectedPack?.directions.some((item) => item.id === detail.task.direction) ? detail.task.direction : selectedPack?.directions[0]?.id || '')
    setCount(detail.task.planCount || 3)
    setCopyOptions({ ...EMPTY_FISSION_COPY_OPTIONS, ...(detail.task.copyOptions ?? {}) })
  }, [detail, selectedPack?.directions])

  const openTask = (id: number) => startTransition(() => setSearchParams({ taskId: String(id) }))
  const reset = () => {
    startTransition(() => setSearchParams({}))
    setProduct(null)
    setReference(null)
    setSpokesperson(null)
    setSignature(null)
    setAnalysisModelId(null)
    setRulePackId(config?.rulePacks[0]?.id ?? 'buv-xiaolvni')
    setDirection(config?.rulePacks[0]?.directions[0]?.id ?? '')
    setCount(config?.planCounts[0] ?? 3)
    setCopyOptions(EMPTY_FISSION_COPY_OPTIONS)
  }

  const submitAnalysis = async () => {
    if (sourceError || !product || !reference) {
      toast.error(sourceError || '请选择产品与参考素材')
      return
    }
    try {
      const task = await createTask.mutateAsync({
        productAssetId: product.ID,
        referenceAssetId: reference.ID,
        spokespersonAssetId: spokesperson?.ID,
        spokespersonSignatureAssetId: signature?.ID,
        analysisModelId: selectedAnalysisId,
        rulePack: rulePackId,
      })
      openTask(task.ID)
    } catch (error) {
      console.warn('[main-image-fission] create task rejected:', error)
    }
  }

  const submitPlans = async () => {
    if (!taskId) return
    const error = getPlanRequestError(selectedPack, direction, count)
    if (error) {
      toast.error(error)
      return
    }
    const replace = (detail?.plans.length ?? 0) > 0
    if (replace) {
      const ok = await confirm({
        title: '替换现有方案',
        description: `将按「${selectedPack?.directions.find((item) => item.id === direction)?.label}」重新生成 ${count} 个方案；旧方案记录会替换，素材库图片保留。`,
      })
      if (!ok) return
    }
    try {
      await createPlans.mutateAsync({ taskId, direction, count, copyOptions })
    } catch (error) {
      console.warn('[main-image-fission] create plans rejected:', error)
    }
  }

  const removeTask = async () => {
    if (!taskId || !detail) return
    const ok = await confirm({
      title: `删除任务 #${detail.task.ID}`,
      description: '任务与方案记录会删除；企业素材库里的输入图和结果图会保留。',
      variant: 'destructive',
    })
    if (!ok) return
    try {
      await deleteTask.mutateAsync(taskId)
      reset()
    } catch (error) {
      console.warn('[main-image-fission] delete task rejected:', taskId, error)
    }
  }

  const mutationBusy = updateBrief.isPending || generatePlan.isPending || retryPlan.isPending || generateAll.isPending
  const eligiblePlans = selectBatchGeneratablePlans(detail?.plans ?? [])
  const taskActive = detail ? isTaskPolling(detail.task.status) : false
  const canExpand = detail && !incompleteLegacyGroup && ['analysis_ready', 'plans_ready', 'completed', 'failed'].includes(detail.task.status)

  return (
    <div className="w-full space-y-4">
      <PageHeader title="BUV 小绿泥参考图裂变" description={FISSION_PAGE_DESCRIPTION}>
        {taskId && <Button variant="outline" onClick={reset}><Plus className="mr-2 h-4 w-4" />新建任务</Button>}
        {detail && !taskActive && <Button variant="ghost" disabled={deleteTask.isPending} onClick={() => void removeTask()}><Trash2 className="mr-2 h-4 w-4" />删除记录</Button>}
      </PageHeader>

      {(configQuery.isError || taskQuery.isError) && (
        <Alert variant="destructive"><AlertCircle className="h-4 w-4" /><AlertTitle>插件数据加载失败</AlertTitle><AlertDescription>请检查菜单/API 权限，或重启后端完成插件初始化。</AlertDescription><Button variant="outline" size="sm" className="mt-3" onClick={() => { void configQuery.refetch(); if (taskId) void taskQuery.refetch() }}>重试</Button></Alert>
      )}
      {config && (!config.analysisAvailable || !config.generationAvailable) && (
        <Alert><AlertCircle className="h-4 w-4" /><AlertTitle>模型配置尚未完整</AlertTitle><AlertDescription>{config.analysisUnavailableReason || config.generationUnavailableReason}</AlertDescription></Alert>
      )}

      {configQuery.isLoading ? (
        <div className="grid gap-4 xl:grid-cols-3"><Skeleton className="h-64 rounded-2xl" /><Skeleton className="h-64 rounded-2xl" /><Skeleton className="h-64 rounded-2xl" /></div>
      ) : !taskId ? (
        <>
          <div className="bg-muted/30 rounded-xl px-4 py-3 text-sm"><p className="font-medium">以参考图为准，保留 BUV 产品真实外观</p><p className="text-muted-foreground mt-1 text-xs leading-5">代言素材可选；未上传且参考图无代言人时，正常生成无代言人主图。已上传的画像与姓名签名每张必用，并沿用完整参考格式。</p></div>
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            <SourceImageCard title="产品白底图" description="上传清晰的产品图，用于保留商品外观。" asset={product} required onChange={setProduct} />
            <SourceImageCard title="爆款参考图" description="上传想借鉴的主图，参考构图、场景、材质和卖点表达。" asset={reference} required onChange={setReference} />
            <SourceImageCard title="代言人人物画像" description="可选；上传后每张必用。透明底 PNG 最适合融入主图，人物与姿势不变。" asset={spokesperson} onChange={setSpokesperson} />
            <SourceImageCard title="代言人签名" description="与画像配套，可不上传。上传后每张必用，姓名与签名完整保留。" asset={signature} onChange={setSignature} />
          </div>
          {spokesperson && signature && <p className="text-muted-foreground text-sm">原图锁定已启用：每张主图都使用这组人物与完整姓名签名，沿用参考格式排版。</p>}
          {sourceError && product && reference && <p role="alert" className="text-destructive text-sm">{sourceError}</p>}
          <section className="grid gap-4 rounded-2xl border p-4 md:grid-cols-2">
            <div><label id="analysis-model-label" className="text-sm font-medium">分析与方案模型</label><Select value={selectedAnalysisId ? String(selectedAnalysisId) : ''} onValueChange={(value) => setAnalysisModelId(Number(value))}><SelectTrigger aria-labelledby="analysis-model-label" className="mt-2 w-full"><SelectValue placeholder="选择 Claude 或 GPT" /></SelectTrigger><SelectContent>{(config?.analysisModels ?? []).map((model) => <SelectItem key={model.id} value={String(model.id)}>{model.displayName || model.name}</SelectItem>)}</SelectContent></Select><p className="text-muted-foreground mt-2 text-xs">参考图拆解和方案生成使用同一模型。</p></div>
            <div><p className="text-sm font-medium">出图模型</p><p className="mt-3 text-sm">{config?.generationModel || '等待配置 GPT Image'}</p><p className="text-muted-foreground mt-2 text-xs">GPT Image 多参考图编辑，模型与密钥由后台统一管理。</p></div>
          </section>
          <Card><CardContent className="flex flex-col gap-4 pt-6 lg:flex-row lg:items-center lg:justify-between"><div><p className="font-medium">开始拆解参考爆款图</p><p className="text-muted-foreground mt-1 text-sm">拆解完成后，选择方向即可生成主图方案。</p></div><Button size="lg" disabled={Boolean(sourceError) || !selectedAnalysisId || config?.analysisAvailable !== true || createTask.isPending} onClick={() => void submitAnalysis()}>{createTask.isPending ? <LoaderCircle className="mr-2 h-5 w-5 animate-spin" /> : <WandSparkles className="mr-2 h-5 w-5" />}开始拆解参考图</Button></CardContent></Card>
        </>
      ) : taskQuery.isLoading || !detail ? (
        <div className="grid gap-4 xl:grid-cols-[minmax(300px,0.7fr)_minmax(0,1.3fr)]"><Skeleton className="h-72 rounded-2xl" /><Skeleton className="h-72 rounded-2xl" /></div>
      ) : (
        <>
          <section className="rounded-xl border px-4 py-3"><div className="flex flex-wrap items-start justify-between gap-4"><div><p className="text-sm font-medium">任务 #{detail.task.ID} · {TASK_STATUS_LABELS[detail.task.status]}</p><p className="text-muted-foreground mt-1 text-xs">规则包：{selectedPack?.name || detail.task.rulePack} · 视觉模型：{detail.task.visionModelName || config?.analysisModel || '待调用'} · 图片模型：{detail.task.imageModelName || config?.generationModel || '待调用'}</p></div><Badge variant={detail.task.status === 'failed' ? 'destructive' : 'secondary'}>{TASK_STATUS_LABELS[detail.task.status]}</Badge></div>{taskActive && <div className="text-muted-foreground mt-6 flex items-center gap-3 text-sm"><LoaderCircle className="h-5 w-5 animate-spin" />{FISSION_PROCESSING_BANNER}</div>}{detail.task.status === 'failed' && <div className="mt-5"><p className="text-destructive text-sm">{detail.task.errorMessage}</p><RetryTaskControls key={`${detail.task.ID}-${detail.task.visionModelId}`} currentModelName={detail.task.visionModelName} models={config?.analysisModels ?? []} disabled={retryTask.isPending || incompleteLegacyGroup} onRetry={(analysisModelId) => retryTask.mutate({ id: detail.task.ID, analysisModelId })} /></div>}</section>
          <div className="bg-card flex flex-wrap gap-x-6 gap-y-3 rounded-2xl border px-4 py-3" aria-label="本次使用的素材">
            {([
              ['产品白底图', detail.product], ['爆款参考图', detail.reference],
              ['代言人画像', detail.spokesperson], ['代言人签名', detail.spokespersonSignature],
            ] as const).filter(([, asset]) => asset).map(([label, asset]) => asset && (
              <div key={label} className="flex min-w-0 items-center gap-3"><AuthImage assetId={asset.ID} alt={label} className="bg-muted size-12 rounded-lg object-contain" /><div><p className="text-xs font-medium">{label}</p><p className="text-muted-foreground mt-1 max-w-32 truncate text-xs">{asset.name || asset.originalFilename}</p></div></div>
            ))}
          </div>
          {detail.spokesperson && detail.spokespersonSignature && <div className="bg-muted/40 rounded-xl px-4 py-3 text-sm"><p className="font-medium">原图锁定 · 肖像与签名</p><p className="text-muted-foreground mt-1 text-xs leading-5">每张主图都保留上传的原始肖像、姓名与签名；沿用参考格式，检查比例、边距和商品避让后合成。</p>{detail.plans.some(({ plan, generated }) => generated && plan.assetLockVersion !== 'original-reviewed-v1') && <p className="text-muted-foreground mt-1 text-xs">当前仍有旧版成图；需点击对应方案的「重新生成」应用原图锁定。</p>}</div>}
          {incompleteLegacyGroup && <Alert><AlertCircle className="h-4 w-4" /><AlertTitle>此历史任务缺少签名素材</AlertTitle><AlertDescription>可以继续查看已有结果；生成新版方案或图片请新建任务，补齐人物画像和签名。</AlertDescription></Alert>}
          {legacyReferencePlan && <Alert><AlertCircle className="h-4 w-4" /><AlertTitle>此任务需要更新参考图与排版规范</AlertTitle><AlertDescription>展开下方裂变设置并点击“重新扩展”，将按参考图更新构图、场景、卖点和文字避让，再生成新方案。已有图片保留，可继续查看和保存。</AlertDescription></Alert>}
          {detail.plans.length > 0 && (
            <section className="space-y-4"><div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between"><div><h2 className="text-xl font-semibold">主图方案</h2><p className="text-muted-foreground mt-1 text-sm">点击图片查看大图，满意后直接保存。</p></div><Button variant="outline" disabled={legacyReferencePlan || mutationBusy || incompleteLegacyGroup || eligiblePlans.length === 0 || config?.generationAvailable !== true} onClick={() => generateAll.mutate(detail.task.ID)}>{generateAll.isPending ? <LoaderCircle className="mr-2 h-4 w-4 animate-spin" /> : <WandSparkles className="mr-2 h-4 w-4" />}生成待出图方案（{eligiblePlans.length}）</Button></div><div className="grid items-start gap-4 md:grid-cols-2 xl:grid-cols-3">{detail.plans.map((item) => <PlanCard key={item.plan.ID} item={item} generationAvailable={config?.generationAvailable === true && !incompleteLegacyGroup && !legacyReferencePlan} busy={mutationBusy || taskActive || incompleteLegacyGroup || detail.task.status === 'failed'} onSaveBrief={(input) => updateBrief.mutateAsync(input)} onGenerate={(planId) => generatePlan.mutateAsync(planId)} onRetry={(planId) => retryPlan.mutateAsync(planId)} />)}</div></section>
          )}
          {detail.task.analysis?.formula && <AnalysisPanel analysis={detail.task.analysis} />}
          {canExpand && selectedPack && (
            <details key={`settings-${detail.task.ID}-${detail.plans.length > 0}`} open={detail.plans.length === 0 || legacyReferencePlan} className="group bg-card rounded-2xl border p-4">
              <summary className="flex cursor-pointer list-none items-center justify-between text-sm font-medium [&::-webkit-details-marker]:hidden">{detail.plans.length ? '调整裂变方向与数量' : '选择裂变方向'}<ChevronDown className="size-4 transition-transform group-open:rotate-180" /></summary>
              <section className="mt-4"><div className="flex flex-col gap-4 xl:flex-row xl:items-end xl:justify-between"><div><h2 className="font-semibold">裂变设置</h2><p className="text-muted-foreground mt-1 text-sm">参考原图的构图、场景、材质和卖点逻辑，生成 3–5 个方案进行比较。</p></div><div className="flex flex-wrap gap-2"><Select value={direction} onValueChange={setDirection}><SelectTrigger className="w-52"><SelectValue placeholder="选择裂变方向" /></SelectTrigger><SelectContent>{selectedPack.directions.map((item) => <SelectItem key={item.id} value={item.id}>{item.label}</SelectItem>)}</SelectContent></Select><Select value={String(count)} onValueChange={(value) => setCount(Number(value))}><SelectTrigger className="w-32"><SelectValue /></SelectTrigger><SelectContent>{(config?.planCounts ?? [3, 4, 5]).map((value) => <SelectItem key={value} value={String(value)}>{value} 个方案</SelectItem>)}</SelectContent></Select><Button disabled={createPlans.isPending || taskActive} onClick={() => void submitPlans()}>{createPlans.isPending ? <LoaderCircle className="mr-2 h-4 w-4 animate-spin" /> : <WandSparkles className="mr-2 h-4 w-4" />}{detail.plans.length || legacyReferencePlan ? '重新扩展' : '生成方案'}</Button></div></div></section>
              <CopyOptionsForm pack={selectedPack} value={copyOptions} disabled={taskActive} onChange={setCopyOptions} />
            </details>
          )}

        </>
      )}

      <section className="border-t pt-5"><div className="flex items-center justify-between gap-3"><div><h2 className="font-semibold">最近任务</h2><p className="text-muted-foreground mt-1 text-sm">打开历史任务可恢复拆解、方案、校验和生成结果。</p></div><History className="text-muted-foreground h-5 w-5" /></div>{recentQuery.isLoading ? <div className="mt-4 grid gap-3 md:grid-cols-2 xl:grid-cols-4">{Array.from({ length: 4 }).map((_, index) => <Skeleton key={index} className="h-20 rounded-xl" />)}</div> : recentQuery.isError ? <div className="py-10 text-center"><AlertCircle className="text-destructive/60 mx-auto h-7 w-7" /><p className="mt-2 text-sm">历史任务加载失败</p><Button variant="outline" size="sm" className="mt-3" onClick={() => void recentQuery.refetch()}>重试</Button></div> : (recentQuery.data?.list ?? []).length === 0 ? <div className="text-muted-foreground py-10 text-center text-sm">还没有任务。选择产品白底图和爆款参考图即可开始。</div> : <div className="mt-4 grid gap-3 md:grid-cols-2 xl:grid-cols-4">{(recentQuery.data?.list ?? []).map((task) => <button key={task.ID} type="button" onClick={() => openTask(task.ID)} className="bg-card flex items-center gap-3 rounded-xl border p-4 text-left transition-colors hover:bg-muted"><span className="bg-muted grid h-10 w-10 shrink-0 place-items-center rounded-lg">{isTaskPolling(task.status) ? <LoaderCircle className="h-5 w-5 animate-spin" /> : <Clock3 className="h-5 w-5" />}</span><span className="min-w-0"><span className="block truncate text-sm font-medium">任务 #{task.ID}</span><span className="text-muted-foreground mt-1 block text-xs">{TASK_STATUS_LABELS[task.status]} · {task.planCount || 0} 个方案</span></span></button>)}</div>}</section>
      <ConfirmDialog />
    </div>
  )
}

export default MainImageFissionPage
