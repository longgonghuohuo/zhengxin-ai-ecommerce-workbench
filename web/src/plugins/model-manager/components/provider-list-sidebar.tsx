/**
 * Provider 列表侧边栏
 * 左侧显示 Provider 列表，支持搜索和添加
 */
import { useState } from 'react'
import { cn } from '@/lib/utils'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { Search, Plus, Settings, type LucideIcon } from 'lucide-react'
import { ProviderAvatar } from './provider-avatar'
import type { ModelProvider } from '../types'

// 特殊选择项类型（非服务商的侧栏入口）
export type SpecialSelection = 'default-config' | 'ocr-playground'

/** 额外侧栏入口（如图片识别页的「识图试用」），按页面按需传入 */
export interface ExtraSpecialEntry {
  key: SpecialSelection
  label: string
  icon: LucideIcon
}

interface ProviderListSidebarProps {
  providers: ModelProvider[]
  selectedId: number | null
  specialSelection?: SpecialSelection | null
  loading?: boolean
  onSelect: (id: number) => void
  onSpecialSelect?: (selection: SpecialSelection) => void
  /** 不传则不显示「添加自定义服务商」 */
  onAdd?: () => void
  /** 是否显示「默认配置」入口(仅 LLM/嵌入 相关，媒体页不显示) */
  showDefaultConfig?: boolean
  /** 「默认配置」下方的额外入口 */
  extraSpecials?: ExtraSpecialEntry[]
  /** 在当前模态下「已启用」(有任意启用模型)的服务商ID集合，决定 ON/OFF 徽章 */
  enabledProviderIds?: Set<number>
}

export function ProviderListSidebar({
  providers,
  selectedId,
  specialSelection,
  loading,
  onSelect,
  onSpecialSelect,
  onAdd,
  showDefaultConfig = true,
  extraSpecials,
  enabledProviderIds,
}: ProviderListSidebarProps) {
  const [search, setSearch] = useState('')

  // 过滤 Provider
  const filteredProviders = providers.filter((p) =>
    p.name.toLowerCase().includes(search.toLowerCase())
  )

  return (
    <div className="w-64 flex flex-col h-full bg-muted/30">
      {/* 搜索框 */}
      <div className="p-3 border-b">
        <div className="relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="搜索模型平台..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9 h-9 bg-background"
          />
        </div>
      </div>

      {/* Provider 列表 */}
      <ScrollArea className="flex-1">
        <div className="p-2">
          {/* 默认配置入口(仅 LLM/嵌入 相关页面显示) */}
          {showDefaultConfig && (
            <>
              <button
                type="button"
                onClick={() => onSpecialSelect?.('default-config')}
                className={cn(
                  'w-full flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors text-left mb-2',
                  'hover:bg-accent',
                  specialSelection === 'default-config' && 'bg-accent'
                )}
              >
                <div className="h-8 w-8 rounded-full bg-primary/10 flex items-center justify-center">
                  <Settings className="h-4 w-4 text-primary" />
                </div>
                <span className="flex-1 font-medium text-sm">默认配置</span>
              </button>

              {extraSpecials?.map((entry) => {
                const Icon = entry.icon
                return (
                  <button
                    key={entry.key}
                    type="button"
                    onClick={() => onSpecialSelect?.(entry.key)}
                    className={cn(
                      'w-full flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors text-left mb-2',
                      'hover:bg-accent',
                      specialSelection === entry.key && 'bg-accent'
                    )}
                  >
                    <div className="h-8 w-8 rounded-full bg-primary/10 flex items-center justify-center">
                      <Icon className="h-4 w-4 text-primary" />
                    </div>
                    <span className="flex-1 font-medium text-sm">{entry.label}</span>
                  </button>
                )
              })}

              <div className="h-px bg-border mb-2" />
            </>
          )}

          {loading ? (
            // 加载骨架屏
            Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="flex items-center gap-3 p-2 mb-1">
                <Skeleton className="h-8 w-8 rounded-full" />
                <Skeleton className="h-4 flex-1" />
              </div>
            ))
          ) : filteredProviders.length === 0 ? (
            <div className="py-8 text-center text-sm text-muted-foreground">
              {search ? '未找到匹配的服务商' : '暂无服务商'}
            </div>
          ) : (
            filteredProviders.map((provider) => (
              <ProviderListItem
                key={provider.ID}
                provider={provider}
                selected={selectedId === provider.ID && !specialSelection}
                enabled={enabledProviderIds?.has(provider.ID) ?? provider.status}
                onClick={() => onSelect(provider.ID)}
              />
            ))
          )}
        </div>
      </ScrollArea>

      {/* 底部添加按钮 */}
      {onAdd && (
        <div className="p-3 border-t">
          <Button
            variant="outline"
            className="w-full justify-start gap-2"
            onClick={onAdd}
          >
            <Plus className="h-4 w-4" />
            添加自定义服务商
          </Button>
        </div>
      )}
    </div>
  )
}

interface ProviderListItemProps {
  provider: ModelProvider
  selected: boolean
  enabled: boolean
  onClick: () => void
}

function ProviderListItem({ provider, selected, enabled, onClick }: ProviderListItemProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'w-full flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors text-left',
        'hover:bg-accent',
        selected && 'bg-accent'
      )}
    >
      {/* Logo */}
      <ProviderAvatar provider={provider.type} size="sm" />

      {/* 名称 */}
      <span className="flex-1 font-medium text-sm truncate">{provider.name}</span>

      {/* 状态徽章：反映当前模态是否启用 */}
      {enabled ? (
        <Badge
          variant="secondary"
          className="h-5 px-1.5 text-[10px] bg-green-500/10 text-green-600 border-0"
        >
          ON
        </Badge>
      ) : (
        <Badge
          variant="secondary"
          className="h-5 px-1.5 text-[10px] bg-muted text-muted-foreground border-0"
        >
          OFF
        </Badge>
      )}
    </button>
  )
}
