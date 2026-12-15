import { ImageIcon } from 'lucide-react'
import { ImageAnnotateCanvas } from './image-annotate-canvas'
import { ImageEditActions } from './image-edit-actions'
import { GenerationProgress } from './generation-progress'
import type { ImageEditController } from '../hooks/use-image-edit'

/**
 * 图像编辑「画布区」——放在中央：
 *  - 整图编辑：只预览当前参考图
 *  - 标注精修：Konva 多工具标注（顶部工具栏：画笔/圈/箭头/文字…）
 * 上传、缩略图、提示词、生成都在左侧控制区。
 */
export const ImageEditCanvas = ({
  edit,
  onAddReference,
  onDownload,
}: {
  edit: ImageEditController
  onAddReference: (url: string) => void
  onDownload: (url: string) => void
}) => {
  const { tool, active, isGenerating, generatedImage, resultStatus, model, annotateExportRef } = edit

  if (!active) {
    return (
      <div className="flex h-full w-full flex-col items-center justify-center rounded-lg border-2 border-dashed text-muted-foreground">
        <div className="mb-3 flex h-16 w-16 items-center justify-center rounded-2xl bg-muted/50">
          <ImageIcon className="h-8 w-8 opacity-40" />
        </div>
        <p className="font-medium">在左侧上传参考图</p>
        <p className="mt-1 text-sm">上传后在此处编辑（整图 / 标注）</p>
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 w-full flex-col gap-2">
      {isGenerating && generatedImage && (
        <GenerationProgress
          id={generatedImage.ID}
          status={resultStatus}
          createdAt={generatedImage.CreatedAt}
          model={generatedImage.model || model}
          className="shrink-0 rounded-md border bg-background px-3 py-2"
        />
      )}

      {tool === 'annotate' ? (
        <div className="min-h-0 w-full flex-1">
          <ImageAnnotateCanvas imageUrl={active.url} exportRef={annotateExportRef} />
        </div>
      ) : (
        <div className="flex min-h-0 w-full min-w-0 flex-1 items-center justify-center overflow-auto rounded-lg border bg-muted/30 p-3">
          <img src={active.url} alt={active.name} className="block max-h-full max-w-full rounded object-contain" crossOrigin="anonymous" />
        </div>
      )}

      <ImageEditActions url={active.url} onAddReference={onAddReference} onDownload={onDownload} className="shrink-0 pb-1" />
    </div>
  )
}
