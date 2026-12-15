/**
 * 模型管理页面 (新架构)
 * 左侧 Provider 列表 + 右侧 Provider 详情
 */
import { useState, useMemo } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { ProviderListSidebar, type SpecialSelection } from '../components/provider-list-sidebar'
import { ProviderDetailPanel } from '../components/provider-detail-panel'
import { ProviderFormDialog } from '../components/provider-form-dialog'
import { ModelManageDialog } from '../components/model-manage-dialog'
import { ModelFormDialog } from '../components/model-form-dialog'
import { DefaultConfigPanel } from '../components/default-config-panel'
import { OcrPlayground } from '../components/ocr-playground'
import { ScanText } from 'lucide-react'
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
import {
  getProviderList,
  createProvider,
  updateProvider,
  deleteProvider,
  getAllModels,
} from '../api'
import type {
  ModelProvider,
  Model,
  CreateProviderRequest,
  UpdateProviderRequest,
} from '../types'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

type PageModelType =
  | 'llm'
  | 'embedding'
  | 'rerank'
  | 'image'
  | 'video'
  | 'music'
  | 'asr'
  | 'voice'
  | 'digital_human'
  | 'search'
  | 'doc_parse'
  | 'ocr'

// 各模态允许展示的服务商类型(null=全部)。图片/视频/音乐/嵌入只列能做该能力的平台。
// 对话、嵌入、图片和图片识别统一经 MuskLove AI 接入，后端同样会拒绝其他服务商。
const RELAY_ONLY_TYPES = ['muskloveai']
const RELAY_ONLY_MODALITIES: PageModelType[] = ['llm', 'embedding', 'image', 'ocr']

const MODALITY_PROVIDER_TYPES: Record<PageModelType, string[] | null> = {
  llm: RELAY_ONLY_TYPES,
  rerank: ['zhipu', 'siliconflow', 'volcengine_rerank'],
  embedding: RELAY_ONLY_TYPES,
  image: RELAY_ONLY_TYPES,
  video: ['volcengine', 'kie', 'grok', 'metaso_h3'],
  music: ['kie', 'suno'],
  asr: ['volcengine_asr'],
  // 语音生成（TTS，当前供应商 MiniMax）
  voice: ['minimax'],
  // 数字人（当前供应商飞天=skyhuman，仅凭证管理，无可选模型）
  digital_human: ['skyhuman'],
  // AI 搜索（联网搜索引擎：知乎 / 博查 / Brave / Tavily），供 agent web_search 工具按启用项分发
  search: ['zhihu', 'bocha', 'brave', 'tavily'],
  // 文档解析（PDF/扫描件转 Markdown）：知识库导入用，按页计费
  doc_parse: ['volcengine_docparse', 'aliyun_docmind', 'textin'],
  // 图片识别（OCR：图片转文字/Markdown）：走 OpenAI 兼容 chat/completions + image_url
  ocr: RELAY_ONLY_TYPES,
}

// 大语言模型页面不展示纯语音/媒体/数字人/搜索/文档解析平台
// (火山语音识别=ASR、Suno/KIE=音乐视频、飞天=数字人、知乎/博查=搜索、火山文档解析/阿里云文档智能/TextIn=文档解析)
const LLM_EXCLUDED_TYPES = [
  'volcengine_asr',
  'volcengine_rerank',
  'suno',
  'kie',
  'skyhuman',
  'zhihu',
  'bocha',
  'brave',
  'tavily',
  'volcengine_docparse',
  'aliyun_docmind',
  'textin',
]

const isPreferredProvider = (provider: ModelProvider) =>
  provider.isSystem && provider.type === 'muskloveai'

