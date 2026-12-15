import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Field, FieldLabel } from '@/components/ui/field'
import { Skeleton } from '@/components/ui/skeleton'
import { Loader2, Wand2, Film, Download } from 'lucide-react'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import { getDefaults } from '@/plugins/model-manager/api'
import { StudioLayout } from './studio-layout'
import { MultiImageUploader, type ImageItem } from '../multi-image-uploader'
import { useAiVideos, useCreateAiVideo } from '../../hooks/use-ai-video'
import {
  getResolutionOptions,
  isMiniMaxH3Model,
  MINIMAX_H3_DURATION_OPTIONS,
  RESOLUTION_POINT_FACTOR,
  type Resolution,
} from '../../lib/seedance-resolution'
import type { CreateAiVideoRequest } from '../../types'

/**
 * 创作台·视频模式：委托 ai_image_gen createAiVideo。
 * 结构照抄 image-mode（共享 StudioLayout），能力分支照搬 ai-video-page：
 * Seedance 走首尾帧单图槽位；veo/sora 走多参考图；时长档随模型变；orientation→aspectRatio。
 * 注：CreateAiVideoRequest / AiVideoSearch 均无 bizRef 字段，故不隔离历史，用全量视频历史。
 */

type Orientation = 'landscape' | 'portrait' | 'square'

const ORIENTATION_OPTIONS: { label: string; value: Orientation; ratio: string }[] = [
  { label: '横屏', value: 'landscape', ratio: '16:9' },
  { label: '竖屏', value: 'portrait', ratio: '9:16' },
  { label: '正方形', value: 'square', ratio: '1:1' },
]

const VEO_MODELS = new Set(['veo3_fast', 'veo3'])
const VEO_DURATION_OPTIONS = [5, 8]
const STORYBOARD_DURATION_OPTIONS = [5, 10, 15]
// Seedance 2.0 原生支持 4-15s 可控时长（离散给一组常用档）；1.0 仅 5/10s。
const SEEDANCE2_DURATION_OPTIONS = [4, 5, 6, 8, 10, 12, 15]
const SEEDANCE1_DURATION_OPTIONS = [5, 10]
const isSeedanceModel = (model: string) => model.toLowerCase().includes('seedance')
const isSeedance2Model = (model: string) => /seedance-?2/.test(model.toLowerCase())

const getDurationOptions = (model: string): number[] => {
  if (VEO_MODELS.has(model)) return VEO_DURATION_OPTIONS
  if (isMiniMaxH3Model(model)) return MINIMAX_H3_DURATION_OPTIONS
  if (isSeedance2Model(model)) return SEEDANCE2_DURATION_OPTIONS
  if (isSeedanceModel(model)) return SEEDANCE1_DURATION_OPTIONS
  return STORYBOARD_DURATION_OPTIONS
}

const getReferenceImageLimit = (model: string): number | null => {
  if (model === 'veo3_fast') return 3
  if (model === 'veo3') return 2
  return null
}

const getAspectRatio = (o: Orientation): CreateAiVideoRequest['aspectRatio'] =>
  o === 'landscape' ? '16:9' : o === 'portrait' ? '9:16' : '1:1'
const getSoraOrientation = (o: Orientation): CreateAiVideoRequest['orientation'] =>
  o === 'square' ? undefined : o

