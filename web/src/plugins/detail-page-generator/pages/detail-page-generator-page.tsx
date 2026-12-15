import { startTransition, useLayoutEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { LoaderCircle, Plus, WandSparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { getErrorMessage } from '@/lib/http-error'
import {
  AssetUploadCard,
  GenerationResults,
  GenerationSettings,
  ModeSwitcher,
  ModuleSelector,
  ProductSetSelector,
} from '../components'
import {
  useCreateDetailPageTask,
  useDetailPageGeneratorConfig,
  useDetailPageIdentity,
  useDetailPageTask,
  useDetailPageTasks,
  useGenerateSellingPoints,
  useRetryDetailPageResult,
  useRetryDetailPageTask,
} from '../hooks'
import type {
  DetailPageAssetSummary,
  DetailPageTaskMode,
  ProductSetItem,
  ProductSetRole,
} from '../types'
import {
  buildGenerationRequest,
  deriveTaskStatusLabel,
  getProductSetValidationError,
} from '../utils'

const APPAREL_MODULES = ['hero', 'detail_closeup', 'size_spec', 'ingredient']
const APPAREL_PROMPT =
  '保持同一件服饰的版型、颜色、花纹、面料纹理与装饰细节。尺码、面料成分、功能和工艺仅采用我提供的真实信息，未提供时不生成具体数值或承诺。'
interface DetailPageGeneratorPageProps {
  initialMode?: DetailPageTaskMode
  lockedMode?: boolean
  apparelPreset?: boolean
}

export const DetailPageGeneratorPage = ({
  initialMode = 'reference',
  lockedMode = false,
  apparelPreset = false,
}: DetailPageGeneratorPageProps) => {
  const identity = useDetailPageIdentity()
  const [searchParams, setSearchParams] = useSearchParams()
  const rawTaskId = Number(searchParams.get('taskId'))
  const taskId = Number.isInteger(rawTaskId) && rawTaskId > 0 ? rawTaskId : null
  const [products, setProducts] = useState<DetailPageAssetSummary[]>([])
  const [references, setReferences] = useState<DetailPageAssetSummary[]>([])
  const [prompt, setPrompt] = useState(apparelPreset ? APPAREL_PROMPT : '')
  const [mode, setMode] = useState<DetailPageTaskMode>(initialMode)
  const [platform, setPlatform] = useState('')
  const [language, setLanguage] = useState('')
  const [sellingPoints, setSellingPoints] = useState('')
  const [moduleCodes, setModuleCodes] = useState<string[] | null>(null)
  const [productSetItems, setProductSetItems] = useState<ProductSetItem[] | null>(null)
  const configQuery = useDetailPageGeneratorConfig()
  const config = configQuery.data
  const taskQuery = useDetailPageTask(taskId)
  const activeMode = taskId ? (taskQuery.data?.task.mode ?? initialMode) : mode
  const recentQuery = useDetailPageTasks({
    page: 1,
    pageSize: 6,
    mode: lockedMode ? initialMode : mode,
  })
  const createTask = useCreateDetailPageTask()
  const retryTask = useRetryDetailPageTask()
  const retryResult = useRetryDetailPageResult()
  const draftSellingPoints = useGenerateSellingPoints()
  const isSetMode = activeMode === 'product_set'
  const isStructured = activeMode !== 'reference'
  const readOnly = taskId !== null
  const canGenerate = config?.generationAvailable === true && !configQuery.isError
  const editDisabled = readOnly || !canGenerate || createTask.isPending
  const activeProducts = taskId ? (taskQuery.data?.products ?? []) : products
  const activeReferences = taskId ? (taskQuery.data?.references ?? []) : references
  const effectivePlatform = platform || config?.platforms[0]?.code || ''
  const effectiveLanguage = language || config?.languages[0]?.code || ''
  const selectedModules =
    moduleCodes ??
    (apparelPreset
      ? APPAREL_MODULES.filter((code) => config?.modules.some((item) => item.code === code))
      : [])
  const selectedSet =
    productSetItems ??
    (config?.productSetRoles ?? []).map((role) => ({ code: role.code as ProductSetRole, count: 1 }))
  const maxTotal = config?.maxProductSetImages ?? 8
  const maxPerRole = config?.maxProductSetPerRole ?? 3
  const setValidation = getProductSetValidationError(selectedSet, maxTotal, maxPerRole)
  const historySet: ProductSetItem[] = []
  for (const item of taskQuery.data?.results ?? []) {
    const found = historySet.find((role) => role.code === item.result.moduleCode)
    if (found) found.count += 1
    else historySet.push({ code: item.result.moduleCode as ProductSetRole, count: 1 })
  }
  const activeSet = readOnly ? historySet : selectedSet
  const activeModuleCodes = readOnly
    ? (taskQuery.data?.results ?? []).map((item) => item.result.moduleCode).filter(Boolean)
    : selectedModules
  const count = isSetMode
    ? activeSet.reduce((sum, item) => sum + item.count, 0)
    : isStructured
      ? activeModuleCodes.length
      : activeReferences.length
  const canSubmit =
    !editDisabled &&
    products.length > 0 &&
    (isStructured
      ? effectivePlatform !== '' &&
        effectiveLanguage !== '' &&
        (isSetMode ? !setValidation : selectedModules.length > 0)
      : references.length > 0)
  const title = isSetMode ? '服饰商品套图' : isStructured ? '服饰详情页' : '详情页参考复刻'
  // A response may arrive after the user edits the product or opens another task.
  // Keep the exact committed draft context, including edits that are later reverted.
  const draftContextKey = JSON.stringify({
    identity,
    taskId,
    mode: activeMode,
    productAssetIds: products.map((asset) => asset.ID),
    platform: effectivePlatform,
    language: effectiveLanguage,
    sellingPoints,
    prompt,
    canGenerate,
  })
  const draftContext = useRef<object | null>(null)
  useLayoutEffect(() => {
    draftContext.current = { key: draftContextKey }
    return () => {
      draftContext.current = null
    }
  }, [draftContextKey])

  const submit = () => {
    if (!canSubmit) {
      toast.error(isSetMode && setValidation ? setValidation : '请检查产品图与生成配置')
      return
    }
    createTask.mutate(
      buildGenerationRequest({
        mode: activeMode,
        productAssetIds: products.map((asset) => asset.ID),
        referenceAssetIds: references.map((asset) => asset.ID),
        prompt: prompt.trim(),
        platform: effectivePlatform,
        language: effectiveLanguage,
        sellingPoints: sellingPoints.trim(),
        moduleCodes: selectedModules,
        productSetItems: selectedSet,
      }),
      { onSuccess: (task) => startTransition(() => setSearchParams({ taskId: String(task.ID) })) }
    )
  }
  const resetWorkspace = () => {
    startTransition(() => setSearchParams({}))
    setMode(lockedMode ? initialMode : mode)
    setProducts([])
    setReferences([])
    setPrompt(apparelPreset ? APPAREL_PROMPT : '')
    setSellingPoints('')
    setModuleCodes(null)
    setProductSetItems(null)
  }
  const draft = () => {
    if (editDisabled || draftSellingPoints.isPending || products.length === 0 || !isStructured)
      return
    const requestedContext = draftContext.current
    draftSellingPoints.mutate(
      {
        mode: isSetMode ? 'product_set' : 'module',
        productAssetIds: products.map((asset) => asset.ID),
        platform: effectivePlatform,
        language: effectiveLanguage,
        hint: sellingPoints.trim().slice(0, 500),
      },
      {
        onSuccess: (value) => {
          if (requestedContext === null || draftContext.current !== requestedContext) {
            toast.info('商品或要求已变更，本次 AI 帮写未覆盖当前内容')
            return
          }
          setSellingPoints(value)
          toast.success('卖点已生成，可继续编辑')
        },
      }
    )
  }
  const toggleModule = (code: string) => {
    if (editDisabled) return
    setModuleCodes(
      selectedModules.includes(code)
        ? selectedModules.filter((item) => item !== code)
        : selectedModules.length < (config?.maxModules ?? 8)
          ? [...selectedModules, code]
          : selectedModules
    )
  }

  return (
    <div className="w-full space-y-5 [--dpg-teal:var(--primary)] [--dpg-gold:var(--muted-foreground)] [--dpg-paper:var(--background)]">
      <PageHeader
        title={title}
        description={
          isSetMode
            ? '上传同一件服饰，按白底、场景、细节和卖点组织一组商品图。'
            : isStructured
              ? '选好详情模块，围绕商品真实卖点、面料与尺码组织详情图。'
              : '上传产品图和参考详情页，每张参考对应生成一张产品版详情图。'
        }
      >
        {readOnly && (
          <Button variant="outline" onClick={resetWorkspace}>
            <Plus className="mr-2 h-4 w-4" />
            新建一组
          </Button>
        )}
      </PageHeader>
      {configQuery.isError ? (
        <Alert variant="destructive">
          <AlertTitle>生成配置加载失败</AlertTitle>
          <AlertDescription>
            {getErrorMessage(configQuery.error)}
            <Button variant="outline" onClick={() => void configQuery.refetch()}>
              重试
            </Button>
          </AlertDescription>
        </Alert>
      ) : (
        config &&
        !config.generationAvailable && (
          <Alert>
            <AlertTitle>图片模型尚未就绪</AlertTitle>
            <AlertDescription>
              {config.generationUnavailableReason || '请联系管理员检查图片模型配置。'}
            </AlertDescription>
          </Alert>
        )
      )}
      {!lockedMode && <ModeSwitcher value={activeMode} onChange={setMode} disabled={readOnly} />}
      {configQuery.isLoading ? (
        <Skeleton className="h-72 w-full" />
      ) : (
        <>
          <div className={isStructured ? 'grid gap-4' : 'grid gap-4 lg:grid-cols-2'}>
            <AssetUploadCard
              index={1}
              title="我的产品图"
              description="上传同一件产品的多角度图片，保留真实结构、颜色与材质。"
              badge="同一产品 · 多角度"
              assets={activeProducts}
              maxCount={config?.maxProductImages ?? 6}
              tone="teal"
              disabled={editDisabled}
              onChange={setProducts}
            />
            {!isStructured && (
              <AssetUploadCard
                index={2}
                title="参考详情页"
                description="每张参考图生成一张对应的新详情页。"
                badge="参考构图与版式"
                assets={activeReferences}
                maxCount={config?.maxReferenceImages ?? 12}
                tone="amber"
                disabled={editDisabled}
                onChange={setReferences}
              />
            )}
          </div>
          {isStructured && (
            <section className="space-y-6 rounded-xl border p-4">
              <GenerationSettings
                platforms={config?.platforms ?? []}
                languages={config?.languages ?? []}
                platform={readOnly ? (taskQuery.data?.task.platform ?? '') : effectivePlatform}
                language={readOnly ? (taskQuery.data?.task.language ?? '') : effectiveLanguage}
                sellingPoints={
                  readOnly ? (taskQuery.data?.task.sellingPoints ?? '') : sellingPoints
                }
                canDraft={products.length > 0 && canGenerate}
                drafting={draftSellingPoints.isPending}
                readOnly={editDisabled}
                onPlatformChange={setPlatform}
                onLanguageChange={setLanguage}
                onSellingPointsChange={setSellingPoints}
                onDraft={draft}
                apparel={apparelPreset}
              />
              {isSetMode ? (
                <ProductSetSelector
                  roles={config?.productSetRoles ?? []}
                  items={activeSet}
                  maxTotal={maxTotal}
                  maxPerRole={maxPerRole}
                  readOnly={editDisabled}
                  onChange={setProductSetItems}
                />
              ) : (
                <ModuleSelector
                  modules={config?.modules ?? []}
                  selected={activeModuleCodes}
                  maxModules={config?.maxModules ?? 8}
                  readOnly={editDisabled}
                  onToggle={toggleModule}
                />
              )}
              {isSetMode && setValidation && !readOnly && (
                <p className="text-sm text-muted-foreground">{setValidation}</p>
              )}
            </section>
          )}
          <section className="grid gap-4 rounded-xl border p-4 lg:grid-cols-[minmax(0,1fr)_280px]">
            <div>
              <label htmlFor="detail-page-prompt" className="text-sm font-medium">
                补充要求（可选）
              </label>
              <Textarea
                id="detail-page-prompt"
                value={readOnly ? (taskQuery.data?.task.prompt ?? '') : prompt}
                onChange={(event) => setPrompt(event.target.value)}
                disabled={editDisabled}
                maxLength={2000}
                rows={3}
                className="mt-2"
                placeholder="补充画面风格、重点展示位置和真实商品信息。"
              />
            </div>
            <div className="flex flex-col justify-end gap-2">
              <p className="text-sm text-muted-foreground">
                本组共 {count} 张{isSetMode ? '商品图' : '详情图'}
              </p>
              <Button size="lg" disabled={!canSubmit} onClick={submit}>
                {createTask.isPending ? (
                  <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <WandSparkles className="mr-2 h-4 w-4" />
                )}
                {readOnly ? '任务已提交' : `生成 ${count} 张${isSetMode ? '商品图' : '详情图'}`}
              </Button>
              <p className="text-xs text-muted-foreground">生成文字及商品细节请在上架前核对。</p>
            </div>
          </section>
        </>
      )}
      <GenerationResults
        detail={taskQuery.data}
        isLoading={taskQuery.isLoading}
        isError={taskQuery.isError}
        retrying={retryTask.isPending}
        retryingResultId={retryResult.isPending ? (retryResult.variables ?? null) : null}
        canRetry={canGenerate}
        onRetry={() => {
          if (taskId && canGenerate) retryTask.mutate(taskId)
        }}
        onRetryResult={(id) => {
          if (canGenerate) retryResult.mutate(id)
        }}
      />
      <section className="space-y-4 border-t pt-5">
        <h2 className="text-lg font-semibold">最近任务</h2>
        {recentQuery.isLoading ? (
          <Skeleton className="h-24 w-full" />
        ) : recentQuery.isError ? (
          <Alert variant="destructive">
            <AlertTitle>历史任务读取失败</AlertTitle>
            <AlertDescription>
              {getErrorMessage(recentQuery.error)}
              <Button variant="outline" onClick={() => void recentQuery.refetch()}>
                重试
              </Button>
            </AlertDescription>
          </Alert>
        ) : (recentQuery.data?.list ?? []).length === 0 ? (
          <div className="rounded-xl border border-dashed py-10 text-center text-sm text-muted-foreground">
            提交第一组任务后，可在这里查看图片和生成进度。
          </div>
        ) : (
          <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {(recentQuery.data?.list ?? []).map((task) => (
              <button
                key={task.ID}
                type="button"
                onClick={() => startTransition(() => setSearchParams({ taskId: String(task.ID) }))}
                className="rounded-xl border bg-card p-4 text-left transition-colors hover:bg-muted"
              >
                <span className="block text-sm font-medium">
                  任务 #{task.ID} ·{' '}
                  {task.mode === 'reference' ? task.referenceCount : task.moduleCount} 张
                </span>
                <span className="mt-1 block text-xs text-muted-foreground">
                  {deriveTaskStatusLabel(task.status, task.resultCount)} · 已出 {task.resultCount}{' '}
                  张
                </span>
              </button>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}
export default DetailPageGeneratorPage
