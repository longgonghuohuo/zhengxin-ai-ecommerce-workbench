import { useState, useEffect } from 'react'
import {
  ArrowUpDown,
  Download,
  Eye,
  FileText,
  RefreshCw,
  Search,
  Trash2,
  Upload,
} from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { getErrorMessage } from '@/lib/http-error'
import { reprocessDocument } from '../api'
import type { DocumentResponse } from '../types'
import { DocumentView } from './document-view'

interface DocumentsTableProps {
  knowledgeBaseName?: string
  documents?: DocumentResponse[]
  initialDocumentId?: number
  initialDocument?: DocumentResponse | null
  initialChunkId?: number
  total: number
  isLoading: boolean
  error: unknown
  page: number
  pageSize: number
  onPageChange: (page: number) => void
  onDeleteDocument: (docId: string) => Promise<void>
  onUploadClick: () => void
  onSearch?: (keyword: string) => void
  onReprocessDocument?: (docId: string) => Promise<void>
}

const formatDateTime = (value?: string) => {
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

const getDocumentTypeLabel = (fileType?: string) => {
  if (!fileType) {
    return '未知'
  }

  return fileType.toUpperCase().split('-')[0]
}

const getDocumentTitle = (document: DocumentResponse) => document.title || '无标题文档'

// 状态点 + 文字（暗色安全），比彩色胶囊更安静
const statusConfig: Record<number, { label: string; dotClassName: string; textClassName: string }> =
  {
    0: {
      label: '未处理',
      dotClassName: 'bg-muted-foreground/40',
      textClassName: 'text-muted-foreground',
    },
    1: {
      label: '处理中',
      dotClassName: 'bg-amber-500',
      textClassName: 'text-amber-600 dark:text-amber-400',
    },
    2: {
      label: '已处理',
      dotClassName: 'bg-emerald-500',
      textClassName: 'text-emerald-600 dark:text-emerald-400',
    },
    3: { label: '处理失败', dotClassName: 'bg-destructive', textClassName: 'text-destructive' },
  }

/**
 * 文档表格（Claude 风）：quiet 边框卡、行操作 hover 才出现、空态三分。
 */
export function DocumentsTable({
  knowledgeBaseName,
  documents = [],
  initialDocumentId,
  initialDocument,
  initialChunkId,
  total,
  isLoading,
  error,
  page,
  pageSize,
  onPageChange,
  onDeleteDocument,
  onUploadClick,
  onSearch,
  onReprocessDocument,
}: DocumentsTableProps) {
  const [searchQuery, setSearchQuery] = useState('')
  const [sortField, setSortField] = useState<'title' | 'fileType' | 'UpdatedAt' | 'processStatus'>(
    'UpdatedAt'
  )
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc')
  const [selectedDocument, setSelectedDocument] = useState<DocumentResponse | null>(null)
  const [showDocumentView, setShowDocumentView] = useState(false)
  const [autoOpenedDocumentId, setAutoOpenedDocumentId] = useState<number | null>(null)
  const [isDeleting, setIsDeleting] = useState(false)
  const { confirm, ConfirmDialog } = useConfirmDialog()

  useEffect(() => {
    const timer = setTimeout(() => {
      onSearch?.(searchQuery.trim())
    }, 400)

    return () => clearTimeout(timer)
  }, [searchQuery, onSearch])

  useEffect(() => {
    const targetDocument =
      initialDocument ||
      (initialDocumentId
        ? documents.find((document) => document.ID === initialDocumentId) || null
        : null)

    if (!targetDocument || showDocumentView || autoOpenedDocumentId === targetDocument.ID) {
      return
    }

    setSelectedDocument(targetDocument)
    setShowDocumentView(true)
    setAutoOpenedDocumentId(targetDocument.ID)
  }, [autoOpenedDocumentId, documents, initialDocument, initialDocumentId, showDocumentView])

  const sortedDocuments = [...documents].sort((left, right) => {
    const leftValue =
      sortField === 'title'
        ? getDocumentTitle(left)
        : sortField === 'fileType'
          ? left.fileType || ''
          : sortField === 'processStatus'
            ? left.processStatus || 0
            : left.UpdatedAt || ''

    const rightValue =
      sortField === 'title'
        ? getDocumentTitle(right)
        : sortField === 'fileType'
          ? right.fileType || ''
          : sortField === 'processStatus'
            ? right.processStatus || 0
            : right.UpdatedAt || ''

    if (typeof leftValue === 'number' && typeof rightValue === 'number') {
      return sortOrder === 'asc' ? leftValue - rightValue : rightValue - leftValue
    }

    return sortOrder === 'asc'
      ? String(leftValue).localeCompare(String(rightValue), 'zh-CN')
      : String(rightValue).localeCompare(String(leftValue), 'zh-CN')
  })

  const handleSort = (field: 'title' | 'fileType' | 'UpdatedAt' | 'processStatus') => {
    if (sortField === field) {
      setSortOrder((currentOrder) => (currentOrder === 'asc' ? 'desc' : 'asc'))
      return
    }

    setSortField(field)
    setSortOrder(field === 'UpdatedAt' ? 'desc' : 'asc')
  }

  const handleViewDocument = (docId: string) => {
    const document = documents.find((doc) => String(doc.ID) === docId)
    if (!document) {
      toast.error('未找到文档详情')
      return
    }

    setSelectedDocument(document)
    setShowDocumentView(true)
  }

  const handleBackToList = () => {
    setShowDocumentView(false)
    setSelectedDocument(null)
  }

  const handleDownloadDocument = async (filePath?: string) => {
    if (!filePath) {
      toast.error('文件路径不存在，无法下载')
      return
    }

    try {
      toast.loading('正在准备下载...')
      const response = await fetch(filePath)

      if (!response.ok) {
        throw new Error(`下载失败: ${response.status} ${response.statusText}`)
      }

      const blob = await response.blob()
      const url = URL.createObjectURL(blob)
      const filename = filePath.split('/').pop() || 'document'
      const link = document.createElement('a')

      link.href = url
      link.download = filename
      link.style.display = 'none'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      URL.revokeObjectURL(url)

      toast.dismiss()
      toast.success('下载成功')
    } catch (downloadError) {
      toast.dismiss()
      console.error('下载文档失败:', downloadError)
      toast.error(
        `下载失败: ${downloadError instanceof Error ? downloadError.message : String(downloadError)}`
      )
    }
  }

  const handleDeleteDocument = async (docId: string) => {
    if (isDeleting) {
      return
    }

    setIsDeleting(true)

    try {
      const confirmed = await confirm({
        title: '确认删除文档',
        description: '确定要删除此文档吗？此操作不可撤销。',
        variant: 'destructive',
        confirmText: '确认删除',
        cancelText: '取消',
      })

      if (confirmed) {
        await onDeleteDocument(docId)
      }
    } finally {
      setIsDeleting(false)
    }
  }

  const handleReprocessDocument = async (docId: string) => {
    const confirmed = await confirm({
      title: '确认重新处理文档',
      description: '确定要重新处理此文档吗？这会删除已有片段并重新处理文档。',
      variant: 'default',
      confirmText: '确认重新处理',
      cancelText: '取消',
    })

    if (!confirmed) {
      return
    }

    try {
      await reprocessDocument(parseInt(docId))
      toast.success('文档已开始重新处理')
      await onReprocessDocument?.(docId)
    } catch (reprocessError) {
      console.error('重新处理文档失败:', reprocessError)
      toast.error(`重新处理失败: ${getErrorMessage(reprocessError)}`)
    }
  }

  const renderStatus = (processStatus?: number) => {
    const config = statusConfig[processStatus ?? -1] || {
      label: '未知',
      dotClassName: 'bg-muted-foreground/40',
      textClassName: 'text-muted-foreground',
    }

    return (
      <span className={`inline-flex items-center gap-1.5 text-sm ${config.textClassName}`}>
        <span className={`h-1.5 w-1.5 rounded-full ${config.dotClassName}`} />
        {config.label}
      </span>
    )
  }

  if (showDocumentView && selectedDocument) {
    return (
      <div className="w-full">
        <DocumentView
          document={selectedDocument}
          initialChunkId={
            selectedDocument.ID === (initialDocument?.ID || initialDocumentId)
              ? initialChunkId
              : undefined
          }
          onBack={handleBackToList}
          onDelete={async (docId) => {
            await onDeleteDocument(String(docId))
            handleBackToList()
          }}
        />
      </div>
    )
  }

  // 空态三分：首次(无文档无搜索)给居中 CTA 并藏搜索框；搜索空给紧凑提示；加载走骨架
  const isFirstRun = !isLoading && !error && documents.length === 0 && !searchQuery
  const isFilteredEmpty = !isLoading && !error && documents.length === 0 && Boolean(searchQuery)

  return (
    <div className="space-y-4">
      {!isFirstRun && !isLoading && !error && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="relative w-full max-w-xs">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="搜索文档"
              className="h-9 border-border/60 bg-card pl-9 shadow-none"
              value={searchQuery}
              onChange={(event) => setSearchQuery(event.target.value)}
            />
          </div>
          <span className="text-xs text-muted-foreground">共 {total} 篇文档</span>
        </div>
      )}

      {isLoading ? (
        <div className="space-y-2">
          <Skeleton className="h-9 w-80" />
          <Skeleton className="h-[320px] w-full rounded-xl" />
        </div>
      ) : error ? (
        <div className="rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
          {getErrorMessage(error, '加载文档出错')}
        </div>
      ) : isFirstRun ? (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-20 text-center">
          <FileText className="h-8 w-8 text-muted-foreground/50" strokeWidth={1.5} />
          <h3 className="mt-5 font-serif text-lg font-semibold tracking-tight text-foreground">
            上传第一份文档
          </h3>
          <p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">
            {knowledgeBaseName ? `「${knowledgeBaseName}」还没有文档。` : ''}
            上传产品资料、SOP 或 FAQ 后，系统会自动解析并生成知识点。
          </p>
          <Button className="mt-6" onClick={onUploadClick}>
            <Upload className="mr-2 h-4 w-4" />
            上传文档
          </Button>
        </div>
      ) : isFilteredEmpty ? (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-14 text-center">
          <p className="text-sm text-muted-foreground">没有匹配「{searchQuery}」的文档</p>
          <Button variant="ghost" size="sm" className="mt-3" onClick={() => setSearchQuery('')}>
            清除搜索
          </Button>
        </div>
      ) : (
        <div className="overflow-hidden rounded-xl border border-border/60 bg-card">
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="w-[42%]">
                    <button
                      type="button"
                      className="flex items-center gap-1 text-left font-medium text-muted-foreground transition-colors hover:text-foreground"
                      onClick={() => handleSort('title')}
                    >
                      文档
                      {sortField === 'title' && <ArrowUpDown className="h-3 w-3" />}
                    </button>
                  </TableHead>
                  <TableHead>
                    <button
                      type="button"
                      className="flex items-center gap-1 text-left font-medium text-muted-foreground transition-colors hover:text-foreground"
                      onClick={() => handleSort('fileType')}
                    >
                      类型
                      {sortField === 'fileType' && <ArrowUpDown className="h-3 w-3" />}
                    </button>
                  </TableHead>
                  <TableHead>
                    <button
                      type="button"
                      className="flex items-center gap-1 text-left font-medium text-muted-foreground transition-colors hover:text-foreground"
                      onClick={() => handleSort('UpdatedAt')}
                    >
                      更新时间
                      {sortField === 'UpdatedAt' && <ArrowUpDown className="h-3 w-3" />}
                    </button>
                  </TableHead>
                  <TableHead>
                    <button
                      type="button"
                      className="flex items-center gap-1 text-left font-medium text-muted-foreground transition-colors hover:text-foreground"
                      onClick={() => handleSort('processStatus')}
                    >
                      状态
                      {sortField === 'processStatus' && <ArrowUpDown className="h-3 w-3" />}
                    </button>
                  </TableHead>
                  <TableHead className="w-36" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {sortedDocuments.map((doc) => (
                  <TableRow
                    key={doc.ID}
                    className="group cursor-pointer"
                    onClick={() => handleViewDocument(String(doc.ID))}
                  >
                    <TableCell className="max-w-[360px]">
                      <div className="truncate font-medium text-foreground">
                        {getDocumentTitle(doc)}
                      </div>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      {getDocumentTypeLabel(doc.fileType)}
                    </TableCell>
                    <TableCell className="whitespace-nowrap text-sm text-muted-foreground">
                      {formatDateTime(doc.UpdatedAt)}
                    </TableCell>
                    <TableCell>
                      <div className="max-w-xs space-y-1">
                        {renderStatus(doc.processStatus)}
                        {doc.processStatus === 3 && doc.errorMessage ? (
                          <p
                            className="line-clamp-2 text-xs leading-5 text-destructive/80"
                            title={doc.errorMessage}
                          >
                            {doc.errorMessage}
                          </p>
                        ) : null}
                      </div>
                    </TableCell>
                    <TableCell>
                      {/* 行操作按需呈现：hover 才出现 */}
                      <div
                        className="flex items-center justify-end gap-0.5 opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100"
                        onClick={(event) => event.stopPropagation()}
                      >
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-8 text-muted-foreground hover:text-foreground"
                          onClick={() => handleViewDocument(String(doc.ID))}
                          title="查看文档"
                        >
                          <Eye className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-8 text-muted-foreground hover:text-foreground"
                          onClick={() => handleDownloadDocument(doc.filePath)}
                          disabled={!doc.filePath}
                          title="下载文档"
                        >
                          <Download className="h-4 w-4" />
                        </Button>
                        {doc.processStatus === 3 && (
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground hover:text-foreground"
                            onClick={() => handleReprocessDocument(String(doc.ID))}
                            title="重新处理文档"
                          >
                            <RefreshCw className="h-4 w-4" />
                          </Button>
                        )}
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-8 text-muted-foreground hover:text-destructive"
                          onClick={() => handleDeleteDocument(String(doc.ID))}
                          disabled={isDeleting}
                          title="删除文档"
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </div>
      )}

      {!isLoading && total > pageSize && (
        <div className="flex items-center justify-center gap-4 pt-2 text-sm text-muted-foreground">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onPageChange(page - 1)}
            disabled={page <= 1}
          >
            上一页
          </Button>
          <span>
            {page} / {Math.ceil(total / pageSize)}
          </span>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onPageChange(page + 1)}
            disabled={page * pageSize >= total}
          >
            下一页
          </Button>
        </div>
      )}

      <ConfirmDialog />
    </div>
  )
}

export default DocumentsTable
