/**
 * Provider 详情面板
 * 右侧显示选中 Provider 的配置和模型列表
 * 参考 Cherry Studio 设计
 */
import { useState, useMemo, useEffect } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import {
  ExternalLink,
  Eye,
  EyeOff,
  Settings2,
  ListFilter,
  Plus,
  RefreshCw,
  Loader2,
  Activity,
  CheckCircle2,
  XCircle,
  Search,
  Globe,
  Wrench,
  Sparkles,
  Minus,
  ChevronDown,
  Save,
  X,
  Pencil,
  Trash2,
  Wallet,
  AlertTriangle,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { ProviderAvatar } from './provider-avatar'
import { getProviderConfig } from '../config/providers'
import {
  getModelList,
  deleteModel,
  checkProvider,
  updateProvider,
  testModel,
  setModelTypeStatus,
  getProviderBalance,
} from '../api'
import type { ModelProvider, Model } from '../types'

const EMPTY_MODELS: Model[] = []

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

// 模态中文名：用于让开关明确「我控制的是这个服务商在哪个模态下的启停」
const TYPE_LABEL: Record<string, string> = {
  llm: '文本',
  embedding: '嵌入',
  rerank: '重排',
  image: '图片',
  video: '视频',
  music: '音乐',
  asr: '语音',
  search: 'AI搜索',
}

interface ProviderDetailPanelProps {
  provider: ModelProvider
  onEdit: () => void
  onDelete: () => void
  onManageModels: () => void
  onAddModel: () => void
  onEditModel: (model: Model) => void
  onRefresh: () => void
  /** 仅显示该类型的模型(图片/视频/音乐/嵌入页用) */
  modelType?: string
}

export function ProviderDetailPanel({
  provider,
  onEdit,
  onDelete,
  onManageModels,
  onAddModel,
  onEditModel,
  onRefresh,
  modelType,
}: ProviderDetailPanelProps) {
  const queryClient = useQueryClient()
  const [showApiKey, setShowApiKey] = useState(false)
  const [testingConnection, setTestingConnection] = useState(false)
  const [connectionStatus, setConnectionStatus] = useState<'idle' | 'success' | 'error'>('idle')
  const [connectionLatency, setConnectionLatency] = useState<number | null>(null)
  const [modelSearch, setModelSearch] = useState('')
  // API Key 编辑状态
  const [editingApiKey, setEditingApiKey] = useState(false)
  const [apiKeyValue, setApiKeyValue] = useState('')
  const [apiKeyDirty, setApiKeyDirty] = useState(false)
  // 第二凭证(SK)编辑状态，用于 VikingDB、阿里云、TextIn 等成对凭证服务商
  const [showApiSecret, setShowApiSecret] = useState(false)
  const [editingApiSecret, setEditingApiSecret] = useState(false)
  const [apiSecretValue, setApiSecretValue] = useState('')
  const [apiSecretDirty, setApiSecretDirty] = useState(false)
  const [deletingModel, setDeletingModel] = useState<Model | null>(null)
  // 低余额预警本地状态
  const [alertEnabled, setAlertEnabled] = useState(provider.balanceAlertEnabled ?? false)
  const [threshold, setThreshold] = useState<number>(provider.balanceAlertThreshold ?? 10)

  // 获取预置配置 (用于显示帮助链接)
  const providerConfig = getProviderConfig(provider.type)

  // 仅部分服务商(DeepSeek/硅基流动/Moonshot/OpenRouter/飞天/博查)有余额查询接口
  const supportsBalance = !!provider.supportsBalance

  // 切换服务商时同步预警本地状态
  useEffect(() => {
    setAlertEnabled(provider.balanceAlertEnabled ?? false)
    setThreshold(provider.balanceAlertThreshold ?? 10)
  }, [provider.ID, provider.balanceAlertEnabled, provider.balanceAlertThreshold])

  // 查询账户余额（仅支持余额接口且已配置密钥时）
  const {
    data: balance,
    isFetching: balanceLoading,
    refetch: refetchBalance,
  } = useQuery({
    queryKey: ['provider-balance', provider.ID],
    queryFn: () => getProviderBalance(provider.ID),
    enabled: supportsBalance && !!provider.hasApiKey,
    staleTime: 60_000,
  })

  // 保存低余额预警设置
  const saveAlertMutation = useMutation({
    mutationFn: (next: { enabled: boolean; threshold: number }) =>
      updateProvider({
        ID: provider.ID,
        name: provider.name,
        type: provider.type,
        baseUrl: provider.baseUrl,
        status: provider.status,
        balanceAlertEnabled: next.enabled,
        balanceAlertThreshold: next.threshold,
      }),
    onSuccess: () => {
      toast.success('预警设置已保存')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '保存失败'))
    },
  })

  // API 地址预览后缀按模态：对话→/chat/completions，嵌入→/embeddings，其余(图片/视频/音乐/语音)端点各异不预览
  const endpointPreviewSuffix =
    modelType === 'embedding'
      ? '/embeddings'
      : modelType === 'rerank'
        ? provider.type === 'volcengine_rerank'
          ? '/api/knowledge/service/rerank'
          : '/rerank'
        : !modelType || modelType === 'llm'
          ? '/chat/completions'
          : ''

  // 当 provider 变化时同步 apiKey / apiSecret 值
  useEffect(() => {
    setApiKeyValue('')
    setApiKeyDirty(false)
    setEditingApiKey(false)
    setApiSecretValue('')
    setApiSecretDirty(false)
    setEditingApiSecret(false)
  }, [provider.ID, provider.hasApiKey, provider.hasApiSecret])

  // 更新 API Key
  const updateApiKeyMutation = useMutation({
    mutationFn: () =>
      updateProvider({
        ID: provider.ID,
        name: provider.name,
        type: provider.type,
        baseUrl: provider.baseUrl,
        status: provider.status,
        ...(apiKeyDirty ? { apiKey: apiKeyValue } : {}),
      }),
    onSuccess: () => {
      toast.success('API 密钥已保存')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      setApiKeyValue('')
      setApiKeyDirty(false)
      setEditingApiKey(false)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '保存失败'))
    },
  })

  // 更新第二凭证(SK)
  const updateApiSecretMutation = useMutation({
    mutationFn: () =>
      updateProvider({
        ID: provider.ID,
        name: provider.name,
        type: provider.type,
        baseUrl: provider.baseUrl,
        status: provider.status,
        ...(apiSecretDirty ? { apiSecret: apiSecretValue } : {}),
      }),
    onSuccess: () => {
      toast.success('API 密钥(SK)已保存')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      setApiSecretValue('')
      setApiSecretDirty(false)
      setEditingApiSecret(false)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '保存失败'))
    },
  })

  // 获取模型列表
  const { data: modelData, isLoading: modelsLoading } = useQuery({
    queryKey: ['models', provider.ID],
    queryFn: () => getModelList({ providerId: provider.ID, page: 1, pageSize: 100 }),
  })

  const models = (modelData?.list ?? EMPTY_MODELS).filter(
    (m) => !modelType || m.modelType === modelType
  )

  // 新增模型可能已启用，但预置服务商仍停用。开启此开关会同时启用服务商。
  // 模态相互独立——这里的开关只切换该模态的模型，不会影响该服务商其它模态。
  const typeKey = modelType || 'llm'
  const typeEnabled = provider.status && models.some((m) => m.status)

  const setTypeStatusMutation = useMutation({
    mutationFn: (status: boolean) => setModelTypeStatus(provider.ID, typeKey, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      queryClient.invalidateQueries({ queryKey: ['all-models'] })
      queryClient.invalidateQueries({ queryKey: ['model-defaults'] })
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '操作失败'))
    },
  })

  // 过滤模型
  const filteredModels = useMemo(() => {
    if (!modelSearch) return models
    const lower = modelSearch.toLowerCase()
    return models.filter(
      (m) =>
        m.name.toLowerCase().includes(lower) ||
        (m.displayName && m.displayName.toLowerCase().includes(lower))
    )
  }, [models, modelSearch])

  // 按分组整理模型
  const groupedModels = useMemo(() => {
    const groups: Record<string, Model[]> = {}
    const ungrouped: Model[] = []

    filteredModels.forEach((model) => {
      if (model.groupName) {
        if (!groups[model.groupName]) {
          groups[model.groupName] = []
        }
        groups[model.groupName].push(model)
      } else {
        ungrouped.push(model)
      }
    })

    // 返回分组数组，未分组的放在最后
    const result: { name: string; models: Model[] }[] = []
    Object.entries(groups).forEach(([name, models]) => {
      result.push({ name, models })
    })
    if (ungrouped.length > 0) {
      result.push({ name: '', models: ungrouped })
    }

    return result
  }, [filteredModels])

  // 删除模型
  const deleteMutation = useMutation({
    mutationFn: deleteModel,
    onSuccess: () => {
      toast.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '删除失败'))
    },
  })

  // 测试连接
  const handleTestConnection = async () => {
    // 检查是否有模型可用于测试
    if (models.length === 0) {
      toast.error('请先添加模型后再检测')
      return
    }

    setTestingConnection(true)
    setConnectionStatus('idle')
    setConnectionLatency(null)

    try {
      const result = await checkProvider({
        id: provider.ID,
        timeout: 15,
      })

      if (result.success) {
        setConnectionStatus('success')
        setConnectionLatency(result.latency)
        toast.success(`连接成功，延迟 ${result.latency}ms`)
      } else {
        setConnectionStatus('error')
        toast.error(result.error || '连接失败')
      }
    } catch (error: unknown) {
      setConnectionStatus('error')
      toast.error(getErrorMessage(error, '检测失败'))
    } finally {
      setTestingConnection(false)
    }
  }

  // 处理删除模型
  const handleDeleteModel = (model: Model) => {
    setDeletingModel(model)
  }

  return (
    <ScrollArea className="h-full">
      <div className="p-6 space-y-6">
        {/* 头部：名称 + 状态开关 */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <h2 className="text-xl font-semibold">{provider.name}</h2>
            {providerConfig?.websites?.official && (
              <a
                href={providerConfig.websites.official}
                target="_blank"
                rel="noopener noreferrer"
                className="text-muted-foreground hover:text-foreground"
              >
                <ExternalLink className="h-4 w-4" />
              </a>
            )}
          </div>
          <div className="flex items-center gap-2">
            {!provider.isSystem && (
              <Button variant="ghost" size="icon" className="h-8 w-8" onClick={onDelete}>
                <Trash2 className="h-4 w-4 text-destructive" />
              </Button>
            )}
            <span className="text-xs text-muted-foreground">
              在「{TYPE_LABEL[typeKey] ?? typeKey}」启用
            </span>
            <Switch
              checked={typeEnabled}
              disabled={models.length === 0 || setTypeStatusMutation.isPending}
              onCheckedChange={(v) => setTypeStatusMutation.mutate(v)}
            />
          </div>
        </div>

        {/* API 密钥 */}
        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <Label className="text-sm text-muted-foreground">
              {providerConfig?.apiKeyLabel ?? (provider.needsApiSecret ? 'API 密钥 (AK)' : 'API 密钥')}
            </Label>
            {!editingApiKey && (
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6"
                      onClick={() => setEditingApiKey(true)}
                    >
                      <Pencil className="h-3.5 w-3.5" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>编辑</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Input
              type={showApiKey ? 'text' : 'password'}
              value={apiKeyValue}
              onChange={(e) => {
                setApiKeyValue(e.target.value)
                setApiKeyDirty(true)
              }}
              placeholder={
                editingApiKey
                  ? provider.hasApiKey
                    ? providerConfig?.apiKeyPlaceholder ?? '输入新密钥以覆盖当前配置'
                    : providerConfig?.apiKeyPlaceholder ?? '输入 API 密钥'
                  : provider.hasApiKey
                    ? '已配置密钥，出于安全原因不回显'
                    : '未配置 API 密钥'
              }
              readOnly={!editingApiKey}
              className={cn('font-mono text-sm', editingApiKey && 'border-primary')}
            />
	            <Button
	              variant="ghost"
	              size="icon"
	              onClick={() => setShowApiKey(!showApiKey)}
	              disabled={!apiKeyValue}
	            >
              {showApiKey ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
            </Button>
            {editingApiKey ? (
              <>
	                <Button
	                  variant="default"
	                  size="sm"
	                  onClick={() => updateApiKeyMutation.mutate()}
	                  disabled={updateApiKeyMutation.isPending || !apiKeyDirty}
	                  className="min-w-[60px]"
	                >
                  {updateApiKeyMutation.isPending ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <>
                      <Save className="h-4 w-4 mr-1" />
                      保存
                    </>
                  )}
                </Button>
                <Button
	                  variant="ghost"
	                  size="icon"
	                  onClick={() => {
	                    setApiKeyValue('')
	                    setApiKeyDirty(false)
	                    setEditingApiKey(false)
	                  }}
	                  disabled={updateApiKeyMutation.isPending}
                >
                  <X className="h-4 w-4" />
                </Button>
              </>
            ) : (
	              <Button
	                variant="outline"
	                size="sm"
	                onClick={handleTestConnection}
	                disabled={testingConnection}
	                className="min-w-[60px]"
	              >
                {testingConnection ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : connectionStatus === 'success' ? (
                  <span className="flex items-center gap-1">
                    <CheckCircle2 className="h-4 w-4 text-green-500" />
                    {connectionLatency !== null && (
                      <span className="text-xs text-green-600">{connectionLatency}ms</span>
                    )}
                  </span>
                ) : connectionStatus === 'error' ? (
                  <XCircle className="h-4 w-4 text-red-500" />
                ) : (
                  '检测'
                )}
              </Button>
            )}
          </div>
          {providerConfig?.websites?.apiKey && (
            <a
              href={providerConfig.websites.apiKey}
              target="_blank"
              rel="noopener noreferrer"
              className="text-xs text-primary hover:underline"
            >
              点击这里获取密钥
            </a>
          )}
          {providerConfig?.apiKeyHint ? (
            <p className="text-xs text-muted-foreground">{providerConfig.apiKeyHint}</p>
          ) : !provider.needsApiSecret ? (
            <p className="text-xs text-muted-foreground text-right">多个密钥使用逗号分隔</p>
          ) : null}
        </div>

        {/* 第二凭证(SK)：仅成对凭证服务商(VikingDB / 阿里云 / TextIn)显示 */}
        {provider.needsApiSecret && (
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <Label className="text-sm text-muted-foreground">API 密钥 (SK)</Label>
              {!editingApiSecret && (
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-6 w-6"
                        onClick={() => setEditingApiSecret(true)}
                      >
                        <Pencil className="h-3.5 w-3.5" />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>编辑</TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              )}
            </div>
            <div className="flex items-center gap-2">
              <Input
                type={showApiSecret ? 'text' : 'password'}
                value={apiSecretValue}
                onChange={(e) => {
                  setApiSecretValue(e.target.value)
                  setApiSecretDirty(true)
                }}
                placeholder={
                  editingApiSecret
                    ? provider.hasApiSecret
                      ? '输入新 SK 以覆盖当前配置'
                      : '输入 AccessKeySecret / AppSecret'
                    : provider.hasApiSecret
                      ? '已配置 SK，出于安全原因不回显'
                      : '未配置 SK'
                }
                readOnly={!editingApiSecret}
                className={cn('font-mono text-sm', editingApiSecret && 'border-primary')}
              />
              <Button
                variant="ghost"
                size="icon"
                onClick={() => setShowApiSecret(!showApiSecret)}
                disabled={!apiSecretValue}
              >
                {showApiSecret ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </Button>
              {editingApiSecret && (
                <>
                  <Button
                    variant="default"
                    size="sm"
                    onClick={() => updateApiSecretMutation.mutate()}
                    disabled={updateApiSecretMutation.isPending || !apiSecretDirty}
                    className="min-w-[60px]"
                  >
                    {updateApiSecretMutation.isPending ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <>
                        <Save className="h-4 w-4 mr-1" />
                        保存
                      </>
                    )}
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => {
                      setApiSecretValue('')
                      setApiSecretDirty(false)
                      setEditingApiSecret(false)
                    }}
                    disabled={updateApiSecretMutation.isPending}
                  >
                    <X className="h-4 w-4" />
                  </Button>
                </>
              )}
            </div>
            <p className="text-xs text-muted-foreground text-right">
              上面「API 密钥」填 AccessKeyId / AppID，这里填对应的 Secret
            </p>
          </div>
        )}

        {/* API 地址 */}
        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <Label className="text-sm text-muted-foreground">API 地址</Label>
            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button variant="ghost" size="icon" className="h-6 w-6" onClick={onEdit}>
                    <Settings2 className="h-3.5 w-3.5" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>配置</TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <Input
            value={provider.baseUrl || ''}
            placeholder={providerConfig?.apiHost || 'https://api.example.com/v1'}
            readOnly
            className="font-mono text-sm"
          />
          {provider.baseUrl && endpointPreviewSuffix && (
            <p className="text-xs text-muted-foreground">
              预览: {provider.baseUrl}{endpointPreviewSuffix}
            </p>
          )}
        </div>

        {/* 账户余额 + 低余额预警（仅支持余额接口的服务商显示） */}
        {supportsBalance && (
          <div className="space-y-3 rounded-lg border border-border/60 p-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Wallet className="h-4 w-4 text-muted-foreground" />
                <Label className="text-sm text-muted-foreground">账户余额</Label>
              </div>
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6"
                      onClick={() => refetchBalance()}
                      disabled={balanceLoading || !provider.hasApiKey}
                    >
                      {balanceLoading ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <RefreshCw className="h-3.5 w-3.5" />
                      )}
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>刷新余额</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>

            {/* 余额展示 */}
            {!provider.hasApiKey ? (
              <p className="text-xs text-muted-foreground">配置 API 密钥后可查询余额</p>
            ) : balance?.error ? (
              <p className="text-xs text-destructive">{balance.error}</p>
            ) : balance ? (
              <div className="flex items-baseline gap-1.5">
                <span
                  className={cn(
                    'text-2xl font-semibold tabular-nums',
                    balance.totalBalance < threshold && 'text-destructive'
                  )}
                >
                  {balance.totalBalance.toFixed(2)}
                </span>
                <span className="text-sm text-muted-foreground">{balance.currency || ''}</span>
                {balance.totalBalance < threshold && (
                  <span className="ml-1 flex items-center gap-1 text-xs text-destructive">
                    <AlertTriangle className="h-3.5 w-3.5" />
                    低于预警阈值
                  </span>
                )}
              </div>
            ) : (
              <p className="text-xs text-muted-foreground">—</p>
            )}

            {/* 低余额预警开关 */}
            <div className="flex items-center justify-between pt-1">
              <div className="space-y-0.5">
                <Label className="text-sm">低余额预警</Label>
                <p className="text-xs text-muted-foreground">
                  余额低于阈值时经通知中心（飞书等）告警
                </p>
              </div>
              <Switch
                checked={alertEnabled}
                disabled={saveAlertMutation.isPending}
                onCheckedChange={(v) => {
                  setAlertEnabled(v)
                  saveAlertMutation.mutate({ enabled: v, threshold })
                }}
              />
            </div>

            {/* 阈值设置 */}
            {alertEnabled && (
              <div className="flex items-center gap-2">
                <Label className="whitespace-nowrap text-xs text-muted-foreground">预警阈值</Label>
                <Input
                  type="number"
                  min={0}
                  step={1}
                  value={threshold}
                  onChange={(e) => setThreshold(Number(e.target.value))}
                  onBlur={() => saveAlertMutation.mutate({ enabled: alertEnabled, threshold })}
                  className="h-8 w-28"
                />
                <span className="text-xs text-muted-foreground">{balance?.currency || '元'}</span>
              </div>
            )}
          </div>
        )}

        {/* 模型列表 */}
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Label className="text-sm text-muted-foreground">模型</Label>
              <span className="text-xs bg-muted px-1.5 py-0.5 rounded">{models.length}</span>
              <div className="relative">
                <Search className="absolute left-2 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
                <Input
                  placeholder="搜索..."
                  value={modelSearch}
                  onChange={(e) => setModelSearch(e.target.value)}
                  className="h-7 w-32 pl-7 text-xs"
                />
              </div>
            </div>
            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button variant="ghost" size="icon" className="h-6 w-6" onClick={onRefresh}>
                    <RefreshCw className="h-3.5 w-3.5" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>刷新</TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>

          {/* 帮助链接 */}
          {(providerConfig?.websites?.docs || providerConfig?.websites?.models) && (
            <p className="flex gap-3 text-xs text-muted-foreground">
              {providerConfig.websites.docs && (
                <a
                  href={providerConfig.websites.docs}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-primary hover:underline"
                >
                  {provider.name} 文档
                </a>
              )}
              {providerConfig.websites.models && (
                <a
                  href={providerConfig.websites.models}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-primary hover:underline"
                >
                  模型列表
                </a>
              )}
            </p>
          )}

          {/* 模型列表 */}
          <div className="space-y-2">
            {modelsLoading ? (
              <div className="py-8 text-center text-sm text-muted-foreground">
                <Loader2 className="h-5 w-5 animate-spin mx-auto mb-2" />
                加载中...
              </div>
            ) : filteredModels.length === 0 ? (
              <div className="py-8 text-center text-sm text-muted-foreground">
                {modelSearch ? '未找到匹配的模型' : '暂无模型，点击下方添加按钮'}
              </div>
            ) : (
              groupedModels.map((group, groupIndex) => (
                <ModelGroup
                  key={group.name || `ungrouped-${groupIndex}`}
                  groupName={group.name}
                  models={group.models}
                  providerType={provider.type}
                  onEditModel={onEditModel}
                  onDeleteModel={handleDeleteModel}
                />
              ))
            )}
          </div>

          {/* 管理和添加按钮 */}
          <div className="flex gap-2 pt-2">
            <Button size="sm" className="gap-1" onClick={onManageModels}>
              <ListFilter className="h-4 w-4" />
              管理
            </Button>
            <Button variant="outline" size="sm" className="gap-1" onClick={onAddModel}>
              <Plus className="h-4 w-4" />
              添加
            </Button>
          </div>
        </div>
      </div>

      <AlertDialog
        open={!!deletingModel}
        onOpenChange={(open) => !open && setDeletingModel(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除模型</AlertDialogTitle>
            <AlertDialogDescription>
              确定要删除模型 “{deletingModel?.displayName || deletingModel?.name}” 吗？此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => {
                if (deletingModel) {
                  deleteMutation.mutate(deletingModel.ID)
                  setDeletingModel(null)
                }
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </ScrollArea>
  )
}

// 模型分组组件
interface ModelGroupProps {
  groupName: string
  models: Model[]
  providerType: string
  onEditModel: (model: Model) => void
  onDeleteModel: (model: Model) => void
}

function ModelGroup({
  groupName,
  models,
  providerType,
  onEditModel,
  onDeleteModel,
}: ModelGroupProps) {
  const [isOpen, setIsOpen] = useState(true)

  // 没有分组名称时，直接显示模型列表
  if (!groupName) {
    return (
      <div className="space-y-1">
        {models.map((model) => (
          <ModelItem
            key={model.ID}
            model={model}
            providerType={providerType}
            onEdit={() => onEditModel(model)}
            onDelete={() => onDeleteModel(model)}
          />
        ))}
      </div>
    )
  }

  return (
    <Collapsible open={isOpen} onOpenChange={setIsOpen}>
      <CollapsibleTrigger className="flex items-center gap-2 w-full px-2 py-1.5 text-sm font-medium text-muted-foreground hover:text-foreground hover:bg-muted/50 rounded-md transition-colors">
        <ChevronDown
          className={cn(
            'h-4 w-4 transition-transform',
            !isOpen && '-rotate-90'
          )}
        />
        <span>{groupName}</span>
        <span className="text-xs bg-muted px-1.5 py-0.5 rounded ml-auto">
          {models.length}
        </span>
      </CollapsibleTrigger>
      <CollapsibleContent className="pl-2 space-y-1">
        {models.map((model) => (
          <ModelItem
            key={model.ID}
            model={model}
            providerType={providerType}
            onEdit={() => onEditModel(model)}
            onDelete={() => onDeleteModel(model)}
          />
        ))}
      </CollapsibleContent>
    </Collapsible>
  )
}

// 模型项组件
interface ModelItemProps {
  model: Model
  providerType: string
  onEdit: () => void
  onDelete: () => void
}

function ModelItem({ model, providerType, onEdit, onDelete }: ModelItemProps) {
  const [testing, setTesting] = useState(false)
  const handleTest = async () => {
    setTesting(true)
    try {
      const r = await testModel(model.ID)
      const label = model.displayName || model.name
      if (r.success) {
        toast.success(`${label} 可用 · ${r.latency}ms`)
      } else {
        toast.error(`${label} 不可用：${r.error || '未知错误'}`)
      }
    } catch (e) {
      toast.error(getErrorMessage(e, '测试失败'))
    } finally {
      setTesting(false)
    }
  }
  return (
    <div className="flex items-center gap-3 px-3 py-2 rounded-lg hover:bg-muted/30 transition-colors group">
      {/* Provider Logo */}
      <ProviderAvatar provider={providerType} size="sm" />

      {/* 模型名称 */}
      <span className="flex-1 text-sm font-medium truncate">
        {model.displayName || model.name}
      </span>

      {/* 能力图标 */}
      <div className="flex items-center gap-1">
        {model.vision && (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger>
                <Eye className="h-4 w-4 text-primary" />
              </TooltipTrigger>
              <TooltipContent>视觉</TooltipContent>
            </Tooltip>
          </TooltipProvider>
        )}
        {model.webSearch && (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger>
                <Globe className="h-4 w-4 text-green-500" />
              </TooltipTrigger>
              <TooltipContent>联网</TooltipContent>
            </Tooltip>
          </TooltipProvider>
        )}
        {model.functionCall && (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger>
                <Wrench className="h-4 w-4 text-orange-500" />
              </TooltipTrigger>
              <TooltipContent>工具调用</TooltipContent>
            </Tooltip>
          </TooltipProvider>
        )}
        {model.reasoning && (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger>
                <Sparkles className="h-4 w-4 text-primary" />
              </TooltipTrigger>
              <TooltipContent>推理</TooltipContent>
            </Tooltip>
          </TooltipProvider>
        )}
      </div>

      {/* 操作按钮 */}
      <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-6 w-6" onClick={handleTest} disabled={testing}>
                {testing ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Activity className="h-3.5 w-3.5" />
                )}
              </Button>
            </TooltipTrigger>
            <TooltipContent>测试可用性</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-6 w-6" onClick={onEdit}>
                <Settings2 className="h-3.5 w-3.5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>设置</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="ghost" size="icon" className="h-6 w-6" onClick={onDelete}>
                <Minus className="h-3.5 w-3.5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>移除</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
    </div>
  )
}
