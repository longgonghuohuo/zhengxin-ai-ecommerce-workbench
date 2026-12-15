import { Wand2, PencilRuler } from 'lucide-react'
import type { AspectRatio } from '../types'

/**
 * 图像编辑共享：编辑模式（整图 / 标注）的类型、常量、纯函数工具。
 * 控制区(左)与画布区(中)共用，状态由 use-image-edit 持有。
 */

export type EditTool = 'whole' | 'annotate'

export const TOOLS: { key: EditTool; label: string; icon: typeof Wand2; hint: string; advanced: boolean }[] = [
  { key: 'whole', label: '整图编辑', icon: Wand2, hint: '基于参考图整体改写，无需标注', advanced: false },
  { key: 'annotate', label: '标注精修', icon: PencilRuler, hint: '高级：用画笔/圈/箭头/文字在图上标注，模型按标注修改局部', advanced: true },
]

export interface WImage {
  id: string
  name: string
  url: string
  naturalWidth: number
  naturalHeight: number
}

export const MAX_IMAGES = 5

export interface EditSubmitArgs {
  prompt: string
  imageUrls: string[]
  aspectRatio: AspectRatio
  maskBase64?: string
}

export const makeImageId = () => `${Date.now()}_${Math.random().toString(36).slice(2, 8)}`

export const filterImageFiles = (files: FileList | null): File[] => {
  if (!files) return []
  return Array.from(files).filter((f) => f.type.startsWith('image/'))
}

export const probeSize = (url: string) =>
  new Promise<{ w: number; h: number }>((resolve, reject) => {
    const probe = new Image()
    probe.crossOrigin = 'anonymous'
    probe.onload = () => resolve({ w: probe.naturalWidth, h: probe.naturalHeight })
    probe.onerror = () => reject(new Error('加载图片失败'))
    probe.src = url
  })
