import { Plus, Download } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/**
 * 图片操作按钮行（放在显示的图片下面）：
 *  - 加入参考图：按「当前 tab」落地（图像编辑→参考图 / 批量处理→批量 / 文生图→图像编辑），无需下拉
 *  - 下载
 */
export const ImageEditActions = ({
  url,
  onAddReference,
  onDownload,
  className,
}: {
  url: string
  onAddReference: (url: string) => void
  onDownload: (url: string) => void
  className?: string
}) => {
  if (!url) return null
  return (
    <div className={cn('flex flex-wrap items-center justify-center gap-2', className)}>
      <Button variant="outline" size="sm" className="h-8" onClick={() => onAddReference(url)}>
        <Plus className="mr-1 h-3.5 w-3.5" />
        加入参考图
      </Button>
      <Button variant="outline" size="sm" className="h-8" onClick={() => onDownload(url)}>
        <Download className="mr-1 h-3.5 w-3.5" />
        下载
      </Button>
    </div>
  )
}
