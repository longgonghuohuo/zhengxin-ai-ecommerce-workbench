import { useDeferredValue, useState } from 'react'
import { ImagePlus, Library, LoaderCircle, Search, Trash2, UploadCloud } from 'lucide-react'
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
import type { ApparelSlotSpec } from '../types'

const MAX_UPLOAD_BYTES = 10 * 1024 * 1024
const ACCEPTED_MIME = ['image/jpeg', 'image/png', 'image/webp']

/** 槽位里已选中的素材，只保留渲染所需字段。 */
export interface SlotAsset {
  id: number
  name: string
  width: number
  height: number
}

interface AssetSlotProps {
  /** 槽位契约由后端下发，前端不硬编码角色与数量。 */
  spec: ApparelSlotSpec
  index: number
  assets: SlotAsset[]
  disabled?: boolean
  onChange: (assets: SlotAsset[]) => void
}

const toSlotAsset = (asset: MediaAsset): SlotAsset => ({
  id: asset.ID,
  name: asset.name,
  width: asset.width,
  height: asset.height,
})

const validateFiles = (current: number, files: File[], maxCount: number): string | null => {
  if (files.length === 0) return '未选择任何文件'
  if (current + files.length > maxCount) return `最多只能选择 ${maxCount} 张`
  const badType = files.find((file) => !ACCEPTED_MIME.includes(file.type))
  if (badType) return `不支持的图片类型：${badType.name}`
  const tooLarge = files.find((file) => file.size > MAX_UPLOAD_BYTES)
  if (tooLarge) return `单张图片不得超过 10MB：${tooLarge.name}`
  return null
}

const aspectRatio = (width: number, height: number) =>
  width > 0 && height > 0 ? `${width} / ${height}` : '1 / 1'

export const AssetSlot = ({ spec, index, assets, disabled = false, onChange }: AssetSlotProps) => {
  const [pickerOpen, setPickerOpen] = useState(false)
  const upload = useUploadMediaAssets()
  const full = assets.length >= spec.maxCount

  const addAssets = (incoming: SlotAsset[]) => {
    const selected = new Set(assets.map((asset) => asset.id))
    onChange(
      [...assets, ...incoming.filter((asset) => !selected.has(asset.id))].slice(0, spec.maxCount)
    )
  }

  const handleFiles = async (files: File[]) => {
    const validationError = validateFiles(assets.length, files, spec.maxCount)
    if (validationError) {
      toast.error(validationError)
      return
    }
    try {
      const result = await upload.mutateAsync({ files })
      addAssets(result.items.flatMap((item) => (item.asset ? [toSlotAsset(item.asset)] : [])))
    } catch (error) {
      console.warn('[apparel-visual] 上传素材失败:', error)
    }
  }

  return (
    <section className="bg-card rounded-2xl border p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="flex gap-3">
          <span className="bg-primary text-primary-foreground grid h-8 w-8 shrink-0 place-items-center rounded-full text-sm font-bold">
            {index + 1}
          </span>
          <div>
            <h3 className="text-base font-semibold">
              {spec.title}
              {!spec.required && (
                <span className="text-muted-foreground ml-2 text-xs font-normal">可选</span>
              )}
            </h3>
            <p className="text-muted-foreground mt-1 text-sm leading-6">{spec.hint}</p>
          </div>
        </div>
        <Badge variant="secondary" className="hidden shrink-0 rounded-full sm:inline-flex">
          {assets.length} / {spec.maxCount}
        </Badge>
      </div>

      <label
        onDragOver={(event) => event.preventDefault()}
        onDrop={(event) => {
          event.preventDefault()
          if (!disabled && !upload.isPending && !full) {
            void handleFiles(Array.from(event.dataTransfer.files))
          }
        }}
        className={`mt-4 flex min-h-32 flex-col items-center justify-center rounded-xl border border-dashed p-4 text-center transition ${
          disabled || full
            ? 'bg-muted/40 cursor-not-allowed opacity-60'
            : 'bg-muted/20 hover:border-primary cursor-pointer'
        }`}
      >
        <span className="bg-background grid h-11 w-11 place-items-center rounded-xl border">
          {upload.isPending ? (
            <LoaderCircle className="h-5 w-5 animate-spin" />
          ) : (
            <UploadCloud className="text-muted-foreground h-5 w-5" />
          )}
        </span>
        <span className="mt-3 text-sm font-medium">点击或拖拽上传</span>
        <span className="text-muted-foreground mt-1 text-xs">JPG / PNG / WebP · 单张 10MB 内</span>
        <input
          type="file"
          multiple={spec.maxCount > 1}
          accept={ACCEPTED_MIME.join(',')}
          className="sr-only"
          disabled={disabled || upload.isPending || full}
          onChange={(event) => {
            void handleFiles(Array.from(event.target.files ?? []))
            event.target.value = ''
          }}
        />
      </label>

      <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
        <span className="text-muted-foreground text-xs">
          已选 <strong className="text-foreground">{assets.length}</strong> / {spec.maxCount} 张
        </span>
        <div className="flex gap-1">
          <Button
            type="button"
            size="sm"
            variant="ghost"
            disabled={disabled || full}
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
        <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4">
          {assets.map((asset, position) => (
            <div
              key={asset.id}
              className="group bg-muted relative overflow-hidden rounded-xl border"
              style={{ aspectRatio: aspectRatio(asset.width, asset.height) }}
            >
              <AuthImage
                assetId={asset.id}
                alt={asset.name}
                className="h-full max-h-48 w-full object-contain"
              />
              <span className="bg-background absolute top-1.5 left-1.5 grid h-5 min-w-5 place-items-center rounded-full px-1 text-[10px] font-bold shadow">
                {position + 1}
              </span>
              {!disabled && (
                <Button
                  type="button"
                  size="icon"
                  variant="destructive"
                  className="absolute top-1.5 right-1.5 h-7 w-7 opacity-100 sm:opacity-0 sm:transition sm:group-hover:opacity-100"
                  onClick={() => onChange(assets.filter((item) => item.id !== asset.id))}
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
        selectedIds={assets.map((asset) => asset.id)}
        availableSlots={spec.maxCount - assets.length}
        onSelect={(asset) => addAssets([toSlotAsset(asset)])}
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
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:w-[720px] sm:max-w-[720px]">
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
              Array.from({ length: 6 }).map((_, index) => (
                <Skeleton key={index} className="aspect-square rounded-xl" />
              ))}
            {isError && (
              <p className="text-muted-foreground col-span-full py-8 text-center text-sm">
                素材加载失败，请稍后重试
              </p>
            )}
            {!isLoading && !isError && assets.length === 0 && (
              <p className="text-muted-foreground col-span-full py-8 text-center text-sm">
                没有匹配的素材
              </p>
            )}
            {assets.map((asset) => {
              const picked = selectedIds.includes(asset.ID)
              return (
                <button
                  key={asset.ID}
                  type="button"
                  disabled={picked || availableSlots <= 0}
                  onClick={() => onSelect(asset)}
                  className={`bg-muted relative overflow-hidden rounded-xl border text-left transition ${
                    picked ? 'opacity-50' : 'hover:border-primary'
                  }`}
                >
                  <div className="aspect-square">
                    <AuthImage
                      assetId={asset.ID}
                      alt={asset.name}
                      className="h-full w-full object-contain"
                    />
                  </div>
                  <div className="bg-background/90 absolute inset-x-0 bottom-0 px-2 py-1">
                    <span className="line-clamp-1 text-xs">{asset.name}</span>
                  </div>
                </button>
              )
            })}
          </div>
        </ScrollArea>
      </SheetContent>
    </Sheet>
  )
}
