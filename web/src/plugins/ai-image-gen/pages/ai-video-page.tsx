import { useState, useEffect, useMemo } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { ScrollArea, ScrollBar } from '@/components/ui/scroll-area'
import { Field, FieldLabel, FieldContent } from '@/components/ui/field'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useQuery } from '@tanstack/react-query'
import { getAllModels, getDefaults } from '@/plugins/model-manager/api'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import { Loader2, Wand2, Film, X, Download, RefreshCw, Trash2, Search, ChevronDown } from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  useCreateAiVideo,
  useAiVideos,
  useDeleteAiVideo,
  useDeleteFailedAiVideos,
  useBatchDeleteAiVideos,
} from '../hooks'
import {
  getResolutionOptions,
  isMiniMaxH3Model,
  MINIMAX_H3_DURATION_OPTIONS,
  RESOLUTION_POINT_FACTOR,
  type Resolution,
} from '../lib/seedance-resolution'
import type { AiVideoResponse } from '../types'
import { STATUS_OPTIONS } from '../types'
import { PromptInput, GenerationProgress, BulkBreedPanel } from '../components'
import UploadImage from '@/components/common/upload/UploadImage'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { toast } from 'sonner'

type Orientation = 'landscape' | 'portrait' | 'square'
type Duration = number

const ORIENTATION_OPTIONS: { label: string; value: Orientation; ratio: string }[] = [
  { label: '横屏', value: 'landscape', ratio: '16:9' },
  { label: '竖屏', value: 'portrait', ratio: '9:16' },
  { label: '正方形', value: 'square', ratio: '1:1' },
]

const MODEL_PRIORITY = ['veo3_fast', 'veo3', 'sora-2'] as const
const VEO_MODELS = new Set(['veo3_fast', 'veo3'])
const VEO_DURATION_OPTIONS: Duration[] = [5, 8]
const STORYBOARD_DURATION_OPTIONS: Duration[] = [5, 10, 15]
// Seedance 2.0：原生支持 4-15s 可控时长(离散给一组常用档)。1.0 仅 5/10s。
const SEEDANCE2_DURATION_OPTIONS: Duration[] = [4, 5, 6, 8, 10, 12, 15]
const SEEDANCE1_DURATION_OPTIONS: Duration[] = [5, 10]
const isSeedanceModel = (model: string) => model.toLowerCase().includes('seedance')
const isSeedance2Model = (model: string) => /seedance-?2/.test(model.toLowerCase())

const getPreferredModel = (models: { name: string }[]) => {
  // 优先选最新的火山 Seedance 2.0，其次任意 Seedance，再按既有优先级
  const seedance2 = models.find((model) => isSeedance2Model(model.name))
  if (seedance2) {
    return seedance2.name
  }
  const seedance = models.find((model) => isSeedanceModel(model.name))
  if (seedance) {
    return seedance.name
  }
  for (const modelName of MODEL_PRIORITY) {
    const matched = models.find((model) => model.name === modelName)
    if (matched) {
      return matched.name
    }
  }
  return models[0]?.name ?? ''
}

const getDurationOptions = (model: string): Duration[] => {
  if (VEO_MODELS.has(model)) {
    return VEO_DURATION_OPTIONS
  }
  if (isMiniMaxH3Model(model)) {
    return MINIMAX_H3_DURATION_OPTIONS
  }
  if (isSeedance2Model(model)) {
    return SEEDANCE2_DURATION_OPTIONS
  }
  if (isSeedanceModel(model)) {
    return SEEDANCE1_DURATION_OPTIONS
  }
  return STORYBOARD_DURATION_OPTIONS
}

const getReferenceImageLimit = (model: string) => {
  if (model === 'veo3_fast') {
    return 3
  }
  if (model === 'veo3') {
    return 2
  }
  return null
}

