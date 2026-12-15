import { useState } from 'react'
import { Check, Images, Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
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
import type { MediaAsset } from '@/plugins/media-library/types'
import { useCreateDetailGeneration, useDetailGenerationConfig } from '../hooks'
import type { AssetVersionItem, DetailSection } from '../types'

interface DetailGenerationSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  productId: number
  section: DetailSection | null
  productVersions: AssetVersionItem[]
}

export const DetailGenerationSheet = ({
  open,
  onOpenChange,
  productId,
  section,
  productVersions,
}: DetailGenerationSheetProps) => {
  const [selectedIds, setSelectedIds] = useState<number[]>([])
  const [reference, setReference] = useState<MediaAsset | null>(null)
  const [pickerOpen, setPickerOpen] = useState(false)
  const [prompt, setPrompt] = useState('')
  const { data: config } = useDetailGenerationConfig()
  const createGeneration = useCreateDetailGeneration()
  const maxImages = config?.maxProductImages ?? 6

  const toggleProductAsset = (assetId: number) =>
    setSelectedIds((current) => {
      if (current.includes(assetId)) return current.filter((id) => id !== assetId)
      if (current.length >= maxImages) return current
      return [...current, assetId]
    })

  const submit = async () => {
    if (!section || !selectedIds.length || !reference) {
      toast.error('请选择目标区块、至少一张商品图和一张参考图')
      return
    }
    try {
      await createGeneration.mutateAsync({
        productId,
        sectionId: section.ID,
        productAssetIds: selectedIds,
        referenceAssetId: reference.ID,
        prompt: prompt.trim(),
      })
      onOpenChange(false)
      setSelectedIds([])
      setReference(null)
      setPrompt('')
    } catch (error) {
      console.warn('[visual-asset-center] detail generation rejected:', error)
    }
  }

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-2xl">
          <SheetHeader className="border-b px-5 py-5">
            <SheetTitle>AI 生成详情图 · {section?.name ?? '未选择区块'}</SheetTitle>
            <SheetDescription>
              商品图提供真实产品信息，参考图提供版式方向；生成结果先进入草稿，不会自动上线。
            </SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 py-5">
            {!config?.available && (
              <div className="rounded-xl border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900">
                当前图片模型不可用：{config?.unavailableReason ?? '尚未配置图片模型'}
              </div>
            )}
            <div>
              <div className="mb-2 flex items-center justify-between">
                <Label>选择商品图</Label>
                <span className="text-muted-foreground text-xs">
                  {selectedIds.length} / {maxImages}
                </span>
              </div>
              {productVersions.length ? (
                <div className="grid grid-cols-3 gap-3 sm:grid-cols-5">
                  {productVersions.map((version) => {
                    const selected = selectedIds.includes(version.mediaAssetId)
                    return (
                      <button
                        key={version.ID}
                        type="button"
                        onClick={() => toggleProductAsset(version.mediaAssetId)}
                        className="relative overflow-hidden rounded-xl border text-left"
                      >
                        <AuthImage
                          assetId={version.mediaAssetId}
                          alt={version.title || version.asset.name}
                          className="aspect-square w-full object-cover"
                        />
                        <span className="block truncate p-2 text-xs">
                          V{version.version} · {version.title || version.asset.name}
                        </span>
                        {selected && (
                          <span className="bg-primary text-primary-foreground absolute top-2 right-2 grid h-6 w-6 place-items-center rounded-full">
                            <Check className="h-3.5 w-3.5" />
                          </span>
                        )}
                      </button>
                    )
                  })}
                </div>
              ) : (
                <div className="text-muted-foreground rounded-xl bg-muted/40 p-4 text-sm">
                  请先为商品创建主图或源素材版本。
                </div>
              )}
            </div>
            <div>
              <Label className="mb-2">参考详情图</Label>
              {reference ? (
                <div className="flex items-center gap-3 rounded-xl border p-3">
                  <AuthImage
                    assetId={reference.ID}
                    alt={reference.name}
                    className="h-20 w-20 rounded-lg object-cover"
                  />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">{reference.name}</p>
                    <p className="text-muted-foreground text-xs">仅参考版式与视觉方向</p>
                  </div>
                  <Button variant="outline" onClick={() => setPickerOpen(true)}>
                    更换
                  </Button>
                </div>
              ) : (
                <Button
                  variant="outline"
                  className="h-24 w-full border-dashed"
                  onClick={() => setPickerOpen(true)}
                >
                  <Images className="mr-2 h-5 w-5" />
                  从素材库选择参考图
                </Button>
              )}
            </div>
            <div className="space-y-2">
              <Label>补充要求（可选）</Label>
              <Textarea
                value={prompt}
                onChange={(event) => setPrompt(event.target.value)}
                rows={5}
                placeholder="例如：强调轻量、防滑；保留品牌橙色；不要改变产品外观"
              />
            </div>
          </div>
          <SheetFooter className="border-t px-5 py-4">
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button
              onClick={() => void submit()}
              disabled={!config?.available || createGeneration.isPending}
            >
              <Sparkles className="mr-2 h-4 w-4" />
              提交生成
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
      <MediaPickerSheet
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        selectedIds={reference ? [reference.ID] : []}
        availableSlots={reference ? 0 : 1}
        onSelect={(asset) => {
          setReference(asset)
          setPickerOpen(false)
        }}
      />
    </>
  )
}
