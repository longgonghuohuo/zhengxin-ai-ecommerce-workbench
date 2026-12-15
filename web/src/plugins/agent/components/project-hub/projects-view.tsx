/**
 * 对话中心 · 项目网格视图（类 Claude Projects）
 * 在 hub 主区内展示项目卡片网格 + 新建项目，不再走独立后台页面。
 */
import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Card } from '@/components/ui/card'
import { stripProjectIcon } from './project-name'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Archive,
  ArchiveRestore,
  ArrowRight,
  Loader2,
  MoreHorizontal,
  Pencil,
  Pin,
  PinOff,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import type {
  CreateProjectRequest,
  Project,
  ProjectVisibilityScope,
  UpdateProjectRequest,
} from '../../types'
import { createProject, deleteProject, getProjectList, updateProject } from '../../api'
import { KnowledgeBaseMultiSelect } from '../knowledge-base-multi-select'

const VISIBILITY_OPTIONS: { value: ProjectVisibilityScope; label: string }[] = [
  { value: 'organization', label: '组织可见' },
  { value: 'private', label: '仅自己' },
]

interface ProjectFormState {
  name: string
  description: string
  instructions: string
  visibilityScope: ProjectVisibilityScope
  kbIDs: number[]
}

const emptyForm: ProjectFormState = {
  name: '',
  description: '',
  instructions: '',
  visibilityScope: 'organization',
  kbIDs: [],
}

const getErrorMessage = (error: unknown, fallback: string) =>
  error instanceof Error ? error.message : fallback

// 相对时间（与 Claude「1 month ago」类似的轻量展示）
function relativeTime(dateStr?: string): string {
  if (!dateStr) return ''
  const ts = new Date(dateStr).getTime()
  if (Number.isNaN(ts)) return ''
  const diff = Date.now() - ts
  const day = Math.floor(diff / 86400000)
  if (day <= 0) return '今天'
  if (day === 1) return '昨天'
  if (day < 30) return `${day} 天前`
  if (day < 365) return `${Math.floor(day / 30)} 个月前`
  return `${Math.floor(day / 365)} 年前`
}

