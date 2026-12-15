import { useState } from 'react'
import { Library, LoaderCircle, Trash2, UploadCloud } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { AuthImage } from '@/plugins/media-library/components'
import { useUploadMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'
import type { FissionAssetSummary } from '../types'
import { MediaPickerSheet } from './media-picker-sheet'

interface SourceImageCardProps {
  title: string
  description: string
  asset: FissionAssetSummary | null
  required?: boolean
  disabled?: boolean
  onChange: (asset: FissionAssetSummary | null) => void
}

const toSummary = (asset: MediaAsset): FissionAssetSummary => ({
  ID: asset.ID,
  name: asset.name,
  originalFilename: asset.originalFilename,
  mimeType: asset.mimeType,
  fileSize: asset.fileSize,
  width: asset.width,
  height: asset.height,
  processingStatus: asset.processingStatus,
})

export const SourceImageCard = ({
  title,
  description,
  asset,
  required = false,
  disabled = false,
  onChange,
}: SourceImageCardProps) => {
  const [pickerOpen, setPickerOpen] = useState(false)
  const upload = useUploadMediaAssets()

  const uploadFile = async (file: File) => {
    if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) {
      toast.error('只支持 JPG、PNG、WebP 图片')
      return
    }
    if (file.size <= 0 || file.size > 20 * 1024 * 1024) {
      toast.error('图片必须小于 20MB')
      return
    }
    try {
      const result = await upload.mutateAsync({ files: [file] })
      const uploaded = result.items.find((item) => item.asset)?.asset
      if (!uploaded) {
        toast.error('素材上传完成，但没有返回可用图片')
        return
      }
      onChange(toSummary(uploaded))
    } catch (error) {
      console.warn(`[main-image-fission] ${title} upload rejected:`, error)
    }
  }

  return (
    <section className="bg-card rounded-2xl border p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h3 className="font-semibold">{title}</h3>
            <Badge variant={required ? 'secondary' : 'outline'}>{required ? '必填' : '可选'}</Badge>
          </div>
          <p className="text-muted-foreground mt-1 text-xs leading-5">{description}</p>
        </div>
      </div>

      {asset ? (
        <div className="mt-4 grid gap-3 sm:grid-cols-[120px_minmax(0,1fr)] sm:items-center">
          <div className="bg-muted overflow-hidden rounded-xl border">
            <AuthImage assetId={asset.ID} alt={asset.name} className="aspect-square w-full object-cover" />
          </div>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium">{asset.name}</p>
            <p className="text-muted-foreground mt-1 text-xs">
              {asset.width} × {asset.height} · {(asset.fileSize / 1024 / 1024).toFixed(1)}MB
            </p>
            {!disabled && (
              <div className="mt-3 flex flex-wrap gap-2">
                <Button type="button" size="sm" variant="outline" onClick={() => setPickerOpen(true)}>
                  <Library className="mr-2 h-4 w-4" />
                  更换
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={() => onChange(null)}>
                  <Trash2 className="mr-2 h-4 w-4" />
                  移除
                </Button>
              </div>
            )}
          </div>
        </div>
      ) : disabled ? (
        <div className="bg-muted/40 text-muted-foreground mt-4 flex min-h-36 items-center justify-center rounded-xl border border-dashed text-sm">
          本任务未使用该素材
        </div>
      ) : (
        <label
          onDragOver={(event) => event.preventDefault()}
          onDrop={(event) => {
            event.preventDefault()
            const file = event.dataTransfer.files[0]
            if (!disabled && file) void uploadFile(file)
          }}
          className="bg-muted/40 mt-4 flex min-h-36 cursor-pointer flex-col items-center justify-center rounded-xl border border-dashed p-4 text-center transition-colors hover:bg-muted"
        >
          {upload.isPending ? (
            <LoaderCircle className="h-6 w-6 animate-spin" />
          ) : (
            <UploadCloud className="text-muted-foreground h-6 w-6" />
          )}
          <span className="mt-2 text-sm font-medium">点击或拖拽上传</span>
          <span className="text-muted-foreground mt-1 text-xs">JPG / PNG / WebP · 20MB 内</span>
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            disabled={disabled || upload.isPending}
            onChange={(event) => {
              const file = event.target.files?.[0]
              if (file) void uploadFile(file)
              event.target.value = ''
            }}
          />
        </label>
      )}

      {!disabled && !asset && (
        <Button type="button" size="sm" variant="outline" className="mt-3 w-full" onClick={() => setPickerOpen(true)}>
          <Library className="mr-2 h-4 w-4" />
          从企业素材库选择
        </Button>
      )}
      <MediaPickerSheet
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedId={asset?.ID}
        title={`选择${title}`}
        description={description}
        onSelect={(selected) => onChange(toSummary(selected))}
      />
    </section>
  )
}
