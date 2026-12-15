import { useEffect, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Input } from '@/components/ui/input'
import { MultiSelect } from '@/components/common/MultiSelect'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { AlertCircle, Search, SlidersHorizontal, Trash2 } from 'lucide-react'
import { getKnowledgeBaseList } from '../../api'
import type { KnowledgeBaseResponse } from '../../types'
import { toast } from 'sonner'

interface SearchHistoryEntry {
  query: string
  kbIds: string[]
  kbNames: string[]
  timestamp: string
  resultCount: number
}

const normalizeSearchHistory = (value: unknown): SearchHistoryEntry[] => {
  if (!Array.isArray(value)) {
    return []
  }

  return value.flatMap((entry) => {
    if (!entry || typeof entry !== 'object') {
      return []
    }

    const candidate = entry as Partial<SearchHistoryEntry> & {
      knowledgeBaseNames?: unknown
    }

    const kbIds = Array.isArray(candidate.kbIds)
      ? candidate.kbIds.filter((item): item is string => typeof item === 'string')
      : []

    const kbNames = Array.isArray(candidate.kbNames)
      ? candidate.kbNames.filter((item): item is string => typeof item === 'string')
      : Array.isArray(candidate.knowledgeBaseNames)
        ? candidate.knowledgeBaseNames.filter((item): item is string => typeof item === 'string')
        : []

    if (typeof candidate.query !== 'string' || candidate.query.trim() === '') {
      return []
    }

    return [
      {
        query: candidate.query,
        kbIds,
        kbNames,
        timestamp:
          typeof candidate.timestamp === 'string' ? candidate.timestamp : new Date().toISOString(),
        resultCount: typeof candidate.resultCount === 'number' ? candidate.resultCount : 0,
      },
    ]
  })
}

interface KnowledgeBaseInfo {
  id: string
  name: string
}

interface KnowledgeSearchBaseProps {
  knowledgeBaseId?: string
  knowledgeBaseType?: 'kb'
  showFilters?: boolean
  showHistory?: boolean
  className?: string
  contentType?: 'document' | 'qa'
  onSearch: (
    query: string,
    kb: Array<{ id: string; name: string; type: 'kb' }>,
    topK: number,
    threshold: number
  ) => Promise<unknown>
  renderResults: (isSearching: boolean, hasSearched: boolean) => ReactNode
  renderInitialState?: () => ReactNode
  searchHistoryKey?: string
}

const DEFAULT_SEARCH_HISTORY_KEY = 'nuwaKnowledgeSearchHistory'

// 下划线式 quiet tab（Claude 风）
const tabTriggerClassName =
  'rounded-none border-0 border-b-2 border-transparent bg-transparent px-0 pb-2.5 pt-0 text-sm text-muted-foreground shadow-none transition-colors hover:text-foreground data-[state=active]:border-b-foreground data-[state=active]:bg-transparent data-[state=active]:text-foreground data-[state=active]:shadow-none'

/**
 * 知识检索基座（Claude 风）：
 * 大输入框是主角；检索参数收进「筛选」开关按需展开；结果/历史用下划线 tabs。
 */
