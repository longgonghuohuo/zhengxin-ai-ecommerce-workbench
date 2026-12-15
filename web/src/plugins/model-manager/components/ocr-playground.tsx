/**
 * 图片识别(OCR)试用面板：左边配置(图片 + 模式)，右边看结果。
 *
 * grounding 模式会把模型返回的版面框(0-1000 归一化坐标)按比例叠在图片上，
 * 一眼能看出「模型到底认到了哪些块」，而不是只给一坨文字。
 */
import { useMemo, useRef, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { Loader2, Upload, ScanText, Copy, Info, X } from 'lucide-react'
import { recognizeImage } from '../api'
import { OCR_MODE_OPTIONS, type OcrMode, type OcrOutcome } from '../types'

// 单张图片上限，与后端 ocrMaxImageBytes 一致（10MB）
const MAX_IMAGE_BYTES = 10 * 1024 * 1024

// grounding 坐标是 0-1000 归一化的，除以它换成百分比
const GROUNDING_SCALE = 1000

export function OcrPlayground() {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [imageBase64, setImageBase64] = useState('')
  const [imageUrl, setImageUrl] = useState('')
  const [fileName, setFileName] = useState('')
  const [mode, setMode] = useState<OcrMode>('markdown')
  const [prompt, setPrompt] = useState('')
  const [result, setResult] = useState<OcrOutcome | null>(null)
  const [activeBlock, setActiveBlock] = useState<number | null>(null)

  // 预览图：本地上传优先，其次外链
  const previewSrc = imageBase64 || imageUrl

  const mutation = useMutation({
    mutationFn: recognizeImage,
    onSuccess: (data) => {
      setResult(data)
      setActiveBlock(null)
      toast.success(`识别完成（${data.modelName}，${data.elapsedMs}ms）`)
    },
    // 不在这里再 toast：axios 拦截器已经把后端 msg（含上游报错原文）弹过一次，
    // 这里再弹会变成两条、且第二条还没有信息量。只留痕，便于排查。
    onError: (error: unknown) => {
      console.warn('[OCR试用] 识别失败', error)
    },
  })

  const handlePickFile = (file: File | undefined) => {
    if (!file) return
    if (!file.type.startsWith('image/')) {
      toast.error('请选择图片文件')
      return
    }
    if (file.size > MAX_IMAGE_BYTES) {
      toast.error(`图片过大（${(file.size / 1024 / 1024).toFixed(1)}MB），请压缩到 10MB 以内`)
      return
    }
    const reader = new FileReader()
    reader.onload = () => {
      setImageBase64(String(reader.result || ''))
      setFileName(file.name)
      setImageUrl('')
      setResult(null)
    }
    reader.onerror = () => {
      // 读文件失败必须留痕，否则用户只看到"点了没反应"
      console.warn('[OCR试用] 读取本地图片失败', reader.error)
      toast.error('读取图片失败，请重试或换一张')
    }
    reader.readAsDataURL(file)
  }

  const handleClearImage = () => {
    setImageBase64('')
    setImageUrl('')
    setFileName('')
    setResult(null)
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  const handleRecognize = () => {
    if (!previewSrc) {
      toast.error('请先上传图片或填写图片 URL')
      return
    }
    setResult(null)
    mutation.mutate({
      imageBase64: imageBase64 || undefined,
      imageUrl: imageBase64 ? undefined : imageUrl.trim(),
      mode,
      prompt: prompt.trim() || undefined,
    })
  }

  const handleCopy = async (text: string) => {
    const ok = await copyText(text)
    toast[ok ? 'success' : 'error'](ok ? '已复制' : '复制失败')
  }

  const blocks = useMemo(() => result?.blocks ?? [], [result])

  return (
    <ScrollArea className="h-full">
      <div className="w-full p-6 space-y-4">
        <div className="flex items-start gap-3">
          <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center shrink-0">
            <ScanText className="h-5 w-5 text-primary" />
          </div>
          <div>
            <h2 className="text-lg font-semibold">识图试用</h2>
            <p className="text-sm text-muted-foreground">
              用当前「默认图片识别模型」跑一张真实图片，验证凭证与效果
            </p>
          </div>
        </div>

        <Alert>
          <Info className="h-4 w-4" />
          {/* AlertDescription 是 grid 容器，每个直接子元素会各占一行——
              整段必须包在单个 <p> 里，否则 <strong> 会被挤到独立行 */}
          <AlertDescription>
            <p>
              OCR 模型<strong className="font-medium text-foreground">转写可信、理解不可信</strong>
              。用自定义提示词问「这是什么」它也会答，但实测会掺假（把粉状冲调饮品说成冰淇淋、
              凭空多出并不存在的物件）。要靠得住的图片理解 / 打标 / 按图问答，请用「大语言模型 →
              默认视觉模型」。
            </p>
          </AlertDescription>
        </Alert>

        <div className="grid gap-4 lg:grid-cols-2">
          {/* 左：配置 */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">1. 选图片 + 选模式</CardTitle>
              <CardDescription>本地图片直接以 base64 直传，无需先上传对象存储</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label>本地图片</Label>
                <div className="flex items-center gap-2">
                  <Button variant="outline" onClick={() => fileInputRef.current?.click()}>
                    <Upload className="mr-2 h-4 w-4" />
                    选择图片
                  </Button>
                  {fileName && (
                    <>
                      <span className="text-sm text-muted-foreground truncate max-w-[180px]">
                        {fileName}
                      </span>
                      <Button variant="ghost" size="icon" onClick={handleClearImage}>
                        <X className="h-4 w-4" />
                      </Button>
                    </>
                  )}
                </div>
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/*"
                  className="hidden"
                  onChange={(e) => handlePickFile(e.target.files?.[0])}
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="ocr-image-url">或图片 URL</Label>
                <Input
                  id="ocr-image-url"
                  placeholder="https://... （可公开访问）"
                  value={imageUrl}
                  disabled={!!imageBase64}
                  onChange={(e) => {
                    setImageUrl(e.target.value)
                    setResult(null)
                  }}
                />
              </div>

              <div className="space-y-2">
                <Label>识别模式</Label>
                <div className="grid gap-2">
                  {OCR_MODE_OPTIONS.map((opt) => (
                    <button
                      key={opt.value}
                      type="button"
                      onClick={() => setMode(opt.value)}
                      className={cn(
                        'w-full rounded-lg border px-3 py-2 text-left transition-colors hover:bg-accent',
                        mode === opt.value && 'border-primary bg-primary/5'
                      )}
                    >
                      <span className="block text-sm font-medium">{opt.label}</span>
                      <span className="block text-xs text-muted-foreground">{opt.description}</span>
                    </button>
                  ))}
                </div>
              </div>

              <div className="space-y-2">
                <Label htmlFor="ocr-prompt">自定义提示词（可选）</Label>
                <Textarea
                  id="ocr-prompt"
                  rows={2}
                  placeholder="留空用模式内置提示词，如 Convert the document to markdown."
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                />
              </div>

              <Button className="w-full" onClick={handleRecognize} disabled={mutation.isPending}>
                {mutation.isPending ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    识别中…
                  </>
                ) : (
                  <>
                    <ScanText className="mr-2 h-4 w-4" />
                    开始识别
                  </>
                )}
              </Button>
            </CardContent>
          </Card>

          {/* 右：预览 + 结果 */}
          <Card>
            <CardHeader>
              <CardTitle className="text-base">2. 结果</CardTitle>
              <CardDescription>
                {result
                  ? `${result.providerName} · ${result.modelName} · ${result.elapsedMs}ms · 输入 ${result.promptTokens} / 输出 ${result.completionTokens} token`
                  : '识别后在此查看转写结果'}
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {/* 图片预览（grounding 结果叠框） */}
              {previewSrc ? (
                <div className="relative inline-block max-w-full overflow-hidden rounded-lg border bg-muted/30">
                  <img src={previewSrc} alt="待识别图片" className="block max-h-72 max-w-full" />
                  {blocks.map((b, i) =>
                    b.box.length === 4 ? (
                      <div
                        key={i}
                        className={cn(
                          'absolute border-2 transition-colors',
                          activeBlock === i
                            ? 'border-primary bg-primary/20'
                            : 'border-primary/60 bg-primary/5'
                        )}
                        style={{
                          left: `${(b.box[0] / GROUNDING_SCALE) * 100}%`,
                          top: `${(b.box[1] / GROUNDING_SCALE) * 100}%`,
                          width: `${((b.box[2] - b.box[0]) / GROUNDING_SCALE) * 100}%`,
                          height: `${((b.box[3] - b.box[1]) / GROUNDING_SCALE) * 100}%`,
                        }}
                        onMouseEnter={() => setActiveBlock(i)}
                        onMouseLeave={() => setActiveBlock(null)}
                      />
                    ) : null
                  )}
                </div>
              ) : (
                <div className="flex h-40 items-center justify-center rounded-lg border border-dashed text-sm text-muted-foreground">
                  还没有图片
                </div>
              )}

              {result?.degenerate && (
                <Alert variant="destructive">
                  <Info className="h-4 w-4" />
                  <AlertDescription>
                    <p>
                      这次输出被判定为<strong className="font-medium">退化复读</strong>
                      ，通常说明这张图里没有可识别的文字——模型不会返回空，而是复读同一片段直到烧光额度。
                      结果不可信，请勿采用。
                    </p>
                  </AlertDescription>
                </Alert>
              )}

              {result && (
                <Tabs defaultValue="text">
                  <TabsList>
                    <TabsTrigger value="text">正文</TabsTrigger>
                    {blocks.length > 0 && (
                      <TabsTrigger value="blocks">版面块 ({blocks.length})</TabsTrigger>
                    )}
                    <TabsTrigger value="raw">原始输出</TabsTrigger>
                  </TabsList>

                  <TabsContent value="text" className="mt-3 space-y-2">
                    <div className="flex justify-end">
                      <Button variant="outline" size="sm" onClick={() => handleCopy(result.text)}>
                        <Copy className="mr-2 h-3.5 w-3.5" />
                        复制
                      </Button>
                    </div>
                    <pre className="max-h-72 overflow-auto rounded-lg bg-muted/50 p-3 text-xs whitespace-pre-wrap break-words font-mono">
                      {result.text || '（模型返回空内容）'}
                    </pre>
                  </TabsContent>

                  {blocks.length > 0 && (
                    <TabsContent value="blocks" className="mt-3">
                      <div className="max-h-72 space-y-2 overflow-auto">
                        {blocks.map((b, i) => (
                          <div
                            key={i}
                            className={cn(
                              'rounded-lg border p-2 transition-colors',
                              activeBlock === i && 'border-primary bg-primary/5'
                            )}
                            onMouseEnter={() => setActiveBlock(i)}
                            onMouseLeave={() => setActiveBlock(null)}
                          >
                            <div className="mb-1 flex items-center gap-2">
                              <Badge variant="secondary">{b.label || '未标注'}</Badge>
                              <span className="text-xs text-muted-foreground font-mono">
                                [{b.box.join(', ')}]
                              </span>
                            </div>
                            <p className="text-xs whitespace-pre-wrap break-words">{b.text}</p>
                          </div>
                        ))}
                      </div>
                    </TabsContent>
                  )}

                  <TabsContent value="raw" className="mt-3">
                    <pre className="max-h-72 overflow-auto rounded-lg bg-muted/50 p-3 text-xs whitespace-pre-wrap break-words font-mono">
                      {result.raw}
                    </pre>
                  </TabsContent>
                </Tabs>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </ScrollArea>
  )
}
