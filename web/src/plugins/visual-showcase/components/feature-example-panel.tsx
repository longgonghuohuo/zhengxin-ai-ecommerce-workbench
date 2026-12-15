import { useId, useRef, useState } from 'react'
import { cn } from '@/lib/utils'
import { ArrowDown, ArrowRight, ChevronDown, ChevronUp, Expand, ImageOff } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import type { ExampleImage, FeatureExample } from '../types/feature-example'

function ExampleVisual({ image, className }: { image: ExampleImage; className: string }) {
  const [failed, setFailed] = useState(false)
  if (failed) {
    return (
      <span
        role="status"
        className={`${className} flex items-center justify-center gap-2 bg-muted text-sm text-muted-foreground`}
      >
        <ImageOff className="size-4" aria-hidden="true" />
        图片暂不可用
      </span>
    )
  }
  return (
    <img
      src={image.src}
      alt={image.alt}
      className={className}
      loading="lazy"
      decoding="async"
      onError={() => {
        console.warn('[feature-example] image failed:', image.label)
        setFailed(true)
      }}
    />
  )
}

/** A curated input → output example, independent from forms, tasks and API state. */
export function FeatureExamplePanel({
  example,
  variant = 'compact',
}: {
  example: FeatureExample
  variant?: 'compact' | 'showcase'
}) {
  const showcase = variant === 'showcase'
  const [expanded, setExpanded] = useState(true)
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [selectedImage, setSelectedImage] = useState<ExampleImage | null>(null)
  const headingId = useId()
  const imageTrigger = useRef<HTMLButtonElement | null>(null)
  const detailsTrigger = useRef<HTMLButtonElement | null>(null)

  return (
    <section
      aria-labelledby={headingId}
      className={cn('mb-6 overflow-hidden', !showcase && 'rounded-xl border bg-card')}
    >
      <Collapsible open={expanded} onOpenChange={setExpanded}>
        <div
          className={cn(
            'flex flex-wrap items-center justify-between gap-3',
            showcase ? 'pb-5' : 'px-4 py-3 sm:px-5'
          )}
        >
          <div className="min-w-0 space-y-1">
            {showcase && (
              <p className="mb-2 text-xs font-semibold tracking-[0.24em] text-primary">
                BEFORE &amp; AFTER
              </p>
            )}
            <div className="flex flex-wrap items-center gap-2">
              <h2
                id={headingId}
                className={showcase ? 'text-2xl font-semibold' : 'text-sm font-semibold'}
              >
                {showcase ? '从产品原图，到统一风格场景' : '效果范例'}
              </h2>
              <Badge variant="outline" className="font-normal">
                {example.provenance}
              </Badge>
            </div>
            {!showcase && <p className="text-sm text-muted-foreground">{example.title}</p>}
          </div>
          <CollapsibleTrigger asChild>
            <Button type="button" variant="ghost" size="sm">
              {expanded ? '收起范例' : '查看效果范例'}
              {expanded ? <ChevronUp className="size-4" /> : <ChevronDown className="size-4" />}
            </Button>
          </CollapsibleTrigger>
        </div>
        <CollapsibleContent>
          <div className={cn('space-y-4', !showcase && 'border-t px-4 py-4 sm:px-5')}>
            <div
              className={
                showcase
                  ? 'grid items-start gap-4 md:grid-cols-2'
                  : 'grid items-center gap-3 md:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)]'
              }
            >
              {[example.before, example.after].map((item, index) => (
                <div key={`${example.id}-${index}`} className="contents">
                  {index === 1 && !showcase && (
                    <div className="flex justify-center text-muted-foreground" aria-hidden="true">
                      <ArrowRight className="hidden size-5 md:block" />
                      <ArrowDown className="size-5 md:hidden" />
                    </div>
                  )}
                  <figure
                    className={cn(
                      'min-w-0 space-y-2',
                      showcase && 'rounded-2xl border bg-card p-3'
                    )}
                  >
                    <button
                      type="button"
                      className="group relative block w-full overflow-hidden rounded-lg bg-muted/40 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                      aria-label={`放大${item.label}`}
                      onClick={(event) => {
                        imageTrigger.current = event.currentTarget
                        setSelectedImage(item)
                      }}
                    >
                      <ExampleVisual
                        key={item.src}
                        image={item}
                        className={
                          showcase
                            ? 'aspect-[4/3] w-full object-contain'
                            : 'h-64 w-full object-contain sm:h-72'
                        }
                      />
                      <span className="absolute right-2 bottom-2 rounded-md bg-background/90 p-1.5 text-muted-foreground transition-colors group-hover:text-foreground">
                        <Expand className="size-4" aria-hidden="true" />
                      </span>
                    </button>
                    <figcaption className="space-y-0.5">
                      <p className="text-sm font-medium">{item.label}</p>
                      <p className="text-xs text-muted-foreground">{item.caption}</p>
                    </figcaption>
                  </figure>
                </div>
              ))}
            </div>
            <div className="flex flex-wrap items-center justify-between gap-4 border-t pt-4">
              <div className="flex min-w-0 flex-wrap items-center gap-3">
                {example.references.length > 0 && (
                  <>
                    <span className="text-xs text-muted-foreground">参考风格</span>
                    <div className="flex gap-2">
                      {example.references.map((reference) => (
                        <button
                          key={reference.src}
                          type="button"
                          onClick={(event) => {
                            imageTrigger.current = event.currentTarget
                            setSelectedImage(reference)
                          }}
                          aria-label={`放大${reference.label}`}
                          className="overflow-hidden rounded-md focus-visible:outline-2 focus-visible:outline-ring"
                        >
                          <ExampleVisual image={reference} className="h-16 w-12 object-cover" />
                        </button>
                      ))}
                    </div>
                  </>
                )}
                <p className="max-w-md text-xs leading-relaxed text-muted-foreground">
                  {example.description}
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={(event) => {
                  detailsTrigger.current = event.currentTarget
                  setDetailsOpen(true)
                }}
              >
                查看完整范例
                <ArrowRight className="size-4" />
              </Button>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>

      <Dialog open={detailsOpen} onOpenChange={setDetailsOpen}>
        <DialogContent
          className="max-h-[90dvh] overflow-y-auto sm:max-w-3xl"
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            detailsTrigger.current?.focus()
          }}
        >
          <DialogHeader>
            <DialogTitle>{example.title}</DialogTitle>
            <DialogDescription>
              {example.provenance}。{example.description}
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 sm:grid-cols-2">
            {[example.before, example.after].map((item, index) => (
              <figure key={index} className="space-y-2">
                <ExampleVisual
                  key={item.src}
                  image={item}
                  className="aspect-square w-full rounded-lg bg-muted object-contain"
                />
                <figcaption className="text-sm">
                  <span className="font-medium">{item.label}</span>
                  <p className="mt-1 text-xs text-muted-foreground">{item.caption}</p>
                </figcaption>
              </figure>
            ))}
          </div>
          {example.references.length > 0 && (
            <div className="space-y-2">
              <h3 className="text-sm font-medium">参考风格 · {example.references.length} 张</h3>
              <div className="grid grid-cols-3 gap-3">
                {example.references.map((item) => (
                  <figure key={item.src} className="min-w-0 space-y-1">
                    <ExampleVisual
                      image={item}
                      className="h-36 w-full rounded-md bg-muted object-contain"
                    />
                    <figcaption className="text-xs text-muted-foreground">
                      {item.caption}
                    </figcaption>
                  </figure>
                ))}
              </div>
            </div>
          )}
          <ol className="space-y-3 border-t pt-4">
            {example.steps.map((step, index) => (
              <li key={step.title} className="flex gap-3 text-sm">
                <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-xs">
                  {index + 1}
                </span>
                <div>
                  <p className="font-medium">{step.title}</p>
                  <p className="mt-1 text-muted-foreground">{step.description}</p>
                </div>
              </li>
            ))}
          </ol>
        </DialogContent>
      </Dialog>
      <Dialog
        open={selectedImage !== null}
        onOpenChange={(open) => {
          if (!open) setSelectedImage(null)
        }}
      >
        <DialogContent
          className="max-h-[95dvh] overflow-y-auto sm:max-w-4xl"
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            imageTrigger.current?.focus()
          }}
        >
          <DialogHeader>
            <DialogTitle>{selectedImage?.label ?? '范例图片'}</DialogTitle>
            <DialogDescription>
              {selectedImage?.caption} · {example.provenance}
            </DialogDescription>
          </DialogHeader>
          {selectedImage && (
            <ExampleVisual
              key={selectedImage.src}
              image={selectedImage}
              className="max-h-[75dvh] w-full rounded-lg object-contain"
            />
          )}
        </DialogContent>
      </Dialog>
    </section>
  )
}
