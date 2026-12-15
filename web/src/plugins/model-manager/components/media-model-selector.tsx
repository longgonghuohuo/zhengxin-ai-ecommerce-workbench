import React from 'react'
import { useQuery } from '@tanstack/react-query'
import { cn } from '@/lib/utils'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Image as ImageIcon } from 'lucide-react'
import { getAllModels } from '../api/model-new'
import { ProviderAvatar } from './provider-avatar'
import type { AllModelInfo, ModelType } from '../types'

// 触发器只显示干净的模型名：去掉末尾的「(...)」补充说明（半/全角）
const cleanTriggerName = (s: string) => s.replace(/\s*[（(][^（）()]*[）)]\s*$/, '')

/**
 * 媒体模型选择器（图片/视频/音乐）。
 *
 * 默认保持按名称取值以兼容视频等旧调用方；图片生成入口使用 valueType="id"，
 * 避免不同服务商登记同名模型时路由到错误 Provider。
 */
interface MediaModelSelectorProps {
  /** 选中的模型名称 */
  value?: string
  /** 选中变化回调 */
  onChange: (value: string) => void
  /** 选中的完整 model_manager 模型 */
  onSelect?: (model: AllModelInfo) => void
  /** 下拉值使用模型名或唯一数据库 ID，默认 name */
  valueType?: 'name' | 'id'
  /** 模型类型，决定可选范围，默认 'image' */
  modelType?: Extract<ModelType, 'image' | 'video' | 'music'>
  placeholder?: string
  disabled?: boolean
  className?: string
}

export const MediaModelSelector: React.FC<MediaModelSelectorProps> = ({
  value,
  onChange,
  onSelect,
  valueType = 'name',
  modelType = 'image',
  placeholder = '选择模型',
  disabled = false,
  className,
}) => {
  const { data: models = [] } = useQuery({
    queryKey: ['all-models', modelType],
    queryFn: () => getAllModels(modelType),
  })

  // 按服务商分组
  const grouped = React.useMemo(() => {
    const map: Record<
      string,
      { providerName: string; providerType: string; models: typeof models }
    > = {}
    for (const m of models) {
      if (!map[m.providerName]) {
        map[m.providerName] = {
          providerName: m.providerName,
          providerType: m.providerType,
          models: [],
        }
      }
      map[m.providerName].models.push(m)
    }
    return Object.values(map)
  }, [models])

  const optionValue = (model: AllModelInfo) => valueType === 'id' ? String(model.id) : model.name
  const selectedModel = models.find((m) => optionValue(m) === value)

  const handleValueChange = (next: string) => {
    onChange(next)
    const selected = models.find((m) => optionValue(m) === next)
    if (selected) onSelect?.(selected)
  }

  return (
    <Select value={value || ''} onValueChange={handleValueChange} disabled={disabled}>
      <SelectTrigger className={cn('h-9 text-sm', className)}>
        <SelectValue placeholder={placeholder}>
          {selectedModel ? (
            // 触发器只显示干净模型名：不展示服务商图标、去掉末尾「(...)」
            <span className="flex items-center">
              <span className="truncate">
                {cleanTriggerName(selectedModel.displayName || selectedModel.name)}
              </span>
            </span>
          ) : (
            <span className="flex items-center gap-1.5 text-muted-foreground">
              <ImageIcon className="h-3.5 w-3.5" />
              {placeholder}
            </span>
          )}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        {grouped.map((group) => (
          <SelectGroup key={group.providerName}>
            <SelectLabel className="flex items-center gap-1.5 text-[10px]">
              <ProviderAvatar provider={group.providerType} size="xs" />
              {group.providerName}
            </SelectLabel>
            {group.models.map((m) => (
              <SelectItem key={m.id} value={optionValue(m)}>
                <span className="truncate">{m.displayName || m.name}</span>
              </SelectItem>
            ))}
          </SelectGroup>
        ))}
      </SelectContent>
    </Select>
  )
}
