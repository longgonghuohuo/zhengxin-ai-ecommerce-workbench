import { useState, useMemo } from 'react'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Check,
  Copy,
  ExternalLink,
  FileText,
  MessageSquareQuote,
  Pencil,
  Search,
} from 'lucide-react'
import { searchKnowledgeBase } from '../../api'
import { ChunkFormDialog } from '../chunk-form-dialog'
import { QaItemFormDialog } from '../qa-item-form-dialog'
import { AttachmentRichText, getAttachmentPlainText } from '../attachment-rich-text'
import { KnowledgeSearchBase } from './knowledge-search-base'
import { Button } from '@/components/ui/button'
import type { ChunkResponse, KnowledgeBaseResponse, KnowledgeRetrieveResult } from '../../types'
import { toast } from 'sonner'

// 统一搜索结果
interface SearchResult {
  id: string
  knowledgeBaseID: number
  documentID: number
  chunkID: number
  qaItemID: number
  resourceID: number
  resourceType: 'chunk' | 'qa'
  content: string
  score: number
  total: number
  kbName: string
  source?: number
  query?: string
  document?: string
  kb?: KnowledgeBaseResponse
  CreatedAt?: string
  UpdatedAt?: string
  matchedQuestion?: string
  answer?: string
  document_info?: KnowledgeRetrieveResult['document_info']
}

// 组件属性接口
interface KnowledgeBaseSearchProps {
  knowledgeBaseId?: string
  knowledgeBaseType?: 'kb'
  showFilters?: boolean
  showHistory?: boolean
  className?: string
  contentType?: 'document' | 'qa'
}

// 相关度文字色（暗色安全 token 变体），不再用彩色胶囊
const getScoreClassName = (score: number): string => {
  const safeScore = Math.max(0, Math.min(1, score))
  if (safeScore > 0.8) return 'text-emerald-600 dark:text-emerald-400'
  if (safeScore > 0.5) return 'text-amber-600 dark:text-amber-400'
  return 'text-destructive'
}

interface SearchResultCardProps {
  result: SearchResult
  onEdit: (result: SearchResult) => void
}

/**
 * 搜索结果卡（Claude 风）：quiet 边框卡，来源与相关度做成一行 meta，操作 hover 才出现。
 */
