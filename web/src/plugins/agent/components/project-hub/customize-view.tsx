/**
 * 对话中心 · 自定义（类 Claude Customize）
 * 左侧 技能/连接器 导航；中间技能列表；右侧技能详情（触发/描述/启用开关 + 渲染 SKILL 内容）。
 * 1:1 借鉴 Claude Customize，文案中文化。技能数据复用 agent 插件已有的 AgentSkill（name/description/content/status）。
 */
import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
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
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import { Skeleton } from '@/components/ui/skeleton'
import {
  ArrowLeft,
  BookOpen,
  Brain,
  Loader2,
  MoreHorizontal,
  Pencil,
  Plug,
  Plus,
  Save,
  Search,
  Sparkles,
  Trash2,
  Users,
  X,
} from 'lucide-react'
import { toast } from 'sonner'
import { ConnectorsPanel } from './connectors-panel'
import { UserMemoryPanel } from './user-memory-panel'
import type { AgentSkill, SkillFile, SkillVisibilityScope } from '../../types/agent-skill'
import { SkillFilesViewer } from '../skill-files-viewer'
import { SkillFilesEditor } from '../skill-files-editor'
import {
  createAgentSkill,
  deleteAgentSkill,
  getAllAgentSkills,
  updateAgentSkill,
} from '../../api/agent-skill'

interface SkillForm {
  id?: number
  name: string
  description: string
  content: string
  status: number
  visibilityScope: SkillVisibilityScope
  files: SkillFile[]
}

const emptyForm: SkillForm = {
  name: '',
  description: '',
  content: '',
  status: 1,
  files: [],
  // 自定义视图默认建「个人技能」：创建即自动在本人所有对话加载（团队共享技能需在智能体编辑页勾选）
  visibilityScope: 'private',
}
const getErrorMessage = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

