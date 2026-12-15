import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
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
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Plus, Search, Wand2, MoreHorizontal, Pencil, Archive, ArchiveRestore,
  Trash2, Loader2, ChevronDown, Package,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useSubjects, useCreateSubject, useUpdateSubject, useDeleteSubject } from '../hooks'
import type { Subject } from '../types'
import { SUBJECT_STATUS_ACTIVE, SUBJECT_STATUS_ARCHIVED } from '../types'
import { MultiImageUploader, type ImageItem } from './multi-image-uploader'
import { ImageGenDialog } from './image-gen-dialog'

const PAGE_SIZE = 24

/** 生成场景图的初始提示词：默认提示词 + 还原要求；都没填给一句能用的兜底 */
const buildScenePrompt = (subject: Subject) => {
  const parts: string[] = []
  if (subject.genPrompt?.trim()) parts.push(subject.genPrompt.trim())
  if (subject.notes?.trim()) parts.push(`还原要求：${subject.notes.trim()}`)
  if (parts.length === 0) {
    parts.push('将参考图中的主体置于真实使用场景中，严格 1:1 还原主体的外观、颜色与细节，不得改变主体本身')
  }
  return parts.join('\n\n')
}

/**
 * 主体库面板：管理生成的「原料/参照物」（产品/人物/IP 形象等），
 * 卡片主操作「生成场景图」直接带参照图 + 默认提示词打开通用生成对话框。
 */
