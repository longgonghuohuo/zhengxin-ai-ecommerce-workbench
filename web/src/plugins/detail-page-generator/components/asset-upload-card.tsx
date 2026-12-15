import { useState } from 'react'
import { ImagePlus, Library, LoaderCircle, Plus, Trash2, UploadCloud } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { AuthImage } from '@/plugins/media-library/components'
import { useUploadMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'
import type { DetailPageAssetSummary } from '../types'
import { getUploadValidationError } from '../utils'
import { MediaPickerSheet } from './media-picker-sheet'

interface AssetUploadCardProps {
  index: number
  title: string
  description: string
  badge: string
  assets: DetailPageAssetSummary[]
  maxCount: number
  disabled?: boolean
  tone: 'teal' | 'amber'
  onChange: (assets: DetailPageAssetSummary[]) => void
}

const toSummary = (asset: MediaAsset): DetailPageAssetSummary => ({
  ID: asset.ID,
  name: asset.name,
  originalFilename: asset.originalFilename,
  mimeType: asset.mimeType,
  fileSize: asset.fileSize,
  width: asset.width,
  height: asset.height,
  processingStatus: asset.processingStatus,
})

export const AssetUploadCard = ({
  index,
  title,
  description,
  badge,
  assets,
  maxCount,
  disabled = false,
  tone,
  onChange,
}: AssetUploadCardProps) => {
  const [pickerOpen, setPickerOpen] = useState(false)
  const upload = useUploadMediaAssets()
  const accentClass = tone === 'teal' ? 'border-t-[var(--dpg-teal)]' : 'border-t-[var(--dpg-gold)]'
  const iconClass = tone === 'teal' ? 'text-[var(--dpg-teal)]' : 'text-[var(--dpg-gold)]'

  const addAssets = (incoming: DetailPageAssetSummary[]) => {
    const existing = new Set(assets.map((asset) => asset.ID))
    onChange([...assets, ...incoming.filter((asset) => !existing.has(asset.ID))].slice(0, maxCount))
  }

  const handleFiles = async (files: File[]) => {
    const error = getUploadValidationError(assets.length, files, maxCount)
    if (error) {
      toast.error(error)
      return
    }
    try {
      const result = await upload.mutateAsync({ files })
      addAssets(result.items.flatMap((item) => (item.asset ? [toSummary(item.asset)] : [])))
    } catch (error) {
      console.warn('[detail-page-generator] upload rejected:', error)
    }
  }

  return (
    <section
      className={`bg-card rounded-[24px] border border-t-4 p-4 shadow-sm sm:p-6 ${accentClass}`}
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <span className={`font-serif text-xl font-semibold ${iconClass}`}>{index}</span>
            <h2 className="text-lg font-bold">{title}</h2>
          </div>
          <p className="text-muted-foreground mt-2 text-sm leading-6">{description}</p>
        </div>
        <Badge variant="secondary" className="shrink-0 rounded-full">
          {badge}
        </Badge>
      </div>

      <label
        onDragOver={(event) => event.preventDefault()}
        onDrop={(event) => {
          event.preventDefault()
          if (!disabled && !upload.isPending) void handleFiles(Array.from(event.dataTransfer.files))
        }}
        className={`bg-muted/40 mt-4 flex min-h-44 flex-col items-center justify-center rounded-[20px] border border-dashed p-5 text-center transition ${
          disabled
            ? 'cursor-not-allowed opacity-60'
            : 'hover:border-primary/60 hover:bg-primary/5 cursor-pointer'
        }`}
      >
        <span className="bg-background grid h-14 w-14 place-items-center rounded-2xl border shadow-sm">
          {upload.isPending ? (
            <LoaderCircle className="h-6 w-6 animate-spin" />
          ) : (
            <Plus className="h-7 w-7" />
          )}
        </span>
        <span className="mt-4 text-sm font-semibold">点击或拖拽上传{title}</span>
        <span className="text-muted-foreground mt-1 text-xs">JPG / PNG / WebP · 单张 20MB 内</span>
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

      <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
        <span className="text-muted-foreground text-xs">
          已选择 <strong className="text-foreground">{assets.length}</strong> / {maxCount} 张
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
          {tone === 'teal' ? (
            <ImagePlus className="h-4 w-4" />
          ) : (
            <UploadCloud className="h-4 w-4" />
          )}
          上传后会在这里显示缩略图和顺序
        </div>
      ) : (
        <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4">
          {assets.map((asset, assetIndex) => (
            <div
              key={asset.ID}
              className="group bg-muted relative overflow-hidden rounded-xl border"
            >
              <AuthImage
                assetId={asset.ID}
                alt={asset.name}
                className="aspect-square w-full object-cover"
              />
              <span className="bg-background absolute top-1.5 left-1.5 grid h-5 min-w-5 place-items-center rounded-full px-1 text-[10px] font-bold shadow">
                {assetIndex + 1}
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

      <MediaPickerSheet
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedIds={assets.map((asset) => asset.ID)}
        availableSlots={maxCount - assets.length}
        onSelect={(asset) => addAssets([toSummary(asset)])}
      />
    </section>
  )
}
