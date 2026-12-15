import { useRef, useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
const base = `${import.meta.env.BASE_URL}examples/low-angle-fashion/`
export function ExampleGallery() {
  const zoomTrigger = useRef<HTMLButtonElement | null>(null)
  const [zoom, setZoom] = useState<{ src: string; label: string } | null>(null)
  const [failed, setFailed] = useState<string[]>([])
  const images = [
    { src: 'demo-product.png', label: '输入 · AI 演示产品图' },
    { src: 'demo-ad.png', label: '输出 · AI 演示广告图' },
  ]
  return (
    <section className="space-y-5" aria-label="案例对比范例">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="text-xs font-semibold tracking-[0.2em] text-orange-600 dark:text-orange-400">
            BEFORE & AFTER
          </p>
          <h2 className="mt-2 text-2xl font-semibold">从产品图，到时尚广告</h2>
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        {images.map((img) => (
          <figure key={img.src} className="min-w-0 rounded-2xl border bg-card p-3">
            {failed.includes(img.src) ? (
              <p role="alert" className="grid min-h-48 place-items-center text-sm text-destructive">
                示例图片加载失败，请刷新页面。
              </p>
            ) : (
              <button
                type="button"
                className="block w-full rounded-xl focus-visible:outline-2 focus-visible:outline-orange-600"
                aria-label={`放大${img.label}`}
                onClick={(event) => {
                  zoomTrigger.current = event.currentTarget
                  setZoom(img)
                }}
              >
                <img
                  src={`${base}${img.src}`}
                  alt={img.label}
                  onError={() => setFailed((v) => [...v, img.src])}
                  className="h-80 w-full rounded-xl bg-white object-contain sm:h-[440px]"
                />
              </button>
            )}
            <figcaption className="mt-3 text-sm font-medium">{img.label}</figcaption>
          </figure>
        ))}
      </div>
      <p className="text-xs leading-relaxed text-muted-foreground">
        图片由 AI 生成，用于说明输入与输出形式，不是客户实拍。
      </p>
      <Dialog
        open={!!zoom}
        onOpenChange={(open) => {
          if (!open) setZoom(null)
        }}
      >
        <DialogContent
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            zoomTrigger.current?.focus()
          }}
          className="max-h-[92dvh] overflow-auto sm:max-w-4xl"
        >
          <DialogHeader>
            <DialogTitle>{zoom?.label}</DialogTitle>
            <DialogDescription>示例图片，仅作效果参考。</DialogDescription>
          </DialogHeader>
          {zoom && (
            <img
              src={`${base}${zoom.src}`}
              alt={zoom.label}
              className="max-h-[74dvh] w-full object-contain"
            />
          )}
        </DialogContent>
      </Dialog>
    </section>
  )
}