const getOrientationLabel = (video: Pick<AiVideoResponse, 'orientation' | 'aspectRatio'>) => {
  const aspectRatio = video.aspectRatio ?? ''

  if (video.orientation === 'landscape' || ['16:9', '4:3', '3:2'].includes(aspectRatio)) {
    return '横屏'
  }
  if (video.orientation === 'portrait' || ['9:16', '3:4', '2:3'].includes(aspectRatio)) {
    return '竖屏'
  }
  if (aspectRatio === '1:1') {
    return '正方形'
  }
  return '-'
}

// FrameSlot 单图槽位（首帧 / 尾帧）：空态显示上传框，已传显示缩略图 + 清除。
const FrameSlot = ({
  label,
  url,
  pathPrefix,
  onUpload,
  onClear,
}: {
  label: string
  url: string
  pathPrefix: string
  onUpload: (url: string) => void
  onClear: () => void
}) => (
  <div className="space-y-1">
    <span className="text-[10px] text-muted-foreground">{label}</span>
    {url ? (
      <div className="relative aspect-square group">
        <img src={url} alt={label} className="w-full h-full object-cover rounded-lg border" />
        <Button
          variant="destructive"
          size="icon"
          onClick={onClear}
          className="absolute -top-1.5 -right-1.5 h-5 w-5 rounded-full z-10 opacity-0 group-hover:opacity-100 transition-opacity"
        >
          <X className="h-3 w-3" />
        </Button>
      </div>
    ) : (
      <UploadImage
        mode="dropzone"
        pathPrefix={pathPrefix}
        onSuccess={onUpload}
        fileSize={10240}
        maxWH={2048}
        className="w-full aspect-square"
        compact
      />
    )}
  </div>
)

