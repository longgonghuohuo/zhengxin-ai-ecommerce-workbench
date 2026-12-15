import { useState, useEffect, useMemo, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { ScrollArea, ScrollBar } from '@/components/ui/scroll-area'
import { Field, FieldLabel, FieldContent } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useQuery } from '@tanstack/react-query'
import { getAllModels, getDefaults } from '@/plugins/model-manager/api'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import {
  Loader2, Wand2, ImageIcon, X, Search, Copy, Settings2, Download, ChevronDown,
  RefreshCw, RotateCw, ArrowRight, Maximize2, Trash2, ListChecks, Check, FileArchive, AlertTriangle,
} from 'lucide-react'
import JSZip from 'jszip'
import { saveAs } from 'file-saver'
import { cn } from '@/lib/utils'
import {
  useCreateAiImage,
  useBatchCreateAiImage,
  useAiImages,
  useDeleteAiImage,
  useBatchDeleteAiImages,
  useImageEdit,
} from '../hooks'
import type { AspectRatio, AiImageResponse } from '../types'
import { ACTION_OPTIONS, AI_IMAGE_STATUS_OPTIONS } from '../types'
import {
  canDeleteAiImage,
  canRetryAiImage,
  getAiImageBillingSummary,
  getAiImageDeleteBlockedMessage,
} from '../lib/ai-image-billing'
import {
  BatchImageUploader, PromptInput, AspectRatioPicker, ImageEditControls, ImageEditCanvas, ImageEditActions,
  GenerationProgress, ImageLightbox, BulkBreedPanel,
  type BatchImage, type EditSubmitArgs,
} from '../components'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { toast } from 'sonner'

