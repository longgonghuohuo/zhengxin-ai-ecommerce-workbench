import { Expand } from 'lucide-react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { AuthImage } from '@/plugins/media-library/components'

interface TaskImagePreviewProps {
  assetId: number
  title: string
  className?: string
}

/** 输入和结果共用鉴权图片预览，不暴露原始素材地址。 */
export const TaskImagePreview = ({ assetId, title, className }: TaskImagePreviewProps) => (
  <Dialog>
    <DialogTrigger asChild>
      <button
        type="button"
        aria-label={`放大查看${title}`}
        className={`group relative block h-full w-full cursor-zoom-in overflow-hidden rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring ${className ?? ''}`}
      >
        <AuthImage assetId={assetId} alt={title} className="h-full w-full object-contain" />
        <span className="bg-background/90 text-muted-foreground pointer-events-none absolute right-2 bottom-2 rounded-md p-1.5">
          <Expand className="h-3.5 w-3.5" />
        </span>
      </button>
    </DialogTrigger>
    <DialogContent className="w-[calc(100vw-2rem)] max-w-[calc(100vw-2rem)] sm:max-w-4xl">
      <DialogHeader>
        <DialogTitle className="pr-6">{title}</DialogTitle>
        <DialogDescription>图片按原始比例展示，可关闭后继续对照其他图片。</DialogDescription>
      </DialogHeader>
      <div className="bg-muted h-[65dvh] min-h-0 overflow-hidden rounded-lg">
        <AuthImage assetId={assetId} alt={title} className="h-full w-full object-contain" />
      </div>
    </DialogContent>
  </Dialog>
)