export function ProjectsView({ onOpenProject }: { onOpenProject: (uuid: string) => void }) {
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const [searchName, setSearchName] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const [editUuid, setEditUuid] = useState<string | null>(null)
  const [form, setForm] = useState<ProjectFormState>(emptyForm)
  const [deleteTarget, setDeleteTarget] = useState<Project | null>(null)
  const [showArchived, setShowArchived] = useState(false)

  const listQuery = useQuery({
    queryKey: ['agentProjectList', searchName, showArchived],
    queryFn: () =>
      getProjectList({
        page: 1,
        pageSize: 200,
        name: searchName || undefined,
        status: showArchived ? 2 : undefined,
      }),
  })

  const createMutation = useMutation({
    mutationFn: (data: CreateProjectRequest) => createProject(data),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已创建')
      setCreateOpen(false)
      setForm(emptyForm)
      if (created?.uuid) onOpenProject(created.uuid)
    },
    onError: (error: unknown) => toast.error(getErrorMessage(error, '创建项目失败')),
  })

  const updateMutation = useMutation({
    mutationFn: (data: UpdateProjectRequest) => updateProject(data),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail'] })
      toast.success('项目已保存')
      setCreateOpen(false)
      setEditUuid(null)
      setForm(emptyForm)
    },
    onError: (error: unknown) => toast.error(getErrorMessage(error, '保存项目失败')),
  })

  // 置顶 / 归档 等轻量字段更新（不开 Sheet）
  const patchMutation = useMutation({
    mutationFn: (data: UpdateProjectRequest) => updateProject(data),
    onSuccess: async (_d, vars) => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      if (vars.status === 2) toast.success('项目已归档')
      else if (vars.status === 1) toast.success('已取消归档')
      else if (vars.isPinned === true) toast.success('项目已置顶')
      else if (vars.isPinned === false) toast.success('已取消置顶')
    },
    onError: (error: unknown) => toast.error(getErrorMessage(error, '操作失败')),
  })

  const deleteMutation = useMutation({
    mutationFn: (uuid: string) => deleteProject(uuid),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已删除')
      setDeleteTarget(null)
    },
    onError: (error: unknown) => toast.error(getErrorMessage(error, '删除项目失败')),
  })

  const projects = listQuery.data?.list || []

  const openCreate = () => {
    setEditUuid(null)
    setForm(emptyForm)
    setCreateOpen(true)
  }
  const openEdit = (p: Project) => {
    setEditUuid(p.uuid)
    setForm({
      name: p.name || '',
      description: p.description || '',
      instructions: p.instructions || '',
      visibilityScope: (p.visibilityScope as ProjectVisibilityScope) || 'organization',
      kbIDs: (p.kbs || []).map((kb) => kb.ID),
    })
    setCreateOpen(true)
  }

  const handleSubmit = () => {
    if (!form.name.trim()) {
      toast.error('请填写项目名称')
      return
    }
    if (editUuid) {
      updateMutation.mutate({
        uuid: editUuid,
        name: form.name.trim(),
        description: form.description.trim() || undefined,
        instructions: form.instructions.trim() || undefined,
        visibilityScope: form.visibilityScope,
        kbIDs: form.kbIDs,
      })
    } else {
      createMutation.mutate({
        name: form.name.trim(),
        description: form.description.trim() || undefined,
        instructions: form.instructions.trim() || undefined,
        visibilityScope: form.visibilityScope,
        kbIDs: form.kbIDs.length ? form.kbIDs : undefined,
      })
    }
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      {/* 头部：标题 + 搜索 + 新建项目 */}
      <div className="shrink-0 px-6 pt-8 pb-5">
        <div className="mx-auto w-full max-w-5xl">
          <div className="flex items-end justify-between gap-4">
            <div>
              <h1 className="text-[28px] font-semibold leading-none tracking-tight">多智能体项目</h1>
              <p className="mt-1.5 text-sm text-muted-foreground">
                组长 + 团队专家协作 · 项目指令、记忆与知识库随会话生效
              </p>
            </div>
            <div className="flex shrink-0 items-center gap-2">
              <Button
                variant={showArchived ? 'secondary' : 'ghost'}
                size="sm"
                onClick={() => setShowArchived((v) => !v)}
                title={showArchived ? '返回正常项目' : '查看已归档项目'}
              >
                <Archive className="mr-2 h-4 w-4" />
                {showArchived ? '已归档' : '归档库'}
              </Button>
              <Button onClick={openCreate}>
                <Plus className="mr-2 h-4 w-4" />
                新建项目
              </Button>
            </div>
          </div>
          <div className="relative mt-5 w-full">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && setSearchName(keyword.trim())}
              placeholder="搜索项目"
              className="h-9 rounded-full border-border/60 bg-muted/40 pl-9"
            />
          </div>
        </div>
      </div>

      {/* 卡片网格 */}
      <div className="min-h-0 flex-1 overflow-y-auto px-6 pb-10">
        <div className="mx-auto w-full max-w-5xl">
          {listQuery.isLoading ? (
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-36 w-full rounded-xl" />
              ))}
            </div>
          ) : projects.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-24 text-center text-muted-foreground">
              <p className="mb-4">{searchName ? '没有匹配的项目' : '还没有项目'}</p>
              <Button variant="outline" onClick={openCreate}>
                <Plus className="mr-2 h-4 w-4" />
                新建项目
              </Button>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {projects.map((p) => (
                <Card
                  key={p.uuid}
                  onClick={() => onOpenProject(p.uuid)}
                  className="group relative flex min-h-[11rem] cursor-pointer flex-col gap-3 rounded-2xl border-border/50 p-5 transition-all duration-200 hover:-translate-y-0.5 hover:border-border hover:shadow-lg hover:shadow-black/[0.04]"
                >
                  <div className="flex-1 space-y-1.5 pr-6">
                    <div className="flex items-center gap-1.5">
                      <h3 className="line-clamp-1 font-semibold tracking-tight">{stripProjectIcon(p.name)}</h3>
                      {p.isPinned && (
                        <Pin className="h-3.5 w-3.5 shrink-0 fill-primary text-primary" aria-label="已置顶" />
                      )}
                    </div>
                    <p className="line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                      {p.description || '暂无描述'}
                    </p>
                  </div>
                  <div className="flex items-center justify-between border-t border-border/40 pt-2.5 text-xs text-muted-foreground">
                    <span>{relativeTime(p.CreatedAt)}</span>
                    <span>{p.visibilityScope === 'private' ? '仅自己' : '组织可见'}</span>
                  </div>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="absolute right-2.5 top-2.5 h-7 w-7 rounded-lg text-muted-foreground opacity-0 transition-opacity hover:bg-muted group-hover:opacity-100 data-[state=open]:bg-muted data-[state=open]:opacity-100"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <MoreHorizontal className="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" onClick={(e) => e.stopPropagation()}>
                      <DropdownMenuItem onClick={() => onOpenProject(p.uuid)}>
                        <ArrowRight className="mr-2 h-4 w-4" /> 进入项目
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        onClick={() => patchMutation.mutate({ uuid: p.uuid, isPinned: !p.isPinned })}
                      >
                        {p.isPinned ? (
                          <>
                            <PinOff className="mr-2 h-4 w-4" /> 取消置顶
                          </>
                        ) : (
                          <>
                            <Pin className="mr-2 h-4 w-4" /> 置顶
                          </>
                        )}
                      </DropdownMenuItem>
                      <DropdownMenuItem onClick={() => openEdit(p)}>
                        <Pencil className="mr-2 h-4 w-4" /> 编辑详情
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        onClick={() =>
                          patchMutation.mutate({ uuid: p.uuid, status: showArchived ? 1 : 2 })
                        }
                      >
                        {showArchived ? (
                          <>
                            <ArchiveRestore className="mr-2 h-4 w-4" /> 取消归档
                          </>
                        ) : (
                          <>
                            <Archive className="mr-2 h-4 w-4" /> 归档
                          </>
                        )}
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        className="text-destructive focus:text-destructive"
                        onClick={() => setDeleteTarget(p)}
                      >
                        <Trash2 className="mr-2 h-4 w-4" /> 删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </Card>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* 新建 / 编辑项目 Sheet */}
      <Sheet open={createOpen} onOpenChange={setCreateOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[560px]">
          <SheetHeader className="shrink-0 space-y-1 border-b px-6 py-4 pr-12">
            <SheetTitle>{editUuid ? '编辑项目' : '新建项目'}</SheetTitle>
            <SheetDescription>项目指令与项目记忆会拼入归属该项目的会话上下文</SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-4">
            <div className="space-y-2">
              <Label>
                项目名称 <span className="text-destructive">*</span>
              </Label>
              <Input
                value={form.name}
                onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
                placeholder="请输入项目名称"
              />
            </div>
            <div className="space-y-2">
              <Label>描述</Label>
              <Textarea
                value={form.description}
                onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
                placeholder="项目简介（可选）"
                rows={2}
              />
            </div>
            <div className="space-y-2">
              <Label>项目指令</Label>
              <Textarea
                value={form.instructions}
                onChange={(e) => setForm((p) => ({ ...p, instructions: e.target.value }))}
                placeholder="项目级 system prompt，将拼入该项目下所有会话"
                rows={6}
              />
            </div>
            <div className="space-y-2">
              <Label>可见范围</Label>
              <Select
                value={form.visibilityScope}
                onValueChange={(v) =>
                  setForm((p) => ({ ...p, visibilityScope: v as ProjectVisibilityScope }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {VISIBILITY_OPTIONS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>关联知识库</Label>
              <KnowledgeBaseMultiSelect
                value={form.kbIDs}
                onChange={(ids) => setForm((p) => ({ ...p, kbIDs: ids }))}
                placeholder="选择关联知识库（可选）"
              />
            </div>
          </div>
          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-6 py-3">
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSubmit}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {createMutation.isPending || updateMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              {editUuid ? '保存' : '创建'}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => !open && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除项目</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除项目「{deleteTarget?.name}」？该操作不可撤销，项目记忆将一并删除。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMutation.isPending}
              onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.uuid)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
