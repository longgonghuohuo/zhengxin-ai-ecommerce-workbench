/**
 * 模型表单组件
 * 分步骤：1. 选择 Provider → 2. 配置模型
 */
import React, { useEffect, useState, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { cn } from '@/lib/utils'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  FormDescription,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import {
  Key,
  Image,
  Video,
  Server,
  ArrowUpDown,
  Bot,
  Database,
  ChevronLeft,
  ChevronDown,
  Check,
  ExternalLink,
  Sparkles,
  Settings2,
} from 'lucide-react'
import type {
  ModelManager,
  CreateModelManagerRequest,
  UpdateModelManagerRequest,
} from '../types'
import { MODEL_TYPES } from '../types'
import { SYSTEM_PROVIDERS, type ProviderConfig } from '../config/providers'
import type { ModelType } from '../config/provider-data'
import { ProviderAvatar } from './provider-avatar'

// 表单验证 schema
const formSchema = z.object({
  name: z.string().min(1, '模型名称不能为空').max(100, '模型名称最多100个字符'),
  status: z.boolean(),
  baseUrl: z.string().min(1, '基本地址不能为空'),
  modelType: z.enum(
    ['llm', 'embedding', 'rerank', 'image', 'video', 'music', 'asr', 'voice', 'digital_human'],
    {
      required_error: '请选择模型类型',
    },
  ),
  apiKey: z.string().optional(),
  displayName: z.string().min(1, '展示名称不能为空').max(100, '展示名称最多100个字符'),
  provider: z.string().min(1, '模型提供商不能为空').max(50, '模型提供商最多50个字符'),
  multiplier: z.number().min(0, '倍率不能小于0').max(100, '倍率不能大于100'),
})

type FormData = z.infer<typeof formSchema>

interface ModelFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  mode: 'create' | 'edit'
  initialData?: Partial<ModelManager> | null
  onSubmit: (data: CreateModelManagerRequest | UpdateModelManagerRequest) => void
  loading?: boolean
}

