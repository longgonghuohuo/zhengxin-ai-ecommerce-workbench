import { useDeferredValue, useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Download, FileDown, MoreHorizontal, Plus, Upload } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useHeaderExtension, usePluginHeaderExtensions } from '@/hooks/useHeaderExtensions'
import { deleteQaItem, downloadQaTemplate, exportQaCsv, getKnowledgeBase, getQaItemList } from '../api'
import {
  KnowledgeBaseSettings,
  QaCsvImportDialog,
  QaItemDetailSheet,
  QaItemFormDialog,
  QaItemTable,
  SearchWrapper,
} from '../components'

const parseTags = (value?: string) =>
  value
    ? value
        .split(',')
        .map((tag) => tag.trim())
        .filter(Boolean)
    : []

const formatAbsoluteDate = (value?: string) => {
  if (!value) {
    return '未知时间'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '未知时间'
  }

  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const formatRelativeDate = (value?: string) => {
  if (!value) {
    return '未知时间'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '未知时间'
  }

  const diffMinutes = Math.round((date.getTime() - Date.now()) / (1000 * 60))
  const absoluteMinutes = Math.abs(diffMinutes)

  if (absoluteMinutes < 1) {
    return '刚刚'
  }

  if (absoluteMinutes < 60) {
    return `${absoluteMinutes} 分钟${diffMinutes >= 0 ? '后' : '前'}`
  }

  const diffHours = Math.round(diffMinutes / 60)
  const absoluteHours = Math.abs(diffHours)
  if (absoluteHours < 24) {
    return `${absoluteHours} 小时${diffHours >= 0 ? '后' : '前'}`
  }

  const diffDays = Math.round(diffHours / 24)
  const absoluteDays = Math.abs(diffDays)
  if (absoluteDays < 30) {
    return `${absoluteDays} 天${diffDays >= 0 ? '后' : '前'}`
  }

  return formatAbsoluteDate(value)
}

const renderError = (title: string, error: unknown) => (
  <Alert variant="destructive">
    <AlertTitle>{title}</AlertTitle>
    <AlertDescription>
      {error instanceof Error ? error.message : '未知错误，请稍后重试。'}
    </AlertDescription>
  </Alert>
)

// 下划线式 quiet tab（Claude 风），与文档知识库详情保持一致
const tabTriggerClassName =
  'rounded-none border-0 border-b-2 border-transparent bg-transparent px-0 pb-2.5 pt-0 text-sm text-muted-foreground shadow-none transition-colors hover:text-foreground data-[state=active]:border-b-foreground data-[state=active]:bg-transparent data-[state=active]:text-foreground data-[state=active]:shadow-none'

/**
 * QA 知识库详情（Claude Project 风）：
 * 衬线标题 + 一行 meta + 下划线 tabs；主 CTA 只留「新增问答」，
 * 导入/导出/模板等次要操作收进 … 菜单，按需呈现。
 */
export function QaKnowledgeBaseDetail() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [searchParams, setSearchParams] = useSearchParams()
  const kbId = searchParams.get('kbId')
  const requestedTab = searchParams.get('tab')
  const requestedKeyword = searchParams.get('keyword') || ''
  const requestedPage = Math.max(1, Number.parseInt(searchParams.get('page') || '1', 10) || 1)
  const knowledgeBaseID = useMemo(() => Number(kbId || 0), [kbId])

  const [page, setPage] = useState(requestedPage)
  const [searchInput, setSearchInput] = useState(requestedKeyword)
  const [activeTab, setActiveTab] = useState('qa')
  const [editingQaItemId, setEditingQaItemId] = useState<number | undefined>()
  const [detailQaItemId, setDetailQaItemId] = useState<number | undefined>()
  const [isFormOpen, setIsFormOpen] = useState(false)
  const [isImportOpen, setIsImportOpen] = useState(false)
  const deferredKeyword = useDeferredValue(searchInput.trim())

  const {
    data: knowledgeBase,
    isLoading: isLoadingKb,
    error: kbError,
  } = useQuery({
    queryKey: ['knowledgeBase', knowledgeBaseID],
    queryFn: () => getKnowledgeBase(knowledgeBaseID),
    enabled: knowledgeBaseID > 0,
  })

  const { data: qaItemsData, isLoading: isLoadingQaItems } = useQuery({
    queryKey: ['qa-items', knowledgeBaseID, page, deferredKeyword],
    queryFn: () =>
      getQaItemList({
        knowledgeBaseID,
        page,
        pageSize: 10,
        keyword: deferredKeyword || undefined,
      }),
    enabled: knowledgeBaseID > 0,
  })

  useEffect(() => {
    if (requestedTab === 'qa' || requestedTab === 'search' || requestedTab === 'settings') {
      setActiveTab(requestedTab)
    }
  }, [requestedTab])

  useEffect(() => {
    setSearchInput(requestedKeyword)
  }, [requestedKeyword])

  useEffect(() => {
    setPage(requestedPage)
  }, [requestedPage])

  useEffect(() => {
    const nextParams = new URLSearchParams(searchParams)

    if (activeTab && activeTab !== 'qa') {
      nextParams.set('tab', activeTab)
    } else {
      nextParams.delete('tab')
    }

    if (searchInput.trim()) {
      nextParams.set('keyword', searchInput.trim())
    } else {
      nextParams.delete('keyword')
    }

    if (page > 1) {
      nextParams.set('page', String(page))
    } else {
      nextParams.delete('page')
    }

    const currentParams = searchParams.toString()
    const nextParamsString = nextParams.toString()
    if (nextParamsString !== currentParams) {
      setSearchParams(nextParams, { replace: true })
    }
  }, [activeTab, page, searchInput, searchParams, setSearchParams])

  usePluginHeaderExtensions('knowledge')
  useHeaderExtension({
    id: 'qa-kb-detail-back',
    pluginId: 'knowledge',
    position: 'left',
    priority: 1,
    component: (
      <Button variant="ghost" size="sm" onClick={() => navigate('/knowledge/qa/list')}>
        返回
      </Button>
    ),
  })

  const refreshQaItems = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['qa-items', knowledgeBaseID] }),
      queryClient.invalidateQueries({ queryKey: ['qa-item'] }),
      queryClient.invalidateQueries({ queryKey: ['knowledgeBase', knowledgeBaseID] }),
      queryClient.invalidateQueries({ queryKey: ['qa-knowledge-base-list'] }),
    ])
  }

  const handleDelete = async (qaItemId: number) => {
    const confirmed = await confirm({
      title: '确认删除 QA 问答',
      description: '删除后该问答及其相似问都会移除，且无法恢复。',
      confirmText: '确认删除',
      cancelText: '取消',
      variant: 'destructive',
    })

    if (!confirmed) {
      return
    }

    try {
      await deleteQaItem(qaItemId)
      toast.success('QA问答删除成功')
      await refreshQaItems()
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : 'QA问答删除失败')
    }
  }

  const handleDownloadTemplate = async () => {
    try {
      await downloadQaTemplate()
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : '下载模板失败')
    }
  }

  const handleExportQaCsv = async () => {
    try {
      await exportQaCsv(knowledgeBaseID)
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : '导出问答失败')
    }
  }

  const openCreateForm = () => {
    setActiveTab('qa')
    setEditingQaItemId(undefined)
    setIsFormOpen(true)
  }

  const tags = parseTags(knowledgeBase?.tags)
  const qaItemTotal = qaItemsData?.total || 0

  if (!knowledgeBaseID) {
    return (
      <Alert variant="destructive" className="m-6">
        <AlertTitle>缺少知识库 ID</AlertTitle>
        <AlertDescription>无法打开 QA 知识库详情页。</AlertDescription>
      </Alert>
    )
  }

  return (
    <div className="w-full">
      {isLoadingKb ? (
        <div className="pt-6">
          <Skeleton className="h-9 w-64" />
          <Skeleton className="mt-3 h-4 w-96" />
          <Skeleton className="mt-3 h-3.5 w-72" />
          <Skeleton className="mt-10 h-64 w-full rounded-xl" />
        </div>
      ) : kbError ? (
        <div className="pt-6">{renderError('加载 QA 知识库出错', kbError)}</div>
      ) : knowledgeBase ? (
        <>
          <header className="flex flex-wrap items-start justify-between gap-4 pb-8 pt-6">
            <div className="min-w-0 flex-1">
              <h1 className="font-serif text-3xl font-semibold tracking-tight text-foreground">
                {knowledgeBase.name}
              </h1>
              {knowledgeBase.description ? (
                <p className="mt-2 max-w-3xl text-sm leading-6 text-muted-foreground">
                  {knowledgeBase.description}
                </p>
              ) : null}
              <div className="mt-3 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs text-muted-foreground">
                <span>{qaItemTotal} 条问答</span>
                <span>·</span>
                <span title={formatAbsoluteDate(knowledgeBase.UpdatedAt)}>
                  更新于 {formatRelativeDate(knowledgeBase.UpdatedAt)}
                </span>
                {knowledgeBase.status === 0 && (
                  <>
                    <span>·</span>
                    <span>已禁用</span>
                  </>
                )}
                {knowledgeBase.visibilityScope === 'private' && (
                  <>
                    <span>·</span>
                    <span>仅自己可见</span>
                  </>
                )}
                {tags.map((tag) => (
                  <span
                    key={tag}
                    className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground"
                  >
                    {tag}
                  </span>
                ))}
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-2">
              <Button onClick={openCreateForm}>
                <Plus className="mr-2 h-4 w-4" />
                新增问答
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="text-muted-foreground hover:text-foreground"
                    title="更多操作"
                  >
                    <MoreHorizontal className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    onClick={() => {
                      setActiveTab('qa')
                      setIsImportOpen(true)
                    }}
                  >
                    <Upload className="mr-2 h-4 w-4" />
                    导入 CSV
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onClick={() => {
                      void handleExportQaCsv()
                    }}
                  >
                    <Download className="mr-2 h-4 w-4" />
                    导出问答
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onClick={() => {
                      void handleDownloadTemplate()
                    }}
                  >
                    <FileDown className="mr-2 h-4 w-4" />
                    下载模板
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </header>

          <Tabs value={activeTab} onValueChange={setActiveTab}>
            <TabsList className="h-auto w-full justify-start gap-6 rounded-none border-b border-border/60 bg-transparent p-0">
              <TabsTrigger value="qa" className={tabTriggerClassName}>
                问答
              </TabsTrigger>
              <TabsTrigger value="search" className={tabTriggerClassName}>
                搜索
              </TabsTrigger>
              <TabsTrigger value="settings" className={tabTriggerClassName}>
                设置
              </TabsTrigger>
            </TabsList>

            <TabsContent value="qa" className="mt-6">
              <QaItemTable
                items={qaItemsData?.list || []}
                total={qaItemTotal}
                page={page}
                pageSize={qaItemsData?.pageSize || 10}
                keyword={searchInput}
                isLoading={isLoadingQaItems}
                onKeywordChange={(nextKeyword) => {
                  setSearchInput(nextKeyword)
                  setPage(1)
                }}
                onPageChange={setPage}
                onView={(qaItemId) => setDetailQaItemId(qaItemId)}
                onEdit={(qaItemId) => {
                  setEditingQaItemId(qaItemId)
                  setIsFormOpen(true)
                }}
                onDelete={(qaItemId) => {
                  void handleDelete(qaItemId)
                }}
                onCreate={openCreateForm}
              />
            </TabsContent>

            <TabsContent value="search" className="mt-6">
              <SearchWrapper
                knowledgeBaseId={String(knowledgeBaseID)}
                showFilters={true}
                contentType="qa"
              />
            </TabsContent>

            <TabsContent value="settings" className="mt-6">
              <KnowledgeBaseSettings
                id={String(knowledgeBaseID)}
                knowledgeBase={knowledgeBase}
                isLoading={isLoadingKb}
              />
            </TabsContent>
          </Tabs>
        </>
      ) : null}

      <QaItemFormDialog
        open={isFormOpen}
        onOpenChange={(open) => {
          setIsFormOpen(open)
          if (!open) {
            setEditingQaItemId(undefined)
          }
        }}
        knowledgeBaseID={knowledgeBaseID}
        qaItemId={editingQaItemId}
        onSuccess={async () => {
          setIsFormOpen(false)
          setEditingQaItemId(undefined)
          await refreshQaItems()
        }}
      />

      <QaCsvImportDialog
        open={isImportOpen}
        onOpenChange={setIsImportOpen}
        knowledgeBaseID={knowledgeBaseID}
        onSuccess={async () => {
          await refreshQaItems()
        }}
      />

      <QaItemDetailSheet
        open={Boolean(detailQaItemId)}
        onOpenChange={(open) => {
          if (!open) {
            setDetailQaItemId(undefined)
          }
        }}
        qaItemId={detailQaItemId}
      />

      <ConfirmDialog />
    </div>
  )
}
