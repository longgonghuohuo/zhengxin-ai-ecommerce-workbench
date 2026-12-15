import { useMemo } from 'react'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'
import { MultiImageUploader } from './multi-image-uploader'
import { SubjectSlotPicker } from './subject-slot-picker'
import type { MaterialSlotMap, MaterialSlotValue } from './material-slot-utils'
import { MATERIAL_ROLE_OPTIONS, type MaterialRole } from '../types'

/** 哪些角色适合从主体库引用（logo/氛围/模特这类一次性参考不进主体库） */
const SUBJECT_ENABLED_ROLES: MaterialRole[] = ['product', 'model']

/**
 * 按角色分槽上传素材。
 *
 * 为什么不用一个大图片列表：图片模型只吃一个有序数组，提示词里必须写清「图1 是商品、图2 是参考版式」。
 * 让用户自己保证上传顺序必然出错，所以角色在这里显式声明，后端按固定顺序拼 imageUrls 和【图片角色】说明块。
 *
 * 商品/模特这类会反复用的主体，走主体库引用比每次重传更省事：
 * 引用会连「还原要求」一起带进提示词，一致性约束不用每次手写。
 */
interface MaterialSlotUploaderProps {
  /** 本次要展示的角色槽，按需裁剪（如买家秀不需要 base/previous） */
  roles: MaterialRole[]
  value: MaterialSlotMap
  onChange: (next: MaterialSlotMap) => void
  maxPerRole?: number
  className?: string
}

const emptySlot = (): MaterialSlotValue => ({ images: [], subjectIds: [] })

export const MaterialSlotUploader = ({
  roles,
  value,
  onChange,
  maxPerRole = 6,
  className,
}: MaterialSlotUploaderProps) => {
  const options = useMemo(
    () => MATERIAL_ROLE_OPTIONS.filter((item) => roles.includes(item.value)),
    [roles]
  )

  const patch = (role: MaterialRole, next: Partial<MaterialSlotValue>) => {
    const current = value[role] || emptySlot()
    onChange({ ...value, [role]: { ...current, ...next } })
  }

  return (
    <div className={cn('grid gap-4 sm:grid-cols-2', className)}>
      {options.map((option) => {
        const slot = value[option.value] || emptySlot()
        const count = slot.images.length + slot.subjectIds.length
        return (
          <div key={option.value} className="space-y-2 rounded-lg border p-3">
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <Label className="text-xs font-medium">{option.label}</Label>
                <p className="mt-0.5 text-[11px] leading-snug text-muted-foreground">
                  {option.hint}
                </p>
              </div>
              {count > 0 && (
                <Badge variant="secondary" className="shrink-0 text-[10px]">
                  {count}
                </Badge>
              )}
            </div>

            {SUBJECT_ENABLED_ROLES.includes(option.value) && (
              <SubjectSlotPicker
                value={slot.subjectIds}
                onChange={(subjectIds) => patch(option.value, { subjectIds })}
              />
            )}

            <MultiImageUploader
              images={slot.images}
              onImagesChange={(images) => patch(option.value, { images })}
              maxCount={maxPerRole}
              pathPrefix="ai-image-material"
            />
          </div>
        )
      })}
    </div>
  )
}
