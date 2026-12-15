import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import {
  AlertCircle,
  CheckCircle2,
  Clock3,
  Download,
  Film,
  History,
  ImagePlus,
  Loader2,
  ShieldCheck,
  Sparkles,
  UploadCloud,
  X,
} from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Progress } from '@/components/ui/progress'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { uploadFileDirectlyToQiniu, uploadVideoWithThumbnail, type VideoInfo } from '@/lib/upload'
import {
  useConfirmViralVideoTask,
  useCreateViralVideoTask,
  useViralVideoConfig,
  useViralVideoTask,
} from '../hooks'
import type { ViralVideoPlanStage, ViralVideoReplacementType, ViralVideoResolution } from '../types'
import { buildSourceStoryboardFrameUrls } from '../utils'

const replacementOptions: Array<{
  value: ViralVideoReplacementType
  label: string
  description: string
}> = [
  { value: 'product', label: '换商品', description: '保留人物、动作和场景，只换画面中的商品' },
  { value: 'subject', label: '换主体', description: '保留镜头与环境，只换人物或动物主体' },
  { value: 'scene', label: '换场景', description: '保留主体动作与镜头，只换环境和背景' },
]

const statusLabel: Record<string, string> = {
  awaiting_confirmation: '待确认',
  generating: '生成中',
  finalizing: '原声封装中',
  succeeded: '已完成',
  failed: '失败',
}

const modeLabel = {
  reference_video: '原生参考视频',
  storyboard: '关键帧故事板',
  keyframe: '单图 / 首尾帧',
}

const resolutionLabel: Record<ViralVideoResolution, string> = {
  auto: '模型自动',
  '480p': '480p',
  '720p': '720p',
  '1080p': '1080p',
  '4K': '4K',
}

const stageIcon = (stage: ViralVideoPlanStage) => {
  if (stage.status === 'completed') return <CheckCircle2 className="size-4 text-primary" />
  if (stage.status === 'running') return <Loader2 className="size-4 animate-spin text-primary" />
  if (stage.status === 'failed') return <AlertCircle className="size-4 text-destructive" />
  return <Clock3 className="size-4 text-muted-foreground" />
}

