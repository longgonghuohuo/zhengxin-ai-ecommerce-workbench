import { useRef } from 'react'
import { AuthImage } from './auth-image'
import { ArrowUpToLine, LoaderCircle, Plus, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { useUploadLowAngle } from '../hooks'
import { MAX_IMAGES, makePrimary, removeAt } from './ordering'

interface Props {
  assetIds: number[]
  onChange: (assetIds: number[]) => void
  disabled?: boolean
  onBusyChange: (busy: boolean) => void
}

/** 同一商品的 1–4 张参考图；第 1 张是产品识别主参考。 */
export function ProductInput({ assetIds, onChange, disabled, onBusyChange }: Props) {
  const upload = useUploadLowAngle()
  const inFlight = useRef(false)
  const blocked = disabled || upload.isPending
  const handleFiles = async (files: File[]) => {
    if (blocked || inFlight.current || !files.length) return
    if (files.length + assetIds.length > MAX_IMAGES) {
      toast.error(`最多上传 ${MAX_IMAGES} 张图片`)
      return
    }
    if (
      files.some(
        (f) =>
          !['image/jpeg', 'image/png', 'image/webp'].includes(f.type) ||
          f.size > 20 * 1024 * 1024 ||
          !f.size
      )
    ) {
      toast.error('请上传 20MB 内的 JPG、PNG 或 WebP 图片')
      return
    }
    inFlight.current = true
    onBusyChange(true)
    try {
      const assets = await upload.mutateAsync(files)
      const next = [...assetIds]
      for (const a of assets) if (!next.includes(a.ID)) next.push(a.ID)
      onChange(next)
    } catch (error) {
      console.warn('[low-angle-fashion] upload failed', error)
    } finally {
      inFlight.current = false
      onBusyChange(false)
    }
  }
  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <h2 className="font-semibold">产品图片</h2>
        <span className="text-xs text-muted-foreground">
          {assetIds.length} / {MAX_IMAGES} 张
        </span>
      </div>
      <label
        className={`flex min-h-56 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/30 p-4 text-center ${blocked ? 'opacity-60' : 'cursor-pointer hover:bg-muted/60'}`}
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault()
          void handleFiles(Array.from(e.dataTransfer.files))
        }}
      >
        {upload.isPending ? (
          <LoaderCircle className="size-5 animate-spin" />
        ) : (
          <Plus className="size-5" />
        )}
        <span className="text-sm">
          {upload.isPending ? '正在上传商品图…' : '点击或拖入同一商品的实拍图'}
        </span>
        <span className="text-xs text-muted-foreground">
          JPG / PNG / WebP · 单张不超过 20MB · 正面、侧面或细节图均可
        </span>
        <input
          aria-label="上传商品图片"
          type="file"
          multiple
          accept="image/jpeg,image/png,image/webp"
          className="sr-only"
          disabled={blocked || assetIds.length >= MAX_IMAGES}
          onChange={(e) => {
            void handleFiles(Array.from(e.target.files ?? []))
            e.target.value = ''
          }}
        />
      </label>
      {assetIds.length > 0 && (
        <>
          <div className="grid grid-cols-4 gap-2">
            {assetIds.map((id, i) => (
              <div key={id} className="relative overflow-hidden rounded-lg border bg-muted">
                <AuthImage
                  assetId={id}
                  alt={`产品图片 ${i + 1}`}
                  className="aspect-square w-full object-contain"
                />
                <span className="absolute inset-x-0 bottom-0 bg-background/90 p-1 text-center text-xs">
                  {i === 0 ? '主视角' : `补充视角 ${i}`}
                </span>
                <div className="absolute top-1 right-1 flex gap-1">
                  {i > 0 && (
                    <Button
                      type="button"
                      variant="secondary"
                      size="icon"
                      className="size-6"
                      disabled={blocked}
                      aria-label={`将图片 ${i + 1} 设为主视角`}
                      title="设为主视角"
                      onClick={() => onChange(makePrimary(assetIds, i))}
                    >
                      <ArrowUpToLine className="size-3" />
                    </Button>
                  )}
                  <Button
                    type="button"
                    variant="secondary"
                    size="icon"
                    className="size-6"
                    disabled={blocked}
                    aria-label={`移除图片 ${i + 1}`}
                    onClick={() => onChange(removeAt(assetIds, i))}
                  >
                    <X className="size-3" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
          <p className="text-xs leading-relaxed text-muted-foreground">
            首图用于识别产品，补充视角用于核对细节；广告会重新设计低角度构图。
          </p>
        </>
      )}
    </section>
  )
}
