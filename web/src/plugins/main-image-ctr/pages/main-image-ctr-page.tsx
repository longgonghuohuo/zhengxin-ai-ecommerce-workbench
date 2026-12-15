import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import {
  ArrowLeft,
  ArrowRight,
  History,
  Images,
  Library,
  LoaderCircle,
  Plus,
  Trash2,
  TriangleAlert,
  UploadCloud,
} from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { AuthImage } from '@/plugins/media-library/components'
import { useUploadMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'
import { useAssetVersions, useProductDetail } from '@/plugins/visual-asset-center/hooks'
import { pickCTRVersionPrefill, resolveCTRVersionIDs } from '@/plugins/visual-asset-center/utils'
import { GenerationSheet, MediaPickerSheet, TaskResults } from '../components'
import { useCreateMainImageCTRTask, useMainImageCTRConfig, useMainImageCTRTask } from '../hooks'
import type { MainImageCTRFormValues, MainImageCTRTaskImage } from '../types'
import { calculateAnalysisPoints, getUploadValidationError } from '../utils'

const defaultForm: MainImageCTRFormValues = {
  productName: '',
  productCategory: '',
  platform: '淘宝',
  productPrice: '',
  targetAudience: '',
  sellingPoints: '',
  usageScene: '',
  placement: '搜索',
}

const parseVersionIds = (value: string) =>
  value
    .split(',')
    .map(Number)
    .filter((id) => Number.isFinite(id) && id > 0)

export const MainImageCTRPage = () => {
  const [searchParams, setSearchParams] = useSearchParams()
  const rawTaskId = Number(searchParams.get('taskId'))
  const taskId = Number.isFinite(rawTaskId) && rawTaskId > 0 ? rawTaskId : null
  const rawProductId = Number(searchParams.get('productId'))
  const productId = Number.isFinite(rawProductId) && rawProductId > 0 ? rawProductId : null
  const requestedVersionIdsValue = searchParams.get('assetVersionIds') ?? ''
  const [form, setForm] = useState(defaultForm)
  const [assets, setAssets] = useState<MediaAsset[]>([])
  const [pickerOpen, setPickerOpen] = useState(false)
  const [generationImage, setGenerationImage] = useState<MainImageCTRTaskImage | null>(null)
  const { data: config } = useMainImageCTRConfig()
  const { data: productDetail } = useProductDetail(productId)
  const { data: productVersions } = useAssetVersions(
    { page: 1, pageSize: 200, productId: productId ?? 0, assetType: 'main' },
    productId !== null
  )
  const { data: detail, isLoading: detailLoading } = useMainImageCTRTask(taskId)
  const upload = useUploadMediaAssets()
  const createTask = useCreateMainImageCTRTask()
  const prefilled = useRef(false)

  useEffect(() => {
    if (taskId || prefilled.current || !productDetail || !productVersions) return
    const requestedVersionIds = parseVersionIds(requestedVersionIdsValue)
    const initial = pickCTRVersionPrefill(
      productVersions.list,
      requestedVersionIds,
      config?.maxImages ?? 10
    )
    setAssets(initial.map((version) => version.asset))
    setForm((current) => ({
      ...current,
      productName: productDetail.product.name,
      productCategory: productDetail.product.category || current.productCategory,
      platform: config?.platforms.includes(productDetail.product.platform)
        ? productDetail.product.platform
        : current.platform,
      sellingPoints: productDetail.product.tags?.join('、') || current.sellingPoints,
    }))
    prefilled.current = true
  }, [
    config?.maxImages,
    config?.platforms,
    productDetail,
    productVersions,
    requestedVersionIdsValue,
    taskId,
  ])

  const updateForm = (key: keyof MainImageCTRFormValues, value: string) =>
    setForm((current) => ({ ...current, [key]: value }))

  const addAssets = (incoming: MediaAsset[]) => {
    setAssets((current) => {
      const existing = new Set(current.map((asset) => asset.ID))
      const unique = incoming.filter((asset) => !existing.has(asset.ID))
      return [...current, ...unique].slice(0, config?.maxImages ?? 10)
    })
  }

  const handleFiles = async (files: File[]) => {
    const error = getUploadValidationError(assets.length, files)
    if (error) {
      toast.error(error)
      return
    }
    try {
      const result = await upload.mutateAsync({ files })
      const uploaded = result.items.flatMap((item) => (item.asset ? [item.asset] : []))
      addAssets(uploaded)
    } catch (error) {
      console.warn('[main-image-ctr] local upload rejected:', error)
    }
  }

  const moveAsset = (index: number, direction: -1 | 1) => {
    const target = index + direction
    if (target < 0 || target >= assets.length) return
    setAssets((current) => {
      const next = [...current]
      ;[next[index], next[target]] = [next[target], next[index]]
      return next
    })
  }

  const submit = async () => {
    if (assets.length === 0) {
      toast.error('请至少选择一张主图')
      return
    }
    if (!form.productName.trim() || !form.productCategory.trim() || !form.sellingPoints.trim()) {
      toast.error('请填写商品、类目和核心卖点')
      return
    }
    try {
      const linkedVersionIds = resolveCTRVersionIDs(
        assets.map((asset) => asset.ID),
        productVersions?.list ?? [],
        parseVersionIds(requestedVersionIdsValue)
      )
      const task = await createTask.mutateAsync({
        assetIds: assets.map((asset) => asset.ID),
        productId: productId ?? undefined,
        assetVersionIds: linkedVersionIds,
        ...form,
        productName: form.productName.trim(),
        productCategory: form.productCategory.trim(),
        sellingPoints: form.sellingPoints.trim(),
        goal: 'click_through_rate',
      })
      setSearchParams({ taskId: String(task.ID) })
    } catch (error) {
      console.warn('[main-image-ctr] create task rejected:', error)
    }
  }

  const resetWorkspace = () => {
    const next = new URLSearchParams()
    if (productId) next.set('productId', String(productId))
    if (requestedVersionIdsValue) next.set('assetVersionIds', requestedVersionIdsValue)
    setSearchParams(next)
    setAssets([])
    setForm(defaultForm)
    prefilled.current = false
  }

  const analysisPoints = calculateAnalysisPoints(assets.length, config?.analysisPointsPerImage ?? 3)

  return (
    <div className="relative w-full overflow-hidden rounded-[28px] bg-[#f5f1ea] p-3 sm:p-4 dark:bg-[#181713]">
      <div className="pointer-events-none absolute -top-32 left-1/3 h-80 w-80 rounded-full bg-amber-200/25 blur-3xl dark:bg-amber-700/10" />
      <div className="relative mb-4 flex flex-col gap-3 px-1 pt-1 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-bold tracking-[0.2em] text-[#d04b34]">MAIN IMAGE LAB</p>
          <h1 className="mt-1 font-serif text-3xl font-semibold tracking-tight sm:text-4xl">
            主图点击率预测
          </h1>
          <p className="text-muted-foreground mt-1 text-sm">
            不是猜 CTR，而是把第一眼点击潜力拆成可执行改图动作。
          </p>
        </div>
        <div className="flex gap-2">
          {taskId && (
            <Button variant="outline" onClick={resetWorkspace}>
              <Plus className="mr-2 h-4 w-4" />
              新建诊断
            </Button>
          )}
          <Button variant="outline" asChild>
            <Link to="/visual-assets/main-image-ctr/history">
              <History className="mr-2 h-4 w-4" />
              诊断历史
            </Link>
          </Button>
        </div>
      </div>

      <div className="relative grid items-start gap-4 xl:grid-cols-[340px_minmax(0,1fr)]">
        <aside className="space-y-4 xl:sticky xl:top-4">
          <Card className="border-0 bg-white/90 shadow-sm dark:bg-white/[0.045]">
            <CardHeader className="pb-1">
              <CardTitle className="text-base">上传主图</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <label
                onDragOver={(event) => event.preventDefault()}
                onDrop={(event) => {
                  event.preventDefault()
                  void handleFiles(Array.from(event.dataTransfer.files))
                }}
                className="group flex min-h-32 cursor-pointer flex-col items-center justify-center rounded-2xl border border-dashed border-[#d8b79f] bg-[#f7f3ed] p-4 text-center transition hover:border-[#ed563b] hover:bg-orange-50/60 dark:bg-white/[0.03]"
              >
                <UploadCloud className="mb-2 h-6 w-6 text-[#d04b34] transition group-hover:-translate-y-0.5" />
                <span className="text-sm font-semibold">添加商品图</span>
                <span className="text-muted-foreground mt-1 text-xs">
                  JPG / PNG / WebP · 单张 10MB 内
                </span>
                <input
                  type="file"
                  multiple
                  accept="image/jpeg,image/png,image/webp"
                  className="sr-only"
                  disabled={upload.isPending || assets.length >= (config?.maxImages ?? 10)}
                  onChange={(event) => {
                    void handleFiles(Array.from(event.target.files ?? []))
                    event.target.value = ''
                  }}
                />
              </label>

              <div className="flex items-center justify-between">
                <span className="rounded-full bg-[#f0ede7] px-3 py-1 text-xs font-medium dark:bg-white/5">
                  已选 {assets.length} / {config?.maxImages ?? 10}
                </span>
                <div className="flex gap-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setPickerOpen(true)}
                    disabled={assets.length >= (config?.maxImages ?? 10)}
                  >
                    <Library className="mr-1.5 h-4 w-4" />
                    素材库
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setAssets([])}
                    disabled={!assets.length}
                  >
                    清空
                  </Button>
                </div>
              </div>

              {assets.length > 0 && (
                <div className="grid grid-cols-3 gap-2">
                  {assets.map((asset, index) => (
                    <div
                      key={asset.ID}
                      className="group relative overflow-hidden rounded-xl border bg-[#eee9e1]"
                    >
                      <AuthImage
                        assetId={asset.ID}
                        alt={`图 ${index + 1}`}
                        className="aspect-square w-full object-cover"
                      />
                      <span className="absolute top-1.5 left-1.5 grid h-6 w-6 place-items-center rounded-full bg-white text-xs font-bold text-black shadow">
                        {index + 1}
                      </span>
                      <div className="absolute inset-x-1 bottom-1 flex justify-center gap-0.5 opacity-100 sm:opacity-0 sm:transition sm:group-hover:opacity-100">
                        <Button
                          variant="secondary"
                          size="icon"
                          className="h-7 w-7"
                          onClick={() => moveAsset(index, -1)}
                          disabled={index === 0}
                          aria-label={`图 ${index + 1} 前移`}
                        >
                          <ArrowLeft className="h-3.5 w-3.5" />
                        </Button>
                        <Button
                          variant="secondary"
                          size="icon"
                          className="h-7 w-7"
                          onClick={() => moveAsset(index, 1)}
                          disabled={index === assets.length - 1}
                          aria-label={`图 ${index + 1} 后移`}
                        >
                          <ArrowRight className="h-3.5 w-3.5" />
                        </Button>
                        <Button
                          variant="secondary"
                          size="icon"
                          className="h-7 w-7"
                          onClick={() =>
                            setAssets((current) => current.filter((item) => item.ID !== asset.ID))
                          }
                          aria-label={`删除图 ${index + 1}`}
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          <Card className="border-0 bg-white/90 shadow-sm dark:bg-white/[0.045]">
            <CardHeader className="pb-1">
              <CardTitle className="text-base">商品信息</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="space-y-1.5">
                <Label htmlFor="ctr-product">商品是什么 *</Label>
                <Input
                  id="ctr-product"
                  value={form.productName}
                  onChange={(e) => updateForm('productName', e.target.value)}
                  placeholder="例如：免打孔厨房收纳架"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label htmlFor="ctr-category">商品类目 *</Label>
                  <Input
                    id="ctr-category"
                    value={form.productCategory}
                    onChange={(e) => updateForm('productCategory', e.target.value)}
                    placeholder="家居收纳"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="ctr-price">商品价格</Label>
                  <Input
                    id="ctr-price"
                    value={form.productPrice}
                    onChange={(e) => updateForm('productPrice', e.target.value)}
                    placeholder="39.9"
                  />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>销售平台 *</Label>
                  <Select
                    value={form.platform}
                    onValueChange={(value) => updateForm('platform', value)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {(
                        config?.platforms ?? ['淘宝', '天猫', '拼多多', '抖音', '小红书', '京东']
                      ).map((item) => (
                        <SelectItem key={item} value={item}>
                          {item}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1.5">
                  <Label>投放位置 *</Label>
                  <Select
                    value={form.placement}
                    onValueChange={(value) => updateForm('placement', value)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {(config?.placements ?? ['搜索', '推荐', '直通车', '活动页', '信息流']).map(
                        (item) => (
                          <SelectItem key={item} value={item}>
                            {item}
                          </SelectItem>
                        )
                      )}
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ctr-audience">目标人群</Label>
                <Input
                  id="ctr-audience"
                  value={form.targetAudience}
                  onChange={(e) => updateForm('targetAudience', e.target.value)}
                  placeholder="租房、小厨房、收纳需求强的年轻用户"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ctr-selling-points">核心卖点 *</Label>
                <Textarea
                  id="ctr-selling-points"
                  value={form.sellingPoints}
                  onChange={(e) => updateForm('sellingPoints', e.target.value)}
                  placeholder="免打孔、大容量、防水、台面更整洁"
                  className="min-h-20"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ctr-scene">主要使用场景</Label>
                <Input
                  id="ctr-scene"
                  value={form.usageScene}
                  onChange={(e) => updateForm('usageScene', e.target.value)}
                  placeholder="厨房 / 租房 / 小户型"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label>目标</Label>
                  <Input value="提升点击率" readOnly className="bg-[#f0ede7] dark:bg-white/5" />
                </div>
                <div className="space-y-1.5">
                  <Label>预计消耗</Label>
                  <Input
                    value={`${analysisPoints} 积分`}
                    readOnly
                    className="bg-[#f0ede7] font-semibold dark:bg-white/5"
                  />
                </div>
              </div>
              {config && !config.analysisAvailable && (
                <Alert className="border-amber-300 bg-amber-50 text-amber-950 dark:border-amber-900 dark:bg-amber-950/20 dark:text-amber-100">
                  <TriangleAlert className="h-4 w-4" />
                  <AlertTitle>分析模型未就绪</AlertTitle>
                  <AlertDescription>{config.analysisUnavailableReason}</AlertDescription>
                </Alert>
              )}
              <Button
                className="h-12 w-full bg-[#ed563b] text-base font-bold text-white hover:bg-[#d94831]"
                onClick={submit}
                disabled={
                  createTask.isPending ||
                  upload.isPending ||
                  assets.length === 0 ||
                  !config?.analysisAvailable
                }
              >
                {createTask.isPending ? (
                  <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <Images className="mr-2 h-4 w-4" />
                )}
                开始分析（{analysisPoints} 积分）
              </Button>
            </CardContent>
          </Card>
        </aside>

        <main className="min-w-0">
          <TaskResults
            detail={detail}
            loading={detailLoading}
            generationAvailable={config?.generationAvailable ?? false}
            generationUnavailableReason={config?.generationUnavailableReason}
            onGenerate={setGenerationImage}
          />
        </main>
      </div>

      <MediaPickerSheet
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedIds={assets.map((asset) => asset.ID)}
        availableSlots={(config?.maxImages ?? 10) - assets.length}
        onSelect={(asset) => addAssets([asset])}
      />
      <GenerationSheet
        key={generationImage?.ID ?? 'closed'}
        image={generationImage}
        points={config?.generationPoints ?? 20}
        onOpenChange={(open) => !open && setGenerationImage(null)}
      />
    </div>
  )
}