export const SubjectLibraryPanel = () => {
  // 列表筛选（增长窗口分页，和生成历史一致）
  const [keyword, setKeyword] = useState('')
  const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'archived'>('all')
  const [limit, setLimit] = useState(PAGE_SIZE)

  const { data, isLoading } = useSubjects({
    page: 1,
    pageSize: limit,
    keyword: keyword.trim() || undefined,
    status: statusFilter === 'all' ? undefined : statusFilter === 'active' ? SUBJECT_STATUS_ACTIVE : SUBJECT_STATUS_ARCHIVED,
  })
  const subjects = data?.list ?? []
  const total = data?.total ?? 0
  const hasMore = subjects.length < total

  const createMutation = useCreateSubject()
  const updateMutation = useUpdateSubject()
  const deleteMutation = useDeleteSubject()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  // 新建/编辑 Sheet（从简受控组件，与插件现有表单风格一致）
  const [sheetOpen, setSheetOpen] = useState(false)
  const [editing, setEditing] = useState<Subject | null>(null)
  const [name, setName] = useState('')
  const [images, setImages] = useState<ImageItem[]>([])
  const [notes, setNotes] = useState('')
  const [genPrompt, setGenPrompt] = useState('')

  // 生成场景图对话框
  const [genSubject, setGenSubject] = useState<Subject | null>(null)

  const openCreate = () => {
    setEditing(null)
    setName('')
    setImages([])
    setNotes('')
    setGenPrompt('')
    setSheetOpen(true)
  }

  const openEdit = (subject: Subject) => {
    setEditing(subject)
    setName(subject.name)
    setImages((subject.imageList ?? []).filter(Boolean).map((url, i) => ({ id: `init-${subject.ID}-${i}`, url })))
    setNotes(subject.notes ?? '')
    setGenPrompt(subject.genPrompt ?? '')
    setSheetOpen(true)
  }

  const saving = createMutation.isPending || updateMutation.isPending

  const handleSubmit = async () => {
    if (!name.trim()) {
      toast.error('请填写主体名称')
      return
    }
    if (images.some((i) => i.isUploading)) {
      toast.error('图片还在上传中，请稍候')
      return
    }
    // 第一张作为主图 coverUrl，全部作为参照图 images
    const urls = images.map((i) => i.url).filter((u) => u && !u.startsWith('blob:'))
    const payload = {
      name: name.trim(),
      coverUrl: urls[0] ?? '',
      images: urls,
      notes: notes.trim(),
      genPrompt: genPrompt.trim(),
    }
    if (editing) {
      await updateMutation.mutateAsync({ ID: editing.ID, ...payload })
    } else {
      await createMutation.mutateAsync(payload)
    }
    setSheetOpen(false)
  }

  // 归档/启用：后端 update 要求 name 必填，带上全量字段只改 status
  const handleToggleStatus = (subject: Subject) => {
    updateMutation.mutate({
      ID: subject.ID,
      name: subject.name,
      coverUrl: subject.coverUrl,
      images: subject.imageList ?? [],
      notes: subject.notes,
      genPrompt: subject.genPrompt,
      status: subject.status === SUBJECT_STATUS_ARCHIVED ? SUBJECT_STATUS_ACTIVE : SUBJECT_STATUS_ARCHIVED,
    })
  }

  const handleDelete = async (subject: Subject) => {
    const ok = await confirm({
      title: '删除主体',
      description: `确定删除「${subject.name}」吗？删除后无法恢复，已生成的图片不受影响。`,
      confirmText: '删除',
      variant: 'destructive',
    })
    if (!ok) return
    deleteMutation.mutate(subject.ID)
  }

  const handleDownload = (url: string) => {
    const link = document.createElement('a')
    link.href = url
    link.download = `subject-scene-${Date.now()}.png`
    link.target = '_blank'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }

  const hasFilter = !!keyword.trim() || statusFilter !== 'all'
  // 首次空态：没有任何主体且没在筛选 → 只留一句说明 + 新建，隐藏搜索/筛选
  const isFirstEmpty = !isLoading && total === 0 && !hasFilter

  return (
    <div className="w-full space-y-4">
      {/* 工具条：有数据才显示搜索与状态筛选 */}
      {!isFirstEmpty && (
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-sm font-medium">主体库{total > 0 && <span className="ml-1 text-muted-foreground font-normal">({total})</span>}</span>
          <div className="relative ml-auto">
            <Search className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={keyword}
              onChange={(e) => { setKeyword(e.target.value); setLimit(PAGE_SIZE) }}
              placeholder="搜索名称/备注"
              className="h-8 w-44 pl-7 text-xs"
            />
          </div>
          <Select
            value={statusFilter}
            onValueChange={(v) => { setStatusFilter(v as typeof statusFilter); setLimit(PAGE_SIZE) }}
          >
            <SelectTrigger className="h-8 w-24 text-xs"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem value="active">启用</SelectItem>
              <SelectItem value="archived">已归档</SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" className="h-8" onClick={openCreate}>
            <Plus className="mr-1.5 h-3.5 w-3.5" />新建主体
          </Button>
        </div>
      )}

      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {Array.from({ length: 8 }).map((_, i) => (
            <div key={i} className="space-y-2 rounded-lg border p-3">
              <Skeleton className="aspect-square w-full rounded-md" />
              <Skeleton className="h-4 w-2/3" />
              <Skeleton className="h-3 w-1/3" />
            </div>
          ))}
        </div>
      ) : isFirstEmpty ? (
        <div className="flex flex-col items-center justify-center py-24 text-center">
          <div className="mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-muted/50">
            <Package className="h-8 w-8 text-muted-foreground/60" />
          </div>
          <p className="text-sm text-muted-foreground">
            主体是生成时需要 1:1 忠实还原的产品 / 人物 / IP 形象，先建一个，再一键生成场景图
          </p>
          <Button className="mt-4" onClick={openCreate}>
            <Plus className="mr-2 h-4 w-4" />新建主体
          </Button>
        </div>
      ) : subjects.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-20 text-sm text-muted-foreground">
          没有匹配的主体，换个关键词或筛选条件试试
        </div>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
            {subjects.map((subject) => {
              const archived = subject.status === SUBJECT_STATUS_ARCHIVED
              const cover = subject.coverUrl || subject.imageList?.[0] || ''
              return (
                <div
                  key={subject.ID}
                  className={cn(
                    'group flex flex-col overflow-hidden rounded-lg border bg-card transition-shadow hover:shadow-sm',
                    archived && 'opacity-60',
                  )}
                >
                  <div className="relative aspect-square w-full overflow-hidden bg-muted">
                    {cover ? (
                      <img src={cover} alt={subject.name} className="h-full w-full object-cover" loading="lazy" />
                    ) : (
                      <div className="flex h-full w-full items-center justify-center">
                        <Package className="h-10 w-10 text-muted-foreground/40" />
                      </div>
                    )}
                    {archived && (
                      <Badge variant="secondary" className="absolute left-2 top-2 font-normal">已归档</Badge>
                    )}
                    {(subject.imageList?.length ?? 0) > 1 && (
                      <span className="absolute right-2 top-2 rounded bg-black/50 px-1.5 py-0.5 text-[10px] text-white">
                        {subject.imageList.length} 图
                      </span>
                    )}
                  </div>
                  <div className="flex flex-1 flex-col gap-1 p-3">
                    <div className="truncate text-sm font-medium" title={subject.name}>{subject.name}</div>
                    <div className="text-xs text-muted-foreground">已用 {subject.usageCount ?? 0} 次</div>
                    <div className="mt-2 flex items-center gap-1.5">
                      {!archived && (
                        <Button
                          size="sm"
                          variant="outline"
                          className="h-7 flex-1 text-xs"
                          onClick={() => setGenSubject(subject)}
                        >
                          <Wand2 className="mr-1 h-3 w-3" />生成场景图
                        </Button>
                      )}
                      {archived && (
                        <Button
                          size="sm"
                          variant="outline"
                          className="h-7 flex-1 text-xs"
                          disabled={updateMutation.isPending}
                          onClick={() => handleToggleStatus(subject)}
                        >
                          <ArchiveRestore className="mr-1 h-3 w-3" />启用
                        </Button>
                      )}
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button size="icon" variant="ghost" className="h-7 w-7 shrink-0">
                            <MoreHorizontal className="h-3.5 w-3.5" />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuItem onClick={() => openEdit(subject)}>
                            <Pencil className="mr-2 h-3.5 w-3.5" />编辑
                          </DropdownMenuItem>
                          <DropdownMenuItem onClick={() => handleToggleStatus(subject)}>
                            {archived ? (
                              <><ArchiveRestore className="mr-2 h-3.5 w-3.5" />启用</>
                            ) : (
                              <><Archive className="mr-2 h-3.5 w-3.5" />归档</>
                            )}
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            className="text-destructive focus:text-destructive"
                            onClick={() => void handleDelete(subject)}
                          >
                            <Trash2 className="mr-2 h-3.5 w-3.5" />删除
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
          {hasMore && (
            <div className="flex justify-center">
              <Button variant="ghost" size="sm" className="h-7 gap-1 text-xs" onClick={() => setLimit((l) => l + PAGE_SIZE)}>
                <ChevronDown className="h-3.5 w-3.5" />加载更多
              </Button>
            </div>
          )}
        </>
      )}

      {/* 新建/编辑主体（SheetContent 无内边距，body 自己加 px-4） */}
      <Sheet open={sheetOpen} onOpenChange={setSheetOpen}>
        <SheetContent className="flex w-full flex-col gap-0 overflow-hidden sm:max-w-md">
          <SheetHeader className="border-b px-4 py-4">
            <SheetTitle>{editing ? '编辑主体' : '新建主体'}</SheetTitle>
            <SheetDescription>
              主体会作为垫图参与生成，AI 需 1:1 忠实还原它的外观
            </SheetDescription>
          </SheetHeader>
          <div className="flex-1 space-y-4 overflow-y-auto px-4 py-4">
            <div className="space-y-1.5">
              <Label className="text-xs">主体名称 <span className="text-destructive">*</span></Label>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="如：小狮子 IP、XX 款保温杯"
                className="text-sm"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">参照图（第一张作为主图，建议白底/正面）</Label>
              <MultiImageUploader
                images={images}
                onImagesChange={setImages}
                maxCount={6}
                pathPrefix="aig-subject"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">还原要求（可选）</Label>
              <Textarea
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                rows={3}
                placeholder="必须保持一致的细节，如：logo 位置、配色、材质、比例…（生成时会拼进提示词）"
                className="resize-none text-sm"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">默认生成提示词（可选）</Label>
              <Textarea
                value={genPrompt}
                onChange={(e) => setGenPrompt(e.target.value)}
                rows={3}
                placeholder="点「生成场景图」时默认填入，如：将主体放在温馨的客厅场景中，自然光…"
                className="resize-none text-sm"
              />
            </div>
          </div>
          <div className="flex justify-end gap-2 border-t px-4 py-3">
            <Button variant="outline" size="sm" onClick={() => setSheetOpen(false)}>取消</Button>
            <Button size="sm" onClick={() => void handleSubmit()} disabled={saving}>
              {saving && <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />}
              {editing ? '保存' : '创建'}
            </Button>
          </div>
        </SheetContent>
      </Sheet>

      {/* 生成场景图：复用通用生成对话框，预填主体参照图 + 默认提示词（有参考图即走图生图垫图） */}
      {genSubject && (
        <ImageGenDialog
          open
          onOpenChange={(o) => { if (!o) setGenSubject(null) }}
          title={`生成场景图 · ${genSubject.name}`}
          initialPrompt={buildScenePrompt(genSubject)}
          initialRefImages={(genSubject.imageList?.length ? genSubject.imageList : [genSubject.coverUrl]).filter(Boolean).slice(0, 5)}
          uploadPathPrefix="aig-subject"
          bizRef={`aig-subject:${genSubject.ID}`}
          applyLabel="下载此图"
          onApply={(url) => handleDownload(url)}
        />
      )}

      <ConfirmDialog />
    </div>
  )
}
