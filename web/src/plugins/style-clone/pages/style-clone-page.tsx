import { useMemo, useRef, useState } from 'react'
import './style-clone-page.css'
import { FeatureExamplePanel } from '@/plugins/visual-showcase/components/feature-example-panel'
import { styleCloneExample } from '../constants/style-clone-example'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { getErrorMessage } from '@/lib/http-error'
import { useAuthStore } from '@/store/auth.store'
import { Badge } from '@/components/ui/badge'
import { Field, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Loader2, Library, ScanSearch, Sparkles, Wand2, ImageIcon, ChevronDown } from 'lucide-react'
import { toast } from 'sonner'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import { AspectRatioPicker } from '@/plugins/ai-image-gen/components/aspect-ratio-picker'
import {
  MultiImageUploader,
  type ImageItem,
} from '@/plugins/ai-image-gen/components/multi-image-uploader'
import type { AspectRatio } from '@/plugins/ai-image-gen/types'
import {
  DecomposeTable,
  ReferenceAnalysisEvidence,
  StyleTableLibrary,
  StylePresetDetail,
} from '../components'
import {
  useAnalyzeReference,
  useAnalyzeProduct,
  useBatchGenerate,
  useTaskStatus,
  useCreateStyleTable,
} from '../hooks/use-style-clone'
import type {
  ConsensusGene,
  DisplayMode,
  ProductCategory,
  ProductSemanticAnalysis,
  ReferenceImageAnalysis,
  StyleTable,
  StylePreset,
  TextMode,
} from '../types'

const MIN_REFERENCE_IMAGES = 3
const MAX_REFERENCE_IMAGES = 8
const MULTI_REFERENCE_VERSION = 'multi-reference-v2'
const STYLE_CLONE_IMAGE_MIME_TYPES = ['image/jpeg', 'image/png', 'image/webp']
const MAX_STYLE_CLONE_IMAGE_MB = 10

const PRODUCT_CATEGORY_LABELS: Record<ProductCategory, string> = {
  adult_apparel: '成人服装',
  child_apparel: '儿童服装',
  footwear: '鞋履',
  jewelry_accessory: '首饰/配饰',
  bag: '箱包',
  furniture: '家具',
  appliance_electronics: '家电/数码',
  beauty_personal_care: '美妆个护',
  food_beverage: '食品饮料',
  packaged_goods: '包装商品',
  other: '其他产品',
}

const DISPLAY_MODE_LABELS: Record<DisplayMode, string> = {
  auto: '智能判断',
  model_worn: '真人上身/佩戴',
  human_interaction: '人物互动',
  product_only: '产品静物',
  no_people_scene: '无人物场景',
}

const isMultiReferenceVersion = (version: string) => version.startsWith('multi-reference-')

/**
 * 风格复制·批量出图。
 *
 * 链路：3-8 张参考图 → 逐图取证 + 跨图求同 → 提炼专属提示词 → 传自己的产品 → 保真批量出图。
 * 出图走 ai_image_gen 的异步任务；本页下发后轮询任务进度，成图直接显示在下方结果区
 * （用户不一定有「AI生成图」那个菜单，只下发不展示等于图生成了也看不见）。
 */
