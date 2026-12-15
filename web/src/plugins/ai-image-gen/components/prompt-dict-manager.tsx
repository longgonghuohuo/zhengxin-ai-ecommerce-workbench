import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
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
import { Plus, Pencil, Trash2, Loader2, Search, Upload } from 'lucide-react'
import { toast } from 'sonner'
import {
  usePromptDictWordList,
  useCreatePromptDictWord,
  useUpdatePromptDictWord,
  useDeletePromptDictWord,
  useBatchImportPromptDict,
} from '../hooks/use-prompt-dict'
import { SUBTYPE_OPTIONS, getSubTypeMeta } from './prompt-subtype'
import type {
  PromptDictWord,
  PromptSubType,
  CreatePromptDictWordRequest,
  BatchImportPromptDictItem,
} from '../types'

const emptyForm: CreatePromptDictWordRequest = {
  text: '',
  langZh: '',
  subType: 'normal',
  dir: '',
  alias: '',
  desc: '',
  sort: 0,
}

/**
 * 词点词典管理 UI（无页面外壳）。供「提示词工作室」里的抽屉(Sheet)内嵌使用。
 * 创建/编辑用 Dialog（而非 Sheet），以避免与外层抽屉嵌套同侧 Sheet 造成的层叠问题。
 */
export const PromptDictManager = () => {
  const [page, setPage] = useState(1)
  const [pageSize] = useState(20)
  const [keyword, setKeyword] = useState('')
  const [subTypeFilter, setSubTypeFilter] = useState<PromptSubType | 'all'>('all')

  const { data, isLoading } = usePromptDictWordList({
    page,
    pageSize,
    keyword,
    subType: subTypeFilter === 'all' ? '' : subTypeFilter,
  })

  const createMutation = useCreatePromptDictWord()
  const updateMutation = useUpdatePromptDictWord()
  const deleteMutation = useDeletePromptDictWord()
  const importMutation = useBatchImportPromptDict()

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<PromptDictWord | null>(null)
  const [form, setForm] = useState<CreatePromptDictWordRequest>(emptyForm)
  const [deleteTarget, setDeleteTarget] = useState<PromptDictWord | null>(null)

  const [importOpen, setImportOpen] = useState(false)
  const [importText, setImportText] = useState('')
  const [importOverwrite, setImportOverwrite] = useState(false)

  const list = data?.list ?? []
  const total = data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / pageSize))

  const openCreate = () => {
    setEditing(null)
    setForm(emptyForm)
    setFormOpen(true)
  }

  const openEdit = (w: PromptDictWord) => {
    setEditing(w)
    setForm({
      text: w.text,
      langZh: w.langZh,
      subType: w.subType,
      dir: w.dir,
      alias: w.alias,
      desc: w.desc,
      sort: w.sort,
    })
    setFormOpen(true)
  }

  const handleSubmit = async () => {
    if (!form.text.trim()) {
      toast.error('提示词原文不能为空')
      return
    }
    try {
      if (editing) {
        await updateMutation.mutateAsync({ id: editing.ID, ...form })
        toast.success('更新成功')
      } else {
        await createMutation.mutateAsync(form)
        toast.success('创建成功')
      }
      setFormOpen(false)
    } catch (error) {
      console.warn('[ai-image-gen] 保存提示词词典条目失败:', error)
      toast.error(editing ? '更新失败' : '创建失败')
    }
  }

  const handleDelete = async () => {
    if (!deleteTarget) return
    try {
      await deleteMutation.mutateAsync(deleteTarget.ID)
      toast.success('删除成功')
    } catch (error) {
      console.warn('[ai-image-gen] 删除提示词词典条目失败:', error)
      toast.error('删除失败')
    } finally {
      setDeleteTarget(null)
    }
  }

  // 批量导入：每行 text | langZh | subType | dir | alias
  const handleImport = async () => {
    const items: BatchImportPromptDictItem[] = importText
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean)
      .map((line) => {
        const [text, langZh, subType, dir, alias] = line.split('|').map((s) => s?.trim() ?? '')
        return { text, langZh, subType, dir, alias }
      })
      .filter((i) => i.text)

    if (items.length === 0) {
      toast.error('没有可导入的内容')
      return
    }
    try {
      const res = await importMutation.mutateAsync({ items, overwrite: importOverwrite })
      toast.success(`导入完成：新增 ${res.created}，更新 ${res.updated}，跳过 ${res.skipped}`)
      setImportOpen(false)
      setImportText('')
    } catch (error) {
      console.warn('[ai-image-gen] 导入提示词词典失败:', error)
      toast.error('导入失败')
    }
  }

  return (
    <div className="flex h-full flex-col px-4">
      <div className="mb-3 flex items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          管理可视化编辑器使用的词点（原文 + 中文 + 分类）
        </p>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
            <Upload className="mr-1.5 h-4 w-4" />
            批量导入
          </Button>
          <Button size="sm" onClick={openCreate}>
            <Plus className="mr-1.5 h-4 w-4" />
            新增词条
          </Button>
        </div>
      </div>

      <div className="mb-3 flex flex-wrap items-center gap-3">
        <div className="relative max-w-sm flex-1">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="搜索原文 / 中文 / 别名..."
            value={keyword}
            onChange={(e) => {
              setKeyword(e.target.value)
              setPage(1)
            }}
            className="pl-9"
          />
        </div>
        <Select
          value={subTypeFilter}
          onValueChange={(v) => {
            setSubTypeFilter(v as PromptSubType | 'all')
            setPage(1)
          }}
        >
          <SelectTrigger className="w-32">
            <SelectValue placeholder="类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部类型</SelectItem>
            {SUBTYPE_OPTIONS.map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {isLoading ? (
        <div className="flex items-center justify-center py-12">
          <Loader2 className="h-6 w-6 animate-spin" />
        </div>
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          <div className="min-h-0 flex-1 overflow-y-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-[200px]">原文</TableHead>
                  <TableHead className="w-[140px]">中文</TableHead>
                  <TableHead className="w-[80px]">类型</TableHead>
                  <TableHead>分类</TableHead>
                  <TableHead className="w-[90px]">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} className="py-8 text-center text-muted-foreground">
                      暂无数据
                    </TableCell>
                  </TableRow>
                ) : (
                  list.map((w) => {
                    const meta = getSubTypeMeta(w.subType)
                    return (
                      <TableRow key={w.ID}>
                        <TableCell className="font-mono text-sm font-medium">{w.text}</TableCell>
                        <TableCell>{w.langZh || '-'}</TableCell>
                        <TableCell>
                          <Badge variant="secondary" className={meta.badge}>
                            {meta.label}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-sm text-muted-foreground">
                          {w.dir || '-'}
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1">
                            <Button variant="ghost" size="icon" className="h-8 w-8" onClick={() => openEdit(w)}>
                              <Pencil className="h-4 w-4" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="icon"
                              className="h-8 w-8"
                              onClick={() => setDeleteTarget(w)}
                            >
                              <Trash2 className="h-4 w-4 text-destructive" />
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    )
                  })
                )}
              </TableBody>
            </Table>
          </div>

          {/* 分页 */}
          <div className="mt-3 flex items-center justify-between">
            <span className="text-sm text-muted-foreground">共 {total} 条</span>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={page <= 1}
                onClick={() => setPage((p) => p - 1)}
              >
                上一页
              </Button>
              <span className="text-sm">
                {page} / {totalPages}
              </span>
              <Button
                variant="outline"
                size="sm"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => p + 1)}
              >
                下一页
              </Button>
            </div>
          </div>
        </div>
      )}

      {/* 新增 / 编辑 Dialog */}
      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle>{editing ? '编辑词条' : '新增词条'}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label>提示词原文 *</Label>
              <Input
                value={form.text}
                onChange={(e) => setForm({ ...form, text: e.target.value })}
                placeholder="例如：masterpiece"
              />
            </div>
            <div className="space-y-2">
              <Label>中文翻译</Label>
              <Input
                value={form.langZh}
                onChange={(e) => setForm({ ...form, langZh: e.target.value })}
                placeholder="例如：杰作"
              />
            </div>
            <div className="space-y-2">
              <Label>类型</Label>
              <Select
                value={form.subType}
                onValueChange={(v) => setForm({ ...form, subType: v as PromptSubType })}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {SUBTYPE_OPTIONS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>分类路径</Label>
              <Input
                value={form.dir}
                onChange={(e) => setForm({ ...form, dir: e.target.value })}
                placeholder="子类用 / 分隔，如：容貌/眼睛"
              />
            </div>
            <div className="space-y-2">
              <Label>别名</Label>
              <Input
                value={form.alias}
                onChange={(e) => setForm({ ...form, alias: e.target.value })}
                placeholder="多个别名用逗号分隔"
              />
            </div>
            <div className="space-y-2">
              <Label>说明</Label>
              <Textarea
                value={form.desc}
                onChange={(e) => setForm({ ...form, desc: e.target.value })}
                placeholder="可选，悬停时显示"
                rows={3}
              />
            </div>
            <div className="space-y-2">
              <Label>排序</Label>
              <Input
                type="number"
                value={form.sort}
                onChange={(e) => setForm({ ...form, sort: parseInt(e.target.value) || 0 })}
                placeholder="数字越大越靠前"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setFormOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSubmit}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {(createMutation.isPending || updateMutation.isPending) && (
                <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
              )}
              {editing ? '保存' : '创建'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 批量导入 */}
      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>批量导入词条</DialogTitle>
          </DialogHeader>
          <div className="space-y-3 py-2">
            <p className="text-sm text-muted-foreground">
              每行一条，用 <code className="rounded bg-muted px-1">|</code> 分隔：
              <br />
              <code className="rounded bg-muted px-1">原文 | 中文 | 类型 | 分类 | 别名</code>
              <br />
              类型取值：normal / style / quality / command（留空默认 normal）
            </p>
            <Textarea
              value={importText}
              onChange={(e) => setImportText(e.target.value)}
              rows={10}
              placeholder={'masterpiece | 杰作 | quality | 质量\nanime | 动漫 | style | 绘画/风格'}
              className="font-mono text-sm"
            />
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={importOverwrite}
                onChange={(e) => setImportOverwrite(e.target.checked)}
              />
              同名词条覆盖（否则跳过）
            </label>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setImportOpen(false)}>
              取消
            </Button>
            <Button onClick={handleImport} disabled={importMutation.isPending}>
              {importMutation.isPending && <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />}
              导入
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(o) => !o && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              将删除词条「{deleteTarget?.text}」，此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={handleDelete}>删除</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
