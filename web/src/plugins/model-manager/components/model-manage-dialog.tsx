/**
 * 模型管理弹窗 (新版)
 * 支持批量勾选推荐模型快速启用
 */
import { useState, useEffect, useMemo } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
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
import { Plus, Trash2, Search, Eye, Globe, Wrench, Sparkles } from 'lucide-react'
import { getModelList, createModel, deleteModel } from '../api'
import { getProviderConfig, type RecommendedModel } from '../config/providers'
import type {
  ModelProvider,
  Model,
  ModelType,
} from '../types'
import { MODEL_TYPE_OPTIONS } from '../types'

interface ModelManageDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  provider: ModelProvider
  /** 锁定到某模型类型(媒体/嵌入页)：只显示该类型推荐模型，自定义也固定该类型 */
  modelType?: ModelType
}

export function ModelManageDialog({
  open,
  onOpenChange,
  provider,
  modelType,
}: ModelManageDialogProps) {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [activeTab, setActiveTab] = useState<ModelType | 'all'>('all')
  const [removingModel, setRemovingModel] = useState<Model | null>(null)

  // 自定义模型表单
  const [customModel, setCustomModel] = useState({
    name: '',
    displayName: '',
    modelType: (modelType ?? 'llm') as ModelType,
  })

  // 获取已添加的模型列表
  const { data: modelData, isLoading } = useQuery({
    queryKey: ['models', provider.ID],
    queryFn: () => getModelList({ providerId: provider.ID, page: 1, pageSize: 100 }),
    enabled: open,
  })

  const existingModels = modelData?.list || []
  const existingModelNames = new Set(existingModels.map((m) => m.name))

  // 获取推荐模型(锁定类型时只取该类型)
  const providerConfig = getProviderConfig(provider.type)
  const recommendedModels = (providerConfig?.models || []).filter(
    (m) => !modelType || m.type === modelType
  )

  // 按类型分组推荐模型
  const modelsByType = useMemo(() => {
    const groups: Record<string, typeof recommendedModels> = {
      all: recommendedModels,
      llm: [],
      embedding: [],
      rerank: [],
      image: [],
      video: [],
    }
    recommendedModels.forEach((m) => {
      if (groups[m.type]) {
        groups[m.type].push(m)
      }
    })
    return groups
  }, [recommendedModels])

  // 过滤显示的模型
  const filteredModels = useMemo(() => {
    let models = activeTab === 'all' ? modelsByType.all : modelsByType[activeTab] || []
    if (search) {
      const lower = search.toLowerCase()
      models = models.filter(
        (m) => m.id.toLowerCase().includes(lower) || m.name.toLowerCase().includes(lower)
      )
    }
    return models
  }, [modelsByType, activeTab, search])

  // 批量创建模型
  const createMutation = useMutation({
    mutationFn: createModel,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
    },
  })

  // 删除模型
  const deleteMutation = useMutation({
    mutationFn: deleteModel,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
    },
  })

  // 处理勾选/取消勾选模型
  const handleToggleModel = async (model: RecommendedModel) => {
    const existing = existingModels.find((m) => m.name === model.id)

    if (existing) {
      // 已存在，删除
      try {
        await deleteMutation.mutateAsync(existing.ID)
        toast.success(`已移除 ${model.name}`)
      } catch (error: any) {
        toast.error(error?.message || '移除失败')
      }
    } else {
      // 不存在，创建（包含能力字段）
      try {
        await createMutation.mutateAsync({
          providerId: provider.ID,
          name: model.id,
          displayName: model.name,
          modelType: model.type as ModelType,
          status: true,
          vision: model.vision ?? false,
          webSearch: model.webSearch ?? false,
          functionCall: model.functionCall ?? false,
          reasoning: model.reasoning ?? false,
        })
        toast.success(`已添加 ${model.name}`)
      } catch (error: any) {
        toast.error(error?.message || '添加失败')
      }
    }
  }

  // 处理添加自定义模型
  const handleAddCustomModel = async () => {
    if (!customModel.name.trim()) {
      toast.error('请输入模型名称')
      return
    }
    if (existingModelNames.has(customModel.name.trim())) {
      toast.error('该模型已存在')
      return
    }

    try {
      await createMutation.mutateAsync({
        providerId: provider.ID,
        name: customModel.name.trim(),
        displayName: customModel.displayName.trim() || undefined,
        modelType: customModel.modelType,
        status: true,
      })
      toast.success('添加成功')
      setCustomModel({ name: '', displayName: '', modelType: (modelType ?? 'llm') as ModelType })
    } catch (error: any) {
      toast.error(error?.message || '添加失败')
    }
  }

  // 全选/全不选当前过滤的模型
  const handleSelectAll = async (checked: boolean) => {
    const modelsToToggle = filteredModels.filter((m) => {
      const exists = existingModelNames.has(m.id)
      return checked ? !exists : exists
    })

    for (const model of modelsToToggle) {
      await handleToggleModel(model)
    }
  }

  // 计算选中数量
  const selectedCount = filteredModels.filter((m) => existingModelNames.has(m.id)).length
  const isAllSelected = filteredModels.length > 0 && selectedCount === filteredModels.length
  const isPartialSelected = selectedCount > 0 && selectedCount < filteredModels.length

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-2xl max-h-[85vh] flex flex-col">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            模型管理 - {provider.name}
            <Badge variant="secondary">{existingModels.length} 个已添加</Badge>
          </DialogTitle>
        </DialogHeader>

        <div className="flex-1 overflow-hidden flex flex-col gap-4">
          {/* 推荐模型区域 */}
          {recommendedModels.length > 0 && (
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <Label className="text-sm font-medium">推荐模型</Label>
                <div className="relative w-48">
                  <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                  <Input
                    placeholder="搜索模型..."
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="pl-8 h-8"
                  />
                </div>
              </div>

              {/* 类型 Tabs */}
              <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as ModelType | 'all')}>
                <div className="flex items-center justify-between">
                  {/* 锁定类型(媒体/嵌入页)时只有一种类型，不显示类型切换 */}
                  {modelType ? (
                    <span className="text-sm font-medium text-muted-foreground">
                      推荐模型 ({modelsByType.all.length})
                    </span>
                  ) : (
                  <TabsList className="h-8">
                    <TabsTrigger value="all" className="text-xs px-3 h-6">
                      全部 ({modelsByType.all.length})
                    </TabsTrigger>
                    {modelsByType.llm.length > 0 && (
                      <TabsTrigger value="llm" className="text-xs px-3 h-6">
                        LLM ({modelsByType.llm.length})
                      </TabsTrigger>
                    )}
                    {modelsByType.embedding.length > 0 && (
                      <TabsTrigger value="embedding" className="text-xs px-3 h-6">
                        Embedding ({modelsByType.embedding.length})
                      </TabsTrigger>
                    )}
                    {modelsByType.image.length > 0 && (
                      <TabsTrigger value="image" className="text-xs px-3 h-6">
                        Image ({modelsByType.image.length})
                      </TabsTrigger>
                    )}
                  </TabsList>
                  )}

                  {/* 全选 */}
                  <div className="flex items-center gap-2">
                    <Checkbox
                      checked={isAllSelected}
                      // @ts-ignore
                      indeterminate={isPartialSelected}
                      onCheckedChange={handleSelectAll}
                      disabled={createMutation.isPending || deleteMutation.isPending}
                    />
                    <span className="text-xs text-muted-foreground">
                      全选 ({selectedCount}/{filteredModels.length})
                    </span>
                  </div>
                </div>

                <TabsContent value={activeTab} className="mt-2">
                  <ScrollArea className="h-[200px] border rounded-lg">
                    <div className="p-2 grid grid-cols-2 gap-1">
                      {filteredModels.length === 0 ? (
                        <div className="col-span-2 py-8 text-center text-sm text-muted-foreground">
                          {search ? '未找到匹配的模型' : '暂无推荐模型'}
                        </div>
                      ) : (
                        filteredModels.map((model) => {
                          const isSelected = existingModelNames.has(model.id)
                          const isLoading =
                            (createMutation.isPending || deleteMutation.isPending) &&
                            (createMutation.variables?.name === model.id ||
                              existingModels.find((m) => m.name === model.id)?.ID ===
                                deleteMutation.variables)

                          return (
                            <label
                              key={model.id}
                              className={cn(
                                'flex items-center gap-2 px-3 py-2 rounded-md cursor-pointer transition-colors',
                                'hover:bg-accent',
                                isSelected && 'bg-primary/5',
                                isLoading && 'opacity-50 pointer-events-none'
                              )}
                            >
                              <Checkbox
                                checked={isSelected}
                                onCheckedChange={() => handleToggleModel(model)}
                                disabled={isLoading}
                              />
                              <div className="flex-1 min-w-0">
                                <p className="text-sm font-medium truncate">{model.name}</p>
                                <p className="text-xs text-muted-foreground truncate">{model.id}</p>
                              </div>
                              {/* 能力图标 */}
                              <div className="flex items-center gap-0.5 shrink-0">
                                {model.vision && <Eye className="h-3 w-3 text-primary" />}
                                {model.webSearch && <Globe className="h-3 w-3 text-green-500" />}
                                {model.functionCall && <Wrench className="h-3 w-3 text-orange-500" />}
                                {model.reasoning && <Sparkles className="h-3 w-3 text-primary" />}
                              </div>
                              <Badge variant="outline" className="text-[10px] shrink-0">
                                {model.type}
                              </Badge>
                            </label>
                          )
                        })
                      )}
                    </div>
                  </ScrollArea>
                </TabsContent>
              </Tabs>
            </div>
          )}

          <Separator />

          {/* 自定义模型 */}
          <div className="space-y-3">
            <Label className="text-sm font-medium">添加自定义模型</Label>
            <div className="flex gap-2">
              <Input
                placeholder="模型名称 (如 gpt-4o)"
                value={customModel.name}
                onChange={(e) => setCustomModel({ ...customModel, name: e.target.value })}
                className="flex-1"
              />
              <Input
                placeholder="展示名称 (可选)"
                value={customModel.displayName}
                onChange={(e) => setCustomModel({ ...customModel, displayName: e.target.value })}
                className="flex-1"
              />
              {/* 锁定类型(媒体/嵌入页)时不显示类型选择，固定为页面类型 */}
              {!modelType && (
                <Select
                  value={customModel.modelType}
                  onValueChange={(v) => setCustomModel({ ...customModel, modelType: v as ModelType })}
                >
                  <SelectTrigger className="w-32">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {MODEL_TYPE_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.value.toUpperCase()}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
              <Button
                onClick={handleAddCustomModel}
                disabled={createMutation.isPending || !customModel.name.trim()}
              >
                <Plus className="h-4 w-4" />
              </Button>
            </div>
          </div>

          {/* 已添加的模型列表 */}
          {existingModels.length > 0 && (
            <div className="space-y-2">
              <Label className="text-sm font-medium">
                已添加的模型 ({existingModels.length})
              </Label>
              <ScrollArea className="h-[150px] border rounded-lg">
                <div className="p-2 space-y-1">
                  {existingModels.map((model) => (
                    <div
                      key={model.ID}
                      className="flex items-center justify-between px-3 py-2 rounded-md bg-muted/30"
                    >
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium truncate">
                          {model.displayName || model.name}
                        </p>
                        {model.displayName && (
                          <p className="text-xs text-muted-foreground truncate">{model.name}</p>
                        )}
                      </div>
                      <div className="flex items-center gap-2">
                        <Badge variant="outline" className="text-[10px]">
                          {model.modelType}
                        </Badge>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-6 w-6"
                          onClick={() => setRemovingModel(model)}
                        >
                          <Trash2 className="h-3.5 w-3.5 text-destructive" />
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              </ScrollArea>
            </div>
          )}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            关闭
          </Button>
        </DialogFooter>
      </DialogContent>

      <AlertDialog
        open={!!removingModel}
        onOpenChange={(open) => !open && setRemovingModel(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>移除模型</AlertDialogTitle>
            <AlertDialogDescription>
              确定要移除 “{removingModel?.displayName || removingModel?.name}” 吗？此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => {
                if (removingModel) {
                  deleteMutation.mutate(removingModel.ID)
                  setRemovingModel(null)
                }
              }}
            >
              移除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  )
}
