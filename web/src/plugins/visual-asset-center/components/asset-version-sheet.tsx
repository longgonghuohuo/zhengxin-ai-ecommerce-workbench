import { useState } from 'react'
import { ImagePlus, Library, UploadCloud, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { MediaPickerSheet } from '@/plugins/main-image-ctr/components/media-picker-sheet'
import { AuthImage } from '@/plugins/media-library/components'
import { useUploadMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'
import { useCreateAssetVersion } from '../hooks'
import type { AssetType } from '../types'

interface AssetVersionSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  productId: number
  assetType: AssetType
  sectionId?: number
  skuId?: number
  title: string
}

export const AssetVersionSheet = ({
  open,
  onOpenChange,
  productId,
  assetType,
  sectionId,
  skuId,
  title,
}: AssetVersionSheetProps) => {
  const [assets, setAssets] = useState<MediaAsset[]>([])
  const [pickerOpen, setPickerOpen] = useState(false)
  const [versionTitle, setVersionTitle] = useState('')
  const [note, setNote] = useState('')
  const upload = useUploadMediaAssets()
  const createVersion = useCreateAssetVersion()

  const close = (next: boolean) => {
    onOpenChange(next)
    if (!next) {
      setAssets([])
      setVersionTitle('')
      setNote('')
    }
  }

  const addAsset = (asset: MediaAsset) => {
    setAssets((current) =>
      current.some((item) => item.ID === asset.ID) ? current : [...current, asset].slice(0, 10)
    )
  }

  const handleFiles = async (files: File[]) => {
    if (!files.length) return
    try {
      const result = await upload.mutateAsync({ files })
      result.items.forEach((item) => {
        if (item.asset) addAsset(item.asset)
      })
    } catch (error) {
      console.warn('[visual-asset-center] upload version assets failed:', error)
    }
  }

  const submit = async () => {
    if (!assets.length) {
      toast.error('请至少选择一张图片')
      return
    }
    try {
      for (const asset of assets) {
        await createVersion.mutateAsync({
          productId,
          assetType,
          sectionId,
          skuId,
          mediaAssetId: asset.ID,
          source: 'upload',
          title: versionTitle.trim(),
          note: note.trim(),
        })
      }
      close(false)
    } catch (error) {
      console.warn('[visual-asset-center] create asset versions interrupted:', error)
    }
  }

  return (
    <>
      <Sheet open={open} onOpenChange={close}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-2xl">
          <SheetHeader className="border-b px-5 py-5">
            <SheetTitle>{title}</SheetTitle>
            <SheetDescription>
              可直接上传，也可复用公司素材库中已有图片；每张图片会形成独立版本。
            </SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 py-5">
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="hover:bg-muted/50 flex min-h-28 cursor-pointer flex-col items-center justify-center rounded-2xl border border-dashed p-4 text-center transition">
                <UploadCloud className="mb-2 h-6 w-6" />
                <span className="text-sm font-semibold">上传本地图片</span>
                <span className="text-muted-foreground mt-1 text-xs">JPG / PNG / WebP</span>
                <input
                  className="sr-only"
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  multiple
                  onChange={(event) => {
                    void handleFiles(Array.from(event.target.files ?? []))
                    event.target.value = ''
                  }}
                />
              </label>
              <button
                type="button"
                onClick={() => setPickerOpen(true)}
                className="hover:bg-muted/50 flex min-h-28 flex-col items-center justify-center rounded-2xl border border-dashed p-4 text-center transition"
              >
                <Library className="mb-2 h-6 w-6" />
                <span className="text-sm font-semibold">从公司素材库选择</span>
                <span className="text-muted-foreground mt-1 text-xs">复用已沉淀素材</span>
              </button>
            </div>
            {assets.length > 0 ? (
              <div className="grid grid-cols-3 gap-3 sm:grid-cols-5">
                {assets.map((asset) => (
                  <div key={asset.ID} className="group relative overflow-hidden rounded-xl border">
                    <AuthImage
                      assetId={asset.ID}
                      alt={asset.name}
                      className="aspect-square w-full object-cover"
                    />
                    <button
                      type="button"
                      className="absolute top-1 right-1 grid h-7 w-7 place-items-center rounded-full bg-black/70 text-white"
                      onClick={() =>
                        setAssets((current) => current.filter((item) => item.ID !== asset.ID))
                      }
                      aria-label={`移除 ${asset.name}`}
                    >
                      <X className="h-4 w-4" />
                    </button>
                  </div>
                ))}
              </div>
            ) : (
              <div className="text-muted-foreground flex min-h-28 items-center justify-center gap-2 rounded-2xl bg-muted/40 text-sm">
                <ImagePlus className="h-5 w-5" />
                尚未选择素材
              </div>
            )}
            <div className="space-y-2">
              <Label>版本标题（可选）</Label>
              <Input
                value={versionTitle}
                onChange={(event) => setVersionTitle(event.target.value)}
                placeholder="例如：高对比卖点版"
              />
            </div>
            <div className="space-y-2">
              <Label>版本备注（可选）</Label>
              <Textarea
                value={note}
                onChange={(event) => setNote(event.target.value)}
                placeholder="记录本次改图假设、使用场景或反馈"
                rows={4}
              />
            </div>
          </div>
          <SheetFooter className="border-t px-5 py-4">
            <Button variant="outline" onClick={() => close(false)}>
              取消
            </Button>
            <Button
              onClick={() => void submit()}
              disabled={upload.isPending || createVersion.isPending}
            >
              {createVersion.isPending ? '创建中…' : `创建 ${assets.length || 0} 个版本`}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
      <MediaPickerSheet
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedIds={assets.map((item) => item.ID)}
        availableSlots={10 - assets.length}
        onSelect={addAsset}
      />
    </>
  )
}
