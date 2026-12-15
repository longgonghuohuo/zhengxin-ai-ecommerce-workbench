/**
 * Agent 开场变量面板 (Dify 风格)
 * - 添加按钮弹出类型菜单（文本 / 段落 / 下拉选项 / 数字）
 * - 变量行列表：引用(插入提示词)、编辑、删除
 * - 自动检测提示词中未定义的 {{xxx}} 引用，一键补建
 */
import { useMemo, useState } from 'react'
import { useFormContext } from 'react-hook-form'
import {
  AlignLeft,
  Braces,
  Hash,
  Info,
  List,
  Pencil,
  Plus,
  Trash2,
  Type as TypeIcon,
  X,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { FeaturePanel } from './feature-panel'
import type { AgentVariable, AgentVariableType } from '../types'

const VARIABLE_TYPES: Array<{
  value: AgentVariableType
  label: string
  icon: typeof TypeIcon
}> = [
  { value: 'text', label: '文本', icon: TypeIcon },
  { value: 'paragraph', label: '段落', icon: AlignLeft },
  { value: 'select', label: '下拉选项', icon: List },
  { value: 'number', label: '数字', icon: Hash },
]

const typeLabel = (type: string) =>
  VARIABLE_TYPES.find((t) => t.value === type)?.label || '文本'

const KEY_PATTERN = /^[a-zA-Z_][a-zA-Z0-9_]{0,29}$/

/** 从提示词中提取 {{xxx}} 引用的变量名（去重） */
export function extractPromptVariableKeys(prompt: string): string[] {
  const keys = new Set<string>()
  for (const match of (prompt || '').matchAll(/\{\{([a-zA-Z_][a-zA-Z0-9_]{0,29})\}\}/g)) {
    keys.add(match[1])
  }
  return Array.from(keys)
}

interface VariableDraft {
  key: string
  label: string
  type: AgentVariableType
  required: boolean
  options: string[]
  default: string
}

const emptyDraft = (type: AgentVariableType): VariableDraft => ({
  key: '',
  label: '',
  type,
  required: false,
  options: type === 'select' ? [''] : [],
  default: '',
})

interface AgentVariablesPanelProps {
  /** 把 {{key}} 插入提示词（光标处优先，退化为追加） */
  onInsertToPrompt?: (token: string) => void
}

export function AgentVariablesPanel({ onInsertToPrompt }: AgentVariablesPanelProps) {
  const { watch, setValue } = useFormContext()
  const watchedVariables = watch('variables') as AgentVariable[] | undefined
  const variables: AgentVariable[] = useMemo(() => watchedVariables || [], [watchedVariables])
  const systemPrompt: string = watch('systemPrompt') || ''

  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingIndex, setEditingIndex] = useState<number | null>(null)
  const [draft, setDraft] = useState<VariableDraft>(emptyDraft('text'))

  // 提示词中引用了但尚未定义的变量，支持一键补建
  const undefinedKeys = useMemo(() => {
    const defined = new Set(variables.map((v) => v.key))
    return extractPromptVariableKeys(systemPrompt).filter((k) => !defined.has(k))
  }, [systemPrompt, variables])

  const commitVariables = (next: AgentVariable[]) => {
    setValue('variables', next, { shouldDirty: true })
  }

  const openCreate = (type: AgentVariableType, presetKey?: string) => {
    setEditingIndex(null)
    setDraft({ ...emptyDraft(type), key: presetKey || '' })
    setDialogOpen(true)
  }

  const openEdit = (index: number) => {
    const v = variables[index]
    if (!v) return
    setEditingIndex(index)
    setDraft({
      key: v.key,
      label: v.label || v.key,
      type: v.type || 'text',
      required: !!v.required,
      options: v.options?.length ? [...v.options] : v.type === 'select' ? [''] : [],
      default: v.default || '',
    })
    setDialogOpen(true)
  }

  const handleDelete = (index: number) => {
    commitVariables(variables.filter((_, i) => i !== index))
  }

  // 校验：key 格式 + 不与其他变量重名
  const keyError = useMemo(() => {
    const key = draft.key.trim()
    if (!key) return '请输入变量名'
    if (!KEY_PATTERN.test(key)) return '以字母或下划线开头，仅限字母/数字/下划线，最长 30 字符'
    const dup = variables.some((v, i) => v.key === key && i !== editingIndex)
    if (dup) return '变量名已存在'
    return ''
  }, [draft.key, variables, editingIndex])

  const optionsError = useMemo(() => {
    if (draft.type !== 'select') return ''
    const cleaned = draft.options.map((o) => o.trim()).filter(Boolean)
    if (cleaned.length === 0) return '至少填写一个选项'
    return ''
  }, [draft.type, draft.options])

  const handleSave = () => {
    if (keyError || optionsError) return
    const key = draft.key.trim()
    const next: AgentVariable = {
      key,
      label: draft.label.trim() || key,
      type: draft.type,
      required: draft.required,
      default: draft.default.trim() || undefined,
      options:
        draft.type === 'select'
          ? draft.options.map((o) => o.trim()).filter(Boolean)
          : undefined,
    }
    if (editingIndex === null) {
      commitVariables([...variables, next])
    } else {
      commitVariables(variables.map((v, i) => (i === editingIndex ? next : v)))
    }
    setDialogOpen(false)
  }

  return (
    <FeaturePanel
      title={
        <div className="flex items-center gap-2">
          <Braces className="h-4 w-4 text-primary" />
          <span>变量</span>
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger asChild>
                <Info className="h-3.5 w-3.5 text-muted-foreground cursor-help" />
              </TooltipTrigger>
              <TooltipContent>
                <p>用户在新对话开场填写，提示词中用 {'{{变量名}}'} 引用</p>
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </div>
      }
      headerRight={
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <button
              type="button"
              className="flex h-7 items-center gap-1 rounded-md px-2.5 text-xs text-primary hover:bg-primary/10 transition-colors"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>添加</span>
            </button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            {VARIABLE_TYPES.map((t) => (
              <DropdownMenuItem key={t.value} onClick={() => openCreate(t.value)}>
                <t.icon className="mr-2 h-4 w-4 text-muted-foreground" />
                {t.label}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      }
    >
      {variables.length === 0 && undefinedKeys.length === 0 ? (
        <p className="text-xs text-muted-foreground pb-1">
          变量以表单形式在对话开始前由用户填写，并替换进提示词。点击「添加」创建，或直接在提示词中输入{' '}
          {'{{变量名}}'} 后一键补建
        </p>
      ) : (
        <div className="space-y-1.5">
          {variables.map((v, index) => (
            <div
              key={v.key}
              className="group flex items-center gap-2 rounded-lg border bg-background px-3 py-2"
            >
              <Braces className="h-3.5 w-3.5 shrink-0 text-primary/70" />
              <code className="shrink-0 rounded bg-muted px-1.5 py-0.5 text-xs font-medium text-foreground">
                {v.key}
              </code>
              <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
                {v.label || v.key}
              </span>
              <Badge variant="outline" className="shrink-0 px-1.5 py-0 text-[10px] font-normal">
                {typeLabel(v.type)}
              </Badge>
              {v.required && (
                <Badge variant="secondary" className="shrink-0 px-1.5 py-0 text-[10px] font-normal">
                  必填
                </Badge>
              )}
              <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100">
                {onInsertToPrompt && (
                  <TooltipProvider>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <button
                          type="button"
                          onClick={() => onInsertToPrompt(`{{${v.key}}}`)}
                          className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                        >
                          <Braces className="h-3.5 w-3.5" />
                        </button>
                      </TooltipTrigger>
                      <TooltipContent>插入提示词</TooltipContent>
                    </Tooltip>
                  </TooltipProvider>
                )}
                <button
                  type="button"
                  onClick={() => openEdit(index)}
                  className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  <Pencil className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => handleDelete(index)}
                  className="rounded p-1 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ))}

          {/* 提示词里引用了但未定义的变量：一键补建为文本变量 */}
          {undefinedKeys.length > 0 && (
            <div className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 dark:border-amber-900 dark:bg-amber-950/40">
              <p className="mb-1.5 text-xs text-amber-700 dark:text-amber-400">
                提示词中引用了未定义的变量：
              </p>
              <div className="flex flex-wrap gap-1.5">
                {undefinedKeys.map((key) => (
                  <button
                    key={key}
                    type="button"
                    onClick={() => openCreate('text', key)}
                    className="flex items-center gap-1 rounded-md border border-amber-300 bg-background px-2 py-0.5 text-xs text-amber-700 hover:bg-amber-100 dark:border-amber-800 dark:text-amber-400 dark:hover:bg-amber-950"
                  >
                    <code>{`{{${key}}}`}</code>
                    <Plus className="h-3 w-3" />
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      )}

      {/* 变量配置侧边栏 */}
      <Sheet open={dialogOpen} onOpenChange={setDialogOpen}>
        <SheetContent className="w-full gap-0 p-0 sm:max-w-md">
          <SheetHeader className="border-b bg-muted/20 px-6 py-5 pr-12">
            <SheetTitle>
              {editingIndex === null ? '添加变量' : '编辑变量'} · {typeLabel(draft.type)}
            </SheetTitle>
          </SheetHeader>
          <div className="flex-1 overflow-y-auto">
            <div className="space-y-4 px-6 py-6">
            {/* 类型 */}
            <div className="space-y-1.5">
              <Label className="text-xs">类型</Label>
              <Select
                value={draft.type}
                onValueChange={(v) =>
                  setDraft((d) => ({
                    ...d,
                    type: v as AgentVariableType,
                    options:
                      v === 'select' ? (d.options.length ? d.options : ['']) : d.options,
                  }))
                }
              >
                <SelectTrigger className="h-9">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {VARIABLE_TYPES.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      <span className="flex items-center gap-2">
                        <t.icon className="h-3.5 w-3.5 text-muted-foreground" />
                        {t.label}
                      </span>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 变量名 */}
            <div className="space-y-1.5">
              <Label className="text-xs">
                变量名 <span className="text-destructive">*</span>
              </Label>
              <Input
                value={draft.key}
                onChange={(e) => setDraft((d) => ({ ...d, key: e.target.value }))}
                placeholder="如 user_name，提示词中用 {{user_name}} 引用"
                className="h-9 font-mono text-sm"
              />
              {draft.key.trim() && keyError && (
                <p className="text-xs text-destructive">{keyError}</p>
              )}
            </div>

            {/* 显示名称 */}
            <div className="space-y-1.5">
              <Label className="text-xs">显示名称</Label>
              <Input
                value={draft.label}
                onChange={(e) => setDraft((d) => ({ ...d, label: e.target.value }))}
                placeholder="开场表单里展示的字段名，留空则用变量名"
                className="h-9 text-sm"
              />
            </div>

            {/* 下拉选项 */}
            {draft.type === 'select' && (
              <div className="space-y-1.5">
                <Label className="text-xs">
                  选项 <span className="text-destructive">*</span>
                </Label>
                <div className="space-y-1.5">
                  {draft.options.map((opt, i) => (
                    <div key={i} className="flex items-center gap-1.5">
                      <Input
                        value={opt}
                        onChange={(e) =>
                          setDraft((d) => ({
                            ...d,
                            options: d.options.map((o, j) => (j === i ? e.target.value : o)),
                          }))
                        }
                        placeholder={`选项 ${i + 1}`}
                        className="h-8 text-sm"
                      />
                      <button
                        type="button"
                        onClick={() =>
                          setDraft((d) => ({
                            ...d,
                            options: d.options.filter((_, j) => j !== i),
                          }))
                        }
                        className="shrink-0 rounded p-1 text-muted-foreground hover:text-destructive"
                      >
                        <X className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  ))}
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-7 gap-1 text-xs"
                    onClick={() => setDraft((d) => ({ ...d, options: [...d.options, ''] }))}
                  >
                    <Plus className="h-3 w-3" />
                    添加选项
                  </Button>
                </div>
                {optionsError && <p className="text-xs text-destructive">{optionsError}</p>}
              </div>
            )}

            {/* 默认值 */}
            <div className="space-y-1.5">
              <Label className="text-xs">默认值</Label>
              {draft.type === 'paragraph' ? (
                <Textarea
                  value={draft.default}
                  onChange={(e) => setDraft((d) => ({ ...d, default: e.target.value }))}
                  placeholder="用户未填写时按此值渲染"
                  className="min-h-[64px] text-sm"
                  rows={3}
                />
              ) : draft.type === 'select' ? (
                <Select
                  value={draft.default || '__none__'}
                  onValueChange={(v) =>
                    setDraft((d) => ({ ...d, default: v === '__none__' ? '' : v }))
                  }
                >
                  <SelectTrigger className="h-9">
                    <SelectValue placeholder="无默认值" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">无默认值</SelectItem>
                    {draft.options
                      .map((o) => o.trim())
                      .filter(Boolean)
                      .map((o) => (
                        <SelectItem key={o} value={o}>
                          {o}
                        </SelectItem>
                      ))}
                  </SelectContent>
                </Select>
              ) : (
                <Input
                  value={draft.default}
                  onChange={(e) => setDraft((d) => ({ ...d, default: e.target.value }))}
                  type={draft.type === 'number' ? 'number' : 'text'}
                  placeholder="用户未填写时按此值渲染"
                  className="h-9 text-sm"
                />
              )}
            </div>

            {/* 必填 */}
            <div className="flex items-center justify-between">
              <Label className="text-xs">必填</Label>
              <Switch
                checked={draft.required}
                onCheckedChange={(checked) => setDraft((d) => ({ ...d, required: checked }))}
              />
            </div>
          </div>
          </div>
          <SheetFooter className="border-t bg-muted/10 px-6 py-4">
            <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
              取消
            </Button>
            <Button type="button" onClick={handleSave} disabled={!!keyError || !!optionsError}>
              保存
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </FeaturePanel>
  )
}
