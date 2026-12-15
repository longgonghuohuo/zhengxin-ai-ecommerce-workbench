import { useRef, useState, useEffect } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { AlertCircleIcon, Upload } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toast } from 'sonner'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import { getErrorMessage } from '@/lib/http-error'
import { useHeaderExtension, usePluginHeaderExtensions } from '@/hooks/useHeaderExtensions'
import {
  getKnowledgeBase,
  getDocumentDetail,
  getDocumentList,
  uploadDocument,
  deleteDocument,
  getProcessStatus,
} from '../api'
import type { SplitterConfig } from '../types'
import { DocumentsTable } from '../components/documents-table'
import { DocumentUploadDialog } from '../components/document-upload-dialog'
import { KnowledgeBaseSettings } from '../components/knowledge-base-settings'
import { SearchWrapper } from '../components/search/search-wrapper'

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

// 下划线式 quiet tab（Claude 风）：文字 + 底部 2px 指示线，不用胶囊高亮
const tabTriggerClassName =
  'rounded-none border-0 border-b-2 border-transparent bg-transparent px-0 pb-2.5 pt-0 text-sm text-muted-foreground shadow-none transition-colors hover:text-foreground data-[state=active]:border-b-foreground data-[state=active]:bg-transparent data-[state=active]:text-foreground data-[state=active]:shadow-none'

/**
 * 文档知识库详情（Claude Project 风）：
 * 衬线标题 + 一行 meta + 下划线 tabs，内容为主，砍掉 hero/统计卡/装饰渐变。
 */
