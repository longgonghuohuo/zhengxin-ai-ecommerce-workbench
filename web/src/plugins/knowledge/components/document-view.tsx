import { useEffect, useState, useCallback } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import {
  BarChart,
  BookOpen,
  ChevronDown,
  ChevronUp,
  Download,
  ExternalLink,
  FilePenLine,
  FileText,
  Info,
  Plus,
  Quote,
  Search,
  Trash,
} from 'lucide-react'
import { toast } from 'sonner'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useHeaderExtension, usePluginHeaderExtensions } from '@/hooks/useHeaderExtensions'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { deleteChunk, deleteDocument, getChunkList } from '../api'
import { getChunkDetail } from '../api'
import type { ChunkResponse, DocumentResponse } from '../types'
import { ChunkFormDialog } from './chunk-form-dialog'

interface DocumentViewProps {
  document: DocumentResponse
  initialChunkId?: number
  onBack?: () => void
  onDelete?: (docId: number) => Promise<void>
}

export function DocumentView({ document, initialChunkId, onBack, onDelete }: DocumentViewProps) {
  const documentTitle = document?.title || '无标题文档'
  const queryClient = useQueryClient()
  const [activeTab, setActiveTab] = useState('chunks')
  const [chunks, setChunks] = useState<ChunkResponse[]>([])
  const [focusedChunk, setFocusedChunk] = useState<ChunkResponse | null>(null)
  const [chunkPagination, setChunkPagination] = useState({
    page: 1,
    pageSize: 20,
    total: 0,
  })
  const [searchQuery, setSearchQuery] = useState('')
  const [isLoadingChunks, setIsLoadingChunks] = useState(false)
  const [isDeleting, setIsDeleting] = useState(false)
  const [isChunkDialogOpen, setIsChunkDialogOpen] = useState(false)
  const [editingChunk, setEditingChunk] = useState<ChunkResponse | null>(null)
  const [deletingChunkId, setDeletingChunkId] = useState<number | null>(null)
  const [expandedChunks, setExpandedChunks] = useState<Record<number, boolean>>({})
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const navigate = useNavigate()

  const loadChunks = useCallback(async () => {
    if (!document?.ID) {
      return
    }

    setIsLoadingChunks(true)
    try {
      const response = await getChunkList({
        documentID: document.ID,
        page: chunkPagination.page,
        pageSize: chunkPagination.pageSize,
        content: searchQuery.trim() || undefined,
      })

      setChunks(response.list || [])
      if (initialChunkId && response.list?.some((chunk) => chunk.ID === initialChunkId)) {
        setExpandedChunks((prev) => ({
          ...prev,
          [initialChunkId]: true,
        }))
      }
      setChunkPagination((prev) => ({
        ...prev,
        total: response.total ?? 0,
        page: response.page ?? prev.page,
        pageSize: response.pageSize ?? prev.pageSize,
      }))
    } catch (error) {
      console.error('Failed to fetch chunks:', error)
      toast.error(error instanceof Error ? error.message : '加载知识块失败')
      setChunks([])
      setChunkPagination((prev) => ({ ...prev, total: 0 }))
    } finally {
      setIsLoadingChunks(false)
    }
  }, [document?.ID, chunkPagination.page, chunkPagination.pageSize, initialChunkId, searchQuery])

  useEffect(() => {
    void loadChunks()
  }, [loadChunks])

  useEffect(() => {
    if (!initialChunkId) {
      setFocusedChunk(null)
      return
    }

    setActiveTab('chunks')

    let cancelled = false

    const run = async () => {
      try {
        const chunk = await getChunkDetail(initialChunkId)
        if (!cancelled) {
          setFocusedChunk(chunk)
          setExpandedChunks((prev) => ({
            ...prev,
            [initialChunkId]: true,
          }))
        }
      } catch (error) {
        if (!cancelled) {
          toast.error(error instanceof Error ? error.message : '加载目标知识块失败')
        }
      }
    }

    void run()

    return () => {
      cancelled = true
    }
  }, [initialChunkId])

  usePluginHeaderExtensions('knowledge')
  useHeaderExtension({
    id: 'document-view-back',
    pluginId: 'knowledge',
    position: 'left',
    priority: 1,
    component: (
      <Button
        className={onBack ? 'flex items-center gap-1' : 'hidden'}
        variant="ghost"
        size="sm"
        onClick={() => {
          if (onBack) {
            onBack()
            return
          }
          navigate('/knowledge/kb/list')
        }}
      >
        返回
      </Button>
    ),
  })

  const handleDelete = async () => {
    if (!document?.ID || isDeleting) {
      return
    }

    const confirmDelete = await confirm({
      title: '确认删除文档',
      description: `确定要删除文档 "${decodeURI(documentTitle)}" 吗？此操作不可撤销。`,
      variant: 'destructive',
      confirmText: '确认删除',
      cancelText: '取消',
    })

    if (!confirmDelete) {
      return
    }

    setIsDeleting(true)
    try {
      if (onDelete) {
        await onDelete(document.ID)
      } else {
        await deleteDocument(document.ID)
      }
      toast.success(`文档 "${decodeURI(documentTitle)}" 已删除。`)
      if (onBack) {
        onBack()
      } else {
        navigate('/knowledge/kb/list')
      }
    } catch (error) {
      console.error('Failed to delete document:', error)
      toast.error(error instanceof Error ? error.message : '删除文档失败')
      setIsDeleting(false)
    }
  }

  const handleDeleteChunk = async (chunk: ChunkResponse) => {
    const confirmed = await confirm({
      title: '确认删除知识块',
      description: `确定要删除知识块 #${chunk.ID} 吗？此操作不可撤销。`,
      variant: 'destructive',
      confirmText: '确认删除',
      cancelText: '取消',
    })

    if (!confirmed) {
      return
    }

    setDeletingChunkId(chunk.ID)
    try {
      await deleteChunk({ chunkID: chunk.ID })
      toast.success(`知识块 #${chunk.ID} 已删除`)
      void queryClient.invalidateQueries({ queryKey: ['knowledgeBase'] })
      if (chunks.length === 1 && chunkPagination.page > 1) {
        setChunkPagination((prev) => ({ ...prev, page: prev.page - 1 }))
      } else {
        void loadChunks()
      }
    } catch (error) {
      console.error('Failed to delete chunk:', error)
      toast.error(error instanceof Error ? error.message : '删除知识块失败')
    } finally {
      setDeletingChunkId(null)
    }
  }

  const handleNextChunkPage = () => {
    if (chunkPagination.page * chunkPagination.pageSize < chunkPagination.total) {
      setChunkPagination((prev) => ({ ...prev, page: prev.page + 1 }))
    }
  }

  const handlePreviousChunkPage = () => {
    if (chunkPagination.page > 1) {
      setChunkPagination((prev) => ({ ...prev, page: prev.page - 1 }))
    }
  }

  const toggleChunkExpand = (chunkId: number) => {
    setExpandedChunks((prev) => ({
      ...prev,
      [chunkId]: !prev[chunkId],
    }))
  }

  const openCreateDialog = () => {
    setEditingChunk(null)
    setIsChunkDialogOpen(true)
  }

  const openEditDialog = (chunk: ChunkResponse) => {
    setEditingChunk(chunk)
    setIsChunkDialogOpen(true)
  }

  const formattedUpdatedDate = document.UpdatedAt
    ? new Date(document.UpdatedAt).toLocaleString()
    : 'N/A'

  const formattedCreatedDate = document.CreatedAt
    ? new Date(document.CreatedAt).toLocaleDateString()
    : 'N/A'

  const getProcessStatusText = (status?: number) => {
    switch (status) {
      case 0:
        return '未处理'
      case 1:
        return '处理中'
      case 2:
        return '已处理'
      case 3:
        return '处理失败'
      default:
        return '未知状态'
    }
  }

  const documentName = documentTitle
  const spotlightChunk =
    focusedChunk && !chunks.some((chunk) => chunk.ID === focusedChunk.ID) ? focusedChunk : null

  return (
    <div className="flex h-full flex-col">
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center">
          <h1
            className="ml-2 max-w-[calc(100vw-200px)] truncate text-2xl font-bold"
            title={decodeURI(documentTitle)}
          >
            {decodeURI(documentTitle)}
          </h1>
        </div>

        <div className="flex items-center space-x-2">
          <Button variant="destructive" size="sm" onClick={handleDelete} disabled={isDeleting}>
            <Trash className="mr-2 h-4 w-4" />
            删除文档
          </Button>
        </div>
      </div>

      <div className="mb-6 grid grid-cols-1 gap-4 lg:grid-cols-2">
        <Card className="w-full">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">文档信息</CardTitle>
            <Info className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="space-y-1 text-sm">
              <p>
                <span className="font-medium">类型：</span>
                {document.fileType?.toUpperCase().replace(/\./g, '') || '未知'}
              </p>
              <p>
                <span className="font-medium">页数/大小：</span>
                {document.totalPages ? `${document.totalPages} 页` : '未知'}
              </p>
              <p>
                <span className="font-medium">创建时间：</span>
                {formattedCreatedDate}
              </p>
              <p>
                <span className="font-medium">更新时间：</span>
                {formattedUpdatedDate}
              </p>
            </div>
          </CardContent>
        </Card>

        <Card className="w-full">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">处理状态</CardTitle>
            <BarChart className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="space-y-1 text-sm">
              <p>
                <span className="font-medium">状态：</span>
                <Badge
                  variant={
                    document.processStatus === 2
                      ? 'default'
                      : document.processStatus === 1
                        ? 'outline'
                        : 'secondary'
                  }
                >
                  {getProcessStatusText(document.processStatus)}
                </Badge>
              </p>
              <p>
                <span className="font-medium">所属知识库ID：</span>
                {document.knowledgeBaseID}
              </p>
              <p>
                <span className="font-medium">路径：</span>
                <span className="block truncate text-xs" title={document.filePath}>
                  {document.filePath || '无路径信息'}
                </span>
              </p>
            </div>
          </CardContent>
        </Card>
      </div>

      <Tabs value={activeTab} className="flex flex-1 flex-col" onValueChange={setActiveTab}>
        <TabsList className="mb-4">
          <TabsTrigger value="chunks" className="flex items-center">
            <BookOpen className="mr-2 h-4 w-4" />
            知识块 ({isLoadingChunks ? '...' : chunkPagination.total || 0})
          </TabsTrigger>
          <TabsTrigger value="content" className="flex items-center">
            <FileText className="mr-2 h-4 w-4" />
            文档信息
          </TabsTrigger>
        </TabsList>

        <TabsContent value="chunks" className="mt-0 flex flex-1 flex-col">
          <div className="relative mb-4 flex flex-wrap items-center justify-between gap-3">
            <div className="relative min-w-[260px] max-w-md flex-1">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="搜索知识块内容"
                className="h-9 pl-10"
                value={searchQuery}
                onChange={(event) => {
                  setSearchQuery(event.target.value)
                  setChunkPagination((prev) => ({ ...prev, page: 1 }))
                }}
                disabled={isLoadingChunks}
              />
            </div>
            <div className="flex items-center gap-2">
              <div className="text-sm text-muted-foreground">
                总计: {chunkPagination.total || 0} 个知识块
              </div>
              <Button size="sm" onClick={openCreateDialog}>
                <Plus className="mr-2 h-4 w-4" />
                新增知识块
              </Button>
            </div>
          </div>

          {spotlightChunk ? (
            <Card className="mb-4 border-primary/30 bg-primary/5">
              <CardHeader className="pb-2">
                <CardTitle className="flex items-center text-base">
                  <Quote className="mr-2 h-4 w-4 text-primary" />
                  已定位目标知识块 #{spotlightChunk.ID}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                <div className="text-sm leading-6 text-foreground whitespace-pre-wrap break-words">
                  {spotlightChunk.content}
                </div>
                <div className="text-xs text-muted-foreground">
                  该知识块当前不在本页分页结果中，已单独展示。
                </div>
              </CardContent>
            </Card>
          ) : null}

          <div className="flex-1 overflow-hidden">
            <ScrollArea className="h-[calc(100vh-300px)]">
              {isLoadingChunks ? (
                <div className="flex items-center justify-center py-10">
                  <p>正在加载知识块...</p>
                </div>
              ) : chunks.length > 0 ? (
                <div className="grid grid-cols-1 gap-4 pb-4 md:grid-cols-2 lg:grid-cols-3">
                  {chunks.map((chunk) => {
                    const isExpanded = expandedChunks[chunk.ID]
                    const content = chunk.content || ''
                    const needsTruncation = content.length > 200
                    const isDeletingChunk = deletingChunkId === chunk.ID

                    return (
                      <Card
                        key={chunk.ID}
                        className={`overflow-hidden border-l-4 transition-shadow hover:shadow-md ${
                          chunk.ID === initialChunkId
                            ? 'border-primary ring-2 ring-primary/20'
                            : 'border-l-primary'
                        }`}
                      >
                        <CardContent className="p-0">
                          <div className="flex items-center justify-between border-b bg-muted/30 p-2">
                            <div className="flex items-center">
                              <Quote className="mr-2 h-4 w-4 text-primary" />
                              <span className="text-xs font-medium text-muted-foreground">
                                知识块 #{chunk.ID}
                              </span>
                            </div>
                            <div className="flex items-center gap-1">
                              <Button
                                variant="ghost"
                                size="icon"
                                className="h-7 w-7"
                                onClick={() => openEditDialog(chunk)}
                                disabled={isDeletingChunk}
                              >
                                <FilePenLine className="h-4 w-4" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="icon"
                                className="h-7 w-7 text-destructive hover:text-destructive"
                                onClick={() => void handleDeleteChunk(chunk)}
                                disabled={isDeletingChunk}
                              >
                                <Trash className="h-4 w-4" />
                              </Button>
                            </div>
                          </div>
                          <div className="relative p-4">
                            <div
                              className={`whitespace-pre-wrap break-words text-sm text-foreground ${needsTruncation && !isExpanded ? 'line-clamp-4' : ''}`}
                            >
                              {content}
                            </div>
                            {needsTruncation && (
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => toggleChunkExpand(chunk.ID)}
                                className="mt-2 flex w-full items-center justify-center py-1 hover:bg-muted/50"
                              >
                                {isExpanded ? (
                                  <>
                                    <ChevronUp className="mr-1 h-4 w-4" />
                                    收起
                                  </>
                                ) : (
                                  <>
                                    <ChevronDown className="mr-1 h-4 w-4" />
                                    查看更多
                                  </>
                                )}
                              </Button>
                            )}
                          </div>
                        </CardContent>
                      </Card>
                    )
                  })}
                </div>
              ) : (
                <div className="py-10 text-center text-muted-foreground">
                  {searchQuery ? '没有找到匹配的知识块' : '该文档暂无知识块数据'}
                </div>
              )}
            </ScrollArea>
          </div>

          {chunkPagination.total > chunkPagination.pageSize && (
            <div className="mt-4 flex items-center justify-between border-t pt-4">
              <span className="text-sm text-muted-foreground">
                第 {chunkPagination.page} /{' '}
                {Math.ceil(chunkPagination.total / chunkPagination.pageSize)} 页 (
                {chunkPagination.pageSize}条/页)
              </span>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handlePreviousChunkPage}
                  disabled={chunkPagination.page <= 1 || isLoadingChunks}
                >
                  上一页
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleNextChunkPage}
                  disabled={
                    chunkPagination.page * chunkPagination.pageSize >= chunkPagination.total ||
                    isLoadingChunks
                  }
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </TabsContent>

        <TabsContent value="content" className="mt-0 flex-1">
          <Card className="flex-1 w-full">
            <CardContent className="p-6">
              <div className="space-y-6">
                <div className="flex flex-col space-y-2">
                  <h3 className="flex items-center text-lg font-semibold">
                    <FileText className="mr-2 h-5 w-5 text-primary" />
                    文档详情
                  </h3>
                  <div className="mt-2 grid grid-cols-1 gap-4 md:grid-cols-2">
                    <div className="space-y-2">
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">文件名</span>
                        <span className="text-sm font-medium">{decodeURI(documentTitle)}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">文件类型</span>
                        <span className="text-sm font-medium">
                          {document.fileType?.toUpperCase().replace(/\./g, '') || '未知'}
                        </span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">创建时间</span>
                        <span className="text-sm font-medium">{formattedCreatedDate}</span>
                      </div>
                    </div>
                    <div className="space-y-2">
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">处理状态</span>
                        <Badge
                          variant={
                            document.processStatus === 2
                              ? 'default'
                              : document.processStatus === 1
                                ? 'outline'
                                : 'secondary'
                          }
                        >
                          {getProcessStatusText(document.processStatus)}
                        </Badge>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">页数/大小</span>
                        <span className="text-sm font-medium">
                          {document.totalPages ? `${document.totalPages} 页` : '未知'}
                        </span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-sm text-muted-foreground">更新时间</span>
                        <span className="text-sm font-medium">{formattedUpdatedDate}</span>
                      </div>
                    </div>
                  </div>
                </div>

                {document.filePath && (
                  <div className="border-t pt-4">
                    <h3 className="mb-4 flex items-center text-lg font-semibold">
                      <Download className="mr-2 h-5 w-5 text-primary" />
                      文档访问
                    </h3>
                    <div className="flex flex-wrap gap-3">
                      <Button
                        variant="outline"
                        size="sm"
                        className="flex items-center"
                        onClick={() => window.open(document.filePath, '_blank')}
                      >
                        <ExternalLink className="mr-2 h-4 w-4" />
                        在浏览器中查看
                      </Button>
                      <Button
                        variant="default"
                        size="sm"
                        className="flex items-center"
                        onClick={() => {
                          if (!document.filePath) {
                            return
                          }

                          fetch(document.filePath)
                            .then((res) => res.blob())
                            .then((blob) => {
                              const url = window.URL.createObjectURL(blob)
                              const anchor = window.document.createElement('a')
                              anchor.href = url
                              anchor.download = decodeURI(documentName)
                              anchor.click()
                              window.URL.revokeObjectURL(url)
                            })
                            .catch((error) => {
                              console.error('下载失败:', error)
                              toast.error('下载文件失败')
                            })
                        }}
                      >
                        <Download className="mr-2 h-4 w-4" />
                        下载原始文件
                      </Button>
                    </div>
                  </div>
                )}
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      <ChunkFormDialog
        open={isChunkDialogOpen}
        onOpenChange={(open) => {
          setIsChunkDialogOpen(open)
          if (!open) {
            setEditingChunk(null)
          }
        }}
        knowledgeBaseID={document.knowledgeBaseID}
        documentID={document.ID}
        chunk={editingChunk}
        onSuccess={() => {
          setIsChunkDialogOpen(false)
          setEditingChunk(null)
          void queryClient.invalidateQueries({ queryKey: ['knowledgeBase'] })
          void loadChunks()
        }}
      />

      <ConfirmDialog />
    </div>
  )
}

export default DocumentView
