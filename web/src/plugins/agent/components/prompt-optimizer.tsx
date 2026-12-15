import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { copyText } from '@/lib/clipboard'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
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
  Sparkles,
  RefreshCw,
  Copy,
  Loader2,
  Play,
  Settings2,
  Pencil,
  Trash2,
  Plus,
  ArrowRight,
  Star,
  X,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Square,
} from 'lucide-react'
import { toast } from 'sonner'
import { getAllModels } from '@/plugins/model-manager/api'
import { LLMModelSelector } from '@/plugins/model-manager/components'
import {
  optimizePromptStream,
  iteratePromptStream,
  compareTestStream,
  getEnabledOptimizeTemplates,
  getOptimizeTemplateList,
  createOptimizeTemplate,
  updateOptimizeTemplate,
  deleteOptimizeTemplate,
  createOptimizeFavorite,
  getOptimizeFavoriteList,
  deleteOptimizeFavorite,
} from '../api/prompt-optimize'
import type {
  OptimizeMode,
  OptimizeTemplateType,
  PromptOptimizeTemplate,
  PromptOptimizeFavorite,
  CreateOptimizeTemplateRequest,
  TestMessage,
} from '../types'

const MODE_LABEL: Record<OptimizeMode, string> = { system: '系统提示词', user: '用户提示词' }
const TYPE_LABEL: Record<OptimizeTemplateType, string> = { system: '系统优化', user: '用户优化', iterate: '迭代' }

interface Version {
  label: string
  content: string
}
interface VarRow {
  key: string
  value: string
}