export function KnowledgeBaseDetail() {
  const getDocumentStatusValue = (status: {
    processStatus?: number
    processingStatus?: number
    status?: number
  }) => status.processStatus ?? status.processingStatus ?? status.status ?? -1
  const [searchParams] = useSearchParams()
  const kbId = searchParams.get('kbId')
  const requestedTab = searchParams.get('tab')
  const focusDocumentId = Number(searchParams.get('documentId') || '') || undefined
  const focusChunkId = Number(searchParams.get('chunkId') || '') || undefined
  const id = kbId
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const refreshKnowledgeBaseSummary = () => {
    if (!id) {
      return
    }

    void queryClient.invalidateQueries({ queryKey: ['knowledgeBase', id] })
  }

  // 状态管理
  const [isUploadDialogOpen, setIsUploadDialogOpen] = useState(false)
  const [isUploading, setIsUploading] = useState(false)
  const [uploadProgress, setUploadProgress] = useState(0)
  const [searchKeyword, setSearchKeyword] = useState('')
  const [activeTab, setActiveTab] = useState('documents')
  const deepLinkNoticeRef = useRef<Record<string, true>>({})
  const [pagination, setPagination] = useState({
    page: 1,
    pageSize: 10,
    total: 0,
  })

  // 获取知识库详情
  const {
    data: knowledgeBaseResponse,
    isLoading: isLoadingKB,
    error: errorKB,
  } = useQuery({
    queryKey: ['knowledgeBase', id],
    queryFn: () => (id ? getKnowledgeBase(parseInt(id)) : null),
    enabled: !!id,
    retry: false,
  })

  // 获取文档列表
  const {
    data: documentsData,
    isLoading: isLoadingDocs,
    error: errorDocs,
  } = useQuery({
    queryKey: ['documents', id, pagination.page, pagination.pageSize, searchKeyword],
    queryFn: () =>
      id
        ? getDocumentList({
            knowledgeBaseID: parseInt(id),
            page: pagination.page,
            pageSize: pagination.pageSize,
            keyword: searchKeyword || undefined,
          })
        : null,
    enabled: !!id,
    retry: false,
  })

  const { data: focusedDocument, error: focusedDocumentError } = useQuery({
    queryKey: ['document-detail', focusDocumentId],
    queryFn: () => getDocumentDetail(focusDocumentId as number),
    enabled: !!focusDocumentId,
  })

  const focusedDocumentInCurrentList = Boolean(
    focusDocumentId && documentsData?.list?.some((document) => document.ID === focusDocumentId)
  )
  const resolvedFocusedDocument =
    focusedDocument && id && focusedDocument.knowledgeBaseID === Number(id) ? focusedDocument : null

  useEffect(() => {
    if (!focusDocumentId || isLoadingDocs) {
      return
    }

    const belongsToCurrentKnowledgeBase =
      !focusedDocument || !id || focusedDocument.knowledgeBaseID === Number(id)
    const needsWarning =
      (!belongsToCurrentKnowledgeBase || Boolean(focusedDocumentError)) &&
      !focusedDocumentInCurrentList

    if (!needsWarning) {
      return
    }

    const noticeKey = `${focusDocumentId}:${focusChunkId || 'document'}:${id || 'unknown'}`
    if (deepLinkNoticeRef.current[noticeKey]) {
      return
    }
    deepLinkNoticeRef.current[noticeKey] = true

    toast.error(
      focusChunkId
        ? '目标文档无法打开，可能已删除、无权限访问，或不属于当前知识库，无法定位对应知识块'
        : '目标文档无法打开，可能已删除、无权限访问，或不属于当前知识库'
    )
  }, [
    documentsData?.list,
    focusChunkId,
    focusDocumentId,
    focusedDocument,
    focusedDocumentError,
    focusedDocumentInCurrentList,
    id,
    isLoadingDocs,
  ])

  useEffect(() => {
    if (focusDocumentId || focusChunkId) {
      setActiveTab('documents')
      return
    }

    if (requestedTab === 'search' || requestedTab === 'settings' || requestedTab === 'documents') {
      setActiveTab(requestedTab)
    }
  }, [focusChunkId, focusDocumentId, requestedTab])

  usePluginHeaderExtensions('knowledge')
  useHeaderExtension({
    id: 'kb-edit-back',
    pluginId: 'knowledge',
    position: 'left',
    priority: 1,
    component: (
      <Button variant="ghost" size="sm" onClick={() => navigate('/knowledge/kb/list')}>
        返回
      </Button>
    ),
  })

  // 轮询检查文档处理状态
  const pollDocumentStatus = async (documentIds: number[]) => {
    const maxAttempts = 60 // 最多轮询60次 (5分钟)
    const pollInterval = 5000 // 每5秒轮询一次
    let attempts = 0

    const poll = async (): Promise<void> => {
      if (attempts >= maxAttempts) {
        toast.warning('文档处理时间较长，请稍后手动刷新查看状态')
        return
      }

      attempts++

      try {
        // 检查所有文档的处理状态
        const statusPromises = documentIds.map((docId) =>
          getProcessStatus(docId).catch(() => ({ status: -1 }))
        )
        const statuses = await Promise.all(statusPromises)

        // 检查是否还有文档在处理中 (processStatus: 0=未处理, 1=处理中, 2=已完成, 3=失败)
        const processingDocs = statuses.filter((s) => {
          const statusValue = getDocumentStatusValue(s)
          return statusValue === 0 || statusValue === 1
        }) // 未处理或处理中
        const completedDocs = statuses.filter((s) => getDocumentStatusValue(s) === 2) // 已完成
        const failedDocs = statuses.filter((s) => getDocumentStatusValue(s) === 3) // 失败

        if (processingDocs.length === 0) {
          // 所有文档处理完成
          if (failedDocs.length > 0) {
            toast.error(`${failedDocs.length}个文档处理失败，${completedDocs.length}个文档处理成功`)
          } else {
            toast.success(`所有${completedDocs.length}个文档处理完成`)
          }

          // 刷新文档列表
          queryClient.invalidateQueries({ queryKey: ['documents', id] })
          refreshKnowledgeBaseSummary()
          return
        }

        // 还有文档在处理中，继续轮询
        setTimeout(poll, pollInterval)
      } catch (error) {
        console.error('轮询文档状态失败:', error)
        // 出错时也尝试刷新文档列表
        queryClient.invalidateQueries({ queryKey: ['documents', id] })
        refreshKnowledgeBaseSummary()
      }
    }

    // 开始轮询
    setTimeout(poll, pollInterval)
  }

  // 处理文件上传
  const handleFilesUpload = async (files: File[], splitterConfig?: SplitterConfig) => {
    if (!files.length || !id) return

    setIsUploading(true)
    setUploadProgress(0)

    try {
      const uploadedUrls: string[] = []

      // 上传所有文件到七牛云
      for (let i = 0; i < files.length; i++) {
        const file = files[i]
        const qiniuPrefix = `documents/kb_${id}`

        const uploadedUrl = await uploadFileDirectlyToQiniu(
          file,
          qiniuPrefix,
          (percent: number) => {
            // 计算总体进度：当前文件进度 + 已完成文件数 * 100
            const totalProgress = (i * 100 + percent) / files.length
            setUploadProgress(totalProgress)
          }
        )

        uploadedUrls.push(uploadedUrl)
      }

      // 将所有上传的文件注册到后端知识库
      await uploadDocument({
        knowledgeBaseID: Number(id),
        fileUrls: uploadedUrls,
        splitterConfig: splitterConfig,
      })

      // 显示上传成功消息
      toast.success(`${files.length}个文件上传成功，正在后台处理...`)
      setIsUploadDialogOpen(false)

      // 立即刷新一次文档列表以显示处理中的文档
      queryClient.invalidateQueries({ queryKey: ['documents', id] })
      refreshKnowledgeBaseSummary()

      // 立即开始轮询检查，不等待
      const startPolling = async () => {
        // 多次检查，因为文档可能处理得很快
        for (let i = 0; i < 5; i++) {
          await new Promise((resolve) => setTimeout(resolve, 1000 * (i + 1))) // 1s, 2s, 3s, 4s, 5s

          try {
            // 获取最新的文档列表
            const docsData = await queryClient.fetchQuery({
              queryKey: ['documents', id, pagination.page, pagination.pageSize, searchKeyword],
              queryFn: () =>
                getDocumentList({
                  knowledgeBaseID: parseInt(id),
                  page: pagination.page,
                  pageSize: pagination.pageSize,
                  keyword: searchKeyword || undefined,
                }),
            })

            if (docsData?.list) {
              // 找到状态为处理中的文档
              const processingDocs = docsData.list
                .filter((doc) => doc.processStatus === 0)
                .map((doc) => doc.ID)

              if (processingDocs.length > 0) {
                // 开始轮询这些文档的状态
                pollDocumentStatus(processingDocs)
                return // 找到处理中的文档，退出检查循环
              } else {
                // 刷新界面以确保显示最新状态
                queryClient.invalidateQueries({ queryKey: ['documents', id] })
                refreshKnowledgeBaseSummary()
              }
            }
          } catch (error) {
            console.error('检查文档状态失败:', error)
          }
        }
      }

      // 开始轮询
      startPolling()
    } catch (error) {
      console.error('上传文档失败:', error)
      toast.error(`文件上传失败: ${getErrorMessage(error)}`)
    } finally {
      setIsUploading(false)
      setUploadProgress(0)
    }
  }

  // 处理文档删除
  const handleDeleteDocument = async (docId: string) => {
    try {
      await deleteDocument(parseInt(docId))
      toast.success('文档删除成功')
      queryClient.invalidateQueries({ queryKey: ['documents', id] })
      refreshKnowledgeBaseSummary()
    } catch (error) {
      console.error('删除文档失败:', error)
      toast.error(`删除文档失败: ${getErrorMessage(error)}`)
    }
  }

  // 处理分页变化
  const handlePageChange = (newPage: number) => {
    setPagination((prev) => ({ ...prev, page: newPage }))
  }

  // 处理搜索
  const handleSearch = (keyword: string) => {
    setSearchKeyword(keyword)
    // 搜索时重置到第一页
    setPagination((prev) => ({ ...prev, page: 1 }))
  }

  // 渲染错误信息
  const renderError = (title: string, error: unknown) => (
    <Alert variant="destructive" className="mb-4">
      <AlertCircleIcon className="h-4 w-4" />
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription>{getErrorMessage(error, '发生未知错误。')}</AlertDescription>
    </Alert>
  )

  // 从响应中获取知识库数据
  const knowledgeBase = knowledgeBaseResponse
  const tags = parseTags(knowledgeBase?.tags)

  // Handle missing ID after all hooks are defined
  if (!id) {
    return (
      <Alert variant="destructive">
        <AlertCircleIcon className="h-4 w-4" />
        <AlertTitle>错误</AlertTitle>
        <AlertDescription>知识库 ID 缺失。无法显示页面。</AlertDescription>
      </Alert>
    )
  }

  return (
    <div className="w-full">
      {isLoadingKB ? (
        <div className="pt-6">
          <Skeleton className="h-9 w-64" />
          <Skeleton className="mt-3 h-4 w-96" />
          <Skeleton className="mt-3 h-3.5 w-72" />
          <Skeleton className="mt-10 h-64 w-full rounded-xl" />
        </div>
      ) : errorKB ? (
        <div className="pt-6">{renderError('加载知识库出错', errorKB)}</div>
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
                <span>{knowledgeBase.documentCount || 0} 份文档</span>
                <span>·</span>
                <span>{knowledgeBase.chunkCount || 0} 个知识点</span>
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

            <Button className="shrink-0" onClick={() => setIsUploadDialogOpen(true)}>
              <Upload className="mr-2 h-4 w-4" />
              上传文档
            </Button>
          </header>

          <Tabs value={activeTab} onValueChange={setActiveTab}>
            <TabsList className="h-auto w-full justify-start gap-6 rounded-none border-b border-border/60 bg-transparent p-0">
              <TabsTrigger value="documents" className={tabTriggerClassName}>
                文档
              </TabsTrigger>
              <TabsTrigger value="search" className={tabTriggerClassName}>
                搜索
              </TabsTrigger>
              <TabsTrigger value="settings" className={tabTriggerClassName}>
                设置
              </TabsTrigger>
            </TabsList>

            <TabsContent value="documents" className="mt-6">
              <DocumentsTable
                knowledgeBaseName={knowledgeBase.name}
                documents={documentsData?.list || []}
                initialDocumentId={focusDocumentId}
                initialDocument={resolvedFocusedDocument}
                initialChunkId={focusChunkId}
                total={documentsData?.total || 0}
                isLoading={isLoadingDocs}
                error={errorDocs}
                page={pagination.page}
                pageSize={pagination.pageSize}
                onPageChange={handlePageChange}
                onDeleteDocument={handleDeleteDocument}
                onUploadClick={() => setIsUploadDialogOpen(true)}
                onSearch={handleSearch}
                onReprocessDocument={async (docId) => {
                  queryClient.invalidateQueries({ queryKey: ['documents', id] })

                  setTimeout(() => {
                    pollDocumentStatus([parseInt(docId)])
                  }, 2000)
                }}
              />
            </TabsContent>

            <TabsContent value="search" className="mt-6">
              <SearchWrapper knowledgeBaseId={id} showFilters={true} contentType="document" />
            </TabsContent>

            <TabsContent value="settings" className="mt-6">
              <KnowledgeBaseSettings
                id={id}
                knowledgeBase={knowledgeBase}
                isLoading={isLoadingKB}
              />
            </TabsContent>
          </Tabs>
        </>
      ) : null}

      <DocumentUploadDialog
        isOpen={isUploadDialogOpen}
        onOpenChange={setIsUploadDialogOpen}
        onUpload={handleFilesUpload}
        isUploading={isUploading}
        uploadProgress={uploadProgress}
        knowledgeBaseName={knowledgeBase?.name}
      />
    </div>
  )
}
