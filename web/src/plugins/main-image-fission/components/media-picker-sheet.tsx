import { useDeferredValue, useState } from 'react'
import { AlertCircle, Check, ImageOff, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import { useMediaAssets } from '@/plugins/media-library/hooks'
import type { MediaAsset } from '@/plugins/media-library/types'

interface MediaPickerSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  selectedId?: number
  title: string
  description: string
  onSelect: (asset: MediaAsset) => void
}

export const MediaPickerSheet = ({
  open,
  onOpenChange,
  selectedId,
  title,
  description,
  onSelect,
}: MediaPickerSheetProps) => {
  const [keyword, setKeyword] = useState('')
  const deferredKeyword = useDeferredValue(keyword)
  const query = useMediaAssets(
    { page: 1, pageSize: 60, keyword: deferredKeyword, processingStatus: 'ready' },
    open
  )
  const assets = query.data?.list ?? []

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:w-[760px] sm:max-w-[760px]">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle>{title}</SheetTitle>
          <SheetDescription>{description}</SheetDescription>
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
            {query.isLoading &&
              Array.from({ length: 9 }).map((_, index) => (
                <Skeleton key={index} className="aspect-square rounded-2xl" />
              ))}
            {!query.isLoading && query.isError && (
              <div className="text-muted-foreground col-span-full flex min-h-64 flex-col items-center justify-center gap-3 text-sm">
                <AlertCircle className="text-destructive/60 h-8 w-8" />
                素材库加载失败
                <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
                  重试
                </Button>
              </div>
            )}
            {!query.isLoading && !query.isError && assets.length === 0 && (
              <div className="text-muted-foreground col-span-full flex min-h-64 flex-col items-center justify-center gap-3 text-sm">
                <ImageOff className="h-8 w-8" />
                {keyword ? '没有符合条件的图片素材' : '企业素材库暂无可用图片'}
                {keyword && (
                  <Button variant="ghost" size="sm" onClick={() => setKeyword('')}>
                    清空搜索
                  </Button>
                )}
              </div>
            )}
            {assets.map((asset) => {
              const selected = selectedId === asset.ID
              return (
                <button
                  key={asset.ID}
                  type="button"
                  onClick={() => {
                    onSelect(asset)
                    onOpenChange(false)
                  }}
                  className="bg-card relative overflow-hidden rounded-2xl border text-left transition-colors hover:bg-muted"
                >
                  <AuthImage assetId={asset.ID} alt={asset.name} className="aspect-square w-full object-cover" />
                  <div className="p-3">
                    <p className="truncate text-sm font-medium">{asset.name}</p>
                    <p className="text-muted-foreground mt-1 text-xs">
                      {asset.width} × {asset.height}
                    </p>
                  </div>
                  {selected && (
                    <span className="bg-primary text-primary-foreground absolute top-2 right-2 grid h-7 w-7 place-items-center rounded-full">
                      <Check className="h-4 w-4" />
                    </span>
                  )}
                </button>
              )
            })}
          </div>
        </ScrollArea>
        <div className="border-t p-4">
          <Button variant="outline" className="w-full" onClick={() => onOpenChange(false)}>
            关闭
          </Button>
        </div>
      </SheetContent>
    </Sheet>
  )
}
