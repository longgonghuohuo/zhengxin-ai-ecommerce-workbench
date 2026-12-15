import type { ImageItem } from './multi-image-uploader'
import type { MaterialRole, MaterialSlot } from '../types'

/** 单个角色槽的内容：临时上传的图 + 从主体库引用的主体 */
export interface MaterialSlotValue {
  images: ImageItem[]
  subjectIds: number[]
}

export type MaterialSlotMap = Partial<Record<MaterialRole, MaterialSlotValue>>

const emptySlot = (): MaterialSlotValue => ({ images: [], subjectIds: [] })

/** 把 UI 状态转成后端要的角色槽结构，丢掉还在上传中和空槽 */
export const toMaterialSlots = (value: MaterialSlotMap): MaterialSlot[] => {
  return (Object.keys(value) as MaterialRole[])
    .map((role) => {
      const slot = value[role] || emptySlot()
      return {
        role,
        urls: slot.images.filter((item) => !item.isUploading && item.url).map((item) => item.url),
        subjectIds: slot.subjectIds,
      }
    })
    .filter((slot) => slot.urls.length > 0 || slot.subjectIds.length > 0)
}

/** 是否还有图片没上传完，用于禁用提交按钮 */
export const hasUploadingMaterial = (value: MaterialSlotMap): boolean =>
  Object.values(value).some((slot) => (slot?.images || []).some((item) => item.isUploading))