export function KnowledgeSearchBase({
  knowledgeBaseId,
  showFilters = true,
  showHistory = true,
  className = '',
  contentType,
  onSearch,
  renderResults,
  renderInitialState,
  searchHistoryKey = DEFAULT_SEARCH_HISTORY_KEY,
}: KnowledgeSearchBaseProps) {
  const [query, setQuery] = useState('')
  const [isSearching, setIsSearching] = useState(false)
  const [hasSearched, setHasSearched] = useState(false)
  const [topK, setTopK] = useState(5)
  const [scoreThreshold, setScoreThreshold] = useState(0.5)
  const [activeTab, setActiveTab] = useState('results')
  const [isFilterOpen, setIsFilterOpen] = useState(false)

  const [knowledgeBases, setKnowledgeBases] = useState<KnowledgeBaseInfo[]>([])
  const [isLoadingKbs, setIsLoadingKbs] = useState(false)
  const [selectedKbIds, setSelectedKbIds] = useState<string[]>([])

  const [searchHistory, setSearchHistory] = useState<SearchHistoryEntry[]>(() => {
    try {
      const stored = localStorage.getItem(searchHistoryKey)
      if (!stored) {
        return []
      }

      return normalizeSearchHistory(JSON.parse(stored))
    } catch {
      return []
    }
  })

  useEffect(() => {
    if (!showHistory) return
    localStorage.setItem(searchHistoryKey, JSON.stringify(searchHistory))
  }, [searchHistory, showHistory, searchHistoryKey])

  useEffect(() => {
    const fetchKnowledgeBases = async () => {
      setIsLoadingKbs(true)
      try {
        const resp = await getKnowledgeBaseList({ page: 1, pageSize: 100, contentType })
        const list = (resp.list || []).map((kb: KnowledgeBaseResponse) => ({
          id: String(kb.ID),
          name: kb.name,
        }))
        setKnowledgeBases(list)

        if (knowledgeBaseId && list.some((kb) => kb.id === knowledgeBaseId)) {
          setSelectedKbIds([knowledgeBaseId])
        } else if (list.length > 0) {
          setSelectedKbIds(list.map((kb) => kb.id))
        }
      } catch (error: unknown) {
        toast.error(error instanceof Error ? error.message : '无法加载知识库列表')
      } finally {
        setIsLoadingKbs(false)
      }
    }

    fetchKnowledgeBases()
  }, [contentType, knowledgeBaseId])

  const doSearch = async (q: string, kbIds: string[]) => {
    if (!q.trim() || kbIds.length === 0 || isSearching) return
    setIsSearching(true)
    setHasSearched(false)
    try {
      const kbs = knowledgeBases
        .filter((kb) => kbIds.includes(kb.id))
        .map((kb) => ({ ...kb, type: 'kb' as const }))
      const results = await onSearch(q, kbs, topK, scoreThreshold)
      if (showHistory) {
        setSearchHistory((prev) =>
          [
            {
              query: q,
              kbIds,
              kbNames: kbs.map((k) => k.name),
              timestamp: new Date().toISOString(),
              resultCount: Array.isArray(results) ? results.length : 0,
            },
            ...prev,
          ].slice(0, 50)
        )
      }
      setHasSearched(true)
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : '搜索失败，请稍后重试')
      setHasSearched(true)
    } finally {
      setIsSearching(false)
    }
  }

  const renderNoKnowledgeBase = () => (
    <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-16 text-center">
      <AlertCircle className="h-6 w-6 text-muted-foreground/50" strokeWidth={1.5} />
      <h3 className="mt-3 text-sm font-medium text-foreground">尚未创建知识库</h3>
      <p className="mt-1 text-sm text-muted-foreground">请先创建一个知识库并添加内容</p>
    </div>
  )

  return (
    <div className={`flex h-full flex-col ${className}`}>
      <div className="relative">
        <Textarea
          placeholder="输入关键词或问题，Enter 检索…"
          className="min-h-24 rounded-xl border-border/60 bg-card p-4 pr-24 text-base shadow-none"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault()
              doSearch(query, selectedKbIds)
            }
          }}
          disabled={isSearching || selectedKbIds.length === 0}
        />
        <Button
          onClick={() => doSearch(query, selectedKbIds)}
          disabled={isSearching || !query.trim() || selectedKbIds.length === 0}
          className="absolute bottom-3 right-3"
          size="sm"
        >
          <Search className="mr-2 h-4 w-4" />
          {isSearching ? '搜索中…' : '搜索'}
        </Button>
      </div>

      {showFilters && (
        <Collapsible open={isFilterOpen} onOpenChange={setIsFilterOpen} className="mt-3">
          <div className="flex justify-end">
            <CollapsibleTrigger asChild>
              <Button
                variant="ghost"
                size="sm"
                className="text-muted-foreground hover:text-foreground"
              >
                <SlidersHorizontal className="mr-2 h-3.5 w-3.5" />
                检索参数
              </Button>
            </CollapsibleTrigger>
          </div>

          <CollapsibleContent>
            <div className="mt-2 grid grid-cols-1 gap-4 rounded-xl border border-border/60 bg-card p-4 md:grid-cols-3">
              <div>
                <label className="mb-2 block text-xs text-muted-foreground">知识库（可多选）</label>
                <MultiSelect
                  key={`knowledge-base-selector:${selectedKbIds.join(',')}`}
                  options={knowledgeBases.map((kb) => ({ label: kb.name, value: kb.id }))}
                  defaultValue={selectedKbIds}
                  onValueChange={setSelectedKbIds}
                  placeholder={isLoadingKbs ? '加载中...' : '选择知识库'}
                  disabled={isLoadingKbs || !!knowledgeBaseId}
                />
              </div>

              <div>
                <label className="mb-2 block text-xs text-muted-foreground">结果数量 (Top K)</label>
                <Input
                  type="number"
                  value={topK}
                  onChange={(e) => setTopK(Math.min(20, Math.max(1, Number(e.target.value) || 5)))}
                  min={1}
                  max={20}
                  className="border-border/60 bg-background shadow-none"
                />
              </div>

              <div>
                <label className="mb-2 block text-xs text-muted-foreground">相关度阈值</label>
                <Input
                  type="number"
                  value={scoreThreshold}
                  onChange={(e) =>
                    setScoreThreshold(Math.min(1, Math.max(0, Number(e.target.value) || 0.5)))
                  }
                  min={0}
                  max={1}
                  step={0.1}
                  className="border-border/60 bg-background shadow-none"
                />
              </div>
            </div>
          </CollapsibleContent>
        </Collapsible>
      )}

      {knowledgeBases.length === 0 && !isLoadingKbs ? (
        <div className="mt-6">{renderNoKnowledgeBase()}</div>
      ) : (
        <Tabs
          value={activeTab}
          onValueChange={setActiveTab}
          className="mt-6 flex min-h-0 flex-1 flex-col"
        >
          <TabsList className="h-auto w-full justify-start gap-6 rounded-none border-b border-border/60 bg-transparent p-0">
            <TabsTrigger value="results" className={tabTriggerClassName}>
              搜索结果
            </TabsTrigger>
            {showHistory && (
              <TabsTrigger value="history" className={tabTriggerClassName}>
                历史记录
              </TabsTrigger>
            )}
          </TabsList>

          <TabsContent value="results" className="mt-5 min-h-0 flex-1">
            {!hasSearched && !isSearching ? (
              renderInitialState ? (
                renderInitialState()
              ) : (
                <div className="py-12 text-center text-sm text-muted-foreground">
                  输入关键词开始检索
                </div>
              )
            ) : (
              renderResults(isSearching, hasSearched)
            )}
          </TabsContent>

          {showHistory && (
            <TabsContent value="history" className="mt-5 min-h-0 flex-1">
              {searchHistory.length === 0 ? (
                <div className="py-12 text-center text-sm text-muted-foreground">暂无搜索记录</div>
              ) : (
                <>
                  <div className="mb-3 flex justify-end">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="text-muted-foreground hover:text-foreground"
                      onClick={() => {
                        setSearchHistory([])
                        localStorage.removeItem(searchHistoryKey)
                      }}
                    >
                      <Trash2 className="mr-2 h-3.5 w-3.5" />
                      清空历史
                    </Button>
                  </div>
                  <div className="overflow-hidden rounded-xl border border-border/60 bg-card">
                    {searchHistory.map((entry, index) => {
                      const kbNamesText =
                        entry.kbNames.length > 0 ? entry.kbNames.join(', ') : '未命名知识库'

                      return (
                        <button
                          key={`${entry.timestamp}-${index}`}
                          type="button"
                          className="flex w-full items-center gap-4 border-b border-border/60 px-4 py-3 text-left text-sm transition-colors last:border-b-0 hover:bg-muted/40"
                          onClick={() => {
                            setQuery(entry.query)
                            setSelectedKbIds(entry.kbIds)
                            setActiveTab('results')
                            setTimeout(() => doSearch(entry.query, entry.kbIds), 100)
                          }}
                        >
                          <span className="min-w-0 flex-1 truncate font-medium text-foreground">
                            {entry.query}
                          </span>
                          <span
                            className="hidden max-w-[220px] truncate text-muted-foreground sm:block"
                            title={kbNamesText}
                          >
                            {kbNamesText}
                          </span>
                          <span className="shrink-0 text-xs text-muted-foreground">
                            {entry.resultCount} 条
                          </span>
                          <span className="hidden shrink-0 text-xs text-muted-foreground md:block">
                            {new Date(entry.timestamp).toLocaleString('zh-CN')}
                          </span>
                        </button>
                      )
                    })}
                  </div>
                </>
              )}
            </TabsContent>
          )}
        </Tabs>
      )}
    </div>
  )
}
