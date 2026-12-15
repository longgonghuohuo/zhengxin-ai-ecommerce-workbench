import { Loader2, Sparkles, Upload, RotateCcw, Plus, X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Attachment, AttachmentMedia, AttachmentContent, AttachmentTitle,
  AttachmentDescription, AttachmentActions, AttachmentAction, AttachmentGroup,
} from '@/components/ui/attachment'
import { cn } from '@/lib/utils'
import { AspectRatioPicker } from './aspect-ratio-picker'
import { TOOLS, MAX_IMAGES } from './image-edit-shared'
import type { ImageEditController } from '../hooks/use-image-edit'

/** 图像编辑「控制区」——放在左侧生成配置面板：编辑模式 + 参考图上传 + 提示词 + 横纵比 + 生成 */
export const ImageEditControls = ({ edit }: { edit: ImageEditController }) => {
  const {
    tool, setTool, activeTool, busy, exporting, prompt, setPrompt, aspect, setAspect, sourceRatio,
    handleGenerate, isGenerating, images, active,
    uploading, dragHoverZone, handleAddFiles, removeImage, makeDragHandlers, setActiveId, resetAll,
  } = edit

  return (
    <div className="space-y-4">
      {/* 编辑模式：整图编辑(基础) + 标注精修(高级) */}
      <div className="space-y-1.5">
        <Label className="text-xs">编辑模式</Label>
        <div className="grid grid-cols-2 gap-1.5">
          {TOOLS.map((t) => (
            <button
              key={t.key}
              type="button"
              onClick={() => setTool(t.key)}
              disabled={busy}
              className={cn(
                'relative flex flex-col items-center gap-1 rounded-lg border px-1 py-2 text-xs transition-all disabled:opacity-60',
                tool === t.key
                  ? 'border-primary bg-primary/10 text-primary font-medium'
                  : 'border-border text-muted-foreground hover:border-primary/50',
              )}
            >
              <t.icon className="h-4 w-4" />
              {t.label}
              {t.advanced && (
                <span className="absolute -top-1.5 -right-1.5 rounded-full bg-amber-500 px-1 text-[8px] font-medium leading-tight text-white">
                  高级
                </span>
              )}
            </button>
          ))}
        </div>
        <p className="text-xs text-muted-foreground">{activeTool.hint}</p>
      </div>

      {/* 参考图：上传 + 缩略图（标注在右侧画布上进行） */}
      <div className="space-y-1.5">
        <div className="flex items-center justify-between">
          <Label className="text-xs">参考图</Label>
          {images.length > 0 && (
            <Button variant="ghost" size="sm" className="h-6 px-1.5 text-[11px]" onClick={resetAll} disabled={busy}>
              <RotateCcw className="mr-1 h-3 w-3" />
              清空
            </Button>
          )}
        </div>
        {images.length === 0 ? (
          uploading ? (
            <div className="flex h-24 items-center justify-center rounded-lg border-2 border-dashed">
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              <span className="text-xs text-muted-foreground">上传中...</span>
            </div>
          ) : (
            <label
              htmlFor="image-edit-upload"
              {...makeDragHandlers('empty')}
              className={cn(
                'flex h-24 flex-col items-center justify-center rounded-lg border-2 border-dashed cursor-pointer transition-colors',
                dragHoverZone === 'empty' ? 'border-primary bg-primary/5' : 'hover:bg-muted/50',
              )}
            >
              <Upload className={cn('mb-1 h-5 w-5', dragHoverZone === 'empty' ? 'text-primary' : 'text-muted-foreground')} />
              <p className="text-xs text-muted-foreground pointer-events-none">点击或拖放上传（最多 {MAX_IMAGES} 张）</p>
              <input
                id="image-edit-upload"
                type="file"
                multiple
                className="hidden"
                accept="image/*"
                onChange={(e) => {
                  handleAddFiles(e.target.files)
                  e.target.value = ''
                }}
              />
            </label>
          )
        ) : (
          <AttachmentGroup>
            {images.map((img, idx) => (
              <Attachment
                key={img.id}
                onClick={() => setActiveId(img.id)}
                className={cn(
                  'cursor-pointer p-1.5',
                  active?.id === img.id ? 'border-primary ring-1 ring-primary/40' : 'hover:border-primary/50',
                )}
              >
                <AttachmentMedia variant="image" className="size-10 rounded-md">
                  <img src={img.url} alt={img.name} crossOrigin="anonymous" />
                </AttachmentMedia>
                <AttachmentContent>
                  <AttachmentTitle>图{idx + 1} · {img.name}</AttachmentTitle>
                  <AttachmentDescription>{img.naturalWidth} × {img.naturalHeight}</AttachmentDescription>
                </AttachmentContent>
                <AttachmentActions>
                  <AttachmentAction
                    aria-label="移除"
                    title="移除"
                    onClick={(e) => {
                      e.stopPropagation()
                      removeImage(img.id)
                    }}
                  >
                    <X className="h-3.5 w-3.5" />
                  </AttachmentAction>
                </AttachmentActions>
              </Attachment>
            ))}
            {images.length < MAX_IMAGES && (
              <label
                htmlFor="image-edit-add"
                {...makeDragHandlers('add')}
                className={cn(
                  'flex h-9 cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-dashed text-xs text-muted-foreground transition-colors',
                  dragHoverZone === 'add' ? 'border-primary bg-primary/5 text-primary' : 'hover:bg-muted/50',
                  uploading && 'pointer-events-none opacity-50',
                )}
              >
                {uploading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Plus className="h-3.5 w-3.5" />}
                添加图片
                <input
                  id="image-edit-add"
                  type="file"
                  multiple
                  className="hidden"
                  accept="image/*"
                  disabled={uploading}
                  onChange={(e) => {
                    handleAddFiles(e.target.files)
                    e.target.value = ''
                  }}
                />
              </label>
            )}
          </AttachmentGroup>
        )}
        {tool === 'annotate' && active && (
          <p className="text-[11px] text-muted-foreground">在右侧画布顶部工具栏选画笔/圈/箭头/文字标注后生成</p>
        )}
      </div>

      {/* 提示词 */}
      <div className="space-y-1.5">
        <Label className="text-xs">提示词</Label>
        <Textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder={tool === 'annotate' ? '例：把红圈里的东西去掉，按箭头方向调整' : '描述想要的整体改写效果...'}
          rows={3}
          disabled={busy}
        />
      </div>

      {/* 横纵比（默认跟随原图） */}
      <div className="space-y-1.5">
        <Label className="text-xs">横纵比</Label>
        <AspectRatioPicker value={aspect} onChange={setAspect} sourceRatio={sourceRatio} />
      </div>

      <Button onClick={handleGenerate} disabled={busy || images.length === 0 || !prompt.trim()} className="h-10 w-full">
        {busy ? (
          <>
            <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            {exporting ? '合成标注中...' : isGenerating ? '生成中...' : '提交中...'}
          </>
        ) : (
          <>
            <Sparkles className="mr-2 h-4 w-4" />
            {activeTool.label} · 生成
          </>
        )}
      </Button>
    </div>
  )
}
