import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { Check, ChevronDown, ChevronUp, History, Loader2, RefreshCw, Wand2 } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { cn } from '@/lib/utils'
import { useQuery } from '@tanstack/react-query'
import { createAiImage, getAiImage, getAiImageList, getSupportedModels } from '../api/ai-image'
import { ASPECT_RATIO_OPTIONS, type AspectRatio } from '../types'
import { MultiImageUploader, type ImageItem } from './multi-image-uploader'

export interface ImageGenDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  /** 对话框标题，默认「AI 生成图片」 */
  title?: string
  /** 初始提示词（如业务侧反推出来的生成描述），打开时填入可继续编辑 */
  initialPrompt?: string
  /** 初始参考图（如当前已生成/已绑定的图）：有参考图走图生图(edit)，沿用其构图风格 */
  initialRefImages?: string[]
  defaultAspectRatio?: AspectRatio
  /** 指定模型名；不传则自动选第一个可用模型 */
  defaultModel?: string
  /** 参考图上传走的存储目录前缀 */
  uploadPathPrefix?: string
  /** 点「使用此图」时回调选中的结果图 URL；ctx 带上最终使用的提示词，便于调用方沉淀素材 */
  onApply: (url: string, ctx: { prompt: string }) => void | Promise<void>
  applyLabel?: string
  /** 业务来源标识（如某张配图槽位）：传了则生成会打上此标记，且「生成历史」默认只看这张图的记录 */
  bizRef?: string
  /** 提示词区右侧的业务扩展动作（拿到当前实时提示词渲染，如「设为该类型通用词」）；通用对话框不关心业务语义 */
  promptExtra?: (prompt: string) => ReactNode
}

/**
 * 可复用的 AI 图片生成/重生成对话框（供其他插件调用）。
 * 能力：提示词编辑、参考图（垫图→图生图）、模型/比例选择、生成轮询、多结果挑选、应用回调。
 */
