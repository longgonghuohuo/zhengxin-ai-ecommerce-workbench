import { useState, useRef, useEffect } from 'react'
import { toast } from 'sonner'
import { uploadAiImageAsset } from '../api'
import type { AiImageResponse, AspectRatio } from '../types'
import { resolveAspectRatio } from '../components/aspect-ratio'
import {
  type EditTool, type WImage, type EditSubmitArgs,
  TOOLS, MAX_IMAGES, makeImageId, filterImageFiles, probeSize,
} from '../components/image-edit-shared'

interface UseImageEditArgs {
  model: string
  submitting: boolean
  generatedImage: AiImageResponse | null
  onSubmit: (args: EditSubmitArgs) => void
  seedImage?: { url: string; nonce: number } | null
  onSeedConsumed?: () => void
}

/**
 * 图像编辑的全部状态 + 行为。提取成 hook，让「控制区(左面板)」与「画布区(中央)」共用同一份状态。
 * 在页面顶层调用一次，把返回的 controller 同时传给两个区块。
 */
export function useImageEdit({
  model,
  submitting,
  generatedImage,
  onSubmit,
  seedImage,
  onSeedConsumed,
}: UseImageEditArgs) {
  const dragDepthRef = useRef(0)
  const seededRef = useRef<number | null>(null)
  const onSeedConsumedRef = useRef(onSeedConsumed)
  onSeedConsumedRef.current = onSeedConsumed
  // 标注画布把「导出合成图」函数塞进来，生成时调用
  const annotateExportRef = useRef<(() => Promise<File | null>) | null>(null)

  const [tool, setTool] = useState<EditTool>('whole')
  const [images, setImages] = useState<WImage[]>([])
  const [activeId, setActiveId] = useState<string>('')
  const [uploading, setUploading] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [dragHoverZone, setDragHoverZone] = useState<'empty' | 'add' | null>(null)
  const [prompt, setPrompt] = useState('')
  const [aspect, setAspect] = useState<AspectRatio | 'auto'>('auto')

  const active = images.find((i) => i.id === activeId) || images[0] || null
  const sourceRatio = active && active.naturalHeight > 0 ? active.naturalWidth / active.naturalHeight : null
  const activeTool = TOOLS.find((t) => t.key === tool)!

  const resultStatus = generatedImage?.status
  const isGenerating = resultStatus === 'pending' || resultStatus === 'processing'
  const resultUrl = generatedImage?.resultImageList?.[0] ?? ''
  const busy = uploading || exporting || submitting || isGenerating

  // 外部注入参考图（结果区「编辑」/历史/编辑生成完成）：把这张图载入为当前编辑图
  useEffect(() => {
    if (!seedImage?.url || seededRef.current === seedImage.nonce) return
    seededRef.current = seedImage.nonce
    const url = seedImage.url
    void (async () => {
      try {
        const size = await probeSize(url)
        const img: WImage = { id: makeImageId(), name: '参考图', url, naturalWidth: size.w, naturalHeight: size.h }
        setImages([img])
        setActiveId(img.id)
      } catch (error) {
        console.warn('[ai-image-gen] 载入参考图失败:', error)
        toast.error('载入参考图失败')
      } finally {
        onSeedConsumedRef.current?.()
      }
    })()
  }, [seedImage])

  const handleAddFiles = async (fileList: FileList | null | File[]) => {
    const incoming = Array.isArray(fileList) ? fileList : filterImageFiles(fileList)
    if (incoming.length === 0) return
    if (images.length >= MAX_IMAGES) {
      toast.error(`最多上传 ${MAX_IMAGES} 张图`)
      return
    }
    const pick = incoming.slice(0, MAX_IMAGES - images.length)
    setUploading(true)
    try {
      const added: WImage[] = []
      for (const f of pick) {
        const url = await uploadAiImageAsset(f, 'ai-image-edit')
        const size = await probeSize(url)
        added.push({ id: makeImageId(), name: f.name, url, naturalWidth: size.w, naturalHeight: size.h })
      }
      setImages((prev) => {
        const next = [...prev, ...added]
        if (!activeId && next.length > 0) setActiveId(next[0].id)
        return next
      })
      if (!activeId && added.length > 0) setActiveId(added[0].id)
    } catch (err) {
      console.error(err)
      toast.error('图片上传失败，请重试')
    } finally {
      setUploading(false)
    }
  }

  const removeImage = (id: string) => {
    setImages((prev) => {
      const next = prev.filter((i) => i.id !== id)
      if (activeId === id) setActiveId(next[0]?.id || '')
      return next
    })
  }

  const resetAll = () => {
    setImages([])
    setActiveId('')
    setPrompt('')
  }

  const handleGenerate = async () => {
    if (!model) {
      toast.error('请先在左侧选择图片模型')
      return
    }
    if (images.length === 0) {
      toast.error('请先上传图片')
      return
    }
    if (!prompt.trim()) {
      toast.error('请输入提示词')
      return
    }
    const aspectRatio = resolveAspectRatio(aspect, sourceRatio)

    if (tool === 'annotate') {
      if (!active) return
      setExporting(true)
      try {
        const file = await annotateExportRef.current?.()
        setExporting(false)
        if (!file) {
          toast.error('标注画布尚未就绪，请稍候重试')
          return
        }
        const url = await uploadAiImageAsset(file, 'ai-image-edit')
        onSubmit({ prompt: prompt.trim(), imageUrls: [url], aspectRatio })
      } catch (err) {
        setExporting(false)
        console.warn('[ai-image-gen] 合成标注失败:', err)
        toast.error(err instanceof Error ? err.message : '合成标注失败')
      }
      return
    }

    // whole
    onSubmit({ prompt: prompt.trim(), imageUrls: images.map((i) => i.url), aspectRatio })
  }

  // 把某张图(结果/当前图)「追加」为一张新参考图(新增不替换；已是参考图则只聚焦不重复加)
  const addReferenceFromUrl = async (url: string) => {
    if (!url) return
    const existing = images.find((i) => i.url === url)
    if (existing) {
      setActiveId(existing.id)
      toast.success('已是参考图')
      return
    }
    if (images.length >= MAX_IMAGES) {
      toast.error(`最多 ${MAX_IMAGES} 张参考图`)
      return
    }
    try {
      const size = await probeSize(url)
      const img: WImage = { id: makeImageId(), name: '参考图', url, naturalWidth: size.w, naturalHeight: size.h }
      setImages((prev) => [...prev, img].slice(0, MAX_IMAGES))
      setActiveId(img.id)
      toast.success('已加入参考图')
    } catch (error) {
      console.warn('[ai-image-gen] 加入参考图失败:', error)
      toast.error('加入参考图失败')
    }
  }

  const makeDragHandlers = (zone: 'empty' | 'add') => ({
    onDragEnter: (e: React.DragEvent) => {
      e.preventDefault()
      dragDepthRef.current += 1
      setDragHoverZone(zone)
    },
    onDragOver: (e: React.DragEvent) => {
      e.preventDefault()
      e.dataTransfer.dropEffect = 'copy'
    },
    onDragLeave: (e: React.DragEvent) => {
      e.preventDefault()
      dragDepthRef.current -= 1
      if (dragDepthRef.current <= 0) {
        dragDepthRef.current = 0
        setDragHoverZone(null)
      }
    },
    onDrop: (e: React.DragEvent) => {
      e.preventDefault()
      dragDepthRef.current = 0
      setDragHoverZone(null)
      const files = filterImageFiles(e.dataTransfer.files)
      if (files.length > 0) handleAddFiles(files)
    },
  })

  return {
    // mode
    tool, setTool, activeTool,
    // images
    images, active, setActiveId,
    // upload
    uploading, dragHoverZone, handleAddFiles, removeImage, makeDragHandlers,
    // 标注
    annotateExportRef,
    // prompt / aspect
    prompt, setPrompt, aspect, setAspect, sourceRatio,
    // generate / reset
    busy, exporting, handleGenerate, resetAll,
    // result / 图片操作
    generatedImage, resultStatus, isGenerating, resultUrl, addReferenceFromUrl,
    // meta
    model, submitting,
  }
}

export type ImageEditController = ReturnType<typeof useImageEdit>
