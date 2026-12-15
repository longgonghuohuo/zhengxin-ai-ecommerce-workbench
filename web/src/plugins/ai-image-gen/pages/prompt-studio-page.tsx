import { useMemo, useRef, useState } from 'react'
import {
  DndContext,
  closestCenter,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core'
import {
  SortableContext,
  useSortable,
  arrayMove,
  rectSortingStrategy,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import {
  GripVertical,
  X,
  Eye,
  EyeOff,
  Copy,
  Trash2,
  Plus,
  Sparkles,
  Languages,
  ChevronRight,
  Search,
  Save,
  Loader2,
  BookText,
} from 'lucide-react'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { toast } from 'sonner'
import { PromptDictManager } from '../components/prompt-dict-manager'
import { usePromptDictWords, usePromptDictTree } from '../hooks/use-prompt-dict'
import { useCreatePromptTemplate } from '../hooks/use-prompt-template'
import { translatePrompt } from '../api/prompt-dict'
import { getSubTypeMeta } from '../components/prompt-subtype'
import type { PromptDictWord, PromptDictTreeNode, PromptSubType } from '../types'

interface Chip {
  id: string
  text: string
  langZh: string
  subType: PromptSubType
  desc: string
  disabled: boolean
}

let chipSeq = 0
const nextId = () => `chip-${Date.now()}-${chipSeq++}`

// 命令判定：以 -- 或 — 开头
const isCommand = (text: string) => text.startsWith('--') || text.startsWith('—')

// 构建词典查找表（text/别名 → 词条），全部小写归一
const buildLookup = (words: PromptDictWord[]) => {
  const map = new Map<string, PromptDictWord>()
  for (const w of words) {
    if (w.text) map.set(w.text.trim().toLowerCase(), w)
    if (w.alias) {
      for (const a of w.alias.split(',')) {
        const k = a.trim().toLowerCase()
        if (k) map.set(k, w)
      }
    }
  }
  return map
}

const makeChip = (rawText: string, lookup: Map<string, PromptDictWord>): Chip => {
  const text = rawText.trim()
  const hit = lookup.get(text.toLowerCase())
  return {
    id: nextId(),
    text,
    langZh: hit?.langZh ?? '',
    subType: (hit?.subType as PromptSubType) ?? (isCommand(text) ? 'command' : 'normal'),
    desc: hit?.desc ?? '',
    disabled: false,
  }
}

// 把整段提示词拆成词条（支持中英文逗号）
const parsePrompt = (raw: string, lookup: Map<string, PromptDictWord>): Chip[] => {
  return raw
    .split(/[,，\n]/)
    .map((t) => t.trim())
    .filter(Boolean)
    .map((t) => makeChip(t, lookup))
}

// ---- 可排序词条 ----
function SortableChip({
  chip,
  onToggle,
  onDelete,
  onEdit,
}: {
  chip: Chip
  onToggle: () => void
  onDelete: () => void
  onEdit: (text: string) => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: chip.id })
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(chip.text)
  const meta = getSubTypeMeta(chip.subType)

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }

  const commitEdit = () => {
    setEditing(false)
    const v = draft.trim()
    if (v && v !== chip.text) onEdit(v)
    else setDraft(chip.text)
  }

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`group relative flex items-center gap-1.5 rounded-lg border px-2 py-1.5 text-sm shadow-sm transition ${meta.chip} ${
        chip.disabled ? 'opacity-40 grayscale' : ''
      }`}
      title={chip.desc || undefined}
    >
      <button
        type="button"
        className="cursor-grab touch-none text-current/60 hover:text-current"
        {...attributes}
        {...listeners}
      >
        <GripVertical className="h-3.5 w-3.5 opacity-50" />
      </button>

      <div className="flex flex-col leading-tight">
        {editing ? (
          <input
            autoFocus
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commitEdit}
            onKeyDown={(e) => {
              if (e.key === 'Enter') commitEdit()
              if (e.key === 'Escape') {
                setDraft(chip.text)
                setEditing(false)
              }
            }}
            className="w-32 rounded border bg-background px-1 py-0.5 text-sm text-foreground outline-none"
          />
        ) : (
          <span
            className={`font-medium ${chip.disabled ? 'line-through' : ''}`}
            onDoubleClick={() => {
              setDraft(chip.text)
              setEditing(true)
            }}
          >
            {chip.text}
          </span>
        )}
        {chip.langZh && (
          <span className="text-[11px] text-current/70">{chip.langZh}</span>
        )}
      </div>

      <div className="ml-1 flex items-center opacity-0 transition group-hover:opacity-100">
        <button
          type="button"
          onClick={onToggle}
          className="rounded p-0.5 hover:bg-black/5 dark:hover:bg-white/10"
          title={chip.disabled ? '启用' : '停用(不计入输出)'}
        >
          {chip.disabled ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
        </button>
        <button
          type="button"
          onClick={onDelete}
          className="rounded p-0.5 hover:bg-black/5 dark:hover:bg-white/10"
          title="删除"
        >
          <X className="h-3.5 w-3.5" />
        </button>
      </div>
    </div>
  )
}