export const ImageGenDialog = ({
  open,
  onOpenChange,
  title = 'AI 生成图片',
  initialPrompt = '',
  initialRefImages = [],
  defaultAspectRatio = '3:4',
  defaultModel,
  uploadPathPrefix = 'ai-image',
  onApply,
  applyLabel = '使用此图',
  bizRef,
  promptExtra,
}: ImageGenDialogProps) => {
  const [prompt, setPrompt] = useState(initialPrompt)
  const [refImages, setRefImages] = useState<ImageItem[]>([])
  const [ratio, setRatio] = useState<AspectRatio>(defaultAspectRatio)
  const [modelKey, setModelKey] = useState('')
  const [generating, setGenerating] = useState(false)
  const [results, setResults] = useState<string[]>([])
  const [selected, setSelected] = useState('')
  // 生成历史：最近已完成的出图任务，点开按需加载；点任意一张可直接选用，不必重新生成
  const [historyOpen, setHistoryOpen] = useState(false)
  // 历史范围：有 bizRef(从某张配图打开)时默认「只看这张图」，否则只能「全部」
  const [historyScope, setHistoryScope] = useState<'this' | 'all'>(bizRef ? 'this' : 'all')
  const cancelledRef = useRef(false)

  const { data: models } = useQuery({
    queryKey: ['ai-image-gen', 'supported-models'],
    queryFn: getSupportedModels,
    enabled: open,
    staleTime: 5 * 60_000,
  })

  const historyBizRef = historyScope === 'this' ? bizRef : undefined
  const { data: historyPage, isLoading: historyLoading } = useQuery({
    queryKey: ['ai-image-gen', 'gen-history', historyBizRef ?? 'all'],
    queryFn: () =>
      getAiImageList({ page: 1, pageSize: 12, status: 'completed', bizRef: historyBizRef }),
    enabled: open && historyOpen,
    staleTime: 60_000,
  })
  const historyImages = useMemo(
    () =>
      (historyPage?.list ?? []).flatMap((t) =>
        (t.resultImageList ?? []).filter(Boolean).map((url) => ({ url, prompt: t.prompt ?? '' })),
      ),
    [historyPage],
  )

  const useEdit = refImages.length > 0
  const usableModels = useMemo(
    () => (models ?? []).filter((m) => m.enabled && m.actions.includes(useEdit ? 'edit' : 'generate')),
    [models, useEdit],
  )
  const modelValue = (item: NonNullable<typeof models>[number]) =>
    item.id > 0 ? String(item.id) : `legacy:${item.provider}:${item.name}`
  const selectedModel = usableModels.find((item) => modelValue(item) === modelKey)

  // 当前是否处于打开态（轮询结束时判断要不要 toast 提醒）
  const openRef = useRef(open)
  openRef.current = open

  // 打开时按入参重置；但「后台还在生成 / 有未取用的结果」时保留现场不重置。
  // 关闭【不】取消轮询：图片生成本来就慢（30-90s），转后台继续等，完成后 toast 提醒回来选用。
  useEffect(() => {
    if (open && !generating && results.length === 0) {
      cancelledRef.current = false
      setPrompt(initialPrompt)
      setRefImages(initialRefImages.filter(Boolean).map((url, i) => ({ id: `init-${i}`, url })))
      setRatio(defaultAspectRatio)
      setSelected('')
      setHistoryOpen(false)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open])

  // 组件卸载（如切换步骤）才真正停止轮询；任务在服务端继续，结果可在「生成历史」找回
  useEffect(() => () => {
    cancelledRef.current = true
  }, [])

  // 模型校正：当前选择不可用（或未选）时回退到默认/第一个可用模型
  useEffect(() => {
    if (!open || usableModels.length === 0) return
    if (selectedModel) return
    const fallback =
      (defaultModel && usableModels.find((m) => m.name === defaultModel)) ||
      usableModels[0]
    setModelKey(modelValue(fallback))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, usableModels, defaultModel])

  const onGenerate = async () => {
    const p = prompt.trim()
    if (!p) {
      toast.error('请先填写提示词')
      return
    }
    if (!selectedModel) {
      toast.error('没有可用的图片生成模型')
      return
    }
    setGenerating(true)
    try {
      const task = await createAiImage({
        modelId: selectedModel.id || undefined,
        model: selectedModel.name,
        action: useEdit ? 'edit' : 'generate',
        prompt: p,
        imageUrls: useEdit ? refImages.map((i) => i.url) : undefined,
        aspectRatio: ratio,
        bizRef, // 打上业务来源标记，便于「只看这张图」的生成历史
      })
      // 轮询任务结果，最多 ~3 分钟；对话框关闭即停止
      for (let i = 0; i < 90; i++) {
        if (cancelledRef.current) return
        await new Promise((r) => setTimeout(r, 2000))
        if (cancelledRef.current) return
        try {
          const t = await getAiImage(task.ID)
          if (t.status === 'completed') {
            const urls = (t.resultImageList ?? []).filter(Boolean)
            if (urls.length === 0) {
              toast.error('生成完成但没有返回图片')
              return
            }
            setResults((prev) => [...urls, ...prev])
            setSelected(urls[0])
            // 用户已把窗口关了去干别的 → 提醒回来取图（结果同时也进了「生成历史」）
            if (!openRef.current) {
              toast.success('AI 图片已生成，重新打开生成窗口即可选用')
            }
            return
          }
          if (t.status === 'failed') {
            toast.error(t.errorMessage || '生成失败，请调整描述后重试')
            return
          }
          if (t.status === 'unknown') {
            toast.warning('任务结果未知，请勿直接重试，以免重复扣费；请在 AI 作图任务列表联系管理员核对')
            return
          }
        } catch (error) {
          console.warn('[ai-image-gen] 生成任务轮询失败，将继续重试:', error)
        }
      }
      toast.error('生成超时，请稍后在 AI 作图任务列表查看结果')
    } finally {
      if (!cancelledRef.current) setGenerating(false)
    }
  }

  const onConfirm = async () => {
    if (!selected) return
    await onApply(selected, { prompt: prompt.trim() })
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <div className="space-y-3">
          <div className="space-y-1.5">
            <div className="flex items-center justify-between gap-2">
              <Label className="text-xs">提示词</Label>
              {promptExtra?.(prompt)}
            </div>
            <Textarea
              rows={3}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              placeholder="描述想要的画面（主体 / 场景 / 风格 / 光线…）"
              className="text-sm"
            />
          </div>

          <MultiImageUploader
            images={refImages}
            onImagesChange={setRefImages}
            maxCount={5}
            pathPrefix={uploadPathPrefix}
          />
          <div className="text-[11px] text-muted-foreground">
            {useEdit
              ? '有参考图：走图生图，新图会沿用参考图的构图与风格；不需要可清空。'
              : '无参考图：按描述文生图。'}
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label className="text-xs">生成模型</Label>
              <Select value={modelKey} onValueChange={setModelKey}>
                <SelectTrigger className="h-8 w-full text-xs">
                  <SelectValue placeholder="选择模型" />
                </SelectTrigger>
                <SelectContent>
                  {usableModels.map((m) => (
                    <SelectItem key={`${m.id}:${m.providerId}`} value={modelValue(m)}>
                      {m.displayName || m.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">画面比例</Label>
              <Select value={ratio} onValueChange={(v) => setRatio(v as AspectRatio)}>
                <SelectTrigger className="h-8 w-full text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {ASPECT_RATIO_OPTIONS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <Button onClick={onGenerate} disabled={generating} className="w-full">
            {generating ? (
              <>
                <Loader2 className="mr-1.5 h-4 w-4 animate-spin" /> 生成中…（约 30-90s）
              </>
            ) : results.length > 0 ? (
              <>
                <RefreshCw className="mr-1.5 h-4 w-4" /> 重新生成
              </>
            ) : (
              <>
                <Wand2 className="mr-1.5 h-4 w-4" /> 开始生成
              </>
            )}
          </Button>
          {generating && (
            <div className="text-center text-[11px] text-muted-foreground">
              生成是异步的：可以先关掉窗口去做别的，完成后会提醒你回来选用（结果也会进「生成历史」）
            </div>
          )}

          {results.length > 0 && (
            <div className="space-y-1.5">
              <Label className="text-xs">生成结果（点选要用的图）</Label>
              <div className="grid grid-cols-3 gap-2 sm:grid-cols-4">
                {results.map((url) => (
                  <ImagePick key={url} url={url} selected={selected === url} onSelect={setSelected} />
                ))}
              </div>
            </div>
          )}

          {/* 生成历史：最近已完成的出图任务，点开即查；选历史图可直接使用，省一次生成 */}
          <div className="space-y-1.5">
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => setHistoryOpen((s) => !s)}
                className="flex flex-1 items-center gap-1.5 text-xs text-muted-foreground transition hover:text-foreground"
              >
                <History className="h-3.5 w-3.5" /> 生成历史
                <span className="ml-auto" />
                {historyOpen ? <ChevronUp className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
              </button>
              {/* 有业务来源(从某张配图打开)时，可在「只看这张图 / 全部」间切换 */}
              {historyOpen && bizRef && (
                <div className="flex shrink-0 overflow-hidden rounded border text-[11px]">
                  {(['this', 'all'] as const).map((s) => (
                    <button
                      key={s}
                      type="button"
                      onClick={() => setHistoryScope(s)}
                      className={cn(
                        'px-2 py-0.5 transition',
                        historyScope === s
                          ? 'bg-primary text-primary-foreground'
                          : 'text-muted-foreground hover:text-foreground',
                      )}
                    >
                      {s === 'this' ? '只看这张图' : '全部'}
                    </button>
                  ))}
                </div>
              )}
            </div>
            {historyOpen &&
              (historyLoading ? (
                <div className="flex items-center justify-center gap-1.5 rounded border border-dashed p-4 text-xs text-muted-foreground">
                  <Loader2 className="h-3.5 w-3.5 animate-spin" /> 加载历史…
                </div>
              ) : historyImages.length === 0 ? (
                <div className="rounded border border-dashed p-4 text-center text-xs text-muted-foreground">
                  {historyScope === 'this' && bizRef ? '这张图还没有生成记录（切「全部」看其它）' : '还没有生成记录'}
                </div>
              ) : (
                <div className="grid grid-cols-4 gap-2 sm:grid-cols-6">
                  {historyImages.map((h) => (
                    <ImagePick
                      key={h.url}
                      url={h.url}
                      title={h.prompt}
                      selected={selected === h.url}
                      onSelect={setSelected}
                    />
                  ))}
                </div>
              ))}
          </div>

          {(results.length > 0 || selected) && (
            <div className="flex justify-end gap-2 pt-1">
              <Button variant="outline" size="sm" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button size="sm" onClick={onConfirm} disabled={!selected}>
                <Check className="mr-1 h-3.5 w-3.5" /> {applyLabel}
              </Button>
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}

/** 可点选的图片格子（生成结果 / 历史共用） */
const ImagePick = ({
  url,
  title,
  selected,
  onSelect,
}: {
  url: string
  title?: string
  selected: boolean
  onSelect: (url: string) => void
}) => (
  <button
    type="button"
    onClick={() => onSelect(url)}
    title={title}
    className={cn(
      'relative aspect-[3/4] overflow-hidden rounded-md border transition',
      selected ? 'border-primary ring-2 ring-primary' : 'hover:border-primary/50',
    )}
  >
    <img src={url} alt="" className="h-full w-full object-cover" loading="lazy" />
    {selected && (
      <span className="absolute right-1 top-1 rounded-full bg-primary p-0.5 text-primary-foreground">
        <Check className="h-3 w-3" />
      </span>
    )}
  </button>
)