export function CustomizeView({ onBack }: { onBack?: () => void }) {
  const queryClient = useQueryClient()
  const [nav, setNav] = useState<'skills' | 'memory' | 'connectors'>('skills')
  const [search, setSearch] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  // createOpen：新建技能仍走 Sheet（没有"在哪个详情页就地编辑"的语境）
  const [createOpen, setCreateOpen] = useState(false)
  const [createForm, setCreateForm] = useState<SkillForm>(emptyForm)
  // editing：详情区内联编辑态；editForm 为编辑态下的草稿
  const [editing, setEditing] = useState(false)
  const [editForm, setEditForm] = useState<SkillForm>(emptyForm)
  const [deleteTarget, setDeleteTarget] = useState<AgentSkill | null>(null)

  const listQuery = useQuery({
    queryKey: ['agentSkillsAll'],
    queryFn: getAllAgentSkills,
  })

  const skills = useMemo(() => {
    const kw = search.trim().toLowerCase()
    return (listQuery.data || []).filter(
      (s) => !kw || (s.name || '').toLowerCase().includes(kw)
    )
  }, [listQuery.data, search])

  // 按可见范围分组：团队共享技能 + 个人技能
  const teamSkills = useMemo(
    () => skills.filter((s) => s.visibilityScope !== 'private'),
    [skills]
  )
  const personalSkills = useMemo(
    () => skills.filter((s) => s.visibilityScope === 'private'),
    [skills]
  )

  // 默认选中第一个技能
  useEffect(() => {
    if (selectedId == null && skills.length > 0) {
      setSelectedId(skills[0].ID)
    }
  }, [skills, selectedId])

  const selected = skills.find((s) => s.ID === selectedId) || null
  // 详情可见性=管理权限：团队共享的他人技能只展示「名片」(canManage=false 时后端已裁掉 content/files)
  const selectedManageable = !!selected && selected.canManage !== false

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['agentSkillsAll'] })

  const createMutation = useMutation({
    mutationFn: () =>
      createAgentSkill({
        name: createForm.name.trim(),
        description: createForm.description.trim() || undefined,
        content: createForm.content,
        status: createForm.status,
        visibilityScope: createForm.visibilityScope,
        files: createForm.files,
      }),
    onSuccess: async (created) => {
      await invalidate()
      toast.success('技能已创建')
      setCreateOpen(false)
      if (created?.ID) setSelectedId(created.ID)
    },
    onError: (e) => toast.error(getErrorMessage(e, '创建技能失败')),
  })

  const updateMutation = useMutation({
    mutationFn: (data: SkillForm) =>
      updateAgentSkill({
        id: data.id!,
        name: data.name.trim(),
        description: data.description.trim() || undefined,
        content: data.content,
        status: data.status,
        visibilityScope: data.visibilityScope,
        files: data.files,
      }),
    onSuccess: async (_data, variables) => {
      await invalidate()
      toast.success('技能已保存')
      // 仅在"内联编辑保存"（带 id 且当前处于编辑态）时退出编辑态；
      // 开关切换 toggleStatus 也走 updateMutation，但不应误关编辑态。
      if (variables.id && editing) setEditing(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存技能失败')),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteAgentSkill(id),
    onSuccess: async () => {
      await invalidate()
      toast.success('技能已删除')
      setDeleteTarget(null)
      setSelectedId(null)
    },
    onError: (e) => toast.error(getErrorMessage(e, '删除技能失败')),
  })

  // 启用/停用开关（复用 update，保持其余字段不变）
  const toggleStatus = (skill: AgentSkill, next: boolean) => {
    updateMutation.mutate({
      id: skill.ID,
      name: skill.name,
      description: skill.description || '',
      content: skill.content,
      status: next ? 1 : 0,
      visibilityScope: skill.visibilityScope || 'organization',
      files: skill.files ?? [], // update 是整体覆盖:不带会把技能文件清空
    })
  }

  const openCreate = () => {
    setCreateForm(emptyForm)
    setCreateOpen(true)
  }

  // 进入详情区内联编辑态：以当前选中技能为基线填充 editForm
  const startEdit = (skill: AgentSkill) => {
    setEditForm({
      id: skill.ID,
      name: skill.name,
      description: skill.description || '',
      content: skill.content,
      status: skill.status ?? 1,
      visibilityScope: skill.visibilityScope || 'organization',
      files: (skill.files ?? []).map((f) => ({ ...f })),
    })
    setEditing(true)
  }
  const cancelEdit = () => setEditing(false)

  // 切换选中技能时，退出未保存的内联编辑态（避免草稿串到别的技能）
  useEffect(() => {
    setEditing(false)
  }, [selectedId])

  const renderSkillItem = (s: AgentSkill) => (
    <button
      key={s.ID}
      onClick={() => setSelectedId(s.ID)}
      className={
        'flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-left text-sm transition-colors ' +
        (selectedId === s.ID ? 'bg-muted font-medium' : 'hover:bg-muted/60')
      }
    >
      <BookOpen className="h-4 w-4 shrink-0 text-muted-foreground" />
      <span className="min-w-0 flex-1 truncate">{s.name}</span>
      {s.status === 0 && (
        <span className="shrink-0 text-[10px] text-muted-foreground">已停用</span>
      )}
    </button>
  )

  // 新建（Sheet）提交
  const handleCreateSubmit = () => {
    if (!createForm.name.trim()) {
      toast.error('请填写技能名称')
      return
    }
    if (!createForm.content.trim()) {
      toast.error('请填写技能内容（SKILL）')
      return
    }
    createMutation.mutate()
  }

  // 内联编辑保存
  const handleEditSave = () => {
    if (!editForm.name.trim()) {
      toast.error('请填写技能名称')
      return
    }
    if (!editForm.content.trim()) {
      toast.error('请填写技能内容（SKILL）')
      return
    }
    updateMutation.mutate(editForm)
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      {/* 顶部返回栏（类 Claude「← Customize」），全屏独占 */}
      <div className="flex h-12 shrink-0 items-center gap-2 border-b border-border/60 px-3">
        {onBack && (
          <Button
            variant="ghost"
            size="icon"
            className="size-7 text-muted-foreground hover:text-foreground"
            onClick={onBack}
            title="返回对话"
          >
            <ArrowLeft className="h-4 w-4" />
          </Button>
        )}
        <span className="text-sm font-medium">自定义</span>
      </div>

      <div className="flex min-h-0 flex-1 overflow-hidden">
      {/* 左侧导航 */}
      <nav className="hidden w-48 shrink-0 flex-col gap-1 border-r border-border/60 bg-muted/20 p-3 md:flex">
        <button
          onClick={() => setNav('skills')}
          className={
            'flex items-center gap-2 rounded-lg px-2.5 py-2 text-sm transition-colors ' +
            (nav === 'skills'
              ? 'bg-muted font-medium text-foreground'
              : 'text-muted-foreground hover:text-foreground')
          }
        >
          <Sparkles className="h-4 w-4" />
          技能
        </button>
        <button
          onClick={() => setNav('memory')}
          className={
            'flex items-center gap-2 rounded-lg px-2.5 py-2 text-sm transition-colors ' +
            (nav === 'memory'
              ? 'bg-muted font-medium text-foreground'
              : 'text-muted-foreground hover:text-foreground')
          }
        >
          <Brain className="h-4 w-4" />
          记忆
        </button>
        <button
          onClick={() => setNav('connectors')}
          className={
            'flex items-center gap-2 rounded-lg px-2.5 py-2 text-sm transition-colors ' +
            (nav === 'connectors'
              ? 'bg-muted font-medium text-foreground'
              : 'text-muted-foreground hover:text-foreground')
          }
        >
          <Plug className="h-4 w-4" />
          连接器
        </button>
      </nav>

      {nav === 'connectors' ? (
        <ConnectorsPanel />
      ) : nav === 'memory' ? (
        <UserMemoryPanel />
      ) : (
        <>
          {/* 中间：技能列表 */}
          <div className="flex w-72 shrink-0 flex-col border-r border-border/60">
            <div className="flex items-center gap-2 border-b border-border/60 px-3 py-3">
              <div className="relative flex-1">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="搜索技能"
                  className="h-9 rounded-lg bg-muted/40 pl-8"
                />
              </div>
              <Button size="icon" variant="ghost" className="h-9 w-9 shrink-0" title="新建技能" onClick={openCreate}>
                <Plus className="h-4 w-4" />
              </Button>
            </div>
            <div className="min-h-0 flex-1 space-y-3 overflow-y-auto p-2">
              {listQuery.isLoading ? (
                <div className="space-y-1.5 p-1">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <Skeleton key={i} className="h-9 w-full rounded-lg" />
                  ))}
                </div>
              ) : skills.length === 0 ? (
                <p className="px-2 py-6 text-center text-sm text-muted-foreground">
                  {search ? '没有匹配的技能' : '还没有技能，点击右上 + 新建'}
                </p>
              ) : (
                <>
                  {personalSkills.length > 0 && (
                    <div>
                      <p
                        className="flex items-center gap-1.5 px-2 py-1.5 text-xs font-medium text-muted-foreground"
                        title="个人技能自动在你的所有对话中加载"
                      >
                        <BookOpen className="h-3 w-3" /> 个人技能 · 所有对话自动加载
                      </p>
                      {personalSkills.map(renderSkillItem)}
                    </div>
                  )}
                  {teamSkills.length > 0 && (
                    <div>
                      <p
                        className="flex items-center gap-1.5 px-2 py-1.5 text-xs font-medium text-muted-foreground"
                        title="团队共享技能由各智能体在编辑页勾选启用"
                      >
                        <Users className="h-3 w-3" /> 团队共享技能 · 按智能体启用
                      </p>
                      {teamSkills.map(renderSkillItem)}
                    </div>
                  )}
                </>
              )}
            </div>
          </div>

          {/* 右侧：技能详情 */}
          <div className="min-w-0 flex-1 overflow-y-auto">
            {!selected ? (
              <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                选择左侧技能查看详情
              </div>
            ) : (
              <div className="w-full px-8 py-8">
                {/* 标题区：展示态显示技能名；编辑态把技能名换成 Input */}
                <div className="flex items-start justify-between gap-4">
                  {editing ? (
                    <Input
                      value={editForm.name}
                      onChange={(e) => setEditForm((p) => ({ ...p, name: e.target.value }))}
                      placeholder="技能名称，例如：skill-creator"
                      className="h-10 max-w-md text-lg font-semibold"
                    />
                  ) : (
                    <h1 className="text-xl font-semibold tracking-tight">{selected.name}</h1>
                  )}
                  <div className="flex shrink-0 items-center gap-2">
                    {!selectedManageable ? (
                      <span className="text-xs text-muted-foreground">仅创建者可管理</span>
                    ) : null}
                    <Switch
                      checked={selected.status !== 0}
                      onCheckedChange={(v) => toggleStatus(selected, v)}
                      disabled={updateMutation.isPending || !selectedManageable}
                    />
                    {!selectedManageable ? null : editing ? (
                      <>
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={cancelEdit}
                          disabled={updateMutation.isPending}
                        >
                          <X className="mr-1.5 h-4 w-4" /> 取消
                        </Button>
                        <Button
                          size="sm"
                          onClick={handleEditSave}
                          disabled={updateMutation.isPending}
                        >
                          {updateMutation.isPending ? (
                            <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
                          ) : (
                            <Save className="mr-1.5 h-4 w-4" />
                          )}
                          保存
                        </Button>
                      </>
                    ) : (
                      <>
                        <Button variant="outline" size="sm" onClick={() => startEdit(selected)}>
                          <Pencil className="mr-1.5 h-4 w-4" /> 编辑
                        </Button>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="icon" className="h-8 w-8">
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem
                              className="text-destructive focus:text-destructive"
                              onClick={() => setDeleteTarget(selected)}
                            >
                              <Trash2 className="mr-2 h-4 w-4" /> 删除
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </>
                    )}
                  </div>
                </div>

                {/* 元信息：可见范围 / 触发 / 被引用（编辑态下"可见范围"变为 Select） */}
                <div className="mt-4 flex flex-wrap gap-x-10 gap-y-3 border-b border-border/60 pb-5">
                  <div>
                    <p className="text-xs text-muted-foreground">可见范围</p>
                    {editing ? (
                      <Select
                        value={editForm.visibilityScope}
                        onValueChange={(v) =>
                          setEditForm((p) => ({ ...p, visibilityScope: v as SkillVisibilityScope }))
                        }
                      >
                        <SelectTrigger className="mt-1 h-8 w-44 text-sm">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="private">个人技能（自动在你的所有对话中加载）</SelectItem>
                          <SelectItem value="organization">团队共享技能（供智能体勾选启用）</SelectItem>
                        </SelectContent>
                      </Select>
                    ) : (
                      <p className="flex items-center gap-1 text-sm">
                        {selected.visibilityScope === 'private' ? (
                          <>
                            <BookOpen className="h-3.5 w-3.5" /> 个人技能
                          </>
                        ) : (
                          <>
                            <Users className="h-3.5 w-3.5" /> 团队共享
                          </>
                        )}
                      </p>
                    )}
                  </div>
                  <div>
                    <p className="text-xs text-muted-foreground">触发方式</p>
                    <p className="text-sm">按相关性自动注入</p>
                  </div>
                  <div>
                    <p className="text-xs text-muted-foreground">被引用</p>
                    <p className="text-sm">{selected.usageCount ?? 0} 次</p>
                  </div>
                </div>

                {/* 描述（编辑态下变为 Textarea） */}
                <div className="border-b border-border/60 py-5">
                  <p className="mb-1 text-xs text-muted-foreground">描述</p>
                  {editing ? (
                    <Textarea
                      value={editForm.description}
                      onChange={(e) => setEditForm((p) => ({ ...p, description: e.target.value }))}
                      placeholder="一句话描述这个技能的用途与触发场景（用于自动匹配）"
                      rows={2}
                      className="resize-none text-sm"
                    />
                  ) : (
                    <p className="text-sm leading-relaxed text-foreground">
                      {selected.description || '暂无描述'}
                    </p>
                  )}
                </div>

                {/* 技能文件(Claude 式)：SKILL.md=技能正文 + 自带文件树；只读=查看器(预览/源码切换)，编辑=文件树编辑器 */}
                <div className="mt-6">
                  <div className="mb-2 flex items-center justify-between">
                    <p className="text-xs text-muted-foreground">技能文件（SKILL）</p>
                    {editing && (
                      <span className="text-[11px] text-muted-foreground">
                        SKILL.md 是技能正文；脚本/参考文档按 scripts/ references/ 目录添加
                      </span>
                    )}
                  </div>
                  {editing ? (
                    <SkillFilesEditor
                      content={editForm.content}
                      onContentChange={(v) => setEditForm((p) => ({ ...p, content: v }))}
                      files={editForm.files}
                      onFilesChange={(files) => setEditForm((p) => ({ ...p, files }))}
                    />
                  ) : selectedManageable ? (
                    <SkillFilesViewer content={selected.content} files={selected.files ?? []} />
                  ) : (
                    <div className="rounded-xl border border-dashed border-border/70 px-4 py-10 text-center text-sm text-muted-foreground">
                      该技能为团队共享，仅创建者可查看技能文件
                    </div>
                  )}

                  {/* 编辑态底部再放一组 保存 / 取消，长内容编辑时无需滚回顶部 */}
                  {editing && (
                    <div className="mt-4 flex justify-end gap-2">
                      <Button
                        variant="outline"
                        onClick={cancelEdit}
                        disabled={updateMutation.isPending}
                      >
                        取消
                      </Button>
                      <Button onClick={handleEditSave} disabled={updateMutation.isPending}>
                        {updateMutation.isPending ? (
                          <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        ) : (
                          <Save className="mr-2 h-4 w-4" />
                        )}
                        保存
                      </Button>
                    </div>
                  )}
                </div>
              </div>
            )}
          </div>
        </>
      )}
      </div>

      {/* 新建技能 Sheet（编辑已改为详情区内联，故此 Sheet 仅用于新建） */}
      <Sheet open={createOpen} onOpenChange={setCreateOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[640px]">
          <SheetHeader className="shrink-0 space-y-1 border-b px-6 py-4 pr-12">
            <SheetTitle>新建技能</SheetTitle>
            <SheetDescription>技能内容会按相关性自动注入到对话上下文</SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-4">
            <div className="space-y-2">
              <Label>
                名称 <span className="text-destructive">*</span>
              </Label>
              <Input
                value={createForm.name}
                onChange={(e) => setCreateForm((p) => ({ ...p, name: e.target.value }))}
                placeholder="例如：skill-creator"
              />
            </div>
            <div className="space-y-2">
              <Label>描述</Label>
              <Textarea
                value={createForm.description}
                onChange={(e) => setCreateForm((p) => ({ ...p, description: e.target.value }))}
                placeholder="一句话描述这个技能的用途与触发场景（用于自动匹配）"
                rows={2}
              />
            </div>
            <div className="space-y-2">
              <Label>可见范围</Label>
              <Select
                value={createForm.visibilityScope}
                onValueChange={(v) =>
                  setCreateForm((p) => ({ ...p, visibilityScope: v as SkillVisibilityScope }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="private">个人技能（自动在你的所有对话中加载）</SelectItem>
                  <SelectItem value="organization">团队共享技能（组织内可见，供智能体勾选启用）</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label>
                  技能内容（SKILL） <span className="text-destructive">*</span>
                </Label>
                <div className="flex items-center gap-2">
                  <span className="text-xs text-muted-foreground">启用</span>
                  <Switch
                    checked={createForm.status !== 0}
                    onCheckedChange={(v) => setCreateForm((p) => ({ ...p, status: v ? 1 : 0 }))}
                  />
                </div>
              </div>
              <SkillFilesEditor
                content={createForm.content}
                onContentChange={(v) => setCreateForm((p) => ({ ...p, content: v }))}
                files={createForm.files}
                onFilesChange={(files) => setCreateForm((p) => ({ ...p, files }))}
              />
            </div>
          </div>
          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-6 py-3">
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              取消
            </Button>
            <Button onClick={handleCreateSubmit} disabled={createMutation.isPending}>
              {createMutation.isPending ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
              创建
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => !open && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除技能</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除技能「{deleteTarget?.name}」？该操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMutation.isPending}
              onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.ID)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
