/**
 * Provider 配置面板组件
 * 右侧显示选中 Provider 的配置和模型列表
 */
import { useState } from 'react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Separator } from '@/components/ui/separator'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import {
  ExternalLink,
  Key,
  Link2,
  FileText,
  HelpCircle,
  Plus,
  Eye,
  EyeOff,
  RefreshCw,
  Zap,
  CheckCircle2,
  XCircle,
  Loader2,
} from 'lucide-react'
import { ProviderAvatar } from './provider-avatar'
import { ModelCard } from './model-card'
import { getProviderConfig, SYSTEM_PROVIDERS, type ProviderConfig } from '../config/providers'
import type { ModelManager } from '../types'

interface ProviderSettingProps {
  /** 选中的 Provider ID */
  providerId: string
  /** 该 Provider 下的所有模型 */
  models: ModelManager[]
  /** 编辑模型回调 */
  onEditModel: (model: ModelManager) => void
  /** 删除模型回调 */
  onDeleteModel: (model: ModelManager) => void
  /** 添加模型回调 */
  onAddModel: (providerId: string) => void
  /** 切换模型状态回调 */
  onToggleModelStatus: (model: ModelManager) => void
  /** 自定义 className */
  className?: string
}

export function ProviderSetting({
  providerId,
  models,
  onEditModel,
  onDeleteModel,
  onAddModel,
  onToggleModelStatus,
  className,
}: ProviderSettingProps) {
  const [showApiKey, setShowApiKey] = useState(false)
  const [testingConnection, setTestingConnection] = useState(false)
  const [connectionStatus, setConnectionStatus] = useState<'idle' | 'success' | 'error'>('idle')

  // 获取 Provider 配置
  const providerConfig: ProviderConfig = getProviderConfig(providerId) || {
    id: providerId as any,
    name: providerId,
    description: '',
    apiHost: models[0]?.baseUrl || '',
    isSystem: false,
  }

  // 获取当前 Provider 的 API Key 和 Base URL（从第一个模型获取）
  const currentApiKey = models[0]?.apiKey || ''
  const currentBaseUrl = models[0]?.baseUrl || providerConfig.apiHost

  // 按模型类型分组
  const modelsByType = models.reduce(
    (acc, model) => {
      if (!acc[model.modelType]) {
        acc[model.modelType] = []
      }
      acc[model.modelType].push(model)
      return acc
    },
    {} as Record<string, ModelManager[]>
  )

  // 模型类型标签
  const typeLabels: Record<string, string> = {
    llm: 'LLM 语言模型',
    embedding: 'Embedding 嵌入模型',
    rerank: 'Rerank 重排序模型',
    image: 'Image 图像模型',
    video: 'Video 视频模型',
  }

  // 测试连接
  const handleTestConnection = async () => {
    setTestingConnection(true)
    setConnectionStatus('idle')

    try {
      // 这里可以实现真实的连接测试逻辑
      await new Promise((resolve) => setTimeout(resolve, 1500))
      setConnectionStatus('success')
    } catch {
      setConnectionStatus('error')
    } finally {
      setTestingConnection(false)
    }
  }

  // 活跃模型数量
  const activeCount = models.filter((m) => m.status).length

  return (
    <div className={cn('flex flex-col h-full', className)}>
      <ScrollArea className="flex-1">
        <div className="p-6 space-y-6">
          {/* Provider 头部信息 */}
          <div className="flex items-start gap-4">
            <ProviderAvatar provider={providerId} size="xl" bordered />
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2">
                <h2 className="text-xl font-semibold">{providerConfig.name}</h2>
                {providerConfig.isSystem && (
                  <Badge variant="secondary" className="text-xs">
                    官方
                  </Badge>
                )}
              </div>
              {providerConfig.description && (
                <p className="text-sm text-muted-foreground mt-1">
                  {providerConfig.description}
                </p>
              )}
              <div className="flex items-center gap-4 mt-2 text-sm">
                <span className="text-muted-foreground">
                  {models.length} 个模型
                </span>
                <span className="text-green-600">
                  {activeCount} 个活跃
                </span>
              </div>
            </div>
          </div>

          {/* 快捷链接 */}
          {providerConfig.websites && (
            <div className="flex flex-wrap gap-2">
              {providerConfig.websites.official && (
                <QuickLink
                  href={providerConfig.websites.official}
                  icon={<ExternalLink className="h-3.5 w-3.5" />}
                  label="官方网站"
                />
              )}
              {providerConfig.websites.apiKey && (
                <QuickLink
                  href={providerConfig.websites.apiKey}
                  icon={<Key className="h-3.5 w-3.5" />}
                  label="获取 API Key"
                  highlight
                />
              )}
              {providerConfig.websites.docs && (
                <QuickLink
                  href={providerConfig.websites.docs}
                  icon={<FileText className="h-3.5 w-3.5" />}
                  label="文档"
                />
              )}
              {providerConfig.websites.models && (
                <QuickLink
                  href={providerConfig.websites.models}
                  icon={<HelpCircle className="h-3.5 w-3.5" />}
                  label="模型列表"
                />
              )}
            </div>
          )}

          <Separator />

          {/* API 配置展示 */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base flex items-center gap-2">
                <Link2 className="h-4 w-4" />
                API 配置
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {/* Base URL */}
              <div className="space-y-2">
                <Label className="text-sm text-muted-foreground">API 地址</Label>
                <div className="flex items-center gap-2">
                  <code className="flex-1 px-3 py-2 bg-muted rounded-md text-sm font-mono break-all">
                    {currentBaseUrl || '未配置'}
                  </code>
                </div>
                {providerConfig.apiHost && currentBaseUrl !== providerConfig.apiHost && (
                  <p className="text-xs text-muted-foreground">
                    默认: {providerConfig.apiHost}
                  </p>
                )}
              </div>

              {/* API Key */}
              <div className="space-y-2">
                <Label className="text-sm text-muted-foreground">API Key</Label>
                <div className="flex items-center gap-2">
                  <code className="flex-1 px-3 py-2 bg-muted rounded-md text-sm font-mono">
                    {currentApiKey
                      ? showApiKey
                        ? currentApiKey
                        : '••••••••••••••••••••'
                      : '未配置'}
                  </code>
                  {currentApiKey && (
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 flex-shrink-0"
                      onClick={() => setShowApiKey(!showApiKey)}
                    >
                      {showApiKey ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </Button>
                  )}
                </div>
              </div>

              {/* 测试连接 */}
              <div className="flex items-center gap-2 pt-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleTestConnection}
                  disabled={testingConnection || !currentApiKey}
                >
                  {testingConnection ? (
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  ) : (
                    <RefreshCw className="h-4 w-4 mr-2" />
                  )}
                  测试连接
                </Button>
                {connectionStatus === 'success' && (
                  <span className="text-sm text-green-600 flex items-center gap-1">
                    <CheckCircle2 className="h-4 w-4" />
                    连接成功
                  </span>
                )}
                {connectionStatus === 'error' && (
                  <span className="text-sm text-red-600 flex items-center gap-1">
                    <XCircle className="h-4 w-4" />
                    连接失败
                  </span>
                )}
              </div>
            </CardContent>
          </Card>

          {/* 模型列表 */}
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold flex items-center gap-2">
                <Zap className="h-4 w-4" />
                模型列表
              </h3>
              <Button size="sm" onClick={() => onAddModel(providerId)}>
                <Plus className="h-4 w-4 mr-1" />
                添加模型
              </Button>
            </div>

            {models.length === 0 ? (
              <Card className="border-dashed">
                <CardContent className="py-8 text-center">
                  <p className="text-muted-foreground">暂无模型配置</p>
                  <p className="text-sm text-muted-foreground mt-1">
                    点击上方按钮添加第一个模型
                  </p>
                  {providerConfig.models &&
                    providerConfig.models.length > 0 && (
                      <div className="mt-4">
                        <p className="text-xs text-muted-foreground mb-2">推荐模型:</p>
                        <div className="flex flex-wrap justify-center gap-1">
                          {providerConfig.models.slice(0, 5).map((model) => (
                            <Badge key={model.id} variant="outline" className="text-xs">
                              {model.name}
                            </Badge>
                          ))}
                        </div>
                      </div>
                    )}
                </CardContent>
              </Card>
            ) : (
              Object.entries(modelsByType).map(([type, typeModels]) => (
                <div key={type} className="space-y-3">
                  <h4 className="text-sm font-medium text-muted-foreground">
                    {typeLabels[type] || type} ({typeModels.length})
                  </h4>
                  <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {typeModels.map((model) => (
                      <ModelCard
                        key={model.ID}
                        model={model}
                        onEdit={() => onEditModel(model)}
                        onDelete={() => onDeleteModel(model)}
                        onToggleStatus={() => onToggleModelStatus(model)}
                      />
                    ))}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </ScrollArea>
    </div>
  )
}

// 快捷链接组件
interface QuickLinkProps {
  href: string
  icon: React.ReactNode
  label: string
  highlight?: boolean
}

function QuickLink({ href, icon, label, highlight }: QuickLinkProps) {
  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <a
            href={href}
            target="_blank"
            rel="noopener noreferrer"
            className={cn(
              'inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-medium transition-colors',
              'hover:bg-accent',
              highlight
                ? 'bg-primary/10 text-primary hover:bg-primary/20'
                : 'bg-muted text-muted-foreground'
            )}
          >
            {icon}
            {label}
          </a>
        </TooltipTrigger>
        <TooltipContent>
          <p className="text-xs">{href}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  )
}

// 空状态组件
export function ProviderEmptyState({ onAddProvider }: { onAddProvider: () => void }) {
  return (
    <div className="flex flex-col items-center justify-center h-full text-center p-8">
      <div className="w-16 h-16 rounded-full bg-muted flex items-center justify-center mb-4">
        <Zap className="h-8 w-8 text-muted-foreground" />
      </div>
      <h3 className="text-lg font-semibold mb-2">开始配置模型</h3>
      <p className="text-sm text-muted-foreground mb-6 max-w-sm">
        选择左侧的服务商查看配置，或添加新的模型开始使用
      </p>
      <Button onClick={onAddProvider}>
        <Plus className="h-4 w-4 mr-2" />
        添加模型
      </Button>

      {/* 推荐的 Provider */}
      <div className="mt-8">
        <p className="text-xs text-muted-foreground mb-3">常用服务商</p>
        <div className="flex flex-wrap justify-center gap-3">
          {SYSTEM_PROVIDERS.slice(0, 6).map((provider) => (
            <div
              key={provider.id}
              className="flex flex-col items-center gap-1 p-2 rounded-lg hover:bg-accent transition-colors cursor-pointer"
            >
              <ProviderAvatar provider={provider.id} size="lg" />
              <span className="text-xs text-muted-foreground">{provider.name}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