// ---- 词典分类树节点 ----
function DictTreeNode({
  node,
  onPick,
  depth = 0,
}: {
  node: PromptDictTreeNode
  onPick: (w: PromptDictWord) => void
  depth?: number
}) {
  const [open, setOpen] = useState(depth === 0)
  const hasChildren = node.children?.length > 0
  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger asChild>
        <button
          type="button"
          className="flex w-full items-center gap-1 rounded px-1.5 py-1 text-left text-sm font-medium hover:bg-muted"
          style={{ paddingLeft: depth * 10 + 6 }}
        >
          <ChevronRight
            className={`h-3.5 w-3.5 shrink-0 transition-transform ${open ? 'rotate-90' : ''}`}
          />
          <span className="truncate">{node.name}</span>
          <span className="ml-auto text-xs text-muted-foreground">
            {node.words?.length || ''}
          </span>
        </button>
      </CollapsibleTrigger>
      <CollapsibleContent>
        {node.words?.length > 0 && (
          <div className="flex flex-wrap gap-1 px-2 py-1.5" style={{ paddingLeft: depth * 10 + 18 }}>
            {node.words.map((w) => {
              const meta = getSubTypeMeta(w.subType)
              return (
                <button
                  key={w.ID}
                  type="button"
                  onClick={() => onPick(w)}
                  title={w.desc || w.text}
                  className={`rounded-md border px-1.5 py-0.5 text-xs transition hover:scale-105 ${meta.chip}`}
                >
                  {w.langZh || w.text}
                </button>
              )
            })}
          </div>
        )}
        {hasChildren &&
          node.children.map((child) => (
            <DictTreeNode key={child.fullPath} node={child} onPick={onPick} depth={depth + 1} />
          ))}
      </CollapsibleContent>
    </Collapsible>
  )
}