export const ViralVideoReplicatorPage = () => {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const configQuery = useViralVideoConfig()
  const createMutation = useCreateViralVideoTask()
  const confirmMutation = useConfirmViralVideoTask()
  const initialTaskId = Number(searchParams.get('taskId'))
  const [taskId, setTaskId] = useState<number | null>(
    Number.isInteger(initialTaskId) && initialTaskId > 0 ? initialTaskId : null
  )
  const taskQuery = useViralVideoTask(taskId)
  const task = taskQuery.data?.task
  const [name, setName] = useState('课程演示 · 爆款短视频复刻')
  const [replacementType, setReplacementType] = useState<ViralVideoReplacementType>('scene')
  const [model, setModel] = useState('')
  const [resolution, setResolution] = useState<ViralVideoResolution>('720p')
  const [brief, setBrief] = useState('')
  const [preserveAudio, setPreserveAudio] = useState(true)
  const [sourceVideoUrl, setSourceVideoUrl] = useState('')
  const [sourceVideoName, setSourceVideoName] = useState('')
  const [videoInfo, setVideoInfo] = useState<VideoInfo | null>(null)
  const [referenceImageUrls, setReferenceImageUrls] = useState<string[]>([])
  const [storyboardFrameUrls, setStoryboardFrameUrls] = useState<string[]>([])
  const [videoUploadProgress, setVideoUploadProgress] = useState(0)
  const [imageUploadProgress, setImageUploadProgress] = useState(0)
  const [uploadingVideo, setUploadingVideo] = useState(false)
  const [uploadingImages, setUploadingImages] = useState(false)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const [confirmedPrompt, setConfirmedPrompt] = useState('')
  const [costAcknowledged, setCostAcknowledged] = useState(false)

  const config = configQuery.data
  const selectedCapability = useMemo(
    () => config?.modelCapabilities.find((item) => item.name === model),
    [config?.modelCapabilities, model]
  )
  useEffect(() => {
    if (!model && config?.defaultModel) setModel(config.defaultModel)
  }, [config?.defaultModel, model])
  useEffect(() => {
    if (!configQuery.isError) return
    console.warn('[viral-video-replicator] config query failed:', configQuery.error)
    toast.error('插件配置加载失败，请检查模型与权限配置')
  }, [configQuery.error, configQuery.isError])
  useEffect(() => {
    if (!selectedCapability) return
    if (!selectedCapability.allowedResolutions.includes(resolution)) {
      setResolution(selectedCapability.defaultResolution)
    }
  }, [resolution, selectedCapability])
  useEffect(() => {
    if (task?.plan?.prompt && !confirmedPrompt) setConfirmedPrompt(task.plan.prompt)
  }, [confirmedPrompt, task?.plan?.prompt])

  const canAnalyze = useMemo(
    () =>
      Boolean(
        name.trim() &&
        model &&
        sourceVideoUrl &&
        videoInfo &&
        referenceImageUrls.length > 0 &&
        selectedCapability &&
        (selectedCapability.nativeReferenceVideo ||
          selectedCapability.maxStoryboardFrames <= 1 ||
          storyboardFrameUrls.length >= 2) &&
        !uploadingVideo &&
        !uploadingImages
      ),
    [
      model,
      name,
      referenceImageUrls.length,
      selectedCapability,
      sourceVideoUrl,
      storyboardFrameUrls.length,
      uploadingImages,
      uploadingVideo,
      videoInfo,
    ]
  )

  const handleVideo = async (file?: File) => {
    if (!file) return
    setUploadingVideo(true)
    setVideoUploadProgress(0)
    try {
      const result = await uploadVideoWithThumbnail(
        file,
        'viral-video-replicator/source',
        (progress) => setVideoUploadProgress(Math.round(progress))
      )
      const min = config?.minDurationSeconds ?? 4
      const max = config?.maxDurationSeconds ?? 15.5
      if (result.videoInfo.duration < min || result.videoInfo.duration > max) {
        throw new Error(
          `当前插件仅支持 ${min}–${max} 秒短视频，当前为 ${result.videoInfo.duration.toFixed(2)} 秒`
        )
      }
      setSourceVideoUrl(result.videoUrl)
      setSourceVideoName(file.name)
      setVideoInfo(result.videoInfo)
      setStoryboardFrameUrls(
        buildSourceStoryboardFrameUrls(
          result.videoUrl,
          result.videoInfo.duration,
          config?.maxStoryboardFrames ?? 6
        )
      )
      toast.success('参考视频上传完成')
    } catch (error) {
      console.warn('[viral-video-replicator] video upload failed:', error)
      toast.error(error instanceof Error ? error.message : '参考视频上传失败')
      setSourceVideoUrl('')
      setVideoInfo(null)
      setStoryboardFrameUrls([])
    } finally {
      setUploadingVideo(false)
    }
  }

  const handleImages = async (files: FileList | null) => {
    if (!files?.length) return
    const max = config?.maxReferenceImages ?? 9
    const selected = Array.from(files).slice(0, Math.max(0, max - referenceImageUrls.length))
    if (!selected.length) {
      toast.error(`最多上传 ${max} 张参考图`)
      return
    }
    setUploadingImages(true)
    setImageUploadProgress(0)
    try {
      const uploaded: string[] = []
      for (let index = 0; index < selected.length; index += 1) {
        const file = selected[index]
        if (!file.type.startsWith('image/')) throw new Error(`${file.name} 不是图片`)
        if (file.size > 10 * 1024 * 1024) throw new Error(`${file.name} 超过 10MB`)
        const url = await uploadFileDirectlyToQiniu(
          file,
          'viral-video-replicator/references',
          (percent) => {
            const total = ((index + percent / 100) / selected.length) * 100
            setImageUploadProgress(Math.round(total))
          }
        )
        uploaded.push(url)
      }
      setReferenceImageUrls((current) => [...current, ...uploaded].slice(0, max))
      toast.success(`${uploaded.length} 张参考图上传完成`)
    } catch (error) {
      console.warn('[viral-video-replicator] image upload failed:', error)
      toast.error(error instanceof Error ? error.message : '参考图上传失败')
    } finally {
      setUploadingImages(false)
    }
  }

  const analyze = async () => {
    if (!videoInfo || !canAnalyze) return
    try {
      const created = await createMutation.mutateAsync({
        name: name.trim(),
        replacementType,
        sourceVideoUrl,
        sourceFilename: sourceVideoName,
        sourceDuration: videoInfo.duration,
        sourceWidth: videoInfo.width,
        sourceHeight: videoInfo.height,
        referenceImageUrls,
        storyboardFrameUrls,
        brief: brief.trim(),
        model,
        resolution,
        preserveAudio,
      })
      setTaskId(created.ID)
      setConfirmedPrompt(created.plan.prompt)
    } catch (error) {
      console.warn(
        '[viral-video-replicator] create task rejected; hook already notified user:',
        error
      )
    }
  }

  const confirmGeneration = async () => {
    if (!task || !costAcknowledged || !confirmedPrompt.trim()) return
    try {
      await confirmMutation.mutateAsync({ id: task.ID, prompt: confirmedPrompt.trim() })
      setConfirmOpen(false)
      setCostAcknowledged(false)
    } catch (error) {
      console.warn(
        '[viral-video-replicator] confirm task rejected; hook already notified user:',
        error
      )
    }
  }

  return (
    <div className="min-h-full w-full space-y-5">
      <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div>
          <div className="mb-1 flex items-center gap-2">
            <Badge variant="secondary">企业插件</Badge>
            <Badge variant="outline">4–15.5 秒 · 多模型</Badge>
          </div>
          <h1 className="text-2xl font-semibold tracking-tight">爆款短视频复刻工作台</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            一次只换一个主变量：商品、主体或场景。先准备结构约束和能力方案，再调用真实视频模型。
          </p>
        </div>
        <Button variant="outline" onClick={() => navigate('/viralVideoReplicator/history')}>
          <History className="mr-2 size-4" />
          生成记录
        </Button>
      </div>

      {!config?.ffmpegAvailable && config && (
        <Alert variant="destructive">
          <AlertCircle />
          <AlertTitle>服务端 FFmpeg 不可用</AlertTitle>
          <AlertDescription className="space-y-1">
            <p>{config.ffmpegReason || '服务端没有返回可诊断的 FFmpeg 运行时原因。'}</p>
            <p>分析仍可进行，但生成完成后无法自动封回原声，任务会明确失败。</p>
          </AlertDescription>
        </Alert>
      )}

      {config && config.models.length === 0 && (
        <Alert variant="destructive">
          <AlertCircle />
          <AlertTitle>没有可用的视频复刻驱动</AlertTitle>
          <AlertDescription>
            请先在模型管理中启用 Seedance、NewAPI、Sora、Veo 或 Grok 视频模型。
          </AlertDescription>
        </Alert>
      )}

      <div className="grid gap-5 xl:grid-cols-[minmax(0,0.92fr)_minmax(0,1.35fr)]">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <UploadCloud className="size-5" />
              1. 输入与唯一替换
            </CardTitle>
            <CardDescription>媒体上传到平台对象存储，任务数据按企业隔离。</CardDescription>
          </CardHeader>
          <CardContent className="space-y-5">
            <div className="space-y-2">
              <Label htmlFor="viral-video-name">任务名称</Label>
              <Input
                id="viral-video-name"
                value={name}
                onChange={(event) => setName(event.target.value)}
                maxLength={160}
              />
            </div>

            <div className="space-y-2">
              <Label>唯一替换目标</Label>
              <div className="grid gap-2 sm:grid-cols-3">
                {replacementOptions.map((option) => (
                  <button
                    type="button"
                    key={option.value}
                    onClick={() => setReplacementType(option.value)}
                    className={`rounded-lg border p-3 text-left transition-colors ${
                      replacementType === option.value ? 'bg-muted' : 'hover:bg-muted/50'
                    }`}
                  >
                    <div className="font-medium">{option.label}</div>
                    <div className="mt-1 text-xs text-muted-foreground">{option.description}</div>
                  </button>
                ))}
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="source-video">参考爆款视频</Label>
              <label
                htmlFor="source-video"
                className="flex min-h-28 cursor-pointer flex-col items-center justify-center rounded-lg border border-dashed p-4 text-center hover:bg-muted/40"
              >
                {uploadingVideo ? (
                  <Loader2 className="mb-2 size-6 animate-spin" />
                ) : (
                  <Film className="mb-2 size-6" />
                )}
                <span className="text-sm font-medium">
                  {sourceVideoName || '上传 MP4 / MOV，4–15.5 秒'}
                </span>
                {videoInfo && (
                  <span className="mt-1 text-xs text-muted-foreground">
                    {videoInfo.width}×{videoInfo.height} · {videoInfo.duration.toFixed(2)} 秒
                  </span>
                )}
                <input
                  id="source-video"
                  type="file"
                  accept="video/mp4,video/quicktime"
                  className="hidden"
                  onChange={(event) => void handleVideo(event.target.files?.[0])}
                />
              </label>
              {uploadingVideo && <Progress value={videoUploadProgress} />}
              {storyboardFrameUrls.length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs text-muted-foreground">
                    已准备 {storyboardFrameUrls.length}{' '}
                    张来源关键帧，供不支持参考视频的模型迁移结构。
                  </p>
                  <div className="grid grid-cols-3 gap-2 sm:grid-cols-6">
                    {storyboardFrameUrls.map((url, index) => (
                      <img
                        key={url}
                        src={url}
                        alt={`来源关键帧 ${index + 1}`}
                        className="aspect-video w-full rounded-md border object-cover"
                      />
                    ))}
                  </div>
                </div>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="reference-images">
                目标参考图（1–{config?.maxReferenceImages ?? 9} 张）
              </Label>
              <label
                htmlFor="reference-images"
                className="flex cursor-pointer items-center justify-center rounded-lg border border-dashed p-4 hover:bg-muted/40"
              >
                {uploadingImages ? (
                  <Loader2 className="mr-2 size-5 animate-spin" />
                ) : (
                  <ImagePlus className="mr-2 size-5" />
                )}
                <span className="text-sm">上传目标外观 / 场景参考</span>
                <input
                  id="reference-images"
                  type="file"
                  accept="image/*"
                  multiple
                  className="hidden"
                  onChange={(event) => void handleImages(event.target.files)}
                />
              </label>
              {uploadingImages && <Progress value={imageUploadProgress} />}
              {referenceImageUrls.length > 0 && (
                <div className="grid grid-cols-4 gap-2 sm:grid-cols-6">
                  {referenceImageUrls.map((url, index) => (
                    <div
                      className="group relative aspect-square overflow-hidden rounded-md border"
                      key={url}
                    >
                      <img
                        src={url}
                        alt={`参考图 ${index + 1}`}
                        className="h-full w-full object-cover"
                      />
                      <Button
                        type="button"
                        size="icon"
                        variant="destructive"
                        className="absolute right-1 top-1 size-6 opacity-0 group-hover:opacity-100"
                        onClick={() =>
                          setReferenceImageUrls((items) => items.filter((item) => item !== url))
                        }
                      >
                        <X className="size-3" />
                      </Button>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label>视频模型</Label>
                <Select value={model} onValueChange={setModel}>
                  <SelectTrigger>
                    <SelectValue placeholder="选择视频模型" />
                  </SelectTrigger>
                  <SelectContent>
                    {config?.modelCapabilities.map((item) => (
                      <SelectItem key={item.name} value={item.name}>
                        {item.name} · {modeLabel[item.mode]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label>输出清晰度</Label>
                <Select
                  value={resolution}
                  onValueChange={(value) => setResolution(value as ViralVideoResolution)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {selectedCapability?.allowedResolutions.map((item) => (
                      <SelectItem key={item} value={item}>
                        {resolutionLabel[item]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            {selectedCapability && (
              <Alert
                variant={selectedCapability.fidelity === 'limited' ? 'destructive' : 'default'}
              >
                <ShieldCheck />
                <AlertTitle>
                  {modeLabel[selectedCapability.mode]} · 复刻保真度 {selectedCapability.fidelity}
                </AlertTitle>
                <AlertDescription>
                  <ul className="mt-1 space-y-1">
                    {selectedCapability.notes.map((note) => (
                      <li key={note}>• {note}</li>
                    ))}
                    {referenceImageUrls.length > selectedCapability.maxReferenceImages && (
                      <li>
                        • 当前模型只会使用前 {selectedCapability.maxReferenceImages}{' '}
                        张目标参考图，其余图片不会提交给模型。
                      </li>
                    )}
                  </ul>
                </AlertDescription>
              </Alert>
            )}

            <div className="space-y-2">
              <Label htmlFor="viral-video-brief">补充要求</Label>
              <Textarea
                id="viral-video-brief"
                value={brief}
                onChange={(event) => setBrief(event.target.value)}
                placeholder="例如：场景换成雪山上的复古地毯和滑雪板，保留原人物动作与节奏。"
                maxLength={2000}
                rows={4}
              />
            </div>

            <label className="flex items-start gap-3 rounded-lg border p-3">
              <Checkbox
                checked={preserveAudio}
                onCheckedChange={(checked) => setPreserveAudio(checked === true)}
              />
              <span>
                <span className="block text-sm font-medium">尽量保留原视频音轨</span>
                <span className="block text-xs text-muted-foreground">
                  模型生成完成后由 FFmpeg 无重编码封回原音轨。
                </span>
              </span>
            </label>

            <Button
              className="w-full"
              size="lg"
              disabled={!canAnalyze || createMutation.isPending}
              onClick={() => void analyze()}
            >
              {createMutation.isPending ? (
                <Loader2 className="mr-2 size-4 animate-spin" />
              ) : (
                <Sparkles className="mr-2 size-4" />
              )}
              先生成结构约束方案（不扣生成积分）
            </Button>
          </CardContent>
        </Card>

        <div className="space-y-5">
          <Card>
            <CardHeader>
              <div className="flex items-start justify-between gap-3">
                <div>
                  <CardTitle>2. 可视化执行链路</CardTitle>
                  <CardDescription>
                    每一步都对应真实状态，不用“已生成”代替仍在排队。
                  </CardDescription>
                </div>
                {task && (
                  <Badge variant={task.status === 'failed' ? 'destructive' : 'secondary'}>
                    {statusLabel[task.status] ?? task.status}
                  </Badge>
                )}
              </div>
            </CardHeader>
            <CardContent>
              {!task ? (
                <div className="flex min-h-56 flex-col items-center justify-center rounded-lg border border-dashed text-center">
                  <ShieldCheck className="mb-3 size-9 text-muted-foreground" />
                  <p className="font-medium">等待输入证据</p>
                  <p className="mt-1 max-w-md text-sm text-muted-foreground">
                    上传视频和目标参考图后，系统先把保留项、替换项、风险和实际提示词完整展开。
                  </p>
                </div>
              ) : (
                <div className="space-y-4">
                  {task.plan.stages.map((stage, index) => (
                    <div className="grid grid-cols-[24px_minmax(0,1fr)] gap-3" key={stage.key}>
                      <div className="flex flex-col items-center">
                        <div className="flex size-6 items-center justify-center rounded-full border bg-background">
                          {stageIcon(stage)}
                        </div>
                        {index < task.plan.stages.length - 1 && (
                          <div className="mt-1 h-full w-px bg-border" />
                        )}
                      </div>
                      <div className="pb-4">
                        <div className="flex items-center justify-between gap-2">
                          <p className="font-medium">{stage.name}</p>
                          <span className="text-xs text-muted-foreground">{stage.status}</span>
                        </div>
                        <p className="mt-1 text-sm text-muted-foreground">{stage.note}</p>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          {task && (
            <Card>
              <CardHeader>
                <CardTitle>3. 方案审阅与交付</CardTitle>
                <CardDescription>{task.plan.summary}</CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
                  <div className="rounded-lg border p-3">
                    <div className="text-xs text-muted-foreground">Go / No-Go</div>
                    <div className="mt-1 font-semibold uppercase">{task.plan.goNoGo}</div>
                  </div>
                  <div className="rounded-lg border p-3">
                    <div className="text-xs text-muted-foreground">技术可执行分</div>
                    <div className="mt-1 font-semibold">{task.plan.score}</div>
                  </div>
                  <div className="rounded-lg border p-3">
                    <div className="text-xs text-muted-foreground">输出</div>
                    <div className="mt-1 font-semibold">
                      {task.plan.output.ratio} · {task.plan.output.duration}s ·{' '}
                      {task.plan.output.resolution}
                    </div>
                  </div>
                  <div className="rounded-lg border p-3">
                    <div className="text-xs text-muted-foreground">模型路由</div>
                    <div className="mt-1 font-semibold">
                      {modeLabel[task.plan.model.mode]} · {task.plan.model.fidelity}
                    </div>
                  </div>
                  <div className="rounded-lg border p-3">
                    <div className="text-xs text-muted-foreground">预计积分</div>
                    <div className="mt-1 font-semibold">
                      {task.plan.pricingKnown ? task.plan.estimatedPoints : '暂不可用'}
                    </div>
                  </div>
                </div>
                <div className="grid gap-4 lg:grid-cols-2">
                  <div className="rounded-lg border p-4">
                    <h3 className="font-medium">锁定不变</h3>
                    <ul className="mt-2 space-y-1 text-sm text-muted-foreground">
                      {task.plan.invariants.map((item) => (
                        <li key={item}>• {item}</li>
                      ))}
                    </ul>
                  </div>
                  <div className="rounded-lg border p-4">
                    <h3 className="font-medium">唯一替换</h3>
                    <ul className="mt-2 space-y-1 text-sm text-muted-foreground">
                      {task.plan.replacement.map((item) => (
                        <li key={item}>• {item}</li>
                      ))}
                    </ul>
                  </div>
                </div>
                <div className="rounded-lg border p-4">
                  <h3 className="font-medium">已知风险</h3>
                  <ul className="mt-2 space-y-1 text-sm text-muted-foreground">
                    {task.plan.risks.map((item) => (
                      <li key={item}>• {item}</li>
                    ))}
                  </ul>
                </div>

                {task.errorMessage && (
                  <Alert variant="destructive">
                    <AlertCircle />
                    <AlertTitle>任务失败</AlertTitle>
                    <AlertDescription>{task.errorMessage}</AlertDescription>
                  </Alert>
                )}

                {task.status === 'awaiting_confirmation' && (
                  <Button size="lg" className="w-full" onClick={() => setConfirmOpen(true)}>
                    <Sparkles className="mr-2 size-4" />
                    审阅提示词并确认付费生成
                  </Button>
                )}

                {['generating', 'finalizing'].includes(task.status) && (
                  <div className="rounded-lg border p-4">
                    <div className="flex items-center gap-2 font-medium">
                      <Loader2 className="size-4 animate-spin" />
                      {statusLabel[task.status]}
                    </div>
                    <p className="mt-2 text-sm text-muted-foreground">
                      页面每 3 秒读取一次后台真实状态，可安全离开后从生成记录继续查看。
                    </p>
                  </div>
                )}

                {task.generatedVideoUrl && (
                  <div className="space-y-2">
                    <Label>模型原始画面</Label>
                    <video
                      controls
                      className="max-h-[520px] w-full rounded-lg border bg-muted"
                      src={task.generatedVideoUrl}
                    />
                  </div>
                )}
                {task.finalVideoUrl && (
                  <div className="space-y-3">
                    <Separator />
                    <div className="flex items-center justify-between">
                      <Label>最终交付视频</Label>
                      <Button asChild variant="outline" size="sm">
                        <a href={task.finalVideoUrl} download target="_blank" rel="noreferrer">
                          <Download className="mr-2 size-4" />
                          下载
                        </a>
                      </Button>
                    </div>
                    <video
                      controls
                      className="max-h-[580px] w-full rounded-lg border bg-muted"
                      src={task.finalVideoUrl}
                    />
                    <div className="grid gap-3 sm:grid-cols-3">
                      <div className="rounded-lg border p-3 text-sm">
                        视频解码：{task.qa.decodePassed ? '通过' : '未通过'}
                      </div>
                      <div className="rounded-lg border p-3 text-sm">
                        原声音轨：{task.qa.audioPreserved ? '已保留' : '未保留'}
                      </div>
                      <div className="rounded-lg border p-3 text-sm">
                        时长：{task.qa.durationSeconds ?? '-'} 秒
                      </div>
                    </div>
                    {task.qa.finalizationNote && (
                      <p className="text-sm text-muted-foreground">{task.qa.finalizationNote}</p>
                    )}
                  </div>
                )}
              </CardContent>
            </Card>
          )}
        </div>
      </div>

      <Sheet open={confirmOpen} onOpenChange={setConfirmOpen}>
        <SheetContent className="w-full overflow-y-auto sm:w-[680px] sm:max-w-[680px]">
          <SheetHeader>
            <SheetTitle>确认真实视频生成</SheetTitle>
            <SheetDescription>
              这一步会创建付费模型任务。自动重试已关闭，避免供应商超时造成重复扣费。
            </SheetDescription>
          </SheetHeader>
          <div className="flex-1 space-y-5 overflow-y-auto px-4">
            <Alert>
              <ShieldCheck />
              <AlertTitle>本次锁定</AlertTitle>
              <AlertDescription>
                只替换“
                {replacementOptions.find((item) => item.value === task?.replacementType)?.label}
                ”。当前使用 {task ? modeLabel[task.generationMode] : '-'}
                ；只有原生参考视频路由能直接读取原片动作与运镜，其余路由按关键帧或提示词近似迁移。
              </AlertDescription>
            </Alert>
            {task && (
              <div className="rounded-lg border p-4 text-sm">
                <div className="font-medium">生成规格与费用</div>
                <div className="mt-2 text-muted-foreground">
                  {task.model} · {task.targetDuration} 秒 · {task.plan.output.resolution} ·{' '}
                  {task.plan.pricingKnown
                    ? `预计 ${task.plan.estimatedPoints} 积分`
                    : '积分预估暂不可用'}
                </div>
              </div>
            )}
            <div className="space-y-2">
              <Label htmlFor="confirmed-prompt">实际提交给模型的提示词</Label>
              <Textarea
                id="confirmed-prompt"
                value={confirmedPrompt}
                onChange={(event) => setConfirmedPrompt(event.target.value)}
                rows={14}
                maxLength={20000}
              />
            </div>
            <label className="flex items-start gap-3 rounded-lg border p-4">
              <Checkbox
                checked={costAcknowledged}
                onCheckedChange={(checked) => setCostAcknowledged(checked === true)}
              />
              <span>
                <span className="block text-sm font-medium">
                  我确认现在调用真实视频模型并消耗企业积分
                </span>
                <span className="block text-xs text-muted-foreground">
                  失败时会保留错误和子任务记录，不会静默再次提交。
                </span>
              </span>
            </label>
          </div>
          <SheetFooter>
            <Button variant="outline" onClick={() => setConfirmOpen(false)}>
              暂不生成
            </Button>
            <Button
              disabled={!costAcknowledged || !confirmedPrompt.trim() || confirmMutation.isPending}
              onClick={() => void confirmGeneration()}
            >
              {confirmMutation.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}
              确认并开始生成
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  )
}