export const AiImagePage = () => {
  const [activeTab, setActiveTab] = useState('text')
  // 「批量」tab 内两种玩法：breed=母提示词繁殖 / multi=多图同提示词处理
  const [batchSubMode, setBatchSubMode] = useState<'breed' | 'multi'>('breed')
  const [prompt, setPrompt] = useState('')
  const [selectedModelId, setSelectedModelId] = useState('')
  const [aspectRatio, setAspectRatio] = useState<AspectRatio>('1:1')
  const [count, setCount] = useState(1)
  const [negativePrompt, setNegativePrompt] = useState('')
  const [currentTaskId, setCurrentTaskId] = useState<number | null>(null)
  const [generatedImage, setGeneratedImage] = useState<AiImageResponse | null>(null)
  const [lightbox, setLightbox] = useState<{ images: string[]; index: number } | null>(null)
  const [batchImages, setBatchImages] = useState<BatchImage[]>([])
  const [deletingImageId, setDeletingImageId] = useState<number | null>(null)
  // 历史筛选 + 分页（后端已支持 keyword/model/action/status；分页用增长窗口）
  const [historyFilters, setHistoryFilters] = useState<{ keyword?: string; model?: string; action?: string; status?: string }>({})
  const [historyLimit, setHistoryLimit] = useState(30)
  // 历史多选
  const [selectMode, setSelectMode] = useState(false)
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set())
  // 注入到编辑工作台的参考图（结果区「编辑」/历史选择/编辑生成完成 → 载入中央；nonce 变化即重载）
  const [editSeed, setEditSeed] = useState<{ url: string; nonce: number } | null>(null)
  // 记录由「图像编辑」发起的生成任务 id，完成后把结果自动载入中央画布
  const editTaskIdsRef = useRef<Set<number>>(new Set())

  // 图片模型唯一来源：model_manager 的 mm_model(model_type=image)
  const { data: models = [], isError: modelsError } = useQuery({
    queryKey: ['all-models', 'image'],
    queryFn: () => getAllModels('image'),
  })
  // 模型列表加载失败（常见于非超管用户缺 model-manager 接口 casbin → 403），明确提示而非静默卡住
  useEffect(() => {
    if (modelsError) toast.error('模型列表加载失败，可能无访问权限，请联系管理员授权')
  }, [modelsError])
  // 系统默认图片模型(模型管理-默认配置)，用于初始选中
  const { data: defaults } = useQuery({ queryKey: ['model-defaults'], queryFn: getDefaults })
  const selectedModel = models.find((model) => String(model.id) === selectedModelId)
  const generateMutation = useCreateAiImage()
  const batchMutation = useBatchCreateAiImage()
  const deleteMutation = useDeleteAiImage()
  const batchDeleteMutation = useBatchDeleteAiImages()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const { data: historyData, refetch: refetchHistory, isFetching: isHistoryFetching } = useAiImages({
    page: 1,
    pageSize: historyLimit,
    keyword: historyFilters.keyword || undefined,
    model: historyFilters.model || undefined,
    action: historyFilters.action as ('generate' | 'edit' | undefined),
    status: historyFilters.status as ('pending' | 'processing' | 'completed' | 'failed' | 'unknown' | undefined),
  })
  const historyImages = useMemo(() => historyData?.list ?? [], [historyData])
  const historyTotal = historyData?.total ?? 0
  const hasMoreHistory = historyImages.length < historyTotal
  // 加载失败(404/失效)的缩略图 ID 集合——这类是 completed 但图挂了，不是 failed 状态
  const [brokenIds, setBrokenIds] = useState<Set<number>>(new Set())
  // 只在提交那一刻禁用按钮；任务在后台跑时可继续提交（后端本就并发，互不阻塞）
  const submitting = generateMutation.isPending || batchMutation.isPending
  // 中间预览跟随「当前查看的任务」；其状态从历史列表(单一请求)派生，不再逐个轮询
  const watchingInFlight = !!currentTaskId
  const cleanableFailedIds = useMemo(
    () => historyImages.filter((i) => i.status === 'failed' && canDeleteAiImage(i)).map((i) => i.ID),
    [historyImages],
  )
  // 失效图：completed 且缩略图加载失败的（仅取仍在当前列表里的）
  const brokenIdList = useMemo(
    () => historyImages.filter((i) => i.status === 'completed' && brokenIds.has(i.ID) && canDeleteAiImage(i)).map((i) => i.ID),
    [historyImages, brokenIds]
  )
  // 看图画廊：历史里已完成且未失效的结果图，供灯箱左右切换
  const galleryUrls = useMemo(
    () => historyImages.filter((i) => i.status === 'completed' && i.resultImageList?.[0] && !brokenIds.has(i.ID)).map((i) => i.resultImageList![0]),
    [historyImages, brokenIds],
  )
  const openLightbox = (images: string[], index: number) => {
    if (images.length === 0 || index < 0) return
    setLightbox({ images, index })
  }
  // 打开某张结果图：优先在画廊里定位(可左右切换)，否则单图
  const openResult = (url: string) => {
    if (!url) return
    const gi = galleryUrls.indexOf(url)
    openLightbox(gi >= 0 ? galleryUrls : [url], gi >= 0 ? gi : 0)
  }
  const cleanableCount = cleanableFailedIds.length + brokenIdList.length
  const cleaning = batchDeleteMutation.isPending
  const markBroken = (id: number) =>
    setBrokenIds((prev) => (prev.has(id) ? prev : new Set(prev).add(id)))
  const handleCleanup = async () => {
    const ok = await confirm({
      title: '清除失败/无效记录',
      description: `确定清除 ${cleanableCount} 条可安全删除的记录吗？（失败 ${cleanableFailedIds.length} 条 + 失效图 ${brokenIdList.length} 条）此操作不可撤销。`,
      confirmText: '清除',
      variant: 'destructive',
    })
    if (!ok) return
    await batchDeleteMutation.mutateAsync([...new Set([...cleanableFailedIds, ...brokenIdList])])
    setBrokenIds(new Set())
    await refetchHistory()
  }

  // 把当前查看任务的最新状态从历史列表同步到预览；终态后解除“查看中”。
  useEffect(() => {
    if (!currentTaskId) return
    const watched = historyImages.find((i) => i.ID === currentTaskId)
    if (watched) {
      setGeneratedImage(watched)
      if (watched.status === 'completed' || watched.status === 'failed' || watched.status === 'unknown') {
        // 「图像编辑」发起的任务完成后，把结果自动载入中央画布
        if (watched.status === 'completed' && editTaskIdsRef.current.has(watched.ID)) {
          const url = watched.resultImageList?.[0]
          if (url) setEditSeed({ url, nonce: watched.ID })
        }
        setCurrentTaskId(null)
      }
    }
  }, [historyImages, currentTaskId])

  // 初始选中：优先系统默认图片模型，否则取第一个
  useEffect(() => {
    if (models.length > 0 && !selectedModelId) {
      const defaultID = defaults?.image?.modelId
      const fallback = models.find((model) => model.id === defaultID) || models[0]
      setSelectedModelId(String(fallback.id))
    }
  }, [models, selectedModelId, defaults])

  // 文生图 / 批量处理：左侧统一提交
  const handleGenerate = () => {
    if (!prompt.trim() || !selectedModel) return
    if (activeTab === 'batch') {
      if (batchImages.length === 0) return
      batchMutation.mutate({
        modelId: selectedModel.id, model: selectedModel.name, action: 'edit', prompt: prompt.trim(),
        aspectRatio, imageUrls: batchImages.map((img) => img.url),
      })
      return
    }
    // 文生图：负向提示词拼进提示词(网关模型无独立 negative 字段)；数量=提交 N 个独立任务
    const neg = negativePrompt.trim() ? `\n\n请避免出现：${negativePrompt.trim()}` : ''
    const finalPrompt = prompt.trim() + neg
    const n = Math.max(1, Math.min(4, count))
    for (let i = 0; i < n; i++) {
      generateMutation.mutate(
        { modelId: selectedModel.id, model: selectedModel.name, action: 'generate', prompt: finalPrompt, aspectRatio },
        i === 0 ? { onSuccess: (data) => { setCurrentTaskId(data.ID); setGeneratedImage(data) } } : undefined,
      )
    }
  }

  // 批量繁殖：把 AI 扩写好的 N 条提示词逐条丢进既有文生图管线，结果自动进历史画廊(可打包下载)
  const handleBulkGenerate = (bulkPrompts: string[]) => {
    if (!selectedModel || bulkPrompts.length === 0) return
    bulkPrompts.forEach((p, i) => {
      generateMutation.mutate(
        { modelId: selectedModel.id, model: selectedModel.name, action: 'generate', prompt: p, aspectRatio },
        i === 0 ? { onSuccess: (data) => { setCurrentTaskId(data.ID); setGeneratedImage(data) } } : undefined,
      )
    })
    toast.success(`已提交 ${bulkPrompts.length} 个生成任务，结果见下方生成历史`)
  }

  // 图像编辑（整图 / 局部涂抹 / 色框精修）：定位标注已在工作台处理，这里只走既有「编辑图片」管线
  const handleEditSubmit = ({ prompt: editPrompt, imageUrls, aspectRatio: ar, maskBase64 }: EditSubmitArgs) => {
    if (!selectedModel || imageUrls.length === 0) return
    generateMutation.mutate(
      { modelId: selectedModel.id, model: selectedModel.name, action: 'edit', prompt: editPrompt, aspectRatio: ar, imageUrls, maskBase64 },
      {
        onSuccess: (data) => {
          editTaskIdsRef.current.add(data.ID)
          setCurrentTaskId(data.ID)
          setGeneratedImage(data)
        },
      },
    )
  }

  const handleDownload = (imageUrl: string) => {
    const link = document.createElement('a')
    link.href = imageUrl
    link.download = `ai-image-${Date.now()}.png`
    link.target = '_blank'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }

  // 复用设置：把某条记录的提示词/模型/比例填回文生图表单
  const handleReuseSettings = (image: AiImageResponse) => {
    if (image.prompt) setPrompt(image.prompt)
    const reusedModel = models.find((m) => m.id === image.modelId) || models.find((m) => m.name === image.model)
    if (reusedModel) setSelectedModelId(String(reusedModel.id))
    if (image.aspectRatio) setAspectRatio(image.aspectRatio as AspectRatio)
    setActiveTab('text')
    toast.success('已复用该作品的设置')
  }

  const handleCopyPrompt = async (text?: string) => {
    if (!text) return
    try {
      await navigator.clipboard.writeText(text)
      toast.success('提示词已复制')
    } catch (error) {
      console.warn('[ai-image-gen] 复制提示词失败:', error)
      toast.error('复制失败')
    }
  }

  // 改筛选时回到第一页窗口
  const setFilter = (patch: Partial<typeof historyFilters>) => {
    setHistoryFilters((prev) => ({ ...prev, ...patch }))
    setHistoryLimit(30)
    // 切换筛选可能把"正在监听的在途任务"挤出当前列表，解除监听避免 spinner 卡死
    setCurrentTaskId(null)
  }

  // 重试：按某条记录的参数重新生成（纯前端复用 createAiImage，无需新接口）
  const handleRetry = (image: AiImageResponse) => {
    if (!canRetryAiImage(image)) {
      toast.warning(getAiImageBillingSummary(image))
      return
    }
    if (!image.model) return
    const ar = (image.aspectRatio || '1:1') as AspectRatio
    if (image.action === 'edit') {
      const urls = image.sourceImageList?.filter(Boolean) ?? []
      if (urls.length === 0) return
      generateMutation.mutate(
        { model: image.model, action: 'edit', prompt: image.prompt, aspectRatio: ar, imageUrls: urls },
        { onSuccess: (data) => { setCurrentTaskId(data.ID); setGeneratedImage(data) } },
      )
    } else {
      generateMutation.mutate(
        { model: image.model, action: 'generate', prompt: image.prompt, aspectRatio: ar },
        { onSuccess: (data) => { setCurrentTaskId(data.ID); setGeneratedImage(data) } },
      )
    }
  }

  // 多选
  const toggleSelect = (id: number) =>
    setSelectedIds((prev) => {
      const n = new Set(prev)
      if (n.has(id)) n.delete(id)
      else n.add(id)
      return n
    })
  const exitSelect = () => {
    setSelectMode(false)
    setSelectedIds(new Set())
  }
  const selectAll = () => setSelectedIds(new Set(historyImages.map((i) => i.ID)))
  const handleBatchDeleteSelected = async () => {
    if (selectedIds.size === 0) return
    const blocked = historyImages.find((image) => selectedIds.has(image.ID) && !canDeleteAiImage(image))
    if (blocked) {
      toast.warning(getAiImageDeleteBlockedMessage(blocked))
      return
    }
    const ok = await confirm({
      title: '删除选中记录',
      description: `确定删除选中的 ${selectedIds.size} 条吗？此操作不可恢复。`,
      confirmText: '删除',
      variant: 'destructive',
    })
    if (!ok) return
    await batchDeleteMutation.mutateAsync([...selectedIds])
    exitSelect()
    await refetchHistory()
  }
  // 打包下载 zip（逐张 fetch→压缩；七牛已开 CORS）
  const handleDownloadZip = async (urls: string[]) => {
    if (urls.length === 0) {
      toast.error('没有可下载的图片')
      return
    }
    toast.info('正在打包...')
    const zip = new JSZip()
    let n = 0
    for (let i = 0; i < urls.length; i++) {
      try {
        const res = await fetch(urls[i], { mode: 'cors' })
        zip.file(`image-${i + 1}.png`, await res.blob())
        n++
      } catch (error) {
        console.warn('[ai-image-gen] 打包图片时跳过下载失败项:', urls[i], error)
      }
    }
    if (n === 0) {
      toast.error('打包失败')
      return
    }
    const content = await zip.generateAsync({ type: 'blob' })
    saveAs(content, `ai-images-${Date.now()}.zip`)
    toast.success(`已打包 ${n} 张`)
  }
  const handleDownloadSelectedZip = () => {
    const urls = historyImages
      .filter((i) => selectedIds.has(i.ID) && i.status === 'completed' && i.resultImageList?.[0] && !brokenIds.has(i.ID))
      .map((i) => i.resultImageList![0])
    handleDownloadZip(urls)
  }

  const handleSelectHistoryImage = (image: AiImageResponse) => {
    // 图像编辑 tab：点历史图直接载入中央画布作为当前图
    if (activeTab === 'edit' && image.status === 'completed') {
      const url = image.resultImageList?.[0]
      if (url) {
        setEditSeed({ url, nonce: Date.now() })
        return
      }
    }
    setGeneratedImage(image)
    setCurrentTaskId(image.status === 'processing' || image.status === 'pending' ? image.ID : null)
  }

  const handleDeleteHistoryImage = async (image: AiImageResponse) => {
    if (!canDeleteAiImage(image)) {
      toast.warning(getAiImageDeleteBlockedMessage(image))
      return
    }
    const shouldDelete = await confirm({
      title: '删除生成记录',
      description: '删除后这条生成记录将无法恢复，是否继续？',
      confirmText: '删除',
      cancelText: '取消',
      variant: 'destructive',
    })

    if (!shouldDelete) {
      return
    }

    setDeletingImageId(image.ID)
    try {
      await deleteMutation.mutateAsync(image.ID)
      if (generatedImage?.ID === image.ID) {
        setGeneratedImage(null)
      }
      if (currentTaskId === image.ID) {
        setCurrentTaskId(null)
      }
      await refetchHistory()
    } finally {
      setDeletingImageId(null)
    }
  }

  // 参考图：取历史记录的 sourceImageList（编辑结果带原图）
  const referenceImages = generatedImage?.sourceImageList?.filter(Boolean) ?? []
  const resultImageUrl = generatedImage?.resultImageList?.[0] ?? ''
  // 「图像编辑」tab 内含整图编辑(基础) + 涂抹/色框(高级模式)
  const isEditing = activeTab === 'edit'
  const isBatch = activeTab === 'batch'
  // 把某张图(结果/当前图)追加进「批量处理」(新增不替换；批量只用 url，file 占位即可)
  const handleAddToBatch = (url: string) => {
    if (!url) return
    setBatchImages((prev) => [
      ...prev,
      {
        id: `${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
        file: new File([], 'reference.png', { type: 'image/png' }),
        url,
        previewUrl: url,
        uploading: false,
      },
    ])
    toast.success('已加入批量处理')
  }
  // 图像编辑状态：控制区(左)与画布区(中)共用同一份；hook 顶层调用，仅 isEditing 时渲染对应 UI
  const edit = useImageEdit({
    model: selectedModel?.name || '',
    submitting,
    generatedImage,
    onSubmit: handleEditSubmit,
    seedImage: editSeed,
    onSeedConsumed: () => setEditSeed(null),
  })
  // 「加入参考图」按当前 tab 落地：批量处理→批量；图像编辑/文生图→进入图像编辑并追加参考图(新增不替换)
  const handleAddReference = (url: string) => {
    if (!url) return
    if (activeTab === 'batch') {
      handleAddToBatch(url)
      return
    }
    edit.addReferenceFromUrl(url)
    if (activeTab !== 'edit') setActiveTab('edit')
  }

  return (
    <div className="ai-image-page flex h-[calc(100dvh-80px)] w-full min-h-0 overflow-hidden bg-background md:h-[calc(100dvh-112px)]">
      {/* Left: Config Panel */}
      <div className="w-80 shrink-0 border-r flex flex-col">
        <div className="h-12 border-b flex items-center px-4 shrink-0">
          <span className="text-sm font-medium">生成配置</span>
        </div>
        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          <Field>
            <FieldLabel className="text-xs">模型</FieldLabel>
            <MediaModelSelector
              modelType="image"
              valueType="id"
              value={selectedModelId}
              onChange={setSelectedModelId}
              className="h-9 w-full"
            />
          </Field>
          <Tabs value={activeTab} onValueChange={setActiveTab}>
            <TabsList className="grid w-full grid-cols-3">
              <TabsTrigger value="text" className="text-xs">文生图</TabsTrigger>
              <TabsTrigger value="edit" className="text-xs">图像编辑</TabsTrigger>
              <TabsTrigger value="batch" className="text-xs">批量</TabsTrigger>
            </TabsList>
          </Tabs>

          {isEditing ? (
            <ImageEditControls edit={edit} />
          ) : isBatch ? (
            <div className="space-y-4">
              {/* 批量两种玩法：母提示词繁殖 / 多图同提示词处理 */}
              <div className="grid grid-cols-2 gap-1.5">
                {([
                  { v: 'breed', label: '提示词繁殖', hint: '一段母提示词 → N 条' },
                  { v: 'multi', label: '多图处理', hint: '多图 + 同一提示词' },
                ] as const).map((o) => (
                  <button
                    key={o.v}
                    type="button"
                    onClick={() => setBatchSubMode(o.v)}
                    className={cn(
                      'rounded-md border px-2 py-1.5 text-center transition-all',
                      batchSubMode === o.v
                        ? 'border-primary bg-primary/10 text-primary'
                        : 'border-border text-muted-foreground hover:border-primary/50',
                    )}
                  >
                    <div className="text-xs font-medium">{o.label}</div>
                    <div className="text-[10px] opacity-70">{o.hint}</div>
                  </button>
                ))}
              </div>

              {batchSubMode === 'breed' ? (
                <>
                  <Field>
                    <FieldLabel className="text-xs">横纵比</FieldLabel>
                    <AspectRatioPicker value={aspectRatio} onChange={(v) => v !== 'auto' && setAspectRatio(v)} />
                  </Field>
                  <BulkBreedPanel submitting={submitting} onGenerate={handleBulkGenerate} />
                </>
              ) : (
                <>
                  <BatchImageUploader images={batchImages} onImagesChange={setBatchImages} title="批量图片" description="上传多张图片，用同一套提示词批量处理" />
                  <PromptInput value={prompt} onChange={setPrompt} />
                  <Field>
                    <FieldLabel className="text-xs">横纵比</FieldLabel>
                    <AspectRatioPicker value={aspectRatio} onChange={(v) => v !== 'auto' && setAspectRatio(v)} />
                  </Field>
                  <Button
                    onClick={handleGenerate}
                    disabled={submitting || !selectedModel || !prompt.trim() || batchImages.length === 0 || batchImages.some((i) => i.uploading)}
                    className="w-full h-10"
                  >
                    {submitting ? (
                      <><Loader2 className="mr-2 h-4 w-4 animate-spin" />提交中...</>
                    ) : (
                      <><Wand2 className="mr-2 h-4 w-4" />批量处理（{batchImages.length}）</>
                    )}
                  </Button>
                </>
              )}
            </div>
          ) : (
            <>
              <PromptInput value={prompt} onChange={setPrompt} />

              <Field>
                <FieldLabel className="text-xs">负向提示词（可选）</FieldLabel>
                <Textarea
                  value={negativePrompt}
                  onChange={(e) => setNegativePrompt(e.target.value)}
                  placeholder="不希望出现的内容，如：文字、水印、多余的手"
                  rows={2}
                  className="resize-none text-sm"
                />
              </Field>
              <Field>
                <FieldLabel className="text-xs">数量</FieldLabel>
                <div className="grid grid-cols-4 gap-1.5">
                  {[1, 2, 3, 4].map((n) => (
                    <button
                      key={n}
                      type="button"
                      onClick={() => setCount(n)}
                      className={cn('py-1.5 rounded-md border text-xs transition-all',
                        count === n ? 'border-primary bg-primary/10 text-primary font-medium' : 'border-border text-muted-foreground hover:border-primary/50')}
                    >
                      {n} 张
                    </button>
                  ))}
                </div>
              </Field>

              <Field>
                <FieldLabel className="text-xs">横纵比</FieldLabel>
                <AspectRatioPicker value={aspectRatio} onChange={(v) => v !== 'auto' && setAspectRatio(v)} />
              </Field>

              <Button onClick={handleGenerate} disabled={submitting || !selectedModel || !prompt.trim()} className="w-full h-10 mt-2">
                {submitting ? (
                  <><Loader2 className="mr-2 h-4 w-4 animate-spin" />提交中...</>
                ) : (
                  <><Wand2 className="mr-2 h-4 w-4" />生成图片</>
                )}
              </Button>
            </>
          )}
        </div>
      </div>
      {/* Right: Edit Workspace / Result Display */}
      <div className="flex-1 flex flex-col overflow-hidden bg-muted/30">
        <div className={cn('flex-1 min-h-0',
          isEditing ? 'flex p-4 overflow-hidden' : 'flex flex-col items-center justify-center p-6 gap-4 overflow-y-auto')}>
          {isEditing ? (
            <ImageEditCanvas edit={edit} onAddReference={handleAddReference} onDownload={handleDownload} />
          ) : watchingInFlight && !generatedImage?.resultImageList?.length ? (
            <div className="flex flex-col items-center gap-4 w-full max-w-xs">
              <div className="relative">
                <div className="h-16 w-16 rounded-full border-4 border-muted" />
                <Loader2 className="h-16 w-16 animate-spin absolute inset-0 text-primary" />
              </div>
              <p className="font-medium text-muted-foreground">正在生成中...</p>
              <GenerationProgress
                id={generatedImage?.ID}
                status={generatedImage?.status}
                createdAt={generatedImage?.CreatedAt}
                model={generatedImage?.model || selectedModel?.name || ''}
              />
            </div>
          ) : generatedImage?.status === 'failed' ? (
            <div className="flex flex-col items-center text-muted-foreground">
              <ImageIcon className="h-16 w-16 text-destructive mb-4" />
              <p className="text-sm text-destructive">生成失败</p>
              <p className="text-xs mt-2">{generatedImage.errorMessage || '请重试'}</p>
              <p className="mt-2 text-xs">{getAiImageBillingSummary(generatedImage)}</p>
              {canRetryAiImage(generatedImage) && (
                <Button variant="outline" size="sm" className="mt-4 gap-1.5" onClick={() => handleRetry(generatedImage)}>
                  <RotateCw className="h-3.5 w-3.5" />重试
                </Button>
              )}
            </div>
          ) : generatedImage?.status === 'unknown' ? (
            <div className="flex max-w-md flex-col items-center text-center text-muted-foreground">
              <AlertTriangle className="mb-4 h-16 w-16 text-amber-600" />
              <p className="text-sm font-medium text-amber-700">结果未知</p>
              <p className="mt-2 text-xs leading-5">
                该任务可能已被供应商执行并计费。请勿直接重试，以免重复扣费；请联系管理员核对供应商记录与账单。
              </p>
            </div>
          ) : resultImageUrl ? (
            <>
              <div className="flex items-start justify-center gap-6 max-w-5xl w-full">
                {/* Reference images */}
                {referenceImages.length > 0 && (<>
                  <div className="flex flex-col items-center">
                    <div className="text-xs text-muted-foreground mb-2">参考图片</div>
                    <div className="relative group rounded-lg overflow-hidden bg-background shadow ring-1 ring-border cursor-pointer"
                      onClick={() => openLightbox(referenceImages, 0)}>
                      <img src={referenceImages[0]} alt="参考" className="max-h-[32vh] w-auto object-contain" />
                      <div className="absolute inset-0 bg-black/0 group-hover:bg-black/10 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                        <Maximize2 className="h-6 w-6 text-white drop-shadow" />
                      </div>
                    </div>
                    {referenceImages.length > 1 && (
                      <div className="flex gap-1.5 mt-2">
                        {referenceImages.map((url, i) => (
                          <div key={i} className="w-8 h-8 rounded overflow-hidden cursor-pointer ring-2 ring-offset-1 ring-transparent hover:ring-muted-foreground/40"
                            onClick={() => openLightbox(referenceImages, i)}>
                            <img src={url} alt="" className="w-full h-full object-cover" />
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                  <ArrowRight className="h-6 w-6 text-muted-foreground/50 shrink-0 mt-12" />
                </>)}

                {/* Generated result */}
                <div className="flex flex-col items-center">
                  <div className="text-xs text-muted-foreground mb-2">生成结果</div>
                  <div className="relative group rounded-lg overflow-hidden bg-background shadow-lg ring-2 ring-primary/50 cursor-pointer"
                    onClick={() => openResult(resultImageUrl)}>
                    <img src={resultImageUrl} alt="生成结果" className="max-h-[32vh] w-auto object-contain" crossOrigin="anonymous" referrerPolicy="no-referrer" />
                    <div className="absolute inset-0 bg-black/0 group-hover:bg-black/10 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                      <Maximize2 className="h-6 w-6 text-white drop-shadow" />
                    </div>
                  </div>
                  <ImageEditActions url={resultImageUrl} onAddReference={handleAddReference} onDownload={handleDownload} className="mt-2" />
                </div>
              </div>

              {/* Generation info card */}
              {generatedImage && (
                <Card className="w-full max-w-4xl bg-background/60 backdrop-blur-sm mt-2">
                  <CardContent className="p-4">
                    <div className="grid md:grid-cols-3 gap-4">
                      <Field>
                        <FieldLabel className="text-xs">模型</FieldLabel>
                        <FieldContent>
                          <Badge variant="secondary" className="font-normal">{generatedImage.model || '-'}</Badge>
                        </FieldContent>
                      </Field>
                      <Field>
                        <FieldLabel className="text-xs">横纵比</FieldLabel>
                        <FieldContent className="text-sm">{generatedImage.aspectRatio || '默认'}</FieldContent>
                      </Field>
                      <Field>
                        <FieldLabel className="text-xs">状态</FieldLabel>
                        <FieldContent>
                          <Badge variant={generatedImage.status === 'completed' ? 'default' : 'secondary'}
                            className={cn('font-normal',
                              generatedImage.status === 'completed' && 'bg-emerald-100 text-emerald-700 hover:bg-emerald-100',
                            )}>
                            {generatedImage.status === 'completed'
                              ? '已完成'
                              : generatedImage.status === 'processing'
                                ? '生成中'
                                : '等待中'}
                          </Badge>
                        </FieldContent>
                      </Field>
                      <Field className="md:col-span-3">
                        <div className="flex items-center justify-between">
                          <FieldLabel className="text-xs">提示词</FieldLabel>
                          <div className="flex items-center gap-1">
                            <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" disabled={!generatedImage.prompt} onClick={() => handleCopyPrompt(generatedImage.prompt)}>
                              <Copy className="mr-1 h-3 w-3" />复制
                            </Button>
                            <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={() => handleReuseSettings(generatedImage)}>
                              <Settings2 className="mr-1 h-3 w-3" />复用设置
                            </Button>
                          </div>
                        </div>
                        <FieldContent>
                          <div className="bg-muted/50 rounded-md p-2 text-sm text-muted-foreground min-h-[40px] break-all">
                            {generatedImage.prompt || '-'}
                          </div>
                        </FieldContent>
                      </Field>
                    </div>
                  </CardContent>
                </Card>
              )}
            </>
          ) : (
            <div className="flex flex-col items-center text-muted-foreground">
              <div className="h-20 w-20 rounded-2xl bg-muted/50 flex items-center justify-center mb-4">
                <ImageIcon className="h-10 w-10 opacity-40" />
              </div>
              <p className="font-medium">开始创作</p>
              <p className="text-sm mt-1">在左侧配置参数后点击生成</p>
            </div>
          )}
        </div>

        {/* Bottom: History strip */}
        <div className="shrink-0 border-t bg-background">
          <div className="flex flex-wrap items-center gap-2 px-4 py-2 border-b">
            {selectMode ? (
              <>
                <span className="shrink-0 text-xs font-medium">已选 {selectedIds.size} / {historyImages.length}</span>
                <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={selectAll}>全选</Button>
                <div className="ml-auto flex items-center gap-1">
                  <Button variant="ghost" size="sm" className="h-6 gap-1 px-2 text-xs" disabled={selectedIds.size === 0} onClick={handleDownloadSelectedZip}>
                    <FileArchive className="h-3 w-3" />打包下载
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-6 gap-1 px-2 text-xs text-destructive hover:text-destructive"
                    disabled={
                      selectedIds.size === 0 ||
                      batchDeleteMutation.isPending ||
                      historyImages.some((image) => selectedIds.has(image.ID) && !canDeleteAiImage(image))
                    }
                    onClick={handleBatchDeleteSelected}
                    title={
                      historyImages.find((image) => selectedIds.has(image.ID) && !canDeleteAiImage(image))
                        ? '所选记录中包含账务未收口或仍在生成的任务'
                        : '删除选中记录'
                    }
                  >
                    <Trash2 className="h-3 w-3" />删除选中
                  </Button>
                  <Button variant="ghost" size="sm" className="h-6 px-2 text-xs" onClick={exitSelect}>退出多选</Button>
                </div>
              </>
            ) : (
              <>
                <span className="shrink-0 text-xs font-medium text-muted-foreground">
                  生成历史{historyTotal > 0 && ` (${historyTotal})`}
                </span>
                <div className="relative">
                  <Search className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
                  <Input
                    value={historyFilters.keyword ?? ''}
                    onChange={(e) => setFilter({ keyword: e.target.value })}
                    placeholder="搜索提示词"
                    className="h-7 w-40 pl-7 text-xs"
                  />
                </div>
                <Select value={historyFilters.model ?? 'all'} onValueChange={(v) => setFilter({ model: v === 'all' ? undefined : v })}>
                  <SelectTrigger className="h-7 w-28 text-xs"><SelectValue placeholder="模型" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部模型</SelectItem>
                    {models.map((m) => <SelectItem key={m.name} value={m.name}>{m.name}</SelectItem>)}
                  </SelectContent>
                </Select>
                <Select value={historyFilters.action ?? 'all'} onValueChange={(v) => setFilter({ action: v === 'all' ? undefined : v })}>
                  <SelectTrigger className="h-7 w-24 text-xs"><SelectValue placeholder="类型" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部类型</SelectItem>
                    {ACTION_OPTIONS.map((o) => <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>)}
                  </SelectContent>
                </Select>
                <Select value={historyFilters.status ?? 'all'} onValueChange={(v) => setFilter({ status: v === 'all' ? undefined : v })}>
                  <SelectTrigger className="h-7 w-24 text-xs"><SelectValue placeholder="状态" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部状态</SelectItem>
                    {AI_IMAGE_STATUS_OPTIONS.map((o) => <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>)}
                  </SelectContent>
                </Select>
                <div className="ml-auto flex items-center gap-1">
                  {historyImages.length > 0 && (
                    <Button variant="ghost" size="sm" className="h-6 gap-1 px-2 text-xs" onClick={() => setSelectMode(true)}>
                      <ListChecks className="h-3 w-3" />多选
                    </Button>
                  )}
                  {galleryUrls.length > 0 && (
                    <Button variant="ghost" size="sm" className="h-6 gap-1 px-2 text-xs" onClick={() => handleDownloadZip(galleryUrls)}>
                      <Download className="h-3 w-3" />下载全部 ({galleryUrls.length})
                    </Button>
                  )}
                  {cleanableCount > 0 && (
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-6 text-xs gap-1 px-2 text-destructive hover:text-destructive"
                      disabled={cleaning}
                      onClick={handleCleanup}
                    >
                      <Trash2 className={cn('h-3 w-3', cleaning && 'animate-pulse')} />
                      清除失败/无效 ({cleanableCount})
                    </Button>
                  )}
                  <Button variant="ghost" size="sm" className="h-6 text-xs gap-1 px-2" onClick={() => refetchHistory()} disabled={isHistoryFetching}>
                    <RefreshCw className={cn('h-3 w-3', isHistoryFetching && 'animate-spin')} />刷新
                  </Button>
                </div>
              </>
            )}
          </div>
          <ScrollArea className="w-full">
            <div className="flex gap-2 p-3 min-h-[88px]">
              {historyImages.length === 0 ? (
                <div className="flex items-center justify-center w-full text-xs text-muted-foreground">暂无生成记录</div>
              ) : (
                historyImages.map((img) => (
                  <div key={img.ID}
                    className={cn('group relative shrink-0 w-16 h-16 rounded-md overflow-hidden cursor-pointer transition-all ring-2 ring-offset-2 ring-offset-background',
                      (selectMode ? selectedIds.has(img.ID) : generatedImage?.ID === img.ID) ? 'ring-primary' : 'ring-transparent hover:ring-muted-foreground/40'
                    )}
                    onClick={() => (selectMode ? toggleSelect(img.ID) : handleSelectHistoryImage(img))}>
                    {selectMode ? (
                      <div className={cn('absolute right-1 top-1 z-10 flex h-4 w-4 items-center justify-center rounded-full border shadow-sm',
                        selectedIds.has(img.ID) ? 'border-primary bg-primary text-primary-foreground' : 'border-white/80 bg-background/70')}>
                        {selectedIds.has(img.ID) && <Check className="h-3 w-3" />}
                      </div>
                    ) : (
                      <>
                        {img.status === 'completed' && img.resultImageList?.[0] && !brokenIds.has(img.ID) && (
                          <Button
                            variant="secondary"
                            size="icon"
                            title="查看大图"
                            className="absolute left-1 top-1 z-10 h-5 w-5 rounded-full bg-background/90 opacity-0 shadow-sm transition-opacity group-hover:opacity-100 hover:bg-background"
                            onClick={(event) => {
                              event.stopPropagation()
                              openResult(img.resultImageList![0])
                            }}
                          >
                            <Maximize2 className="h-3 w-3" />
                          </Button>
                        )}
                        {canRetryAiImage(img) && (
                          <Button
                            variant="secondary"
                            size="icon"
                            title="重试"
                            className="absolute left-1 top-1 z-10 h-5 w-5 rounded-full bg-background/90 opacity-0 shadow-sm transition-opacity group-hover:opacity-100 hover:bg-background"
                            onClick={(event) => {
                              event.stopPropagation()
                              handleRetry(img)
                            }}
                          >
                            <RotateCw className="h-3 w-3" />
                          </Button>
                        )}
                        <Button
                          variant="secondary"
                          size="icon"
                          title={canDeleteAiImage(img) ? '删除' : getAiImageDeleteBlockedMessage(img)}
                          className="absolute right-1 top-1 z-10 h-5 w-5 rounded-full bg-background/90 text-destructive shadow-sm transition-opacity hover:bg-background"
                          onClick={(event) => {
                            event.stopPropagation()
                            void handleDeleteHistoryImage(img)
                          }}
                          disabled={deleteMutation.isPending || !canDeleteAiImage(img)}
                        >
                          {deletingImageId === img.ID ? (
                            <Loader2 className="h-3 w-3 animate-spin" />
                          ) : (
                            <Trash2 className="h-3 w-3" />
                          )}
                        </Button>
                      </>
                    )}
                    {img.status === 'completed' && img.resultImageList?.length && !brokenIds.has(img.ID) ? (
                      <img
                        src={img.resultImageList[0]}
                        alt=""
                        className="w-full h-full object-cover"
                        onError={() => markBroken(img.ID)}
                      />
                    ) : img.status === 'unknown' ? (
                      <div className="flex h-full w-full flex-col items-center justify-center bg-amber-500/10">
                        <AlertTriangle className="h-4 w-4 text-amber-600" />
                        <span className="mt-0.5 text-[9px] text-amber-700">结果未知</span>
                      </div>
                    ) : img.status === 'failed' || (img.status === 'completed' && brokenIds.has(img.ID)) ? (
                      <div className="w-full h-full flex flex-col items-center justify-center bg-destructive/10">
                        <X className="h-4 w-4 text-destructive" />
                        <span className="text-[9px] text-destructive mt-0.5">{img.status === 'failed' ? '失败' : '失效'}</span>
                      </div>
                    ) : (
                      <div className="w-full h-full flex flex-col items-center justify-center bg-muted">
                        <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                        <span className="text-[9px] text-muted-foreground mt-0.5">生成中</span>
                      </div>
                    )}
                  </div>
                ))
              )}
            </div>
            <ScrollBar orientation="horizontal" />
          </ScrollArea>
          {hasMoreHistory && (
            <div className="flex justify-center border-t py-1.5">
              <Button variant="ghost" size="sm" className="h-7 gap-1 text-xs" onClick={() => setHistoryLimit((l) => l + 30)} disabled={isHistoryFetching}>
                <ChevronDown className="h-3.5 w-3.5" />加载更多
              </Button>
            </div>
          )}
        </div>
      </div>
      {/* 全屏看图（缩放/平移/左右切换） */}
      {lightbox && (
        <ImageLightbox
          images={lightbox.images}
          index={lightbox.index}
          onIndexChange={(i) => setLightbox((lb) => (lb ? { ...lb, index: i } : lb))}
          onClose={() => setLightbox(null)}
          onDownload={handleDownload}
        />
      )}
      <ConfirmDialog />
    </div>
  )
}