export const PromptOptimizer = ({
  initialPrompt,
  onApply,
}: {
  /** 初始原始提示词（从智能体编辑页带入） */
  initialPrompt?: string
  /** 采用优化结果回填（提供则在优化结果区显示「采用」按钮） */
  onApply?: (prompt: string) => void
} = {}) => {
  const [mode, setMode] = useState<OptimizeMode>('system')
  const [selectedModel, setSelectedModel] = useState<string>('')
  const [testModel, setTestModel] = useState<string>('') // '' = 与优化模型相同
  const [templateId, setTemplateId] = useState<string>('')

  const [original, setOriginal] = useState(initialPrompt ?? '')
  const [requirements, setRequirements] = useState('')
  const [optimized, setOptimized] = useState('')
  const [iterateInput, setIterateInput] = useState('')
  const [versions, setVersions] = useState<Version[]>([])
  const [versionIdx, setVersionIdx] = useState(0)

  const [streaming, setStreaming] = useState(false)
  const [iterating, setIterating] = useState(false)
  const streamRef = useRef<{ close: () => void } | null>(null)
  const [testStreaming, setTestStreaming] = useState(false)
  const compareRef = useRef<{ close: () => void } | null>(null)

  // 测试：变量 + 单轮/多轮
  const [vars, setVars] = useState<VarRow[]>([])
  const [varsOpen, setVarsOpen] = useState(false)
  const [multiTurn, setMultiTurn] = useState(false)
  const [testInput, setTestInput] = useState('')
  const [turns, setTurns] = useState<TestMessage[]>([{ role: 'user', content: '' }])
  const [testResult, setTestResult] = useState<{ original: string; optimized: string } | null>(null)

  const [manageOpen, setManageOpen] = useState(false)
  const [favOpen, setFavOpen] = useState(false)
  const [saveOpen, setSaveOpen] = useState(false)
  const [saveTitle, setSaveTitle] = useState('')

  const { data: models = [] } = useQuery({ queryKey: ['all-models', 'llm'], queryFn: () => getAllModels('llm') })
  // 仅保留配置了网关地址(base_url)的模型，未配置的无法调用，直接过滤掉
  const modelOptions = useMemo(
    () =>
      models
        .filter((m) => (m.baseUrl ?? '').trim() !== '')
        .map((m) => ({ value: String(m.id), label: m.displayName || m.name })),
    [models]
  )
  const optimizeModelInfo = useMemo(
    () => models.find((m) => String(m.id) === selectedModel) ?? null,
    [models, selectedModel]
  )
  const { data: templates = [] } = useQuery({ queryKey: ['optimize-templates', 'enabled'], queryFn: getEnabledOptimizeTemplates })
  const modeTemplates = useMemo(() => templates.filter((t) => t.type === mode), [templates, mode])

  useEffect(() => {
    if (modelOptions.length > 0 && !selectedModel) {
      const saved = localStorage.getItem('prompt-optimize-model')
      setSelectedModel(saved && modelOptions.some((o) => o.value === saved) ? saved : modelOptions[0].value)
    }
  }, [modelOptions, selectedModel])
  useEffect(() => setTemplateId(''), [mode])

  const handleModelChange = (v: string) => {
    setSelectedModel(v)
    localStorage.setItem('prompt-optimize-model', v)
  }

  const modelId = Number(selectedModel)
  const tplId = templateId ? Number(templateId) : undefined
  const modelName = modelOptions.find((o) => o.value === selectedModel)?.label || ''

  const handleOptimize = () => {
    if (!original.trim()) return toast.error('请输入原始提示词')
    if (!modelId) return toast.error('请选择模型')
    setOptimized('')
    setVersions([])
    setVersionIdx(0)
    setTestResult(null)
    setStreaming(true)
    streamRef.current = optimizePromptStream(
      { originalPrompt: original, mode, templateId: tplId, requirements: requirements || undefined, modelId },
      {
        onDelta: (d) => setOptimized((p) => p + d),
        onDone: (full) => {
          setStreaming(false)
          if (full) setOptimized(full)
          setVersions([{ label: 'V1', content: full }])
          setVersionIdx(0)
          toast.success('优化完成')
        },
        onError: (m) => {
          setStreaming(false)
          toast.error('优化失败：' + m)
        },
      }
    )
  }

  const handleIterate = () => {
    if (!optimized.trim()) return toast.error('请先优化或填写优化结果')
    if (!iterateInput.trim()) return toast.error('请输入迭代要求')
    if (!modelId) return toast.error('请选择模型')
    const last = optimized
    const instruction = iterateInput
    const newIdx = versions.length // 追加后新版本所在下标
    setIterateInput('')
    setOptimized('')
    setIterating(true)
    setTestResult(null)
    streamRef.current = iteratePromptStream(
      { lastPrompt: last, originalPrompt: original, instruction, mode, modelId },
      {
        onDelta: (d) => setOptimized((p) => p + d),
        onDone: (full) => {
          setIterating(false)
          if (full) setOptimized(full)
          setVersions((prev) => [...prev, { label: `V${prev.length + 1}`, content: full }])
          setVersionIdx(newIdx)
          toast.success('迭代完成')
        },
        onError: (m) => {
          setIterating(false)
          setOptimized(last)
          toast.error('迭代失败：' + m)
        },
      }
    )
  }

  const handleStop = () => {
    streamRef.current?.close()
    setStreaming(false)
    setIterating(false)
  }

  const gotoVersion = (idx: number) => {
    if (idx < 0 || idx >= versions.length) return
    setVersionIdx(idx)
    setOptimized(versions[idx].content)
  }

  const handleCompare = () => {
    if (!original.trim() || !optimized.trim()) return toast.error('需要原始与优化两版提示词')
    if (!modelId) return toast.error('请选择模型')
    const variables = vars.reduce<Record<string, string>>((acc, r) => {
      if (r.key.trim()) acc[r.key.trim()] = r.value
      return acc
    }, {})
    const messages = multiTurn ? turns.filter((t) => t.content.trim()) : undefined
    setTestResult({ original: '', optimized: '' })
    setTestStreaming(true)
    compareRef.current = compareTestStream(
      {
        originalPrompt: original,
        optimizedPrompt: optimized,
        testInput: multiTurn ? undefined : testInput || undefined,
        messages,
        variables: Object.keys(variables).length ? variables : undefined,
        mode,
        modelId,
        testModelId: testModel ? Number(testModel) : undefined,
      },
      {
        onDelta: (side, delta) =>
          setTestResult((prev) => ({ ...(prev ?? { original: '', optimized: '' }), [side]: (prev?.[side] ?? '') + delta })),
        onSideDone: (side, output) =>
          setTestResult((prev) => ({ ...(prev ?? { original: '', optimized: '' }), [side]: output })),
        onDone: () => {
          setTestStreaming(false)
          toast.success('对比测试完成')
        },
        onError: (m) => {
          setTestStreaming(false)
          toast.error('测试失败：' + m)
        },
      }
    )
  }

  const handleStopCompare = () => {
    compareRef.current?.close()
    setTestStreaming(false)
  }

  const copy = async (text: string) => {
    if (!text) return
    if (await copyText(text)) {
      toast.success('已复制')
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  const saveFavMutation = useMutation({
    mutationFn: createOptimizeFavorite,
    onSuccess: () => {
      toast.success('已收藏')
      setSaveOpen(false)
      setSaveTitle('')
    },
    onError: (e: Error) => toast.error('收藏失败：' + e.message),
  })
  const handleSaveFav = () => {
    if (!saveTitle.trim()) return toast.error('请输入标题')
    saveFavMutation.mutate({
      title: saveTitle.trim(),
      mode,
      originalPrompt: original,
      optimizedPrompt: optimized,
      modelName,
    })
  }

  const loadFavorite = (f: PromptOptimizeFavorite) => {
    setOriginal(f.originalPrompt)
    setOptimized(f.optimizedPrompt)
    setVersions(f.optimizedPrompt ? [{ label: 'V1', content: f.optimizedPrompt }] : [])
    if (f.mode === 'system' || f.mode === 'user') setMode(f.mode)
    setFavOpen(false)
    setTestResult(null)
    toast.success('已载入收藏')
  }

  const busy = streaming || iterating

  return (
    <div className="flex h-full flex-col gap-4 p-4">
      {/* 头部 */}
      <div className="flex flex-wrap items-center justify-end gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <div className="flex rounded-md border p-0.5">
            {(['system', 'user'] as OptimizeMode[]).map((m) => (
              <button
                key={m}
                onClick={() => setMode(m)}
                className={`rounded px-3 py-1 text-sm transition ${
                  mode === m ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                {MODE_LABEL[m]}
              </button>
            ))}
          </div>
          <LLMModelSelector
            value={modelId || undefined}
            onChange={(id) => handleModelChange(String(id))}
            allowDefault={false}
            onlyConfigured
            placeholder="优化模型"
            className="h-9 w-48 text-sm"
          />
          <Select value={templateId || 'default'} onValueChange={(v) => setTemplateId(v === 'default' ? '' : v)}>
            <SelectTrigger className="w-36">
              <SelectValue placeholder="优化模板" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="default">默认模板</SelectItem>
              {modeTemplates.map((t) => (
                <SelectItem key={t.ID} value={String(t.ID)}>
                  {t.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button variant="outline" size="icon" onClick={() => setFavOpen(true)} title="我的收藏">
            <Star className="h-4 w-4" />
          </Button>
          <Button variant="outline" size="icon" onClick={() => setManageOpen(true)} title="管理优化模板">
            <Settings2 className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* 优化主体 */}
      <div className="grid min-h-0 flex-1 grid-cols-1 gap-4 lg:grid-cols-2">
        {/* 原始 */}
        <Card className="flex min-h-0 flex-col">
          <CardHeader className="pb-2">
            <CardTitle className="text-base">原始提示词</CardTitle>
          </CardHeader>
          <CardContent className="flex min-h-0 flex-1 flex-col gap-3">
            <Textarea
              value={original}
              onChange={(e) => setOriginal(e.target.value)}
              placeholder={mode === 'system' ? '粘贴待优化的系统提示词…' : '粘贴待优化的用户指令…'}
              className="min-h-0 flex-1 resize-none"
            />
            <Input
              value={requirements}
              onChange={(e) => setRequirements(e.target.value)}
              placeholder="额外优化要求（可选，如：更简洁 / 加入示例）"
            />
            {busy ? (
              <Button variant="destructive" onClick={handleStop}>
                <Square className="mr-2 h-4 w-4" />
                停止
              </Button>
            ) : (
              <Button onClick={handleOptimize}>
                <Sparkles className="mr-2 h-4 w-4" />
                优化
              </Button>
            )}
          </CardContent>
        </Card>

        {/* 优化结果 */}
        <Card className="flex min-h-0 flex-col">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="flex items-center gap-2 text-base">
              优化结果
              {(streaming || iterating) && <Loader2 className="h-3.5 w-3.5 animate-spin text-muted-foreground" />}
            </CardTitle>
            <div className="flex items-center gap-1">
              {versions.length > 0 && (
                <div className="mr-1 flex items-center rounded-md border bg-muted/40">
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-7 w-7"
                    disabled={versionIdx <= 0}
                    onClick={() => gotoVersion(versionIdx - 1)}
                    title="上一版本"
                  >
                    <ChevronLeft className="h-4 w-4" />
                  </Button>
                  <span className="px-1 text-xs font-medium tabular-nums">
                    V{versionIdx + 1}/{versions.length}
                  </span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-7 w-7"
                    disabled={versionIdx >= versions.length - 1}
                    onClick={() => gotoVersion(versionIdx + 1)}
                    title="下一版本"
                  >
                    <ChevronRight className="h-4 w-4" />
                  </Button>
                </div>
              )}
              <Button variant="ghost" size="icon" onClick={() => setSaveOpen(true)} disabled={!optimized} title="收藏">
                <Star className="h-4 w-4" />
              </Button>
              <Button variant="ghost" size="icon" onClick={() => copy(optimized)} disabled={!optimized} title="复制">
                <Copy className="h-4 w-4" />
              </Button>
              {onApply && (
                <Button size="sm" className="ml-1" onClick={() => onApply(optimized)} disabled={!optimized} title="采用为智能体提示词">
                  采用
                </Button>
              )}
            </div>
          </CardHeader>
          <CardContent className="flex min-h-0 flex-1 flex-col gap-3">
            <Textarea
              value={optimized}
              onChange={(e) => setOptimized(e.target.value)}
              placeholder="优化后的提示词将显示在这里，可直接编辑"
              className="min-h-0 flex-1 resize-none"
            />
            <div className="flex items-center gap-2">
              <Input
                value={iterateInput}
                onChange={(e) => setIterateInput(e.target.value)}
                placeholder="继续迭代：描述要改进的点后回车"
                onKeyDown={(e) => {
                  if (e.key === 'Enter') handleIterate()
                }}
                disabled={!optimized || busy}
              />
              <Button variant="secondary" onClick={handleIterate} disabled={busy || !optimized}>
                <RefreshCw className="h-4 w-4" />
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 对比测试 */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="text-base">对比测试</CardTitle>
          <div className="flex items-center gap-2">
            <LLMModelSelector
              value={testModel ? Number(testModel) : 0}
              onChange={(id) => setTestModel(id ? String(id) : '')}
              fallbackModel={optimizeModelInfo}
              onlyConfigured
              placeholder="测试模型：同优化"
              className="w-44"
            />
            <label className="flex cursor-pointer items-center gap-1 text-xs text-muted-foreground">
              <input type="checkbox" checked={multiTurn} onChange={(e) => setMultiTurn(e.target.checked)} />
              多轮
            </label>
            {testStreaming ? (
              <Button size="sm" variant="destructive" onClick={handleStopCompare}>
                <Square className="mr-2 h-4 w-4" />
                停止
              </Button>
            ) : (
              <Button size="sm" onClick={handleCompare} disabled={!optimized}>
                <Play className="mr-2 h-4 w-4" />
                运行对比
              </Button>
            )}
          </div>
        </CardHeader>
        <CardContent className="space-y-3">
          {/* 变量 */}
          <Collapsible open={varsOpen} onOpenChange={setVarsOpen}>
            <CollapsibleTrigger asChild>
              <button className="flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground">
                <ChevronDown className={`h-3.5 w-3.5 transition ${varsOpen ? '' : '-rotate-90'}`} />
                变量替换 {vars.length > 0 && `(${vars.length})`}
              </button>
            </CollapsibleTrigger>
            <CollapsibleContent className="pt-2">
              <p className="mb-2 text-xs text-muted-foreground">
                在提示词或测试内容中用 <code>{'{{变量名}}'}</code> 引用，下面填值
              </p>
              <div className="space-y-2">
                {vars.map((row, i) => (
                  <div key={i} className="flex items-center gap-2">
                    <Input
                      value={row.key}
                      onChange={(e) =>
                        setVars((p) => p.map((r, idx) => (idx === i ? { ...r, key: e.target.value } : r)))
                      }
                      placeholder="变量名"
                      className="h-8 w-40"
                    />
                    <Input
                      value={row.value}
                      onChange={(e) =>
                        setVars((p) => p.map((r, idx) => (idx === i ? { ...r, value: e.target.value } : r)))
                      }
                      placeholder="值"
                      className="h-8 flex-1"
                    />
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8"
                      onClick={() => setVars((p) => p.filter((_, idx) => idx !== i))}
                    >
                      <X className="h-4 w-4" />
                    </Button>
                  </div>
                ))}
                <Button variant="outline" size="sm" onClick={() => setVars((p) => [...p, { key: '', value: '' }])}>
                  <Plus className="mr-1 h-3.5 w-3.5" />
                  添加变量
                </Button>
              </div>
            </CollapsibleContent>
          </Collapsible>

          {/* 测试输入：单轮 / 多轮 */}
          {multiTurn ? (
            <div className="space-y-2">
              {turns.map((t, i) => (
                <div key={i} className="flex items-start gap-2">
                  <Select
                    value={t.role}
                    onValueChange={(v) =>
                      setTurns((p) => p.map((r, idx) => (idx === i ? { ...r, role: v as TestMessage['role'] } : r)))
                    }
                  >
                    <SelectTrigger className="h-9 w-28 shrink-0">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="user">用户</SelectItem>
                      <SelectItem value="assistant">助手</SelectItem>
                    </SelectContent>
                  </Select>
                  <Textarea
                    value={t.content}
                    onChange={(e) =>
                      setTurns((p) => p.map((r, idx) => (idx === i ? { ...r, content: e.target.value } : r)))
                    }
                    placeholder="消息内容（支持 {{变量}}）"
                    rows={1}
                    className="min-h-9 flex-1 resize-none"
                  />
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setTurns((p) => (p.length > 1 ? p.filter((_, idx) => idx !== i) : p))}
                  >
                    <X className="h-4 w-4" />
                  </Button>
                </div>
              ))}
              <Button
                variant="outline"
                size="sm"
                onClick={() => setTurns((p) => [...p, { role: 'user', content: '' }])}
              >
                <Plus className="mr-1 h-3.5 w-3.5" />
                添加一轮
              </Button>
            </div>
          ) : (
            <Textarea
              value={testInput}
              onChange={(e) => setTestInput(e.target.value)}
              rows={2}
              className="resize-none"
              placeholder={mode === 'system' ? '测试用户消息（系统模式下作为用户输入，支持 {{变量}}）' : '测试补充上下文（可选，支持 {{变量}}）'}
            />
          )}

          {testResult && (
            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div className="rounded-md border p-3">
                <div className="mb-1 flex items-center justify-between">
                  <span className="text-xs font-medium text-muted-foreground">原始提示词输出</span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6"
                    onClick={() => copy(testResult.original)}
                    disabled={!testResult.original}
                  >
                    <Copy className="h-3.5 w-3.5" />
                  </Button>
                </div>
                <ScrollArea className="h-44">
                  <p className="whitespace-pre-wrap text-sm">
                    {testResult.original || (testStreaming && <span className="text-muted-foreground">生成中…</span>)}
                    {testStreaming && testResult.original && <span className="ml-0.5 animate-pulse">▌</span>}
                  </p>
                </ScrollArea>
              </div>
              <div className="rounded-md border border-primary/40 bg-primary/5 p-3">
                <div className="mb-1 flex items-center justify-between">
                  <span className="flex items-center gap-1 text-xs font-medium text-primary">
                    <ArrowRight className="h-3 w-3" />
                    优化提示词输出
                  </span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6"
                    onClick={() => copy(testResult.optimized)}
                    disabled={!testResult.optimized}
                  >
                    <Copy className="h-3.5 w-3.5" />
                  </Button>
                </div>
                <ScrollArea className="h-44">
                  <p className="whitespace-pre-wrap text-sm">
                    {testResult.optimized || (testStreaming && <span className="text-muted-foreground">生成中…</span>)}
                    {testStreaming && testResult.optimized && <span className="ml-0.5 animate-pulse">▌</span>}
                  </p>
                </ScrollArea>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      <TemplateManagerSheet open={manageOpen} onOpenChange={setManageOpen} />
      <FavoritesSheet open={favOpen} onOpenChange={setFavOpen} onLoad={loadFavorite} />

      {/* 收藏弹窗 */}
      <Dialog open={saveOpen} onOpenChange={setSaveOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>收藏优化结果</DialogTitle>
          </DialogHeader>
          <div className="space-y-3 py-2">
            <Label>标题 *</Label>
            <Input value={saveTitle} onChange={(e) => setSaveTitle(e.target.value)} placeholder="给这条优化结果起个名字" />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setSaveOpen(false)}>
              取消
            </Button>
            <Button onClick={handleSaveFav} disabled={saveFavMutation.isPending}>
              {saveFavMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              收藏
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

// ============== 收藏夹 ==============
function FavoritesSheet({
  open,
  onOpenChange,
  onLoad,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  onLoad: (f: PromptOptimizeFavorite) => void
}) {
  const queryClient = useQueryClient()
  const { data: list = [] } = useQuery({
    queryKey: ['optimize-favorites'],
    queryFn: getOptimizeFavoriteList,
    enabled: open,
  })
  const [deleteTarget, setDeleteTarget] = useState<PromptOptimizeFavorite | null>(null)
  const deleteM = useMutation({
    mutationFn: deleteOptimizeFavorite,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['optimize-favorites'] }),
  })

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col sm:max-w-lg">
        <SheetHeader>
          <SheetTitle>我的收藏</SheetTitle>
        </SheetHeader>
        <ScrollArea className="flex-1 px-4">
          <div className="space-y-2">
            {list.map((f) => (
              <div key={f.ID} className="rounded-md border p-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium">{f.title}</span>
                      {f.mode && <Badge variant="secondary">{f.mode === 'system' ? '系统' : '用户'}</Badge>}
                    </div>
                    <p className="mt-1 line-clamp-2 text-xs text-muted-foreground">{f.optimizedPrompt}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-1">
                    <Button variant="ghost" size="icon" onClick={() => onLoad(f)} title="载入">
                      <ArrowRight className="h-4 w-4" />
                    </Button>
                    <Button variant="ghost" size="icon" onClick={() => setDeleteTarget(f)}>
                      <Trash2 className="h-4 w-4 text-destructive" />
                    </Button>
                  </div>
                </div>
              </div>
            ))}
            {list.length === 0 && <p className="py-8 text-center text-sm text-muted-foreground">还没有收藏</p>}
          </div>
        </ScrollArea>
        <SheetFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            关闭
          </Button>
        </SheetFooter>
      </SheetContent>

      <AlertDialog open={!!deleteTarget} onOpenChange={(o) => !o && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>将删除收藏「{deleteTarget?.title}」。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={async () => {
                if (deleteTarget) await deleteM.mutateAsync(deleteTarget.ID)
                setDeleteTarget(null)
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Sheet>
  )
}

// ============== 优化模板管理 ==============
const emptyTplForm: CreateOptimizeTemplateRequest = { name: '', type: 'system', content: '', description: '', sort: 0 }

function TemplateManagerSheet({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const queryClient = useQueryClient()
  const [editing, setEditing] = useState<PromptOptimizeTemplate | null>(null)
  const [form, setForm] = useState<CreateOptimizeTemplateRequest>(emptyTplForm)
  const [showForm, setShowForm] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<PromptOptimizeTemplate | null>(null)

  const { data } = useQuery({
    queryKey: ['optimize-templates', 'list'],
    queryFn: () => getOptimizeTemplateList({ page: 1, pageSize: 100 }),
    enabled: open,
  })
  const list = data?.list ?? []
  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['optimize-templates'] })
  const createM = useMutation({ mutationFn: createOptimizeTemplate, onSuccess: invalidate })
  const updateM = useMutation({ mutationFn: updateOptimizeTemplate, onSuccess: invalidate })
  const deleteM = useMutation({ mutationFn: deleteOptimizeTemplate, onSuccess: invalidate })

  const openCreate = () => {
    setEditing(null)
    setForm(emptyTplForm)
    setShowForm(true)
  }
  const openEdit = (t: PromptOptimizeTemplate) => {
    setEditing(t)
    setForm({ name: t.name, type: t.type, content: t.content, description: t.description, sort: t.sort })
    setShowForm(true)
  }
  const submit = async () => {
    if (!form.name.trim() || !form.content.trim()) return toast.error('名称和内容不能为空')
    try {
      if (editing) {
        await updateM.mutateAsync({ id: editing.ID, ...form })
        toast.success('已更新')
      } else {
        await createM.mutateAsync(form)
        toast.success('已创建')
      }
      setShowForm(false)
    } catch {
      toast.error('保存失败')
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col sm:max-w-2xl">
        <SheetHeader>
          <SheetTitle>{showForm ? (editing ? '编辑模板' : '新增模板') : '优化模板管理'}</SheetTitle>
        </SheetHeader>
        {showForm ? (
          <div className="flex-1 space-y-4 overflow-y-auto px-4">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <Label>名称 *</Label>
                <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
              </div>
              <div className="space-y-2">
                <Label>类型 *</Label>
                <Select value={form.type} onValueChange={(v) => setForm({ ...form, type: v as OptimizeTemplateType })}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="system">系统优化</SelectItem>
                    <SelectItem value="user">用户优化</SelectItem>
                    <SelectItem value="iterate">迭代</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="space-y-2">
              <Label>说明</Label>
              <Input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
            </div>
            <div className="space-y-2">
              <Label>模板内容 *</Label>
              <p className="text-xs text-muted-foreground">
                占位符：system/user 用 <code>{'{{.OriginalPrompt}}'}</code> <code>{'{{.Requirements}}'}</code>；iterate 用{' '}
                <code>{'{{.LastPrompt}}'}</code> <code>{'{{.Instruction}}'}</code>
              </p>
              <Textarea
                value={form.content}
                onChange={(e) => setForm({ ...form, content: e.target.value })}
                rows={12}
                className="font-mono text-sm"
              />
            </div>
          </div>
        ) : (
          <ScrollArea className="flex-1 px-4">
            <div className="mb-3">
              <Button size="sm" onClick={openCreate}>
                <Plus className="mr-2 h-4 w-4" />
                新增模板
              </Button>
            </div>
            <div className="space-y-2">
              {list.map((t) => (
                <div key={t.ID} className="flex items-start justify-between gap-2 rounded-md border p-3">
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium">{t.name}</span>
                      <Badge variant="secondary">{TYPE_LABEL[t.type]}</Badge>
                      {t.builtIn && <Badge variant="outline">内置</Badge>}
                      {!t.enabled && <Badge variant="outline">停用</Badge>}
                    </div>
                    <p className="mt-1 truncate text-sm text-muted-foreground">{t.description || '—'}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-1">
                    <Button variant="ghost" size="icon" onClick={() => openEdit(t)}>
                      <Pencil className="h-4 w-4" />
                    </Button>
                    {!t.builtIn && (
                      <Button variant="ghost" size="icon" onClick={() => setDeleteTarget(t)}>
                        <Trash2 className="h-4 w-4 text-destructive" />
                      </Button>
                    )}
                  </div>
                </div>
              ))}
              {list.length === 0 && <p className="py-8 text-center text-sm text-muted-foreground">暂无模板</p>}
            </div>
          </ScrollArea>
        )}
        <SheetFooter>
          {showForm ? (
            <>
              <Button variant="outline" onClick={() => setShowForm(false)}>
                返回
              </Button>
              <Button onClick={submit} disabled={createM.isPending || updateM.isPending}>
                {(createM.isPending || updateM.isPending) && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                保存
              </Button>
            </>
          ) : (
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              关闭
            </Button>
          )}
        </SheetFooter>
      </SheetContent>

      <AlertDialog open={!!deleteTarget} onOpenChange={(o) => !o && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>将删除模板「{deleteTarget?.name}」，此操作不可撤销。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={async () => {
                if (deleteTarget) {
                  try {
                    await deleteM.mutateAsync(deleteTarget.ID)
                    toast.success('已删除')
                  } catch (e) {
                    toast.error('删除失败：' + (e as Error).message)
                  }
                }
                setDeleteTarget(null)
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Sheet>
  )
}
