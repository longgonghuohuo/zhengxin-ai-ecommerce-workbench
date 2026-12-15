import { useDeferredValue, useState } from 'react'
import {
  Check,
  ImageOff,
  ImagePlus,
  Library,
  LoaderCircle,
  Search,
  Trash2,
  UploadCloud,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import { useMediaAssets, useUploadMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'
import type { MainImageAssetSummary } from '../types'
import { formatImageDimensions, getImageAspectRatio, getUploadValidationError } from '../utils'

interface AssetSelectorProps {
  number: string
  title: string
  description: string
  badge: string
  assets: MainImageAssetSummary[]
  maxCount: number
  tone: 'ink' | 'orange'
  disabled?: boolean
  onChange: (assets: MainImageAssetSummary[]) => void
}

const toSummary = (asset: MediaAsset): MainImageAssetSummary => ({
  ID: asset.ID,
  name: asset.name,
  originalFilename: asset.originalFilename,
  mimeType: asset.mimeType,
  fileSize: asset.fileSize,
  width: asset.width,
  height: asset.height,
  processingStatus: asset.processingStatus,
})

export const AssetSelector = ({
  number,
  title,
  description,
  badge,
  assets,
  maxCount,
  tone,
  disabled = false,
  onChange,
}: AssetSelectorProps) => {
  const [pickerOpen, setPickerOpen] = useState(false)
  const upload = useUploadMediaAssets()
  const accent = tone === 'orange' ? 'var(--mir-orange)' : 'var(--mir-ink)'

  const addAssets = (incoming: MainImageAssetSummary[]) => {
    const selected = new Set(assets.map((asset) => asset.ID))
    onChange([...assets, ...incoming.filter((asset) => !selected.has(asset.ID))].slice(0, maxCount))
  }

  const handleFiles = async (files: File[]) => {
    const validationError = getUploadValidationError(assets.length, files, maxCount)
    if (validationError) {
      toast.error(validationError)
      return
    }
    try {
      const result = await upload.mutateAsync({ files })
      addAssets(result.items.flatMap((item) => (item.asset ? [toSummary(item.asset)] : [])))
    } catch (error) {
      console.warn('[main-image-replicator] upload rejected:', error)
    }
  }

  return (
    <section className="rounded-[26px] border bg-white/90 p-4 shadow-[0_18px_50px_-36px_rgba(28,25,23,0.7)] sm:p-5 dark:bg-card">
      <div className="flex items-start justify-between gap-3">
        <div className="flex gap-3">
          <span
            className="grid h-10 w-10 shrink-0 place-items-center rounded-full text-sm font-black text-white"
            style={{ backgroundColor: accent }}
          >
            {number}
          </span>
          <div>
            <h2 className="text-lg font-black tracking-tight">{title}</h2>
            <p className="text-muted-foreground mt-1 max-w-md text-sm leading-6">{description}</p>
          </div>
        </div>
        <Badge variant="secondary" className="hidden rounded-full sm:inline-flex">
          {badge}
        </Badge>
      </div>

      <label
        onDragOver={(event) => event.preventDefault()}
        onDrop={(event) => {
          event.preventDefault()
          if (!disabled && !upload.isPending) void handleFiles(Array.from(event.dataTransfer.files))
        }}
        className={`mt-4 flex min-h-36 flex-col items-center justify-center rounded-[20px] border border-dashed p-4 text-center transition ${
          disabled
            ? 'cursor-not-allowed bg-muted/40 opacity-60'
            : 'cursor-pointer bg-stone-50 hover:-translate-y-0.5 hover:border-orange-400 hover:bg-orange-50/60 dark:bg-muted/30'
        }`}
      >
        <span className="grid h-12 w-12 place-items-center rounded-2xl border bg-white shadow-sm dark:bg-background">
          {upload.isPending ? (
            <LoaderCircle className="h-5 w-5 animate-spin" />
          ) : (
            <UploadCloud className="h-5 w-5" style={{ color: accent }} />
          )}
        </span>
        <span className="mt-3 text-sm font-bold">点击或拖拽上传</span>
        <span className="text-muted-foreground mt-1 text-xs">JPG / PNG / WebP · 单张 10MB 内</span>
        <input
          type="file"
          multiple
          accept="image/jpeg,image/png,image/webp"
          className="sr-only"
          disabled={disabled || upload.isPending || assets.length >= maxCount}
          onChange={(event) => {
            void handleFiles(Array.from(event.target.files ?? []))
            event.target.value = ''
          }}
        />
      </label>

      <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
        <span className="text-muted-foreground text-xs">
          已选 <strong className="text-foreground">{assets.length}</strong> / {maxCount} 张
        </span>
        <div className="flex gap-1">
          <Button
            type="button"
            size="sm"
            variant="ghost"
            disabled={disabled || assets.length >= maxCount}
            onClick={() => setPickerOpen(true)}
          >
            <Library className="mr-1.5 h-4 w-4" />
            素材库
          </Button>
          <Button
            type="button"
            size="sm"
            variant="ghost"
            disabled={disabled || assets.length === 0}
            onClick={() => onChange([])}
          >
            清空
          </Button>
        </div>
      </div>

      {assets.length === 0 ? (
        <div className="text-muted-foreground mt-3 flex items-center gap-2 rounded-xl border border-dashed px-3 py-3 text-xs">
          <ImagePlus className="h-4 w-4" />
          上传后会在这里显示缩略图与顺序
        </div>
      ) : (
        <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-5">
          {assets.map((asset, index) => (
            <div
              key={asset.ID}
              className="group bg-muted relative overflow-hidden rounded-xl border"
              style={{ aspectRatio: getImageAspectRatio(asset.width, asset.height) }}
            >
              <AuthImage
                assetId={asset.ID}
                alt={asset.name}
                className="h-full max-h-52 w-full object-contain"
              />
              <span className="absolute top-1.5 left-1.5 grid h-5 min-w-5 place-items-center rounded-full bg-white px-1 text-[10px] font-black text-stone-900 shadow">
                {index + 1}
              </span>
              {!disabled && (
                <Button
                  type="button"
                  size="icon"
                  variant="destructive"
                  className="absolute top-1.5 right-1.5 h-7 w-7 opacity-100 sm:opacity-0 sm:transition sm:group-hover:opacity-100"
                  onClick={() => onChange(assets.filter((item) => item.ID !== asset.ID))}
                  aria-label={`移除 ${asset.name}`}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </Button>
              )}
            </div>
          ))}
        </div>
      )}

      <MediaPicker
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedIds={assets.map((asset) => asset.ID)}
        availableSlots={maxCount - assets.length}
        onSelect={(asset) => addAssets([toSummary(asset)])}
      />
    </section>
  )
}

interface MediaPickerProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  selectedIds: number[]
  availableSlots: number
  onSelect: (asset: MediaAsset) => void
}

const MediaPicker = ({
  open,
  onOpenChange,
  selectedIds,
  availableSlots,
  onSelect,
}: MediaPickerProps) => {
  const [keyword, setKeyword] = useState('')
  const deferredKeyword = useDeferredValue(keyword)
  const { data, isLoading, isError } = useMediaAssets(
    { page: 1, pageSize: 60, keyword: deferredKeyword, processingStatus: 'ready' },
    open
  )
  const assets = data?.list ?? []

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:w-[760px] sm:max-w-[760px]">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle>从智能素材库选择</SheetTitle>
          <SheetDescription>选择可用图片，还可添加 {availableSlots} 张。</SheetDescription>
        </SheetHeader>
        <div className="border-b px-5 py-4">
          <div className="relative">
            <Search className="text-muted-foreground absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2" />
            <Input
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
              placeholder="搜索素材名称、标签或描述"
              className="pl-9"
            />
          </div>
        </div>
        <ScrollArea className="min-h-0 flex-1">
          <div className="grid grid-cols-2 gap-3 p-5 sm:grid-cols-3">
            {isLoading &&
              Array.from({ length: 9 }).map((_, index) => (
                <Skeleton key={index} className="aspect-square rounded-2xl" />
              ))}
            {!isLoading && (isError || assets.length === 0) && (
              <div className="text-muted-foreground col-span-full flex min-h-64 flex-col items-center justify-center gap-3 text-sm">
                <ImageOff className="h-8 w-8" />
                {isError ? '素材库加载失败，请稍后重试' : '没有符合条件的可用素材'}
              </div>
            )}
            {assets.map((asset) => {
              const selected = selectedIds.includes(asset.ID)
              return (
                <button
                  key={asset.ID}
                  type="button"
                  disabled={selected || availableSlots <= 0}
                  onClick={() => onSelect(asset)}
                  className="group bg-card relative overflow-hidden rounded-2xl border text-left transition hover:-translate-y-0.5 hover:shadow-md disabled:cursor-not-allowed disabled:opacity-60"
                >
                  <AuthImage
                    assetId={asset.ID}
                    alt={asset.name}
                    className="aspect-square w-full object-contain"
                  />
                  <div className="p-3">
                    <p className="truncate text-sm font-medium">{asset.name}</p>
                    <p className="text-muted-foreground mt-1 text-xs">
                      {formatImageDimensions(asset.width, asset.height)}
                    </p>
                  </div>
                  {selected && (
                    <span className="absolute top-2 right-2 grid h-7 w-7 place-items-center rounded-full bg-stone-900 text-white">
                      <Check className="h-4 w-4" />
                    </span>
                  )}
                </button>
              )
            })}
          </div>
        </ScrollArea>
      </SheetContent>
    </Sheet>
  )
}
