import { useState } from 'react'
import { ArrowLeft, ArrowRight, Search, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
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
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/store/auth.store'
import { useDeleteStyleTable, useStyleTables, useStylePresets } from '../hooks/use-style-clone'
import type { StylePreset, StyleTable } from '../types'
import { StyleLibraryImage } from './style-library-image'
import { StylePresetDetail } from './style-preset-detail'

interface StyleTableLibraryProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onApply: (table: StyleTable) => void
  onApplyPreset: (preset: StylePreset) => void
}

const PAGE_SIZE = 12

const StyleLibraryContent = ({
  open,
  onOpenChange,
  onApply,
  onApplyPreset,
}: StyleTableLibraryProps) => {
  const [source, setSource] = useState<'official' | 'saved'>('official')
  const [keyword, setKeyword] = useState('')
  const [category, setCategory] = useState('all')
  const [page, setPage] = useState(1)
  const [selectedPreset, setSelectedPreset] = useState<StylePreset | null>(null)
  const [selectedTable, setSelectedTable] = useState<StyleTable | null>(null)
  const [pendingDelete, setPendingDelete] = useState<StyleTable | null>(null)
  const orgId = useAuthStore((s) => s.user?.org_id ?? 0)
  const saved = useStyleTables(
    { page, pageSize: PAGE_SIZE, keyword: keyword.trim() },
    open && source === 'saved'
  )
  const official = useStylePresets(open && source === 'official')
  const removeTable = useDeleteStyleTable()
  const rows = saved.data?.list ?? []
  const presets = official.data ?? []
  const categories = [...new Set(presets.map((item) => item.category))]
  const filtered = presets.filter(
    (item) =>
      (category === 'all' || item.category === category) &&
      `${item.name} ${item.category} ${item.tags.join(' ')} ${item.description} ${item.suitableFor.join(' ')}`
        .toLocaleLowerCase()
        .includes(keyword.trim().toLocaleLowerCase())
  )
  const query = source === 'official' ? official : saved
  const total = source === 'official' ? filtered.length : (saved.data?.total ?? 0)
  const hasFilters = keyword.trim() !== '' || (source === 'official' && category !== 'all')
  const showFilters =
    hasFilters || (source === 'official' ? presets.length > 0 : (saved.data?.total ?? 0) > 0)
  const detail = selectedPreset || selectedTable
  const changeSource = (next: 'official' | 'saved') => {
    setSource(next)
    setKeyword('')
    setCategory('all')
    setPage(1)
    setSelectedPreset(null)
    setSelectedTable(null)
  }

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent className="w-full overflow-y-auto sm:w-[min(960px,90vw)] sm:max-w-[960px]">
          <SheetHeader>
            <SheetTitle>风格库</SheetTitle>
            <SheetDescription>
              先看图选风格，再放入你的商品。已有参考图也可以继续上传反推。
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-5 px-4 pb-6">
            {detail ? (
              <>
                <div className="sticky top-0 z-10 flex items-center justify-between gap-2 bg-background py-2">
                  <Button
                    variant="ghost"
                    onClick={() => {
                      setSelectedPreset(null)
                      setSelectedTable(null)
                    }}
                  >
                    <ArrowLeft className="mr-2 h-4 w-4" />
                    返回风格库
                  </Button>
                  <Button
                    className="shrink-0"
                    onClick={() =>
                      selectedPreset
                        ? onApplyPreset(selectedPreset)
                        : selectedTable && onApply(selectedTable)
                    }
                  >
                    使用这套风格
                    <ArrowRight className="ml-2 h-4 w-4" />
                  </Button>
                </div>
                {selectedPreset ? (
                  <StylePresetDetail preset={selectedPreset} />
                ) : (
                  selectedTable && (
                    <div className="space-y-4">
                      <h3 className="text-lg font-medium">{selectedTable.name}</h3>
                      <p className="text-sm text-muted-foreground">
                        {selectedTable.styleSummary || '暂无风格概括'}
                      </p>
                      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                        {(selectedTable.referenceImageUrls?.length
                          ? selectedTable.referenceImageUrls
                          : [selectedTable.coverUrl]
                        ).map((url, i) => (
                          <StyleLibraryImage
                            key={`${url}-${i}`}
                            src={url}
                            alt={`${selectedTable.name}参考 ${i + 1}`}
                            className="aspect-[2/3] rounded-lg"
                          />
                        ))}
                      </div>
                      <details className="text-sm">
                        <summary className="cursor-pointer">查看已保存的风格规则</summary>
                        <p className="mt-3 whitespace-pre-wrap text-muted-foreground">
                          {selectedTable.stylePrompt ||
                            '此记录尚无可用风格规则，请补充参考图重新反推。'}
                        </p>
                      </details>
                    </div>
                  )
                )}
              </>
            ) : (
              <>
                <div role="group" aria-label="风格来源" className="flex gap-2 border-b pb-3">
                  <Button
                    aria-pressed={source === 'official'}
                    variant={source === 'official' ? 'secondary' : 'ghost'}
                    onClick={() => changeSource('official')}
                  >
                    官方预设
                  </Button>
                  <Button
                    aria-pressed={source === 'saved'}
                    variant={source === 'saved' ? 'secondary' : 'ghost'}
                    onClick={() => changeSource('saved')}
                  >
                    {orgId ? '本组织风格' : '我的风格'}
                  </Button>
                </div>
                {source === 'official' && presets.length > 0 && (
                  <div role="group" aria-label="风格方向" className="flex flex-wrap gap-2">
                    {['all', ...categories].map((value) => (
                      <Button
                        key={value}
                        size="sm"
                        variant={category === value ? 'secondary' : 'ghost'}
                        aria-pressed={category === value}
                        onClick={() => setCategory(value)}
                      >
                        {value === 'all' ? '全部风格' : value}
                      </Button>
                    ))}
                  </div>
                )}
                {showFilters && (
                  <div className="flex flex-wrap gap-2">
                    <div className="relative min-w-48 flex-1">
                      <Search className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
                      <Input
                        aria-label="搜索风格"
                        value={keyword}
                        onChange={(e) => {
                          setKeyword(e.target.value)
                          setPage(1)
                        }}
                        placeholder={
                          source === 'official' ? '搜索风格、场景或标签' : '搜索已保存的风格名称'
                        }
                        className="pl-9"
                      />
                    </div>
                    {source === 'official' && (
                      <select
                        aria-label="风格分类"
                        value={category}
                        onChange={(e) => setCategory(e.target.value)}
                        className="h-10 rounded-md border border-input bg-background px-3 text-sm"
                      >
                        <option value="all">全部分类</option>
                        {categories.map((value) => (
                          <option key={value} value={value}>
                            {value}
                          </option>
                        ))}
                      </select>
                    )}
                  </div>
                )}
                {query.isLoading ? (
                  <div className="grid grid-cols-2 gap-4">
                    {[0, 1].map((i) => (
                      <Skeleton key={i} className="h-80 rounded-lg" />
                    ))}
                  </div>
                ) : query.isError ? (
                  <div role="alert" className="space-y-3 py-12 text-center">
                    <p className="text-sm">{query.error?.message || '风格库加载失败'}</p>
                    <Button
                      variant="outline"
                      onClick={() => {
                        void query.refetch()
                      }}
                    >
                      重试
                    </Button>
                  </div>
                ) : total === 0 ? (
                  <div className="space-y-3 py-12 text-center text-sm text-muted-foreground">
                    <p>
                      {hasFilters
                        ? '没有符合条件的风格'
                        : source === 'official'
                          ? '官方预设暂未发布，可以上传参考图创建自己的风格'
                          : '还没有保存的风格，上传 3–8 张参考图反推后即可存入这里'}
                    </p>
                    {hasFilters ? (
                      <Button
                        variant="ghost"
                        onClick={() => {
                          setKeyword('')
                          setCategory('all')
                          setPage(1)
                        }}
                      >
                        清空筛选
                      </Button>
                    ) : (
                      <Button variant="outline" onClick={() => onOpenChange(false)}>
                        返回工作台
                      </Button>
                    )}
                  </div>
                ) : (
                  <>
                    {source === 'official' && (
                      <p className="text-xs text-muted-foreground" aria-live="polite">
                        {category === 'all' ? '全部风格' : category} · {filtered.length} 套
                        <span className="ml-2">每套含多张示例与摄影规则</span>
                      </p>
                    )}
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                      {source === 'official'
                        ? filtered.map((preset) => (
                            <button
                              key={preset.key}
                              className="overflow-hidden rounded-xl border text-left transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                              onClick={() => setSelectedPreset(preset)}
                              aria-label={`查看${preset.name}`}
                            >
                              <StyleLibraryImage
                                src={preset.referenceImageUrls[0]}
                                alt={preset.name}
                                className="aspect-[2/3]"
                              />
                              <div className="space-y-2 p-3">
                                <div className="flex items-center justify-between gap-2">
                                  <span className="font-medium">{preset.name}</span>
                                  <Badge variant="outline">AI 示例</Badge>
                                </div>
                                <p className="line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                                  {preset.description}
                                </p>
                                <div className="flex flex-wrap gap-1">
                                  {preset.tags.map((tag) => (
                                    <Badge key={tag} variant="secondary">
                                      {tag}
                                    </Badge>
                                  ))}
                                </div>
                              </div>
                            </button>
                          ))
                        : rows.map((table) => (
                            <article key={table.ID} className="overflow-hidden rounded-xl border">
                              <button
                                className="w-full text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                onClick={() => setSelectedTable(table)}
                                aria-label={`查看${table.name}`}
                              >
                                <StyleLibraryImage
                                  src={table.referenceImageUrls?.[0] ?? table.coverUrl}
                                  alt={table.name}
                                  className="aspect-[2/3]"
                                />
                                <div className="space-y-2 p-3">
                                  <p className="truncate font-medium">{table.name}</p>
                                  <p className="line-clamp-2 text-xs text-muted-foreground">
                                    {table.styleSummary || '暂无风格概括'}
                                  </p>
                                  <p className="text-xs text-muted-foreground">
                                    {table.referenceImageUrls?.length ?? (table.coverUrl ? 1 : 0)}{' '}
                                    张样本 · 已用于出图 {table.usageCount} 次
                                  </p>
                                  <Badge variant="secondary">
                                    {table.analysisVersion?.startsWith('multi-reference-')
                                      ? '多图反推'
                                      : '单图草稿'}
                                  </Badge>
                                </div>
                              </button>
                              <div className="flex justify-between gap-2 px-3 pb-3">
                                <Button
                                  variant="secondary"
                                  size="sm"
                                  onClick={() => onApply(table)}
                                >
                                  套用
                                </Button>
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  disabled={removeTable.isPending}
                                  onClick={() => setPendingDelete(table)}
                                  aria-label={`删除 ${table.name}`}
                                >
                                  <Trash2 className="h-4 w-4" />
                                </Button>
                              </div>
                            </article>
                          ))}
                    </div>
                    {source === 'saved' && (
                      <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                        <span>
                          共 {total} 套 · 第 {page} 页
                        </span>
                        <div className="flex gap-2">
                          <Button
                            variant="outline"
                            size="sm"
                            disabled={page <= 1 || saved.isFetching}
                            onClick={() => setPage((p) => p - 1)}
                          >
                            上一页
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            disabled={page * PAGE_SIZE >= total || saved.isFetching}
                            onClick={() => setPage((p) => p + 1)}
                          >
                            下一页
                          </Button>
                        </div>
                      </div>
                    )}
                  </>
                )}
              </>
            )}
          </div>
        </SheetContent>
      </Sheet>
      <AlertDialog
        open={pendingDelete !== null}
        onOpenChange={(value) => {
          if (!value && !removeTable.isPending) setPendingDelete(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除风格</AlertDialogTitle>
            <AlertDialogDescription>
              删除“{pendingDelete?.name}”后，它将从风格库移除；已生成图片不受影响。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={removeTable.isPending}>取消</AlertDialogCancel>
            <AlertDialogAction
              disabled={removeTable.isPending}
              onClick={(event) => {
                event.preventDefault()
                if (!pendingDelete) return
                removeTable.mutate(pendingDelete.ID, {
                  onSuccess: () => {
                    setPendingDelete(null)
                    if (rows.length === 1 && page > 1) setPage(page - 1)
                  },
                })
              }}
            >
              {removeTable.isPending ? '删除中…' : '删除'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

export const StyleTableLibrary = (props: StyleTableLibraryProps) => {
  const userId = useAuthStore((s) => s.user?.ID ?? 0)
  const orgId = useAuthStore((s) => s.user?.org_id ?? 0)
  return <StyleLibraryContent key={`${orgId}:${userId}:${props.open}`} {...props} />
}