export const VideoMode = () => {
  const [model, setModel] = useState('')
  const [prompt, setPrompt] = useState('')
  const [orientation, setOrientation] = useState<Orientation>('landscape')
  const [duration, setDuration] = useState(5)
  const [resolution, setResolution] = useState<Resolution>('720p')
  const [refImages, setRefImages] = useState<ImageItem[]>([])
  const [firstFrame, setFirstFrame] = useState<ImageItem[]>([])
  const [lastFrame, setLastFrame] = useState<ImageItem[]>([])

  // 系统默认视频模型（模型管理-默认配置），挂载后自动选中；无默认则保持空由用户选。
  const { data: defaults } = useQuery({ queryKey: ['model-defaults'], queryFn: getDefaults })
  useEffect(() => {
    const def = defaults?.video?.model?.name
    if (def && !model) setModel(def)
  }, [defaults, model])

  const { data: list, isLoading } = useAiVideos({ page: 1, pageSize: 30 })
  const items = useMemo(() => list?.list ?? [], [list])
  const generate = useCreateAiVideo()

  // Seedance / MiniMax H3 走「首尾帧」单图槽位；veo/sora 走多图参考。
  const useFrameSlots = isSeedanceModel(model) || isMiniMaxH3Model(model)
  const durationOptions = getDurationOptions(model)
  const resolutionOptions = getResolutionOptions(model)
  const referenceImageLimit = getReferenceImageLimit(model)

  const firstUrl = useMemo(() => firstFrame.find((i) => !i.isUploading && i.url)?.url, [firstFrame])
  const lastUrl = useMemo(() => lastFrame.find((i) => !i.isUploading && i.url)?.url, [lastFrame])
  const refUrls = useMemo(
    () => refImages.filter((i) => !i.isUploading && i.url).map((i) => i.url),
    [refImages]
  )
  const uploading =
    refImages.some((i) => i.isUploading) ||
    firstFrame.some((i) => i.isUploading) ||
    lastFrame.some((i) => i.isUploading)

  // 切换模型后当前时长不在新档位内时，回落到该模型首个可选时长。
  useEffect(() => {
    if (!durationOptions.includes(duration)) setDuration(durationOptions[0])
  }, [duration, durationOptions])

  // 切模型后当前分辨率不在新档位内时，回落到该模型首个可售档位。
  useEffect(() => {
    if (resolutionOptions.length > 0 && !resolutionOptions.includes(resolution)) setResolution(resolutionOptions[0])
  }, [resolution, resolutionOptions])

  // veo 系列参考图有上限，超出自动裁剪并提示。
  useEffect(() => {
    if (referenceImageLimit !== null && refUrls.length > referenceImageLimit) {
      setRefImages((prev) => prev.slice(0, referenceImageLimit))
      toast.warning(`当前模型最多支持 ${referenceImageLimit} 张参考图，已自动保留前 ${referenceImageLimit} 张`)
    }
  }, [refUrls.length, referenceImageLimit])

  const handleGenerate = () => {
    if (!model) return toast.error('请选择视频模型')
    if (!prompt.trim()) return toast.error('请输入提示词')
    generate.mutate({
      model,
      action: 'generate',
      prompt: prompt.trim(),
      aspectRatio: getAspectRatio(orientation),
      orientation: getSoraOrientation(orientation),
      durationSec: duration,
      resolution: resolutionOptions.length > 0 ? resolution : undefined,
      imageUrls: !useFrameSlots && refUrls.length > 0 ? refUrls : undefined,
      firstFrameUrl: useFrameSlots && firstUrl ? firstUrl : undefined,
      lastFrameUrl: useFrameSlots && lastUrl ? lastUrl : undefined,
    })
  }

  const config = (
    <>
      <Field>
        <FieldLabel className="text-xs">视频模型</FieldLabel>
        <MediaModelSelector modelType="video" value={model} onChange={setModel} className="h-9 w-full" />
      </Field>

      <Field>
        <FieldLabel className="text-xs">提示词</FieldLabel>
        <Textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder="描述你想生成的视频画面与运镜，越具体越好"
          rows={5}
          className="resize-none text-sm"
        />
      </Field>

      <Field>
        <FieldLabel className="text-xs">视频方向</FieldLabel>
        <div className="grid grid-cols-3 gap-1.5">
          {ORIENTATION_OPTIONS.map((opt) => (
            <button
              key={opt.value}
              type="button"
              onClick={() => setOrientation(opt.value)}
              className={cn(
                'rounded-md border py-2 text-center text-xs transition-all',
                orientation === opt.value
                  ? 'border-primary bg-primary/10 font-medium text-primary'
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
        <div className="grid grid-cols-3 gap-1.5">
          {durationOptions.map((d) => (
            <button
              key={d}
              type="button"
              onClick={() => setDuration(d)}
              className={cn(
                'rounded-md border py-1.5 text-xs transition-all',
                duration === d
                  ? 'border-primary bg-primary/10 font-medium text-primary'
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
                type="button"
                onClick={() => setResolution(r)}
                className={cn(
                  'rounded-md border py-1.5 text-xs transition-all',
                  resolution === r
                    ? 'border-primary bg-primary/10 font-medium text-primary'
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

      {useFrameSlots ? (
        <Field>
          <FieldLabel className="text-xs">首尾帧（可选）</FieldLabel>
          <div className="grid grid-cols-2 gap-2">
            <div className="space-y-1">
              <span className="text-[10px] text-muted-foreground">首帧</span>
              <MultiImageUploader
                images={firstFrame}
                onImagesChange={setFirstFrame}
                maxCount={1}
                pathPrefix="studio-video/first-frame"
              />
            </div>
            <div className="space-y-1">
              <span className="text-[10px] text-muted-foreground">尾帧</span>
              <MultiImageUploader
                images={lastFrame}
                onImagesChange={setLastFrame}
                maxCount={1}
                pathPrefix="studio-video/last-frame"
              />
            </div>
          </div>
          <p className="mt-2 text-[10px] text-muted-foreground">
            首帧定义画面起点、尾帧锁定结尾画面；仅传首帧即图生视频，留空则为文生视频。
          </p>
        </Field>
      ) : (
        <Field>
          <FieldLabel className="text-xs">参考图片（可选）</FieldLabel>
          <MultiImageUploader
            images={refImages}
            onImagesChange={setRefImages}
            maxCount={referenceImageLimit ?? 5}
            pathPrefix="studio-video/reference"
          />
          {referenceImageLimit !== null && (
            <p className="mt-2 text-[10px] text-muted-foreground">
              当前模型最多支持 {referenceImageLimit} 张参考图
            </p>
          )}
        </Field>
      )}

      <Button
        onClick={handleGenerate}
        disabled={generate.isPending || uploading || !model || !prompt.trim()}
        className="mt-1 h-10 w-full"
      >
        {generate.isPending ? (
          <><Loader2 className="mr-2 h-4 w-4 animate-spin" />提交中…</>
        ) : (
          <><Wand2 className="mr-2 h-4 w-4" />生成视频</>
        )}
      </Button>
    </>
  )

  const main = (
    <div className="p-4 md:p-6">
      {isLoading ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="aspect-video w-full rounded-lg" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div className="flex h-full min-h-[50vh] flex-col items-center justify-center gap-3 text-center text-muted-foreground">
          <Film className="h-10 w-10 text-muted-foreground/50" />
          <p className="text-sm">左侧填写提示词，开始你的第一段视频创作</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((v) => {
            const url = v.resultVideoList?.[0]
            const done = v.status === 'completed' && !!url
            const failed = v.status === 'failed'
            return (
              <div
                key={v.ID}
                className="group relative flex aspect-video items-center justify-center overflow-hidden rounded-lg border bg-black"
              >
                {done ? (
                  <>
                    <video
                      src={url}
                      controls
                      preload="metadata"
                      className="h-full w-full object-contain"
                    />
                    <a
                      href={url}
                      download
                      className="absolute right-2 top-2 z-10 rounded-md bg-background/80 p-1.5 text-foreground opacity-0 shadow-sm backdrop-blur transition-opacity group-hover:opacity-100"
                    >
                      <Download className="h-3.5 w-3.5" />
                    </a>
                  </>
                ) : failed ? (
                  <div className="flex flex-col items-center gap-1 text-destructive">
                    <Film className="h-5 w-5" />
                    <span className="text-[10px]">{v.errorMessage || '生成失败'}</span>
                  </div>
                ) : (
                  <div className="flex flex-col items-center gap-1 text-muted-foreground">
                    <Loader2 className="h-5 w-5 animate-spin" />
                    <span className="text-[10px]">生成中…</span>
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )

  return <StudioLayout configTitle="视频创作" config={config} main={main} />
}
