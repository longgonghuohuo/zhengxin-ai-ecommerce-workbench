/**
 * Provider 列表组件
 * 左侧显示的 Provider 列表，支持选择和管理
 */
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Plus, ChevronRight } from 'lucide-react'
import { ProviderAvatar } from './provider-avatar'
import { SYSTEM_PROVIDERS, type ProviderConfig } from '../config/providers'
import type { ModelManager } from '../types'

// 使用 Omit 避免 models 属性冲突
interface ProviderWithModels extends Omit<ProviderConfig, 'models'> {
  /** 用户配置的模型列表 */
  userModels: ModelManager[]
  activeCount: number
}

interface ProviderListProps {
  /** 所有模型数据 */
  models: ModelManager[]
  /** 当前选中的 Provider ID */
  selectedProviderId: string | null
  /** 选择 Provider 回调 */
  onSelectProvider: (providerId: string) => void
  /** 添加 Provider 回调 */
  onAddProvider: () => void
  /** 自定义 className */
  className?: string
}

export function ProviderList({
  models,
  selectedProviderId,
  onSelectProvider,
  onAddProvider,
  className,
}: ProviderListProps) {
  // 按 Provider 分组模型
  const providerMap = new Map<string, ModelManager[]>()

  models.forEach((model) => {
    const providerId = model.provider.toLowerCase()
    if (!providerMap.has(providerId)) {
      providerMap.set(providerId, [])
    }
    providerMap.get(providerId)!.push(model)
  })

  // 合并系统预置 Provider 和用户自定义 Provider
  const allProviders: ProviderWithModels[] = []

  // 先添加有模型的系统 Provider
  SYSTEM_PROVIDERS.forEach((provider) => {
    const providerModels = providerMap.get(provider.id) || []
    if (providerModels.length > 0) {
      allProviders.push({
        ...provider,
        userModels: providerModels,
        activeCount: providerModels.filter((m) => m.status).length,
      })
      providerMap.delete(provider.id)
    }
  })

  // 添加用户自定义的 Provider（不在系统预置列表中的）
  providerMap.forEach((providerModels, providerId) => {
    // 尝试匹配到系统 Provider
    const systemProvider = SYSTEM_PROVIDERS.find(
      (p) =>
        p.id === providerId ||
        p.name.toLowerCase() === providerId ||
        providerId.includes(p.id)
    )

    if (systemProvider) {
      allProviders.push({
        ...systemProvider,
        userModels: providerModels,
        activeCount: providerModels.filter((m) => m.status).length,
      })
    } else {
      // 完全自定义的 Provider
      allProviders.push({
        id: providerId as any,
        name: providerId,
        description: '',
        apiHost: providerModels[0]?.baseUrl || '',
        isSystem: false,
        userModels: providerModels,
        activeCount: providerModels.filter((m) => m.status).length,
      })
    }
  })

  // 按模型数量排序
  allProviders.sort((a, b) => b.userModels.length - a.userModels.length)

  return (
    <div className={cn('flex flex-col h-full', className)}>
      {/* 头部 */}
      <div className="flex items-center justify-between px-4 py-3 border-b">
        <h3 className="font-semibold text-sm">服务商</h3>
        <Button variant="ghost" size="icon" className="h-7 w-7" onClick={onAddProvider}>
          <Plus className="h-4 w-4" />
        </Button>
      </div>

      {/* Provider 列表 */}
      <ScrollArea className="flex-1">
        <div className="p-2 space-y-1">
          {allProviders.length === 0 ? (
            <div className="py-8 text-center text-muted-foreground text-sm">
              <p>暂无模型配置</p>
              <p className="mt-1 text-xs">点击右侧添加按钮开始配置</p>
            </div>
          ) : (
            allProviders.map((provider) => (
              <ProviderListItem
                key={provider.id}
                provider={provider}
                selected={selectedProviderId === provider.id}
                onClick={() => onSelectProvider(provider.id)}
              />
            ))
          )}
        </div>
      </ScrollArea>

      {/* 底部统计 */}
      <div className="px-4 py-3 border-t bg-muted/30">
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span>共 {allProviders.length} 个服务商</span>
          <span>{models.length} 个模型</span>
        </div>
      </div>
    </div>
  )
}

interface ProviderListItemProps {
  provider: ProviderWithModels
  selected: boolean
  onClick: () => void
}

function ProviderListItem({ provider, selected, onClick }: ProviderListItemProps) {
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
      <ProviderAvatar provider={provider.id} size="md" />

      {/* 信息 */}
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <span className="font-medium text-sm truncate">{provider.name}</span>
          {provider.activeCount > 0 && (
            <Badge variant="secondary" className="h-5 px-1.5 text-xs">
              {provider.activeCount} 活跃
            </Badge>
          )}
        </div>
        <div className="text-xs text-muted-foreground truncate">
          {provider.userModels.length} 个模型
        </div>
      </div>

      {/* 箭头 */}
      <ChevronRight
        className={cn(
          'h-4 w-4 text-muted-foreground transition-transform',
          selected && 'text-foreground'
        )}
      />
    </button>
  )
}