export const PromptStudioPage = () => {
  const { data: dictWords = [] } = usePromptDictWords()
  const { data: tree = [] } = usePromptDictTree()
  const createTemplate = useCreatePromptTemplate()

  const lookup = useMemo(() => buildLookup(dictWords), [dictWords])

  const [chips, setChips] = useState<Chip[]>([])
  const [addText, setAddText] = useState('')
  const [importOpen, setImportOpen] = useState(false)
  const [importText, setImportText] = useState('')
  const [dictSearch, setDictSearch] = useState('')
  const [translating, setTranslating] = useState(false)
  const [saveOpen, setSaveOpen] = useState(false)
  const [saveTitle, setSaveTitle] = useState('')
  const [saveCategory, setSaveCategory] = useState('')
  const [dictOpen, setDictOpen] = useState(false)
  const importedZh = useRef('')

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 4 } }))

  // 启用的词条拼成最终英文提示词
  const outputPrompt = useMemo(
    () =>
      chips
        .filter((c) => !c.disabled)
        .map((c) => c.text)
        .join(', '),
    [chips]
  )
  // 中文释义拼接
  const outputZh = useMemo(
    () =>
      chips
        .filter((c) => !c.disabled)
        .map((c) => c.langZh || c.text)
        .join('，'),
    [chips]
  )

  const handleDragEnd = (e: DragEndEvent) => {
    const { active, over } = e
    if (over && active.id !== over.id) {
      setChips((prev) => {
        const from = prev.findIndex((c) => c.id === active.id)
        const to = prev.findIndex((c) => c.id === over.id)
        return arrayMove(prev, from, to)
      })
    }
  }

  const addWord = (word: PromptDictWord) => {
    setChips((prev) => [
      ...prev,
      {
        id: nextId(),
        text: word.text,
        langZh: word.langZh,
        subType: (word.subType as PromptSubType) ?? 'normal',
        desc: word.desc,
        disabled: false,
      },
    ])
  }

  const handleAddCustom = () => {
    const text = addText.trim()
    if (!text) return
    setChips((prev) => [...prev, ...parsePrompt(text, lookup)])
    setAddText('')
  }

  const handleImport = () => {
    setChips(parsePrompt(importText, lookup))
    setImportOpen(false)
    importedZh.current = ''
  }

  const editChip = (id: string, text: string) => {
    setChips((prev) =>
      prev.map((c) => {
        if (c.id !== id) return c
        const hit = lookup.get(text.toLowerCase())
        return {
          ...c,
          text,
          langZh: hit?.langZh ?? c.langZh,
          subType: (hit?.subType as PromptSubType) ?? c.subType,
          desc: hit?.desc ?? '',
        }
      })
    )
  }

  // 翻译未识别（无中文）的英文词条
  const handleTranslateMissing = async () => {
    const targets = chips.filter((c) => !c.langZh && c.text)
    if (targets.length === 0) {
      toast.info('没有需要翻译的词条')
      return
    }
    setTranslating(true)
    try {
      const results = await Promise.allSettled(
        targets.map((c) => translatePrompt({ text: c.text, target: 'zh' }))
      )
      const zhMap = new Map<string, string>()
      let failed = 0
      results.forEach((r, i) => {
        if (r.status === 'fulfilled' && r.value.result) {
          zhMap.set(targets[i].id, r.value.result)
        } else if (r.status === 'rejected') {
          failed++
          console.warn('[ai-image-gen] 翻译词条失败:', targets[i].text, r.reason)
        }
      })
      if (zhMap.size === 0) {
        toast.error('翻译失败，请检查网关配置')
        return
      }
      setChips((prev) =>
        prev.map((c) => (zhMap.has(c.id) ? { ...c, langZh: zhMap.get(c.id)! } : c))
      )
      toast.success(`已翻译 ${zhMap.size} 个词条${failed > 0 ? `，${failed} 个失败` : ''}`)
    } finally {
      setTranslating(false)
    }
  }

  const handleCopy = async () => {
    if (!outputPrompt) return
    await navigator.clipboard.writeText(outputPrompt)
    toast.success('已复制提示词')
  }

  const handleSave = async () => {
    if (!saveTitle.trim()) {
      toast.error('请输入标题')
      return
    }
    if (!outputPrompt) {
      toast.error('提示词为空')
      return
    }
    try {
      await createTemplate.mutateAsync({
        title: saveTitle.trim(),
        content: outputPrompt,
        category: saveCategory.trim(),
        description: outputZh,
      })
      toast.success('已保存到提示词库')
      setSaveOpen(false)
      setSaveTitle('')
      setSaveCategory('')
    } catch (error) {
      console.warn('[ai-image-gen] 保存提示词工作室内容失败:', error)
      toast.error('保存失败')
    }
  }

  // 词典搜索结果（扁平）
  const searchResults = useMemo(() => {
    const kw = dictSearch.trim().toLowerCase()
    if (!kw) return []
    return dictWords
      .filter(
        (w) =>
          w.text.toLowerCase().includes(kw) ||
          w.langZh.toLowerCase().includes(kw) ||
          w.alias?.toLowerCase().includes(kw)
      )
      .slice(0, 60)
  }, [dictSearch, dictWords])

  const enabledCount = chips.filter((c) => !c.disabled).length

  return (
    <div className="flex h-[calc(100dvh-80px)] w-full flex-col gap-4 md:h-[calc(100dvh-112px)]">
      {/* 头部 */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="text-xl font-semibold">提示词工作室</h1>
          <p className="text-sm text-muted-foreground">
            可视化编辑 AIGC 提示词 · 词典即词点，全部由后端管理
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => setDictOpen(true)}>
            <BookText className="mr-1.5 h-4 w-4" />
            管理词典
          </Button>
          <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
            <Plus className="mr-1.5 h-4 w-4" />
            导入提示词
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={handleTranslateMissing}
            disabled={translating}
          >
            {translating ? (
              <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
            ) : (
              <Languages className="mr-1.5 h-4 w-4" />
            )}
            翻译未识别词
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => setChips([])}
            disabled={chips.length === 0}
          >
            <Trash2 className="mr-1.5 h-4 w-4" />
            清空
          </Button>
          <Button size="sm" onClick={() => setSaveOpen(true)} disabled={!outputPrompt}>
            <Save className="mr-1.5 h-4 w-4" />
            保存为模板
          </Button>
        </div>
      </div>

      {/* 主体：左编辑 / 右词典 */}
      <div className="grid min-h-0 flex-1 grid-cols-1 gap-4 lg:grid-cols-[1fr_340px]">
        {/* 编辑区 */}
        <div className="flex min-h-0 flex-col gap-4">
          <Card className="flex min-h-0 flex-1 flex-col">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-base">
                编辑画布
                <span className="ml-2 text-xs font-normal text-muted-foreground">
                  {chips.length} 个词 · {enabledCount} 个生效 · 拖拽排序 / 双击改词 / 悬停看说明
                </span>
              </CardTitle>
            </CardHeader>
            <CardContent className="flex min-h-0 flex-1 flex-col gap-3">
              <ScrollArea className="min-h-0 flex-1 rounded-md border bg-muted/30 p-3">
                {chips.length === 0 ? (
                  <div className="flex h-full min-h-[160px] flex-col items-center justify-center text-sm text-muted-foreground">
                    <Sparkles className="mb-2 h-6 w-6 opacity-50" />
                    从右侧词典点选，或下方输入 / 导入提示词
                  </div>
                ) : (
                  <DndContext
                    sensors={sensors}
                    collisionDetection={closestCenter}
                    onDragEnd={handleDragEnd}
                  >
                    <SortableContext items={chips.map((c) => c.id)} strategy={rectSortingStrategy}>
                      <div className="flex flex-wrap gap-2">
                        {chips.map((chip) => (
                          <SortableChip
                            key={chip.id}
                            chip={chip}
                            onToggle={() =>
                              setChips((prev) =>
                                prev.map((c) =>
                                  c.id === chip.id ? { ...c, disabled: !c.disabled } : c
                                )
                              )
                            }
                            onDelete={() =>
                              setChips((prev) => prev.filter((c) => c.id !== chip.id))
                            }
                            onEdit={(text) => editChip(chip.id, text)}
                          />
                        ))}
                      </div>
                    </SortableContext>
                  </DndContext>
                )}
              </ScrollArea>

              {/* 添加自定义词 */}
              <div className="flex items-center gap-2">
                <Input
                  placeholder="输入提示词后回车添加（支持逗号分隔批量）"
                  value={addText}
                  onChange={(e) => setAddText(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleAddCustom()
                  }}
                />
                <Button variant="secondary" onClick={handleAddCustom} disabled={!addText.trim()}>
                  <Plus className="h-4 w-4" />
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* 输出 */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-base">输出</CardTitle>
              <Button variant="outline" size="sm" onClick={handleCopy} disabled={!outputPrompt}>
                <Copy className="mr-1.5 h-4 w-4" />
                复制
              </Button>
            </CardHeader>
            <CardContent className="space-y-2">
              <Textarea
                readOnly
                value={outputPrompt}
                placeholder="最终英文提示词将显示在这里"
                rows={3}
                className="resize-none font-mono text-sm"
              />
              {outputZh && (
                <p className="rounded-md bg-muted/50 px-3 py-2 text-sm text-muted-foreground">
                  {outputZh}
                </p>
              )}
            </CardContent>
          </Card>
        </div>

        {/* 词典面板 */}
        <Card className="flex min-h-0 flex-col">
          <CardHeader className="space-y-2 pb-2">
            <CardTitle className="text-base">词典</CardTitle>
            <div className="relative">
              <Search className="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="搜索词条..."
                value={dictSearch}
                onChange={(e) => setDictSearch(e.target.value)}
                className="pl-8"
              />
            </div>
          </CardHeader>
          <CardContent className="min-h-0 flex-1 p-0">
            <ScrollArea className="h-full px-2 pb-3">
              {dictSearch.trim() ? (
                <div className="flex flex-wrap gap-1 p-2">
                  {searchResults.length === 0 ? (
                    <p className="p-2 text-sm text-muted-foreground">无匹配词条</p>
                  ) : (
                    searchResults.map((w) => {
                      const meta = getSubTypeMeta(w.subType)
                      return (
                        <button
                          key={w.ID}
                          type="button"
                          onClick={() => addWord(w)}
                          title={`${w.text}${w.desc ? ' · ' + w.desc : ''}`}
                          className={`rounded-md border px-1.5 py-0.5 text-xs transition hover:scale-105 ${meta.chip}`}
                        >
                          {w.langZh || w.text}
                        </button>
                      )
                    })
                  )}
                </div>
              ) : tree.length === 0 ? (
                <p className="p-3 text-sm text-muted-foreground">词典为空，请到「提示词词典」添加</p>
              ) : (
                tree.map((node) => (
                  <DictTreeNode key={node.fullPath} node={node} onPick={addWord} />
                ))
              )}
            </ScrollArea>
          </CardContent>
        </Card>
      </div>

      {/* 导入弹窗 */}
      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>导入提示词</DialogTitle>
          </DialogHeader>
          <Textarea
            placeholder="粘贴一段提示词，用逗号分隔，例如：masterpiece, best quality, 1girl, anime"
            value={importText}
            onChange={(e) => setImportText(e.target.value)}
            rows={6}
          />
          <p className="text-xs text-muted-foreground">
            将自动按逗号拆分为词条，并匹配词典补全中文与分类。
          </p>
          <DialogFooter>
            <Button variant="outline" onClick={() => setImportOpen(false)}>
              取消
            </Button>
            <Button onClick={handleImport} disabled={!importText.trim()}>
              导入
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 保存为模板弹窗 */}
      <Dialog open={saveOpen} onOpenChange={setSaveOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>保存为提示词模板</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <Label>标题 *</Label>
              <Input
                value={saveTitle}
                onChange={(e) => setSaveTitle(e.target.value)}
                placeholder="给这条提示词起个名字"
              />
            </div>
            <div className="space-y-2">
              <Label>分类</Label>
              <Input
                value={saveCategory}
                onChange={(e) => setSaveCategory(e.target.value)}
                placeholder="可选"
              />
            </div>
            <div className="space-y-2">
              <Label>内容预览</Label>
              <Textarea readOnly value={outputPrompt} rows={3} className="resize-none font-mono text-xs" />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setSaveOpen(false)}>
              取消
            </Button>
            <Button onClick={handleSave} disabled={createTemplate.isPending}>
              {createTemplate.isPending && <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />}
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 词典管理抽屉 */}
      <Sheet open={dictOpen} onOpenChange={setDictOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-3xl">
          <SheetHeader className="border-b px-4 py-3">
            <SheetTitle>提示词词典</SheetTitle>
          </SheetHeader>
          <div className="min-h-0 flex-1 py-3">
            <PromptDictManager />
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}