export function ModelForm({
  open,
  onOpenChange,
  mode,
  initialData,
  onSubmit,
  loading = false,
}: ModelFormProps) {
  // 当前步骤：select-provider | configure-model
  const [step, setStep] = useState<'select-provider' | 'configure-model'>(
    mode === 'edit' ? 'configure-model' : 'select-provider'
  )
  // 选中的 Provider
  const [selectedProvider, setSelectedProvider] = useState<ProviderConfig | null>(null)
  // 模型名称下拉是否打开
  const [modelNameOpen, setModelNameOpen] = useState(false)

  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      status: true,
      baseUrl: '',
      modelType: 'llm',
      apiKey: '',
      displayName: '',
      provider: '',
      multiplier: 1,
    },
  })

  const modelType = form.watch('modelType')

  // 当前 Provider 的推荐模型列表（按类型过滤）
  const recommendedModels = useMemo(() => {
    if (!selectedProvider?.models) return []
    return selectedProvider.models.filter((m) => m.type === modelType)
  }, [selectedProvider, modelType])

  // 重置表单状态
  useEffect(() => {
    if (!open) {
      // 对话框关闭时重置
      if (mode === 'create') {
        setStep('select-provider')
        setSelectedProvider(null)
      }
    }
  }, [open, mode])

  // 初始化表单数据
  useEffect(() => {
    if (initialData && mode === 'edit') {
      // 编辑模式：直接进入配置步骤
      setStep('configure-model')

      // 尝试匹配 Provider
      const matchedProvider = SYSTEM_PROVIDERS.find(
        (p) =>
          p.name.toLowerCase() === initialData.provider?.toLowerCase() ||
          p.id === initialData.provider?.toLowerCase()
      )
      setSelectedProvider(matchedProvider || null)

      form.reset({
        name: initialData.name || '',
        status: initialData.status ?? true,
        baseUrl: initialData.baseUrl || '',
        modelType: initialData.modelType || 'llm',
        apiKey: initialData.apiKey || '',
        displayName: initialData.displayName || '',
        provider: initialData.provider || '',
        multiplier: initialData.multiplier ?? 1,
      })
    } else if (mode === 'create' && initialData?.provider) {
      // 创建模式但有预设 Provider
      const matchedProvider = SYSTEM_PROVIDERS.find(
        (p) =>
          p.name.toLowerCase() === initialData.provider?.toLowerCase() ||
          p.id === initialData.provider?.toLowerCase()
      )
      if (matchedProvider) {
        handleSelectProvider(matchedProvider)
      }
    }
  }, [initialData, mode, form, open])

  // 选择 Provider
  const handleSelectProvider = (provider: ProviderConfig) => {
    setSelectedProvider(provider)
    setStep('configure-model')

    // 自动填充表单
    form.setValue('provider', provider.name)
    form.setValue('baseUrl', provider.apiHost)
    form.setValue('modelType', 'llm')
    form.setValue('status', true)
    form.setValue('multiplier', 1)
  }

  // 选择推荐模型
  const handleSelectRecommendedModel = (model: {
    id: string
    name: string
    type: ModelType
  }) => {
    form.setValue('name', model.id)
    form.setValue('displayName', model.name)
    form.setValue('modelType', model.type)
    setModelNameOpen(false)
  }

  // 返回选择 Provider
  const handleBackToSelectProvider = () => {
    setStep('select-provider')
    form.reset()
  }

  // 提交表单
  const handleSubmit = (data: FormData) => {
    if (mode === 'edit' && initialData?.ID) {
      onSubmit({
        ...data,
        ID: initialData.ID,
      } as UpdateModelManagerRequest)
    } else {
      onSubmit(data as CreateModelManagerRequest)
    }
  }

  // 取消
  const handleCancel = () => {
    onOpenChange(false)
    form.reset()
    setStep('select-provider')
    setSelectedProvider(null)
  }

  // 获取图标
  const getIcon = (iconName: string) => {
    const icons: Record<string, React.ReactNode> = {
      Image: <Image className="h-4 w-4" />,
      Video: <Video className="h-4 w-4" />,
      Bot: <Bot className="h-4 w-4" />,
      Database: <Database className="h-4 w-4" />,
      ArrowUpDown: <ArrowUpDown className="h-4 w-4" />,
    }
    return icons[iconName] || null
  }

  // ==================== 第一步：选择 Provider ====================
  if (step === 'select-provider') {
    return (
      <div className="space-y-6">
        <div className="text-center">
          <h3 className="text-lg font-semibold mb-2">选择模型服务商</h3>
          <p className="text-sm text-muted-foreground">
            选择一个服务商开始配置，或添加自定义服务商
          </p>
        </div>

        {/* Provider 网格 */}
        <ScrollArea className="h-[400px] pr-4">
          <div className="grid grid-cols-3 gap-3">
            {SYSTEM_PROVIDERS.map((provider) => (
              <button
                key={provider.id}
                type="button"
                onClick={() => handleSelectProvider(provider)}
                className={cn(
                  'flex flex-col items-center gap-2 p-4 rounded-lg border-2 transition-all',
                  'hover:border-primary hover:bg-accent',
                  'focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2'
                )}
              >
                <ProviderAvatar provider={provider.id} size="lg" />
                <span className="text-sm font-medium">{provider.name}</span>
                {provider.models && provider.models.length > 0 && (
                  <span className="text-xs text-muted-foreground">
                    {provider.models.length} 个推荐模型
                  </span>
                )}
              </button>
            ))}

            {/* 自定义 Provider */}
            <button
              type="button"
              onClick={() => {
                setSelectedProvider(null)
                setStep('configure-model')
              }}
              className={cn(
                'flex flex-col items-center justify-center gap-2 p-4 rounded-lg border-2 border-dashed transition-all',
                'hover:border-primary hover:bg-accent',
                'focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2'
              )}
            >
              <div className="w-10 h-10 rounded-full bg-muted flex items-center justify-center">
                <Settings2 className="h-5 w-5 text-muted-foreground" />
              </div>
              <span className="text-sm font-medium">自定义服务商</span>
            </button>
          </div>
        </ScrollArea>

        {/* 底部按钮 */}
        <div className="flex justify-end">
          <Button variant="outline" onClick={handleCancel}>
            取消
          </Button>
        </div>
      </div>
    )
  }

  // ==================== 第二步：配置模型 ====================
  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        {/* 返回按钮和 Provider 信息 */}
        {mode === 'create' && (
          <div className="flex items-center gap-4">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={handleBackToSelectProvider}
              className="gap-1"
            >
              <ChevronLeft className="h-4 w-4" />
              返回
            </Button>

            {selectedProvider && (
              <div className="flex items-center gap-2">
                <ProviderAvatar provider={selectedProvider.id} size="sm" />
                <span className="font-medium">{selectedProvider.name}</span>
                {selectedProvider.websites?.apiKey && (
                  <a
                    href={selectedProvider.websites.apiKey}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-xs text-primary hover:underline flex items-center gap-1"
                  >
                    获取 API Key
                    <ExternalLink className="h-3 w-3" />
                  </a>
                )}
              </div>
            )}
          </div>
        )}

        {/* 模型名称（带推荐列表） */}
        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-base flex items-center gap-2">
              <Sparkles className="h-4 w-4" />
              模型信息
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            {/* 模型名称 - 支持从推荐列表选择或手动输入 */}
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem className="flex flex-col">
                  <FormLabel>模型名称 *</FormLabel>
                  {recommendedModels.length > 0 ? (
                    <Popover open={modelNameOpen} onOpenChange={setModelNameOpen}>
                      <PopoverTrigger asChild>
                        <FormControl>
                          <Button
                            variant="outline"
                            role="combobox"
                            className={cn(
                              'w-full justify-between font-normal',
                              !field.value && 'text-muted-foreground'
                            )}
                          >
                            {field.value || '选择或输入模型名称'}
                            <ChevronDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                          </Button>
                        </FormControl>
                      </PopoverTrigger>
                      <PopoverContent className="w-[400px] p-0" align="start">
                        <Command>
                          <CommandInput
                            placeholder="搜索或输入模型名称..."
                            value={field.value}
                            onValueChange={(value) => {
                              field.onChange(value)
                              // 同步更新 displayName
                              const matched = recommendedModels.find((m) => m.id === value)
                              if (matched) {
                                form.setValue('displayName', matched.name)
                              }
                            }}
                          />
                          <CommandList>
                            <CommandEmpty>
                              <div className="py-2 text-center">
                                <p className="text-sm text-muted-foreground">未找到匹配的模型</p>
                                <p className="text-xs text-muted-foreground mt-1">
                                  按回车使用当前输入
                                </p>
                              </div>
                            </CommandEmpty>
                            <CommandGroup heading="推荐模型">
                              {recommendedModels.map((model) => (
                                <CommandItem
                                  key={model.id}
                                  value={model.id}
                                  onSelect={() => handleSelectRecommendedModel(model)}
                                >
                                  <Check
                                    className={cn(
                                      'mr-2 h-4 w-4',
                                      field.value === model.id ? 'opacity-100' : 'opacity-0'
                                    )}
                                  />
                                  <div className="flex flex-col">
                                    <span className="font-medium">{model.id}</span>
                                    <span className="text-xs text-muted-foreground">
                                      {model.name}
                                    </span>
                                  </div>
                                  <Badge variant="outline" className="ml-auto text-xs">
                                    {model.type}
                                  </Badge>
                                </CommandItem>
                              ))}
                            </CommandGroup>
                          </CommandList>
                        </Command>
                      </PopoverContent>
                    </Popover>
                  ) : (
                    <FormControl>
                      <Input placeholder="请输入模型名称，如 gpt-4o" {...field} />
                    </FormControl>
                  )}
                  <FormDescription>模型的唯一标识符，用于 API 调用</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-2 gap-4">
              {/* 展示名称 */}
              <FormField
                control={form.control}
                name="displayName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>展示名称 *</FormLabel>
                    <FormControl>
                      <Input placeholder="用户可见的名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 模型类型 */}
              <FormField
                control={form.control}
                name="modelType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>模型类型 *</FormLabel>
                    <Select onValueChange={field.onChange} value={field.value}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择模型类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {MODEL_TYPES.map((type) => (
                          <SelectItem key={type.value} value={type.value}>
                            <div className="flex items-center">
                              {getIcon(type.icon)}
                              <span className="ml-2">{type.label}</span>
                            </div>
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* 状态和倍率 */}
            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between rounded-lg border p-3">
                    <div className="space-y-0.5">
                      <FormLabel>启用状态</FormLabel>
                    </div>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="multiplier"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>计费倍率</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        step="0.01"
                        min="0"
                        max="100"
                        {...field}
                        onChange={(e) => field.onChange(parseFloat(e.target.value) || 1)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </CardContent>
        </Card>

        {/* API 配置 */}
        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-base flex items-center gap-2">
              <Server className="h-4 w-4" />
              API 配置
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            {/* Provider 名称（隐藏或只在自定义时显示） */}
            {!selectedProvider && (
              <FormField
                control={form.control}
                name="provider"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>服务商名称 *</FormLabel>
                    <FormControl>
                      <Input placeholder="如 OpenAI, Anthropic" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* API 地址 */}
            <FormField
              control={form.control}
              name="baseUrl"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>API 地址 *</FormLabel>
                  <FormControl>
                    <Input placeholder="https://api.openai.com/v1" {...field} />
                  </FormControl>
                  <FormDescription>模型 API 的基础地址</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* API Key */}
            <FormField
              control={form.control}
              name="apiKey"
              render={({ field }) => (
                <FormItem>
                  <FormLabel className="flex items-center gap-1">
                    <Key className="h-4 w-4" />
                    API Key
                  </FormLabel>
                  <FormControl>
                    <Input type="password" placeholder="sk-..." {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </CardContent>
        </Card>

        {/* 底部按钮 */}
        <div className="flex justify-end gap-2 pt-4">
          <Button type="button" variant="outline" onClick={handleCancel} disabled={loading}>
            取消
          </Button>
          <Button type="submit" disabled={loading}>
            {loading ? '保存中...' : mode === 'create' ? '添加模型' : '保存修改'}
          </Button>
        </div>
      </form>
    </Form>
  )
}