export default function ModelManagerPageNew({ modelType = 'llm' }: { modelType?: PageModelType } = {}) {
  const queryClient = useQueryClient()

  // 当前选中的 Provider
  const [selectedProviderId, setSelectedProviderId] = useState<number | null>(null)
  // 特殊选择（如默认配置）
  const [specialSelection, setSpecialSelection] = useState<SpecialSelection | null>(null)
  // Provider 表单弹窗
  const [providerFormOpen, setProviderFormOpen] = useState(false)
  const [editingProvider, setEditingProvider] = useState<ModelProvider | null>(null)
  // 模型管理弹窗
  const [modelManageOpen, setModelManageOpen] = useState(false)
  // 模型表单弹窗
  const [modelFormOpen, setModelFormOpen] = useState(false)
  const [editingModel, setEditingModel] = useState<Model | null>(null)
  const [deletingProvider, setDeletingProvider] = useState<ModelProvider | null>(null)

  // 获取 Provider 列表
  const { data: providerData, isLoading } = useQuery({
    queryKey: ['providers'],
    queryFn: () => getProviderList({ page: 1, pageSize: 100 }),
  })

  // 当前模态下「已启用」的模型(只返回启用项)，用于左侧 ON/OFF 徽章按模态显示
  const { data: enabledModels = [] } = useQuery({
    queryKey: ['all-models', modelType],
    queryFn: () => getAllModels(modelType),
  })
  const enabledProviderIds = useMemo(
    () => new Set(enabledModels.map((m) => m.providerId)),
    [enabledModels]
  )
  // 凭证型模态(语音生成/数字人)没有可选模型，ON/OFF 徽章应反映「服务商是否启用」而非「是否有启用模型」，
  // 否则已配置好的服务商也显示 OFF。传 undefined 让徽章回退到 provider.status。
  const isCredentialOnlyModality = modelType === 'voice' || modelType === 'digital_human'

  // 各模态只展示能提供该能力的服务商类型（图片/视频/嵌入不应出现 Groq/Ollama 等纯 LLM 平台）
  const allowedTypes = MODALITY_PROVIDER_TYPES[modelType]
  const providers = (providerData?.list || [])
    .filter((p) => !allowedTypes || allowedTypes.includes(p.type))
    .filter((p) => modelType !== 'llm' || !LLM_EXCLUDED_TYPES.includes(p.type))
    .sort((a, b) => Number(isPreferredProvider(b)) - Number(isPreferredProvider(a)))
  // 只预选后台返回的服务商，不改变已保存的模型路由或密钥。
  const selectedProvider = selectedProviderId === null && !specialSelection
    ? providers.find(isPreferredProvider)
    : providers.find((p) => p.ID === selectedProviderId)

  // 创建 Provider
  const createMutation = useMutation({
    mutationFn: createProvider,
    onSuccess: (data) => {
      toast.success('创建成功')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      setProviderFormOpen(false)
      if (data?.ID) {
        setSelectedProviderId(data.ID)
      }
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '创建失败'))
    },
  })

  // 更新 Provider
  const updateMutation = useMutation({
    mutationFn: updateProvider,
    onSuccess: () => {
      toast.success('更新成功')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      setProviderFormOpen(false)
      setEditingProvider(null)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '更新失败'))
    },
  })

  // 删除 Provider
  const deleteMutation = useMutation({
    mutationFn: deleteProvider,
    onSuccess: () => {
      toast.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      if (selectedProviderId) {
        setSelectedProviderId(null)
      }
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '删除失败'))
    },
  })

  // 处理添加 Provider
  const handleAddProvider = () => {
    setEditingProvider(null)
    setProviderFormOpen(true)
  }

  // 处理选择 Provider
  const handleSelectProvider = (id: number) => {
    setSelectedProviderId(id)
    setSpecialSelection(null)
  }

  // 处理选择特殊项
  const handleSpecialSelect = (selection: SpecialSelection) => {
    setSpecialSelection(selection)
    setSelectedProviderId(null)
  }

  // 处理编辑 Provider (点击设置图标)
  const handleEditProvider = (provider: ModelProvider) => {
    setEditingProvider(provider)
    setProviderFormOpen(true)
  }

  // 处理删除 Provider
  const handleDeleteProvider = (provider: ModelProvider) => {
    if (provider.isSystem) {
      toast.error('系统预置服务商不允许删除')
      return
    }
    setDeletingProvider(provider)
  }

  // 处理提交 Provider 表单
  const handleSubmitProvider = (data: CreateProviderRequest | UpdateProviderRequest) => {
    if ('ID' in data) {
      updateMutation.mutate(data as UpdateProviderRequest)
    } else {
      createMutation.mutate(data as CreateProviderRequest)
    }
  }

  // 处理打开模型管理
  const handleManageModels = () => {
    setModelManageOpen(true)
  }

  // 处理添加模型
  const handleAddModel = () => {
    setEditingModel(null)
    setModelFormOpen(true)
  }

  // 处理编辑模型
  const handleEditModel = (model: Model) => {
    setEditingModel(model)
    setModelFormOpen(true)
  }

  // 模型增删弹窗默认类型：llm 页传 undefined（弹窗内默认 llm），其余按当前模态（含语音生成/数字人）。
  const dialogModelType = modelType === 'llm' ? undefined : modelType

  return (
    <div className="flex h-[calc(100vh-120px)] bg-background">
      {/* 左侧 Provider 列表 */}
      <ProviderListSidebar
        providers={providers}
        selectedId={selectedProvider?.ID ?? null}
        specialSelection={specialSelection}
        loading={isLoading}
        onSelect={handleSelectProvider}
        onSpecialSelect={handleSpecialSelect}
        onAdd={RELAY_ONLY_MODALITIES.includes(modelType) ? undefined : handleAddProvider}
        enabledProviderIds={isCredentialOnlyModality ? undefined : enabledProviderIds}
        showDefaultConfig={!isCredentialOnlyModality}
        extraSpecials={
          modelType === 'ocr'
            ? [{ key: 'ocr-playground' as const, label: '识图试用', icon: ScanText }]
            : undefined
        }
      />

      {/* 右侧详情面板 */}
      <div className="flex-1 border-l">
        {specialSelection === 'default-config' ? (
          <DefaultConfigPanel modelType={modelType} />
        ) : specialSelection === 'ocr-playground' ? (
          <OcrPlayground />
        ) : selectedProvider ? (
          <ProviderDetailPanel
            key={selectedProvider.ID}
            provider={selectedProvider}
            modelType={modelType}
            onEdit={() => handleEditProvider(selectedProvider)}
            onDelete={() => handleDeleteProvider(selectedProvider)}
            onManageModels={handleManageModels}
            onAddModel={handleAddModel}
            onEditModel={handleEditModel}
            onRefresh={() => queryClient.invalidateQueries({ queryKey: ['providers'] })}
          />
        ) : (
          <div className="flex items-center justify-center h-full text-muted-foreground">
            <div className="text-center">
              <p className="text-lg">选择一个服务商查看详情</p>
              <p className="text-sm mt-2">或点击左侧 + 添加新服务商</p>
            </div>
          </div>
        )}
      </div>

      {/* Provider 表单弹窗 */}
      <ProviderFormDialog
        open={providerFormOpen}
        onOpenChange={setProviderFormOpen}
        mode={editingProvider ? 'edit' : 'create'}
        initialData={editingProvider}
        onSubmit={handleSubmitProvider}
        loading={createMutation.isPending || updateMutation.isPending}
      />

      {/* 模型管理弹窗 */}
      {selectedProvider && (
        <ModelManageDialog
          open={modelManageOpen}
          onOpenChange={setModelManageOpen}
          provider={selectedProvider}
          modelType={dialogModelType}
        />
      )}

      {/* 模型表单弹窗 */}
      {selectedProvider && (
        <ModelFormDialog
          open={modelFormOpen}
          onOpenChange={setModelFormOpen}
          provider={selectedProvider}
          model={editingModel}
          defaultModelType={dialogModelType}
        />
      )}

      {/* 删除服务商确认 */}
      <AlertDialog
        open={!!deletingProvider}
        onOpenChange={(open) => !open && setDeletingProvider(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除服务商</AlertDialogTitle>
            <AlertDialogDescription>
              确定要删除服务商 “{deletingProvider?.name}” 吗？这将同时删除该服务商下的所有模型，且操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => {
                if (deletingProvider) {
                  deleteMutation.mutate(deletingProvider.ID)
                  setDeletingProvider(null)
                }
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