const StyleCloneWorkspace = () => {
  const [appliedPreset, setAppliedPreset] = useState<StylePreset | null>(null)
  const [referenceImages, setReferenceImages] = useState<ImageItem[]>([])
  const [fieldValues, setFieldValues] = useState<Record<string, string>>({})
  const [perImage, setPerImage] = useState<ReferenceImageAnalysis[]>([])
  const [consensusGenes, setConsensusGenes] = useState<ConsensusGene[]>([])
  const [analysisVersion, setAnalysisVersion] = useState('')
  const [analysisProof, setAnalysisProof] = useState('')
  const [styleSummary, setStyleSummary] = useState('')
  const [regenPrompt, setRegenPrompt] = useState('')
  const [stylePrompt, setStylePrompt] = useState('')
  const [tableName, setTableName] = useState('')
  const [appliedTableId, setAppliedTableId] = useState<number | undefined>()

  const [productImages, setProductImages] = useState<ImageItem[]>([])
  const [productInfo, setProductInfo] = useState('')
  const [productAnalysis, setProductAnalysis] = useState<ProductSemanticAnalysis | null>(null)
  const [productAnalysisProof, setProductAnalysisProof] = useState('')
  const [displayMode, setDisplayMode] = useState<DisplayMode>('auto')
  const [modelId, setModelId] = useState('')
  const [modelName, setModelName] = useState('')
  const [aspectRatio, setAspectRatio] = useState<AspectRatio>('1:1')
  const [count, setCount] = useState('4')
  const [textMode, setTextMode] = useState<TextMode>('none')
  const [libraryOpen, setLibraryOpen] = useState(false)
  const analysisEpochRef = useRef(0)
  const productAnalysisEpochRef = useRef(0)

  const analyze = useAnalyzeReference()
  const analyzeProduct = useAnalyzeProduct()
  const saveTable = useCreateStyleTable()
  const generate = useBatchGenerate()
  const [taskIds, setTaskIds] = useState<number[]>([])
  const tasks = useTaskStatus(taskIds)
  const taskItems = tasks.data?.items ?? []
  const doneCount = taskItems.filter((item) => item.status === 'completed').length
  const runningCount = taskItems.filter(
    (item) => item.status === 'pending' || item.status === 'processing'
  ).length

  const referenceUrls = useMemo(
    () => referenceImages.filter((item) => !item.isUploading).map((item) => item.url),
    [referenceImages]
  )
  const referenceUrlsRef = useRef(referenceUrls)
  referenceUrlsRef.current = referenceUrls
  const hasUploadingReference = referenceImages.some((item) => item.isUploading)
  const missingReferenceCount = Math.max(0, MIN_REFERENCE_IMAGES - referenceUrls.length)
  const canAnalyze =
    referenceUrls.length >= MIN_REFERENCE_IMAGES &&
    referenceUrls.length <= MAX_REFERENCE_IMAGES &&
    !hasUploadingReference &&
    !analyze.isPending
  const productUrls = useMemo(
    () => productImages.filter((i) => !i.isUploading).map((i) => i.url),
    [productImages]
  )
  const productUrlsRef = useRef(productUrls)
  productUrlsRef.current = productUrls
  const hasUploadingProduct = productImages.some((item) => item.isUploading)
  const hasDecomposed = Object.values(fieldValues).some((v) => v.trim() !== '')
  const needsManualDisplayMode =
    productAnalysis !== null && productAnalysis.confidence < 0.55 && displayMode === 'auto'

  const clearAnalysis = () => {
    setAppliedPreset(null)
    setFieldValues({})
    setPerImage([])
    setConsensusGenes([])
    setStyleSummary('')
    setRegenPrompt('')
    setStylePrompt('')
    setAnalysisVersion('')
    setAnalysisProof('')
    setAppliedTableId(undefined)
  }

  const handleReferenceImagesChange = (images: ImageItem[]) => {
    analysisEpochRef.current += 1
    setReferenceImages(images)
    clearAnalysis()
  }

  const clearProductAnalysis = () => {
    setProductAnalysis(null)
    setProductAnalysisProof('')
    setDisplayMode('auto')
  }

  const handleProductImagesChange = (images: ImageItem[]) => {
    productAnalysisEpochRef.current += 1
    setProductImages(images)
    clearProductAnalysis()
  }

  const handleProductInfoChange = (value: string) => {
    productAnalysisEpochRef.current += 1
    setProductInfo(value)
    clearProductAnalysis()
  }

  const handleAnalyze = () => {
    if (referenceUrls.length < MIN_REFERENCE_IMAGES) {
      toast.error(`联合风格萃取至少需要 ${MIN_REFERENCE_IMAGES} 张不同参考图`)
      return
    }
    if (hasUploadingReference) {
      toast.error('参考图仍在上传，请等待全部上传完成')
      return
    }
    const submittedUrls = [...referenceUrls]
    const requestEpoch = ++analysisEpochRef.current
    analyze.mutate(
      { imageUrls: submittedUrls },
      {
        onSuccess: (data) => {
          const stillCurrent =
            requestEpoch === analysisEpochRef.current &&
            referenceUrlsRef.current.length === submittedUrls.length &&
            referenceUrlsRef.current.every((url, index) => url === submittedUrls[index])
          if (!stillCurrent) {
            toast.warning('参考图已变化，已丢弃旧拆解结果，请重新联合拆解')
            return
          }
          setFieldValues(data.fields ?? {})
          setPerImage(data.perImage ?? [])
          setConsensusGenes(data.consensusGenes ?? [])
          setStyleSummary(data.styleSummary ?? '')
          setRegenPrompt(data.regenPrompt ?? '')
          setStylePrompt(data.stylePrompt ?? '')
          setAnalysisVersion(data.analysisVersion ?? MULTI_REFERENCE_VERSION)
          setAnalysisProof(data.analysisProof ?? '')
          // 套用过的表格已被新拆解覆盖，解绑避免出图时误算到旧表头上
          setAppliedTableId(undefined)
          toast.success(`已完成 ${referenceUrls.length} 张逐图拆解与跨图求同`)
        },
      }
    )
  }

  const handleAnalyzeProduct = () => {
    if (productUrls.length === 0) {
      toast.error('请先上传至少一张产品图')
      return
    }
    if (hasUploadingProduct) {
      toast.error('产品图仍在上传，请等待全部上传完成')
      return
    }
    const submittedUrls = [...productUrls]
    const submittedInfo = productInfo.trim()
    const requestEpoch = ++productAnalysisEpochRef.current
    analyzeProduct.mutate(
      { imageUrls: submittedUrls, productInfo: submittedInfo },
      {
        onSuccess: (data) => {
          const stillCurrent =
            requestEpoch === productAnalysisEpochRef.current &&
            productUrlsRef.current.length === submittedUrls.length &&
            productUrlsRef.current.every((url, index) => url === submittedUrls[index])
          if (!stillCurrent) {
            toast.warning('产品图或产品信息已变化，已丢弃旧识别结果')
            return
          }
          setProductAnalysis(data.analysis)
          setProductAnalysisProof(data.analysisProof)
          setDisplayMode('auto')
          toast.success(
            `已识别为${PRODUCT_CATEGORY_LABELS[data.analysis.productCategory]}，推荐${DISPLAY_MODE_LABELS[data.analysis.recommendedMode]}`
          )
        },
      }
    )
  }

  const handleApplyTable = (table: StyleTable) => {
    setAppliedPreset(null)
    analysisEpochRef.current += 1
    setFieldValues(table.fields ?? {})
    setPerImage(table.perImage ?? [])
    setConsensusGenes(table.consensusGenes ?? [])
    setStyleSummary(table.styleSummary ?? '')
    setRegenPrompt(table.regenPrompt ?? '')
    setStylePrompt(table.stylePrompt ?? '')
    setAnalysisVersion(table.analysisVersion ?? 'single-reference-v0')
    setAnalysisProof('')
    setTableName(table.name)
    setAppliedTableId(table.ID)
    const savedReferences = table.referenceImageUrls?.length
      ? table.referenceImageUrls
      : table.coverUrl
        ? [table.coverUrl]
        : []
    setReferenceImages(
      savedReferences.map((url, index) => ({ id: `table-${table.ID}-${index}`, url }))
    )
    setLibraryOpen(false)
    if (isMultiReferenceVersion(table.analysisVersion ?? 'single-reference-v0')) {
      toast.success(`已套用「${table.name}」`)
    } else {
      toast.warning(`「${table.name}」是旧版单图草稿，请补足 3 张样本后重新联合拆解`)
    }
  }

  const handleApplyPreset = (preset: StylePreset) => {
    analysisEpochRef.current += 1
    clearAnalysis()
    setReferenceImages([])
    setAppliedPreset(preset)
    setStylePrompt(preset.stylePrompt)
    setStyleSummary(preset.description)
    setTableName(preset.name)
    setLibraryOpen(false)
    toast.success(`已选择「${preset.name}」，上传并识别你的商品即可出图`)
  }

  const switchToReference = () => {
    if (!appliedPreset) return
    analysisEpochRef.current += 1
    clearAnalysis()
    setReferenceImages([])
    setTableName('')
  }

  const handleSaveTable = () => {
    if (appliedPreset) return
    if (!hasDecomposed) {
      toast.error('还没有拆解结果可保存')
      return
    }
    if (referenceUrls.length < MIN_REFERENCE_IMAGES || perImage.length !== referenceUrls.length) {
      toast.error('正式风格母体必须由 3-8 张参考图联合拆解后保存')
      return
    }
    if (consensusGenes.length === 0) {
      toast.error('缺少跨图共识证据，无法保存正式风格母体')
      return
    }
    if (analysisVersion !== MULTI_REFERENCE_VERSION || !analysisProof) {
      toast.error('当前结果缺少有效分析凭证，请重新联合拆解后再保存')
      return
    }
    const name = tableName.trim()
    if (!name) {
      toast.error('请先给这份风格起个名字')
      return
    }
    const requestEpoch = analysisEpochRef.current
    saveTable.mutate(
      {
        name,
        coverUrl: referenceUrls[0] ?? '',
        referenceImageUrls: referenceUrls,
        fields: fieldValues,
        perImage,
        consensusGenes,
        styleSummary,
        regenPrompt,
        stylePrompt,
        analysisVersion: MULTI_REFERENCE_VERSION,
        analysisProof,
      },
      {
        onSuccess: (table) => {
          // 保存可以在后台完成，但旧请求不能重新绑定用户已经切换的风格来源。
          if (requestEpoch !== analysisEpochRef.current) return
          setStylePrompt(table.stylePrompt ?? '')
          setAnalysisVersion(table.analysisVersion ?? MULTI_REFERENCE_VERSION)
          setAppliedTableId(table.ID)
        },
      }
    )
  }

  const handleGenerate = () => {
    if (!modelName) {
      toast.error('请选择出图模型')
      return
    }
    if (productUrls.length === 0) {
      toast.error('请上传至少一张你自己的产品图')
      return
    }
    if (!productAnalysis || !productAnalysisProof) {
      toast.error('请先识别产品与展示方式')
      return
    }
    if (!stylePrompt.trim()) {
      toast.error('还没有风格提示词，请先拆解参考图或从风格库套用一份')
      return
    }
    generate.mutate(
      {
        modelId: Number(modelId) || 0,
        model: modelName,
        styleTableId: appliedTableId,
        stylePresetKey: appliedPreset?.key,
        stylePresetVersion: appliedPreset?.version,
        stylePrompt: appliedPreset ? undefined : stylePrompt,
        productImageUrls: productUrls,
        productInfo: productInfo.trim(),
        productAnalysis,
        productAnalysisProof,
        displayMode,
        aspectRatio,
        count: Number(count),
        textMode,
      },
      {
        onSuccess: (data) => setTaskIds(data.items.map((item) => item.taskId)),
      }
    )
  }

  return (
    <div className="style-clone-page w-full min-w-0 space-y-8">
      <section className="style-clone-hero rounded-[32px] p-5 sm:p-8 xl:p-10">
        <header className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex flex-wrap gap-2 text-xs font-semibold">
            <span className="rounded-full bg-foreground px-3 py-1.5 text-background">
              风格复制 · 批量出图
            </span>
            <span className="rounded-full bg-primary px-3 py-1.5 text-primary-foreground">
              统一风格 · 商品保真
            </span>
          </div>
          <Button
            variant="outline"
            className="rounded-xl bg-card/80"
            onClick={() => setLibraryOpen(true)}
          >
            <Library className="mr-2 size-4" />
            风格库
          </Button>
        </header>
        <p className="mt-9 text-xs font-semibold tracking-[0.24em] text-primary">
          STYLE CLONE · BATCH CREATE
        </p>
        <h1 className="style-clone-title mt-3 text-[clamp(2rem,4.7vw,5rem)] font-black leading-[1.15] tracking-tight">
          选定一种风格，
          <br />
          让你的商品<span className="text-primary">批量出图</span>
        </h1>
        <p className="mt-6 max-w-3xl text-sm leading-7 text-muted-foreground sm:text-base">
          从风格库选择，或上传 3–8 张参考图提取风格。带上你的商品，让配色、光线与氛围保持一致。
        </p>
        <ol className="mt-8 grid gap-3 md:grid-cols-3" aria-label="出图流程">
          {[
            ['01', '选择参考风格', '从风格库选择，或上传 3–8 张参考图'],
            ['02', '上传真实商品', '提供产品图，识别商品与展示方式'],
            ['03', '批量生成图片', '设置出图要求，逐张核对与下载'],
          ].map(([number, title, description]) => (
            <li
              key={number}
              className="flex items-center gap-4 rounded-2xl border bg-card p-5 shadow-sm"
            >
              <span className="text-xl font-semibold text-primary">{number}</span>
              <div>
                <p className="font-semibold">{title}</p>
                <p className="mt-1 text-xs leading-5 text-muted-foreground">{description}</p>
              </div>
            </li>
          ))}
        </ol>
        <div className="mt-6 grid items-start gap-5 lg:grid-cols-2">
          <div className="style-clone-card min-w-0 space-y-5 rounded-[28px] border bg-card p-5 sm:p-7">
            <section className="space-y-5">
              <div className="space-y-2">
                <div className="mb-5 flex items-center gap-3">
                  <span className="grid size-10 shrink-0 place-items-center rounded-full bg-foreground font-semibold text-background">
                    A
                  </span>
                  <div>
                    <h2 className="text-xl font-semibold">选择你的参考风格</h2>
                    <p className="mt-1 text-xs text-muted-foreground">
                      从风格库开始，或用一组参考图定义风格
                    </p>
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-2">
                  <Button
                    variant={appliedPreset ? 'secondary' : 'outline'}
                    onClick={() => setLibraryOpen(true)}
                  >
                    从风格库选择
                  </Button>
                  <Button
                    variant={appliedPreset ? 'outline' : 'secondary'}
                    onClick={switchToReference}
                  >
                    上传参考图反推
                  </Button>
                </div>
              </div>
              {appliedPreset ? (
                <div className="space-y-2 text-sm">
                  <p className="font-medium">已选择：{appliedPreset.name}</p>
                  <p className="text-muted-foreground">
                    已载入风格规则，无需再次上传参考图。接下来上传你的产品事实图。
                  </p>
                  <Button variant="ghost" size="sm" onClick={() => setLibraryOpen(true)}>
                    更换风格
                  </Button>
                </div>
              ) : (
                <>
                  <div>
                    <h3 className="text-sm font-medium">风格对标样本 → 联合拆解</h3>
                    <p className="text-[11px] text-muted-foreground">
                      至少 3 张、最多 8 张；建议同品牌、同系列或同一视觉企划
                    </p>
                  </div>
                  <MultiImageUploader
                    className={
                      referenceImages.length === 0
                        ? 'style-clone-upload is-empty'
                        : 'style-clone-upload'
                    }
                    images={referenceImages}
                    onImagesChange={handleReferenceImagesChange}
                    maxCount={MAX_REFERENCE_IMAGES}
                    pathPrefix="style-clone-ref"
                    label="风格对标样本"
                    showOrder
                    acceptedMimeTypes={STYLE_CLONE_IMAGE_MIME_TYPES}
                    maxFileSizeMB={MAX_STYLE_CLONE_IMAGE_MB}
                  />
                  <Button
                    onClick={handleAnalyze}
                    disabled={!canAnalyze}
                    className="h-11 w-full rounded-xl"
                  >
                    {analyze.isPending ? (
                      <>
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        正在联合拆解 {referenceUrls.length} 张样本…
                      </>
                    ) : missingReferenceCount > 0 ? (
                      <>还需 {missingReferenceCount} 张参考图</>
                    ) : (
                      <>
                        <Sparkles className="mr-2 h-4 w-4" />
                        联合拆解 {referenceUrls.length} 张参考图
                      </>
                    )}
                  </Button>
                  {analyze.isError && (
                    <Alert variant="destructive">
                      <AlertTitle>参考图拆解失败</AlertTitle>
                      <AlertDescription>
                        {getErrorMessage(analyze.error, '请重新点击联合拆解重试')}
                      </AlertDescription>
                    </Alert>
                  )}
                  <p className="text-[11px] text-muted-foreground">
                    支持点击或拖入 JPG / PNG / WebP，单张不超过 10
                    MB。联合提取配色、光线与构图规律。
                  </p>
                </>
              )}
            </section>
            {appliedPreset ? (
              <section className="min-w-0 border-t pt-5">
                <StylePresetDetail preset={appliedPreset} />
              </section>
            ) : (
              <>
                <section className="space-y-4 border-t pt-5">
                  <div className="flex flex-wrap items-end gap-2">
                    <Field className="min-w-[180px] flex-1">
                      <FieldLabel className="text-xs">风格名称</FieldLabel>
                      <Input
                        value={tableName}
                        onChange={(e) => setTableName(e.target.value)}
                        placeholder="例：法式温柔轻婚礼风"
                        className="h-9"
                      />
                    </Field>
                    <Button
                      variant="secondary"
                      onClick={handleSaveTable}
                      disabled={saveTable.isPending}
                      className="h-9"
                    >
                      存入风格库
                    </Button>
                  </div>
                  <Field>
                    <div className="flex items-center justify-between gap-2">
                      <FieldLabel className="text-xs">
                        专属提示词（视觉基因，出图时作为风格锚点）
                      </FieldLabel>
                      {analysisVersion && (
                        <Badge
                          variant={
                            isMultiReferenceVersion(analysisVersion) ? 'secondary' : 'outline'
                          }
                        >
                          {analysisVersion === MULTI_REFERENCE_VERSION
                            ? '多图训练'
                            : isMultiReferenceVersion(analysisVersion)
                              ? '多图训练·旧版'
                              : '单图草稿'}
                        </Badge>
                      )}
                    </div>
                    <Textarea
                      value={stylePrompt}
                      onChange={(e) => {
                        analysisEpochRef.current += 1
                        setStylePrompt(e.target.value)
                        setAppliedTableId(undefined)
                      }}
                      placeholder="拆解完成后自动生成，可手动微调"
                      rows={4}
                      className="resize-none text-sm"
                    />
                  </Field>
                  {styleSummary && (
                    <p className="text-xs text-muted-foreground">风格概括：{styleSummary}</p>
                  )}
                </section>

                <details className="group rounded-2xl border bg-background/50 p-4">
                  <summary className="flex cursor-pointer list-none items-center justify-between gap-3 text-sm font-medium focus-visible:outline-2 focus-visible:outline-ring">
                    <span>
                      查看联合拆解与证据{' '}
                      <span className="ml-1 text-xs font-normal text-muted-foreground">
                        {consensusGenes.length} 条共识
                      </span>
                    </span>
                    <ChevronDown className="size-4 shrink-0 transition-transform group-open:rotate-180" />
                  </summary>
                  <div className="mt-5 min-w-0 space-y-5 overflow-x-auto">
                    <ReferenceAnalysisEvidence
                      perImage={perImage}
                      consensusGenes={consensusGenes}
                    />

                    <section className="space-y-3">
                      <h2 className="text-sm font-medium">跨图联合拆解表格（可逐条改写）</h2>
                      {hasDecomposed ? (
                        <DecomposeTable
                          values={fieldValues}
                          onChange={(key, value) =>
                            setFieldValues((prev) => ({ ...prev, [key]: value }))
                          }
                        />
                      ) : (
                        <p className="rounded-lg border border-dashed py-12 text-center text-sm text-muted-foreground">
                          还没有拆解结果。上传 3-8
                          张参考图并点「联合拆解」，或从风格库套用一份已有风格
                        </p>
                      )}
                    </section>
                  </div>
                </details>
              </>
            )}
          </div>
          <section className="style-clone-card min-w-0 space-y-5 rounded-[28px] border bg-card p-5 sm:p-7">
            <div className="flex items-center gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-full bg-primary font-semibold text-primary-foreground">
                B
              </span>
              <div>
                <h2 className="text-xl font-semibold">上传商品，生成同风格图片</h2>
                <p className="mt-1 text-xs text-muted-foreground">
                  以你的商品原图为依据，保留外观与细节
                </p>
              </div>
            </div>
            <Field>
              <FieldLabel className="text-xs">产品图（保真主体）</FieldLabel>
              <MultiImageUploader
                className={
                  productImages.length === 0 ? 'style-clone-upload is-empty' : 'style-clone-upload'
                }
                images={productImages}
                onImagesChange={handleProductImagesChange}
                maxCount={5}
                pathPrefix="style-clone-product"
                label="产品事实图"
                acceptedMimeTypes={STYLE_CLONE_IMAGE_MIME_TYPES}
                maxFileSizeMB={MAX_STYLE_CLONE_IMAGE_MB}
              />
            </Field>
            <Field>
              <FieldLabel className="text-xs">产品信息（可选）</FieldLabel>
              <Textarea
                value={productInfo}
                onChange={(e) => handleProductInfoChange(e.target.value)}
                placeholder="产品名、材质、卖点。只会照用，不会编造价格或功效"
                rows={3}
                className="resize-none text-sm"
              />
            </Field>
            <Button
              type="button"
              variant="secondary"
              onClick={handleAnalyzeProduct}
              disabled={productUrls.length === 0 || hasUploadingProduct || analyzeProduct.isPending}
              className="h-11 w-full rounded-xl"
            >
              {analyzeProduct.isPending ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  正在识别产品与展示方式…
                </>
              ) : (
                <>
                  <ScanSearch className="mr-2 h-4 w-4" />
                  识别产品与展示方式
                </>
              )}
            </Button>
            {analyzeProduct.isError && (
              <Alert variant="destructive">
                <AlertTitle>产品识别失败</AlertTitle>
                <AlertDescription>
                  {getErrorMessage(analyzeProduct.error, '请重新点击识别产品重试')}
                </AlertDescription>
              </Alert>
            )}
            {productAnalysis ? (
              <div data-testid="product-semantic-result" className="space-y-2 border-t pt-2.5">
                <div className="flex flex-wrap items-center gap-1.5">
                  <Badge variant="secondary">
                    {PRODUCT_CATEGORY_LABELS[productAnalysis.productCategory]}
                  </Badge>
                  <span className="text-xs font-medium">{productAnalysis.productType}</span>
                  <Badge variant={productAnalysis.confidence >= 0.7 ? 'outline' : 'destructive'}>
                    置信度 {Math.round(productAnalysis.confidence * 100)}%
                  </Badge>
                </div>
                <p className="text-[11px] leading-5 text-muted-foreground">
                  目标对象：{productAnalysis.targetAudience} · 推荐：
                  {DISPLAY_MODE_LABELS[productAnalysis.recommendedMode]}
                </p>
                <Field>
                  <FieldLabel className="text-xs">展示方式</FieldLabel>
                  <Select
                    value={displayMode}
                    onValueChange={(value) => setDisplayMode(value as DisplayMode)}
                  >
                    <SelectTrigger className="h-11 w-full rounded-xl" aria-label="展示方式">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {(Object.keys(DISPLAY_MODE_LABELS) as DisplayMode[]).map((mode) => (
                        <SelectItem key={mode} value={mode}>
                          {DISPLAY_MODE_LABELS[mode]}
                          {mode === 'auto'
                            ? `（${DISPLAY_MODE_LABELS[productAnalysis.recommendedMode]}）`
                            : ''}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </Field>
                <p className="line-clamp-3 text-[11px] leading-5 text-muted-foreground">
                  主体保真：{productAnalysis.mustPreserve.join('；')}
                </p>
                {needsManualDisplayMode && (
                  <p className="text-[11px] font-medium text-destructive">
                    识别置信度较低，请补充产品信息重新识别，或手动选择展示方式
                  </p>
                )}
              </div>
            ) : (
              <p className="text-[11px] text-muted-foreground">
                出图前必须先识别产品品类、使用关系和主体保真项
              </p>
            )}
            <Field>
              <FieldLabel className="text-xs">出图模型</FieldLabel>
              <MediaModelSelector
                value={modelId}
                onChange={setModelId}
                onSelect={(selected) => setModelName(selected.name)}
                valueType="id"
                modelType="image"
                className="h-11 w-full rounded-xl"
              />
            </Field>
            <Field>
              <FieldLabel className="text-xs">横纵比</FieldLabel>
              <AspectRatioPicker
                value={aspectRatio}
                onChange={(v) => v !== 'auto' && setAspectRatio(v)}
              />
            </Field>
            <div className="grid grid-cols-2 gap-2">
              <Field>
                <FieldLabel className="text-xs">出几版</FieldLabel>
                <Select value={count} onValueChange={setCount}>
                  <SelectTrigger className="h-11 w-full rounded-xl">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {[1, 2, 4, 6, 8].map((n) => (
                      <SelectItem key={n} value={String(n)}>
                        {n} 版
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field>
                <FieldLabel className="text-xs">画面文字</FieldLabel>
                <Select value={textMode} onValueChange={(v) => setTextMode(v as TextMode)}>
                  <SelectTrigger className="h-11 w-full rounded-xl">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">纯图无文案</SelectItem>
                    <SelectItem value="withText">画面带文案</SelectItem>
                  </SelectContent>
                </Select>
              </Field>
            </div>
            <Button
              onClick={handleGenerate}
              disabled={
                generate.isPending ||
                analyzeProduct.isPending ||
                !productAnalysis ||
                needsManualDisplayMode
              }
              className="h-12 w-full rounded-xl"
            >
              {generate.isPending ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  下发中…
                </>
              ) : (
                <>
                  <Wand2 className="mr-2 h-4 w-4" />
                  批量出图（{count} 版）
                </>
              )}
            </Button>
            <p className="text-[11px] text-muted-foreground">
              生成后可在下方结果区查看进度。请对照原图核对商品结构、颜色、文字及细节。
            </p>
          </section>
        </div>
      </section>

      <FeatureExamplePanel example={styleCloneExample} variant="showcase" />

      {taskIds.length > 0 ? (
        <section aria-label="本次生成结果" className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-2xl font-semibold">出图结果</h2>
            <span className="text-xs text-muted-foreground">
              {doneCount}/{taskIds.length} 已完成
              {runningCount > 0 && ` · ${runningCount} 张生成中`}
            </span>
          </div>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
            {(tasks.data?.items ?? []).map((item) => (
              <div key={item.id} className="overflow-hidden rounded-lg border">
                {item.status === 'completed' && item.imageUrls.length > 0 ? (
                  <a href={item.imageUrls[0]} target="_blank" rel="noreferrer">
                    <img
                      src={item.imageUrls[0]}
                      alt={`生成结果 ${item.id}`}
                      className="aspect-square w-full object-cover"
                      loading="lazy"
                    />
                  </a>
                ) : (
                  <div className="flex aspect-square w-full flex-col items-center justify-center gap-2 bg-muted/40 p-3 text-center">
                    {item.status === 'failed' ? (
                      <>
                        <span className="text-xs font-medium text-destructive">生成失败</span>
                        <span className="line-clamp-4 text-[11px] text-muted-foreground">
                          {item.errorMessage || '未返回失败原因'}
                        </span>
                      </>
                    ) : (
                      <>
                        <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
                        <span className="text-[11px] text-muted-foreground">
                          {item.status === 'processing' ? '生成中…' : '排队中…'}
                        </span>
                      </>
                    )}
                  </div>
                )}
              </div>
            ))}
          </div>
        </section>
      ) : (
        <section
          aria-label="本次生成结果"
          className="flex min-h-56 flex-col items-center justify-center gap-3 rounded-[28px] border border-dashed bg-muted/20 p-6 text-center"
        >
          <ImageIcon className="size-9 text-muted-foreground" aria-hidden="true" />
          <h2 className="text-xl font-semibold">让你的商品，拥有统一的视觉风格</h2>
          <p className="text-sm text-muted-foreground">
            选好风格、上传商品并完成识别后，即可开始生成。结果会显示在这里。
          </p>
        </section>
      )}

      <StyleTableLibrary
        open={libraryOpen}
        onOpenChange={setLibraryOpen}
        onApply={handleApplyTable}
        onApplyPreset={handleApplyPreset}
      />
    </div>
  )
}

export const StyleClonePage = () => {
  const userId = useAuthStore((state) => state.user?.ID ?? 0)
  const orgId = useAuthStore((state) => state.user?.org_id ?? 0)
  return <StyleCloneWorkspace key={`${orgId}:${userId}`} />
}

export default StyleClonePage