export const AiVideoPage = () => {
  const [mode, setMode] = useState<'single' | 'bulk'>('single')
  const [prompt, setPrompt] = useState('')
  const [selectedModel, setSelectedModel] = useState('')
  const [orientation, setOrientation] = useState<Orientation>('landscape')
  const [duration, setDuration] = useState<Duration>(5)
  const [resolution, setResolution] = useState<Resolution>('720p')
  const [imageUrls, setImageUrls] = useState<string[]>([])
  const [firstFrameUrl, setFirstFrameUrl] = useState('')
  const [lastFrameUrl, setLastFrameUrl] = useState('')
  const [currentTaskId, setCurrentTaskId] = useState<number | null>(null)
  const [generatedVideo, setGeneratedVideo] = useState<AiVideoResponse | null>(null)
  const [previewImage, setPreviewImage] = useState<string | null>(null)
  const [deletingVideoId, setDeletingVideoId] = useState<number | null>(null)
  // 历史筛选 + 分页
  const [historyFilters, setHistoryFilters] = useState<{ keyword?: string; model?: string; status?: string }>({})
  const [historyLimit, setHistoryLimit] = useState(30)

  // 视频模型唯一来源：model_manager 的 mm_model(model_type=video)
  const { data: modelList = [], isError: modelsError } = useQuery({
    queryKey: ['all-models', 'video'],
    queryFn: () => getAllModels('video'),
  })
  // 模型列表加载失败（常见于非超管用户缺 model-manager 接口 casbin → 403），明确提示而非静默卡住
  useEffect(() => {
    if (modelsError) toast.error('模型列表加载失败，可能无访问权限，请联系管理员授权')
  }, [modelsError])
  // 系统默认视频模型(模型管理-默认配置)，用于初始选中
  const { data: defaults } = useQuery({ queryKey: ['model-defaults'], queryFn: getDefaults })
  const generateMutation = useCreateAiVideo()
  const deleteMutation = useDeleteAiVideo()
  const deleteFailedMutation = useDeleteFailedAiVideos()
  const batchDeleteMutation = useBatchDeleteAiVideos()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const {
    data: historyData,
    refetch: refetchHistory,
    isFetching: isHistoryFetching,
  } = useAiVideos({
    page: 1,
    pageSize: historyLimit,
    keyword: historyFilters.keyword || undefined,
    model: historyFilters.model || undefined,
    status: historyFilters.status as ('pending' | 'processing' | 'completed' | 'failed' | undefined),
  })
  const historyVideos = useMemo(() => historyData?.list ?? [], [historyData])
  const historyTotal = historyData?.total ?? 0
  const hasMoreHistory = historyVideos.length < historyTotal
  const setFilter = (patch: Partial<typeof historyFilters>) => {
    setHistoryFilters((prev) => ({ ...prev, ...patch }))
    setHistoryLimit(30)
    // 切换筛选可能把"正在监听的在途任务"挤出当前列表，解除监听避免 spinner 卡死
    setCurrentTaskId(null)
  }
  const [brokenIds, setBrokenIds] = useState<Set<number>>(new Set())
  // 只在提交那一刻禁用按钮；任务后台跑时可继续提交（后端并发）
  const submitting = generateMutation.isPending
  const watchingInFlight = !!currentTaskId
  const failedCount = historyVideos.filter((i) => i.status === 'failed').length
  // 失效视频：completed 但缩略图加载失败的（仅取仍在当前列表里的）
  const brokenIdList = useMemo(
    () => historyVideos.filter((i) => i.status === 'completed' && brokenIds.has(i.ID)).map((i) => i.ID),
    [historyVideos, brokenIds]
  )
  const cleanableCount = failedCount + brokenIdList.length
  const cleaning = deleteFailedMutation.isPending || batchDeleteMutation.isPending
  const markBroken = (id: number) =>
    setBrokenIds((prev) => (prev.has(id) ? prev : new Set(prev).add(id)))
  const handleCleanup = async () => {
    const ok = await confirm({
      title: '清除失败/无效记录',
      description: `确定清除 ${cleanableCount} 条记录吗？（失败 ${failedCount} 条 + 失效 ${brokenIdList.length} 条）此操作不可撤销。`,
      confirmText: '清除',
      variant: 'destructive',
    })
    if (!ok) return
    if (failedCount > 0) await deleteFailedMutation.mutateAsync()
    if (brokenIdList.length > 0) await batchDeleteMutation.mutateAsync(brokenIdList)
    setBrokenIds(new Set())
    await refetchHistory()
  }

  const durationOptions = getDurationOptions(selectedModel)
  const resolutionOptions = getResolutionOptions(selectedModel)
  const referenceImageLimit = getReferenceImageLimit(selectedModel)
  // Seedance 走「首尾帧」单图槽位；veo/sora 走多图参考。
  const useFrameSlots = isSeedanceModel(selectedModel) || isMiniMaxH3Model(selectedModel)

  // 初始选中：优先系统默认视频模型，否则按既有优先级(seedance > …)
  useEffect(() => {
    if (modelList.length > 0 && !selectedModel) {
      const def = defaults?.video?.model?.name
      setSelectedModel(
        def && modelList.some((m) => m.name === def) ? def : getPreferredModel(modelList)
      )
    }
  }, [modelList, selectedModel, defaults])

  useEffect(() => {
    if (!durationOptions.includes(duration)) {
      setDuration(durationOptions[0])
    }
  }, [duration, durationOptions])

  // 切模型后当前分辨率不在新档位内时，回落到 720p(计费基准档)。
  useEffect(() => {
    if (resolutionOptions.length > 0 && !resolutionOptions.includes(resolution)) {
      setResolution(resolutionOptions[0])
    }
  }, [resolution, resolutionOptions])

  useEffect(() => {
    if (referenceImageLimit !== null && imageUrls.length > referenceImageLimit) {
      setImageUrls((prev) => prev.slice(0, referenceImageLimit))
      toast.warning(`当前模型最多支持 ${referenceImageLimit} 张参考图，已自动保留前 ${referenceImageLimit} 张`)
    }
  }, [imageUrls.length, referenceImageLimit])

  // 当前查看任务的状态从历史列表(单一请求)同步到预览；完成/失败后解除"查看中"
  useEffect(() => {
    if (!currentTaskId) return
    const watched = historyVideos.find((i) => i.ID === currentTaskId)
    if (watched) {
      setGeneratedVideo(watched)
      if (watched.status === 'completed' || watched.status === 'failed') {
        setCurrentTaskId(null)
      }
    }
  }, [historyVideos, currentTaskId])

  const getAspectRatio = (o: Orientation) =>
    o === 'landscape' ? ('16:9' as const) : o === 'portrait' ? ('9:16' as const) : ('1:1' as const)
  const getSoraOrientation = (o: Orientation) => (o === 'square' ? undefined : o)

  const handleGenerate = () => {
    if (!prompt.trim() || !selectedModel) return
    generateMutation.mutate(
      {
        model: selectedModel,
        action: 'generate',
        prompt: prompt.trim(),
        aspectRatio: getAspectRatio(orientation),
        orientation: getSoraOrientation(orientation),
        durationSec: duration,
        resolution: resolutionOptions.length > 0 ? resolution : undefined,
        imageUrls: !useFrameSlots && imageUrls.length > 0 ? imageUrls : undefined,
        firstFrameUrl: useFrameSlots && firstFrameUrl ? firstFrameUrl : undefined,
        lastFrameUrl: useFrameSlots && lastFrameUrl ? lastFrameUrl : undefined,
      },
      {
        onSuccess: (data) => {
          setCurrentTaskId(data.ID)
          setGeneratedVideo(data)
        },
      }
    )
  }

  // 批量繁殖：把 AI 扩写好的 N 条提示词逐条丢进既有视频生成管线，结果进历史(逐个可下载)
  const handleBulkGenerate = (bulkPrompts: string[]) => {
    if (!selectedModel || bulkPrompts.length === 0) return
    bulkPrompts.forEach((p, i) => {
      generateMutation.mutate(
        {
          model: selectedModel,
          action: 'generate',
          prompt: p,
          aspectRatio: getAspectRatio(orientation),
          orientation: getSoraOrientation(orientation),
          durationSec: duration,
          resolution: resolutionOptions.length > 0 ? resolution : undefined,
        },
        i === 0 ? { onSuccess: (data) => { setCurrentTaskId(data.ID); setGeneratedVideo(data) } } : undefined,
      )
    })
    toast.success(`已提交 ${bulkPrompts.length} 个视频生成任务，结果见下方生成历史`)
  }

  const handleSelectHistoryVideo = (video: AiVideoResponse) => {
    setGeneratedVideo(video)
    setCurrentTaskId(video.status === 'processing' || video.status === 'pending' ? video.ID : null)
  }

  const handleDeleteHistoryVideo = async (video: AiVideoResponse) => {
    const shouldDelete = await confirm({
      title: '删除生成记录',
      description:
        video.status === 'processing' || video.status === 'pending'
          ? '删除后这条记录会从历史中移除，但不会取消已经提交的视频生成任务，且操作不可恢复。'
          : '删除后这条生成记录将无法恢复，是否继续？',
      confirmText: '删除',
      cancelText: '取消',
      variant: 'destructive',
    })

    if (!shouldDelete) {
      return
    }

    setDeletingVideoId(video.ID)
    try {
      await deleteMutation.mutateAsync(video.ID)
      if (generatedVideo?.ID === video.ID) {
        setGeneratedVideo(null)
      }
      if (currentTaskId === video.ID) {
        setCurrentTaskId(null)
      }
      await refetchHistory()
    } finally {
      setDeletingVideoId(null)
    }
  }

  const handleDownload = (url: string) => {
    const a = document.createElement('a')
    a.href = url
    a.download = `ai-video-${Date.now()}.mp4`
    a.target = '_blank'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
  }

  const resultVideoUrl = generatedVideo?.resultVideoList?.[0] ?? ''
  return (
    <div className="ai-image-page flex h-[calc(100dvh-80px)] w-full min-h-0 overflow-hidden bg-background md:h-[calc(100dvh-112px)]">
      {/* Left: Config Panel */}
      <div className="w-80 shrink-0 border-r flex flex-col">
        <div className="h-12 border-b flex items-center px-4 shrink-0">
          <span className="text-sm font-medium">生成配置</span>
        </div>
        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          <Field>
            <FieldLabel className="text-xs">视频模型</FieldLabel>
            <MediaModelSelector
              modelType="video"
              value={selectedModel}
              onChange={setSelectedModel}
              className="h-9 w-full"
            />
          </Field>

          <Tabs value={mode} onValueChange={(v) => setMode(v as 'single' | 'bulk')}>
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="single" className="text-xs">单个</TabsTrigger>
              <TabsTrigger value="bulk" className="text-xs">批量繁殖</TabsTrigger>
            </TabsList>
          </Tabs>

          {mode === 'single' && <PromptInput value={prompt} onChange={setPrompt} maxLength={800} />}

          <Field>
            <FieldLabel className="text-xs">视频方向</FieldLabel>
            <div className="grid grid-cols-3 gap-1.5">
              {ORIENTATION_OPTIONS.map((opt) => (
                <button
                  key={opt.value}
                  onClick={() => setOrientation(opt.value)}
                  className={cn(
                    'py-2 rounded-md border text-xs transition-all text-center',
                    orientation === opt.value
                      ? 'border-primary bg-primary/10 text-primary font-medium'
                      : 'border-border text-muted-foreground hover:border-primary/50'
                  )}
                >
                  <div>{opt.label}</div>
                  <div className="text-[10px] opacity-70">{opt.ratio}</div>
                </button>
              ))}
            </div>
          </Field>

          <Field>
            <FieldLabel className="text-xs">视频时长</FieldLabel>
            <div className="grid grid-cols-2 gap-1.5">
              {durationOptions.map((d) => (
                <button
                  key={d}
                  onClick={() => setDuration(d)}
                  className={cn(
                    'py-1.5 rounded-md border text-xs transition-all',
                    duration === d
                      ? 'border-primary bg-primary/10 text-primary font-medium'
                      : 'border-border text-muted-foreground hover:border-primary/50'
                  )}
                >
                  {d} 秒
                </button>
              ))}
            </div>
          </Field>

          {resolutionOptions.length > 0 && (
            <Field>
              <FieldLabel className="text-xs">分辨率</FieldLabel>
              <div className="grid grid-cols-2 gap-1.5">
                {resolutionOptions.map((r) => (
                  <button
                    key={r}
                    onClick={() => setResolution(r)}
                    className={cn(
                      'py-1.5 rounded-md border text-xs transition-all',
                      resolution === r
                        ? 'border-primary bg-primary/10 text-primary font-medium'
                        : 'border-border text-muted-foreground hover:border-primary/50'
                    )}
                  >
                    {r}
                    <span className="ml-1 opacity-60">×{RESOLUTION_POINT_FACTOR[r]}</span>
                  </button>
                ))}
              </div>
              <p className="mt-1 text-[10px] text-muted-foreground">
                积分 = 对应的单价 × 算力倍率 × 时长
              </p>
            </Field>
          )}

          {mode === 'single' && (useFrameSlots ? (
            <Field>
              <FieldLabel className="text-xs">首尾帧（可选）</FieldLabel>
              <div className="grid grid-cols-2 gap-2">
                <FrameSlot
                  label="首帧"
                  url={firstFrameUrl}
                  pathPrefix="ai-video/first-frame"
                  onUpload={setFirstFrameUrl}
                  onClear={() => setFirstFrameUrl('')}
                />
                <FrameSlot
                  label="尾帧"
                  url={lastFrameUrl}
                  pathPrefix="ai-video/last-frame"
                  onUpload={setLastFrameUrl}
                  onClear={() => setLastFrameUrl('')}
                />
              </div>
              <p className="mt-2 text-[10px] text-muted-foreground">
                首帧定义画面起点、尾帧锁定结尾画面；仅传首帧即图生视频，留空则为文生视频。
              </p>
            </Field>
          ) : (
            <Field>
              <FieldLabel className="text-xs">参考图片（可选）</FieldLabel>
              {imageUrls.length > 0 && (
                <div className="grid grid-cols-3 gap-2 mb-2">
                  {imageUrls.map((url, i) => (
                    <div key={i} className="relative aspect-square group">
                      <img
                        src={url}
                        alt=""
                        className="w-full h-full object-cover rounded-lg border"
                      />
                      <Button
                        variant="destructive"
                        size="icon"
                        onClick={() => setImageUrls((prev) => prev.filter((_, idx) => idx !== i))}
                        className="absolute -top-1.5 -right-1.5 h-5 w-5 rounded-full z-10 opacity-0 group-hover:opacity-100 transition-opacity"
                      >
                        <X className="h-3 w-3" />
                      </Button>
                    </div>
                  ))}
                </div>
              )}
              <UploadImage
                mode="dropzone"
                pathPrefix="ai-video/reference-images"
                onSuccess={(url) => {
                  setImageUrls((prev) => {
                    if (prev.includes(url)) {
                      return prev
                    }
                    if (referenceImageLimit !== null && prev.length >= referenceImageLimit) {
                      toast.warning(`当前模型最多支持 ${referenceImageLimit} 张参考图`)
                      return prev
                    }
                    return [...prev, url]
                  })
                }}
                fileSize={10240}
                maxWH={2048}
                className="w-full h-20"
                compact
              />
              {referenceImageLimit !== null && (
                <p className="mt-2 text-[10px] text-muted-foreground">
                  当前模型最多支持 {referenceImageLimit} 张参考图
                </p>
              )}
            </Field>
          ))}

          {mode === 'single' && (
            <Button
              onClick={handleGenerate}
              disabled={submitting || !selectedModel || !prompt.trim()}
              className="w-full h-10 mt-2"
            >
              {submitting ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  提交中...
                </>
              ) : (
                <>
                  <Wand2 className="mr-2 h-4 w-4" />
                  生成视频
                </>
              )}
            </Button>
          )}

          {mode === 'bulk' && (
            <BulkBreedPanel forVideo submitting={submitting} onGenerate={handleBulkGenerate} />
          )}
        </div>
      </div>
      {/* Right: Result Display */}
      <div className="flex-1 flex flex-col overflow-hidden bg-muted/30">
        <div className="flex-1 flex flex-col items-center justify-center p-6 gap-4 overflow-y-auto">
          {watchingInFlight && !resultVideoUrl ? (
            <div className="flex flex-col items-center gap-4 w-full max-w-xs">
              <div className="relative">
                <div className="h-16 w-16 rounded-full border-4 border-muted" />
                <Loader2 className="h-16 w-16 animate-spin absolute inset-0 text-primary" />
              </div>
              <p className="font-medium text-muted-foreground">正在生成中...</p>
              <GenerationProgress
                id={generatedVideo?.ID}
                status={generatedVideo?.status}
                createdAt={generatedVideo?.CreatedAt}
                model={generatedVideo?.model || selectedModel}
                etaSeconds={40 + (generatedVideo?.durationSec || 5) * 6}
              />
            </div>
          ) : generatedVideo?.status === 'failed' ? (
            <div className="flex flex-col items-center text-muted-foreground">
              <Film className="h-16 w-16 text-destructive mb-4" />
              <p className="text-sm text-destructive">生成失败</p>
              <p className="text-xs mt-2">{generatedVideo.errorMessage || '请重试'}</p>
            </div>
          ) : resultVideoUrl ? (
            <>
              <div className="flex flex-col items-center max-w-3xl w-full">
                <div className="text-xs text-muted-foreground mb-2">生成结果</div>
                <div className="rounded-lg overflow-hidden bg-black shadow-lg ring-2 ring-primary/50 w-full max-h-[50vh]">
                  <video
                    src={resultVideoUrl}
                    controls
                    className="w-full max-h-[50vh] object-contain"
                  />
                </div>
                <div className="flex items-center gap-1.5 mt-3">
                  <Button
                    variant="outline"
                    size="sm"
                    className="h-7 gap-1 text-xs px-2"
                    onClick={handleGenerate}
                    disabled={submitting}
                  >
                    <RefreshCw className="h-3 w-3" />
                    重新生成
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    className="h-7 gap-1 text-xs px-2"
                    onClick={() => handleDownload(resultVideoUrl)}
                  >
                    <Download className="h-3 w-3" />
                    下载
                  </Button>
                </div>
              </div>

              {/* Info card */}
              {generatedVideo && (
                <Card className="w-full max-w-3xl bg-background/60 backdrop-blur-sm mt-2">
                  <CardContent className="p-4">
                    <div className="grid md:grid-cols-4 gap-4">
                      <Field>
                        <FieldLabel className="text-xs">模型</FieldLabel>
                        <FieldContent>
                          <Badge variant="secondary" className="font-normal">
                            {generatedVideo.model || '-'}
                          </Badge>
                        </FieldContent>
                      </Field>
                      <Field>
                        <FieldLabel className="text-xs">方向</FieldLabel>
                        <FieldContent className="text-sm">
                          {getOrientationLabel(generatedVideo)}
                          {generatedVideo.aspectRatio && ` (${generatedVideo.aspectRatio})`}
                        </FieldContent>
                      </Field>
                      <Field>
                        <FieldLabel className="text-xs">时长</FieldLabel>
                        <FieldContent className="text-sm">
                          {generatedVideo.durationSec || 0} 秒
                        </FieldContent>
                      </Field>
                      <Field>
                        <FieldLabel className="text-xs">状态</FieldLabel>
                        <FieldContent>
                          <Badge
                            variant={
                              generatedVideo.status === 'completed' ? 'default' : 'secondary'
                            }
                            className={cn(
                              'font-normal',
                              generatedVideo.status === 'completed' &&
                                'bg-emerald-100 text-emerald-700 hover:bg-emerald-100'
                            )}
                          >
                            {generatedVideo.status === 'completed'
                              ? '已完成'
                              : generatedVideo.status === 'processing'
                                ? '生成中'
                                : '等待中'}
                          </Badge>
                        </FieldContent>
                      </Field>
                      {(generatedVideo.firstFrameUrl || generatedVideo.lastFrameUrl) && (
                        <Field className="md:col-span-4">
                          <FieldLabel className="text-xs">首尾帧</FieldLabel>
                          <FieldContent>
                            <div className="flex items-center gap-2">
                              {generatedVideo.firstFrameUrl && (
                                <div className="text-center">
                                  <img
                                    src={generatedVideo.firstFrameUrl}
                                    alt="首帧"
                                    className="h-16 w-16 rounded-md border object-cover cursor-pointer"
                                    onClick={() => setPreviewImage(generatedVideo.firstFrameUrl ?? null)}
                                  />
                                  <div className="mt-0.5 text-[10px] text-muted-foreground">首帧</div>
                                </div>
                              )}
                              {generatedVideo.lastFrameUrl && (
                                <div className="text-center">
                                  <img
                                    src={generatedVideo.lastFrameUrl}
                                    alt="尾帧"
                                    className="h-16 w-16 rounded-md border object-cover cursor-pointer"
                                    onClick={() => setPreviewImage(generatedVideo.lastFrameUrl ?? null)}
                                  />
                                  <div className="mt-0.5 text-[10px] text-muted-foreground">尾帧</div>
                                </div>
                              )}
                            </div>
                          </FieldContent>
                        </Field>
                      )}
                      <Field className="md:col-span-4">
                        <FieldLabel className="text-xs">提示词</FieldLabel>
                        <FieldContent>
                          <div className="bg-muted/50 rounded-md p-2 text-sm text-muted-foreground min-h-[40px] break-all">
                            {generatedVideo.prompt || '-'}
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
                <Film className="h-10 w-10 opacity-40" />
              </div>
              <p className="font-medium">开始创作</p>
              <p className="text-sm mt-1">在左侧配置参数后点击生成</p>
            </div>
          )}
        </div>

        {/* Bottom: History strip */}
        <div className="shrink-0 border-t bg-background">
          <div className="flex flex-wrap items-center gap-2 px-4 py-2 border-b">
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
                {modelList.map((m) => <SelectItem key={m.name} value={m.name}>{m.name}</SelectItem>)}
              </SelectContent>
            </Select>
            <Select value={historyFilters.status ?? 'all'} onValueChange={(v) => setFilter({ status: v === 'all' ? undefined : v })}>
              <SelectTrigger className="h-7 w-24 text-xs"><SelectValue placeholder="状态" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                {STATUS_OPTIONS.map((o) => <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>)}
              </SelectContent>
            </Select>
            <div className="ml-auto flex items-center gap-1">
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
              <Button
                variant="ghost"
                size="sm"
                className="h-6 text-xs gap-1 px-2"
                onClick={() => refetchHistory()}
                disabled={isHistoryFetching}
              >
                <RefreshCw className={cn('h-3 w-3', isHistoryFetching && 'animate-spin')} />
                刷新
              </Button>
            </div>
          </div>
          <ScrollArea className="w-full">
            <div className="flex gap-2 p-3 min-h-[88px]">
              {historyVideos.length === 0 ? (
                <div className="flex items-center justify-center w-full text-xs text-muted-foreground">
                  暂无生成记录
                </div>
              ) : (
                historyVideos.map((v) => (
                  <div
                    key={v.ID}
                    className={cn(
                      'group relative shrink-0 w-16 h-16 rounded-md overflow-hidden cursor-pointer transition-all ring-2 ring-offset-2 ring-offset-background bg-black',
                      generatedVideo?.ID === v.ID
                        ? 'ring-primary'
                        : 'ring-transparent hover:ring-muted-foreground/40'
                    )}
                    onClick={() => handleSelectHistoryVideo(v)}
                  >
                    <Button
                      variant="secondary"
                      size="icon"
                      className="absolute right-1 top-1 z-10 h-5 w-5 rounded-full bg-background/90 text-destructive shadow-sm transition-opacity hover:bg-background"
                      onClick={(event) => {
                        event.stopPropagation()
                        void handleDeleteHistoryVideo(v)
                      }}
                      disabled={deleteMutation.isPending}
                    >
                      {deletingVideoId === v.ID ? (
                        <Loader2 className="h-3 w-3 animate-spin" />
                      ) : (
                        <Trash2 className="h-3 w-3" />
                      )}
                    </Button>
                    {v.status === 'completed' && v.resultVideoList?.length && !brokenIds.has(v.ID) ? (
                      <>
                        <video
                          src={v.resultVideoList[0]}
                          className="w-full h-full object-cover"
                          muted
                          preload="metadata"
                          onError={() => markBroken(v.ID)}
                        />
                        <div className="absolute bottom-0 left-0 right-0 text-center text-[10px] font-medium py-0.5 bg-black/60 text-white">
                          {v.durationSec || 0}s
                        </div>
                      </>
                    ) : v.status === 'failed' || (v.status === 'completed' && brokenIds.has(v.ID)) ? (
                      <div className="w-full h-full flex flex-col items-center justify-center bg-destructive/10">
                        <X className="h-4 w-4 text-destructive" />
                        <span className="text-[9px] text-destructive mt-0.5">{v.status === 'failed' ? '失败' : '失效'}</span>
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
      {/* Preview overlay */}
      {previewImage && (
        <div
          className="fixed inset-0 bg-black/90 z-50 flex items-center justify-center p-4"
          onClick={() => setPreviewImage(null)}
        >
          <div className="relative max-w-[95vw] max-h-[95vh]">
            <img
              src={previewImage}
              alt="预览"
              className="max-w-full max-h-[95vh] object-contain"
              onClick={(e) => e.stopPropagation()}
            />
            <Button
              variant="secondary"
              size="sm"
              className="absolute top-4 right-4"
              onClick={() => setPreviewImage(null)}
            >
              <X className="h-4 w-4 mr-1" />
              关闭
            </Button>
          </div>
        </div>
      )}
      <ConfirmDialog />
    </div>
  )
}

export default AiVideoPage
