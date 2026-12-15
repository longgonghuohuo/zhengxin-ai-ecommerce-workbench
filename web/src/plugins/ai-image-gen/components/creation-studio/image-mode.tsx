import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Field, FieldLabel } from '@/components/ui/field'
import { Skeleton } from '@/components/ui/skeleton'
import { AlertTriangle, Loader2, Wand2, ImageOff, Download } from 'lucide-react'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import { getDefaults } from '@/plugins/model-manager/api'
import { StudioLayout } from './studio-layout'
import { AspectRatioPicker } from '../aspect-ratio-picker'
import { MultiImageUploader, type ImageItem } from '../multi-image-uploader'
import { useAiImages, useCreateAiImage } from '../../hooks/use-ai-image'
import type { AspectRatio } from '../../types'

/** 创作台·图片模式：委托 ai_image_gen createAiImage。作为其它模态照抄的交互样板。 */
const STUDIO_IMAGE_BIZREF = 'studio:image'

export const ImageMode = () => {
  const [modelId, setModelId] = useState('')
  const [modelName, setModelName] = useState('')
  const [prompt, setPrompt] = useState('')
  const [negativePrompt, setNegativePrompt] = useState('')
  const [count, setCount] = useState(1)
  const [aspectRatio, setAspectRatio] = useState<AspectRatio>('1:1')
  const [refImages, setRefImages] = useState<ImageItem[]>([])

  // 系统默认图片模型（模型管理-默认配置），挂载后自动选中；无默认则保持空由用户选。
  const { data: defaults } = useQuery({ queryKey: ['model-defaults'], queryFn: getDefaults })
  useEffect(() => {
    const def = defaults?.image?.model
    if (def && !modelId) {
      setModelId(String(def.id))
      setModelName(def.name)
    }
  }, [defaults, modelId])

  const { data: list, isLoading } = useAiImages({
    page: 1,
    pageSize: 30,
    bizRef: STUDIO_IMAGE_BIZREF,
  })
  const items = useMemo(() => list?.list ?? [], [list])
  const generate = useCreateAiImage()

  const uploading = refImages.some((i) => i.isUploading)
  const refUrls = refImages.filter((i) => !i.isUploading && i.url).map((i) => i.url)

  const handleGenerate = () => {
    if (!modelId || !modelName) return toast.error('请选择图片模型')
    if (!prompt.trim()) return toast.error('请输入提示词')
    // 负向提示词拼进提示词（网关模型无独立 negative 字段）；数量=提交 N 个独立任务。
    const neg = negativePrompt.trim() ? `\n\n请避免出现：${negativePrompt.trim()}` : ''
    const finalPrompt = prompt.trim() + neg
    const action = refUrls.length > 0 ? 'edit' : 'generate'
    const n = Math.max(1, Math.min(4, count))
    for (let i = 0; i < n; i++) {
      generate.mutate({
        modelId: Number(modelId),
        model: modelName,
        action,
        prompt: finalPrompt,
        imageUrls: refUrls.length > 0 ? refUrls : undefined,
        aspectRatio,
        bizRef: STUDIO_IMAGE_BIZREF,
      })
    }
  }

  const config = (
    <>
      <Field>
        <FieldLabel className="text-xs">模型</FieldLabel>
        <MediaModelSelector
          modelType="image"
          valueType="id"
          value={modelId}
          onChange={setModelId}
          onSelect={(selected) => setModelName(selected.name)}
          className="h-9 w-full"
        />
      </Field>

      <Field>
        <FieldLabel className="text-xs">提示词</FieldLabel>
        <Textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder="描述你想生成的画面，越具体越好"
          rows={5}
          className="resize-none text-sm"
        />
      </Field>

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
        <FieldLabel className="text-xs">参考图 / 垫图（可选）</FieldLabel>
        <MultiImageUploader images={refImages} onImagesChange={setRefImages} maxCount={5} pathPrefix="studio-image" />
      </Field>

      <Field>
        <FieldLabel className="text-xs">数量</FieldLabel>
        <div className="grid grid-cols-4 gap-1.5">
          {[1, 2, 3, 4].map((n) => (
            <button
              key={n}
              type="button"
              onClick={() => setCount(n)}
              className={cn(
                'rounded-md border py-1.5 text-xs transition-all',
                count === n
                  ? 'border-primary bg-primary/10 font-medium text-primary'
                  : 'border-border text-muted-foreground hover:border-primary/50'
              )}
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

      <Button
        onClick={handleGenerate}
        disabled={generate.isPending || uploading || !modelId || !modelName || !prompt.trim()}
        className="mt-1 h-10 w-full"
      >
        {generate.isPending ? (
          <><Loader2 className="mr-2 h-4 w-4 animate-spin" />提交中…</>
        ) : (
          <><Wand2 className="mr-2 h-4 w-4" />生成图片</>
        )}
      </Button>
    </>
  )

  const main = (
    <div className="p-4 md:p-6">
      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {Array.from({ length: 8 }).map((_, i) => (
            <Skeleton key={i} className="aspect-square w-full rounded-lg" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div className="flex h-full min-h-[50vh] flex-col items-center justify-center gap-3 text-center text-muted-foreground">
          <ImageOff className="h-10 w-10 text-muted-foreground/50" />
          <p className="text-sm">左侧填写提示词，开始你的第一张创作</p>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {items.map((img) => {
            const url = img.resultImageList?.[0]
            const done = img.status === 'completed' && url
            const failed = img.status === 'failed'
            const unknown = img.status === 'unknown'
            return (
              <div
                key={img.ID}
                className={cn(
                  'group relative aspect-square overflow-hidden rounded-lg border bg-muted/40',
                  done && 'cursor-zoom-in'
                )}
                onClick={() => done && window.open(url, '_blank', 'noopener')}
              >
                {done ? (
                  <>
                    <img src={url} alt={img.prompt} className="h-full w-full object-cover" loading="lazy" />
                    <a
                      href={url}
                      download
                      onClick={(e) => e.stopPropagation()}
                      className="absolute right-2 top-2 rounded-md bg-background/80 p-1.5 text-foreground opacity-0 shadow-sm backdrop-blur transition-opacity group-hover:opacity-100"
                    >
                      <Download className="h-3.5 w-3.5" />
                    </a>
                  </>
                ) : unknown ? (
                  <div className="flex h-full flex-col items-center justify-center gap-1 text-amber-700">
                    <AlertTriangle className="h-5 w-5" />
                    <span className="text-[10px]">结果未知，请勿重试</span>
                  </div>
                ) : failed ? (
                  <div className="flex h-full flex-col items-center justify-center gap-1 text-destructive">
                    <ImageOff className="h-5 w-5" />
                    <span className="text-[10px]">生成失败</span>
                  </div>
                ) : (
                  <div className="flex h-full flex-col items-center justify-center gap-1 text-muted-foreground">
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

  return <StudioLayout configTitle="图片创作" config={config} main={main} />
}