const SearchResultCard = ({ result, onEdit }: SearchResultCardProps) => {
  const isQaResult = result.resourceType === 'qa'
  const cleanContent = result.content?.replace(/<[^>]*>?/gm, '') || ''
  const plainTextContent = isQaResult ? getAttachmentPlainText(result.content) : cleanContent
  const [copied, setCopied] = useState(false)

  // 复制内容到剪贴板
  const copyToClipboard = () => {
    navigator.clipboard
      .writeText(plainTextContent)
      .then(() => {
        setCopied(true)
        toast.success('内容已复制到剪贴板')
        setTimeout(() => setCopied(false), 2000)
      })
      .catch((err) => {
        console.error('复制失败:', err)
        toast.error('复制失败')
      })
  }

  const sourceTitle = isQaResult
    ? result.matchedQuestion || '命中的问题'
    : result.document_info?.title || (result.document_info ? `文档 ${result.document_info.ID}` : '')

  const SourceIcon = isQaResult ? MessageSquareQuote : FileText

  return (
    <div className="group flex flex-col rounded-xl border border-border/60 bg-card p-4 transition-colors hover:border-border">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-1.5 text-sm text-foreground">
            <SourceIcon className="h-4 w-4 shrink-0 text-muted-foreground" strokeWidth={1.5} />
            <span className="truncate font-medium" title={sourceTitle}>
              {sourceTitle || result.kbName}
            </span>
          </div>
          <div className="mt-1 flex flex-wrap items-center gap-x-1.5 text-xs text-muted-foreground">
            <span className="truncate">{result.kbName}</span>
            <span>·</span>
            <span className={getScoreClassName(result.score)}>
              相关度 {Math.min(100, Math.max(0, Math.round(result.score * 100)))}%
            </span>
            {(result.document_info?.totalPages ?? 0) > 0 && (
              <>
                <span>·</span>
                <span>{result.document_info?.totalPages} 页</span>
              </>
            )}
          </div>
        </div>

        {/* 操作按需呈现：hover 才出现 */}
        <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100">
          <Button
            variant="ghost"
            size="icon"
            onClick={copyToClipboard}
            className="size-7 text-muted-foreground hover:text-foreground"
            title="复制内容"
          >
            {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
          </Button>

          {(result.chunkID > 0 || result.qaItemID > 0) && (
            <Button
              variant="ghost"
              size="icon"
              className="size-7 text-muted-foreground hover:text-foreground"
              onClick={() => onEdit(result)}
              title={isQaResult ? '编辑QA问答' : '编辑知识块'}
            >
              <Pencil className="h-3.5 w-3.5" />
            </Button>
          )}

          {result.document_info?.filePath && (
            <Button
              variant="ghost"
              size="icon"
              className="size-7 text-muted-foreground hover:text-foreground"
              onClick={() => window.open(result.document_info?.filePath, '_blank')}
              title="查看原文档"
            >
              <ExternalLink className="h-3.5 w-3.5" />
            </Button>
          )}
        </div>
      </div>

      <div className="mt-3 max-h-[200px] overflow-y-auto break-words text-sm leading-6 text-muted-foreground">
        {isQaResult ? <AttachmentRichText content={result.content} compact={true} /> : cleanContent}
      </div>
    </div>
  )
}

/**
 * 知识库搜索组件
 * 专门用于搜索普通知识库内容，支持混合模式
 */
export function KnowledgeBaseSearch({
  knowledgeBaseId,
  knowledgeBaseType = 'kb',
  showFilters = true,
  showHistory = true,
  className = '',
  contentType,
}: KnowledgeBaseSearchProps) {
  const [results, setResults] = useState<SearchResult[]>([])
  const [editingResult, setEditingResult] = useState<SearchResult | null>(null)
  const [isEditDialogOpen, setIsEditDialogOpen] = useState(false)
  const [lastSearchPayload, setLastSearchPayload] = useState<{
    query: string
    topK: number
    scoreThreshold: number
    knowledgeBaseIDs: number[]
  } | null>(null)

  const editingChunk = useMemo<ChunkResponse | null>(() => {
    if (!editingResult || editingResult.chunkID <= 0) {
      return null
    }

    return {
      ID: editingResult.chunkID,
      content: editingResult.content,
      documentID: editingResult.documentID,
      CreatedAt: editingResult.document_info?.CreatedAt || new Date().toISOString(),
      UpdatedAt:
        editingResult.document_info?.UpdatedAt ||
        editingResult.document_info?.CreatedAt ||
        new Date().toISOString(),
    }
  }, [editingResult])

  const handleEditResult = (result: SearchResult) => {
    setEditingResult(result)
    setIsEditDialogOpen(true)
  }

  const runSearch = async (payload: {
    query: string
    topK: number
    scoreThreshold: number
    knowledgeBaseIDs: number[]
  }) => {
    const response = await searchKnowledgeBase(payload)
    const searchResults = response.map((item, index): SearchResult => {
      const resourceType = item.resourceType || (item.qaItemID ? 'qa' : 'chunk')
      const resourceID = item.resourceID || item.source || 0
      const content =
        resourceType === 'qa' ? item.answer || item.document || '' : item.document || ''

      return {
        id: `kb-${item.ID}-${item.source || '0'}-${index}`,
        knowledgeBaseID: item.kb?.ID || item.ID,
        documentID: item.document_info?.ID || 0,
        chunkID: resourceType === 'chunk' ? resourceID : 0,
        qaItemID: item.qaItemID || 0,
        resourceID,
        resourceType,
        content,
        score: item.score,
        total: content.length,
        kbName: item.kb?.name || item.name || '',
        source: item.source,
        query: item.query,
        document: item.document,
        kb: item.kb,
        CreatedAt: item.CreatedAt,
        UpdatedAt: item.UpdatedAt,
        matchedQuestion: item.matchedQuestion,
        answer: item.answer,
        document_info: item.document_info || null,
      }
    })

    setResults(searchResults)
    return searchResults
  }

  const handleEditSuccess = async () => {
    setIsEditDialogOpen(false)
    setEditingResult(null)

    if (!lastSearchPayload) {
      return
    }

    try {
      await runSearch(lastSearchPayload)
      toast.success('搜索结果已刷新')
    } catch (error) {
      console.error('刷新搜索结果失败:', error)
    }
  }

  // 处理搜索
  const handleSearch = async (
    query: string,
    kbs: { id: string; type: string; name: string }[],
    topK: number,
    threshold: number
  ) => {
    // kbs已经在KnowledgeSearchBase中过滤过，只包含kb类型
    // 提取知识库ID
    const kbIds = kbs.map((kb) => parseInt(kb.id))

    const payload = {
      query: query.trim(),
      topK,
      scoreThreshold: threshold,
      knowledgeBaseIDs: kbIds,
    }

    setLastSearchPayload(payload)

    try {
      return await runSearch(payload)
    } catch (error) {
      console.error('搜索失败:', error)
      setResults([])
      return []
    }
  }

  // 渲染搜索结果
  const renderSearchResults = (isSearching: boolean, hasSearched: boolean) => {
    if (isSearching) {
      return renderSkeletons()
    }

    if (hasSearched && results.length === 0) {
      return renderEmptyState()
    }

    return (
      <div>
        <ChunkFormDialog
          open={isEditDialogOpen && editingResult?.resourceType === 'chunk'}
          onOpenChange={(open) => {
            setIsEditDialogOpen(open)
            if (!open) {
              setEditingResult(null)
            }
          }}
          knowledgeBaseID={editingResult?.knowledgeBaseID || 0}
          documentID={editingResult?.documentID || 0}
          chunk={editingChunk}
          onSuccess={handleEditSuccess}
        />
        <QaItemFormDialog
          open={isEditDialogOpen && editingResult?.resourceType === 'qa'}
          onOpenChange={(open) => {
            setIsEditDialogOpen(open)
            if (!open) {
              setEditingResult(null)
            }
          }}
          knowledgeBaseID={editingResult?.knowledgeBaseID || 0}
          qaItemId={editingResult?.qaItemID || 0}
          onSuccess={handleEditSuccess}
        />
        {hasSearched && results.length > 0 && (
          <div className="mb-4 text-xs text-muted-foreground">找到 {results.length} 条匹配</div>
        )}

        <ScrollArea className="h-[calc(100vh-400px)]">
          <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
            {results.map((result) => (
              <SearchResultCard key={result.id} result={result} onEdit={handleEditResult} />
            ))}
          </div>
        </ScrollArea>
      </div>
    )
  }

  // 渲染空结果状态
  const renderEmptyState = () => (
    <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-16 text-center">
      <Search className="h-6 w-6 text-muted-foreground/50" strokeWidth={1.5} />
      <h3 className="mt-3 text-sm font-medium text-foreground">没有找到相关内容</h3>
      <p className="mt-1 text-sm text-muted-foreground">试试其他关键词，或调低相关度阈值</p>
    </div>
  )

  // 渲染加载中的骨架屏
  const renderSkeletons = () => (
    <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
      {Array(6)
        .fill(0)
        .map((_, idx) => (
          <div key={idx} className="rounded-xl border border-border/60 bg-card p-4">
            <Skeleton className="h-5 w-2/3" />
            <Skeleton className="mt-2 h-3.5 w-1/2" />
            <div className="mt-4 space-y-2">
              <Skeleton className="h-3 w-full" />
              <Skeleton className="h-3 w-full" />
              <Skeleton className="h-3 w-3/4" />
            </div>
          </div>
        ))}
    </div>
  )

  return (
    <KnowledgeSearchBase
      knowledgeBaseId={knowledgeBaseId}
      knowledgeBaseType={knowledgeBaseType}
      showFilters={showFilters}
      showHistory={showHistory}
      className={className}
      contentType={contentType}
      onSearch={handleSearch}
      renderResults={renderSearchResults}
      searchHistoryKey="nuwaKnowledgeBaseSearchHistory"
    />
  )
}
