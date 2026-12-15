import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowLeft,
  BookOpen,
  Copy,
  FileText,
  Loader2,
  Lock,
  Pencil,
  Trash2,
  Users,
} from 'lucide-react'
import { toast } from 'sonner'
import { copyText } from '@/lib/clipboard'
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
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { Separator } from '@/components/ui/separator'
import { SkillFilesViewer } from '../components/skill-files-viewer'
import { skillToneStyle } from '../lib/skill-tone'
import { useAuthStore } from '@/store/auth.store'
import { cn } from '@/lib/utils'
import type { AgentSkill } from '../types'
import { deleteAgentSkill, getAgentSkill, updateAgentSkill } from '../api'

const formatDateTime = (value?: string) => {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function AgentSkillDetailPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)
  const id = Number(searchParams.get('id'))
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  const {
    data: skill,
    isLoading,
    error,
  } = useQuery<AgentSkill>({
    queryKey: ['agentSkill', id],
    queryFn: () => getAgentSkill(id),
    enabled: Number.isFinite(id) && id > 0,
  })

  const manageable =
    !!skill &&
    (skill.canManage != null
      ? skill.canManage
      : !!currentUser &&
        (currentUser.authorityId === 888 ||
          (skill.createdBy != null && skill.createdBy === currentUser.ID)))

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['agentSkill', id] })
    queryClient.invalidateQueries({ queryKey: ['agentSkillList'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkillCatalog', 'all'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkills', 'all'] })
  }

  const toggleMutation = useMutation({
    mutationFn: updateAgentSkill,
    onSuccess: (_data, variables) => {
      toast.success(variables.status === 1 ? '技能已启用' : '技能已禁用')
      invalidate()
    },
    onError: (err: unknown) =>
      toast.error(err instanceof Error && err.message ? err.message : '状态切换失败'),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteAgentSkill,
    onSuccess: () => {
      toast.success('技能删除成功')
      navigate('/agent/skills')
    },
    onError: (err: unknown) =>
      toast.error(err instanceof Error && err.message ? err.message : '技能删除失败'),
  })

  const handleToggle = (checked: boolean) => {
    if (!skill) return
    toggleMutation.mutate({
      id: skill.ID,
      name: skill.name,
      description: skill.description || '',
      content: skill.content,
      status: checked ? 1 : 0,
      visibilityScope: skill.visibilityScope === 'private' ? 'private' : 'organization',
      files: skill.files ?? [], // update 整体覆盖:不带会清空技能文件
    })
  }

  const handleCopy = async () => {
    if (!skill) return
    if (await copyText(skill.content)) {
      toast.success('已复制 SKILL.md 内容')
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  if (!Number.isFinite(id) || id <= 0 || error) {
    return (
      <div className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background py-24">
        <p className="text-sm text-muted-foreground">技能不存在或已被删除</p>
        <Button variant="outline" onClick={() => navigate('/agent/skills')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回 Skills 中心
        </Button>
      </div>
    )
  }

  // 详情可见性=管理权限：团队共享技能对非创建者只开放「名片」，内容不可见（后端已裁剪，此处兜底直链）
  if (skill && !manageable) {
    return (
      <div className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background py-24">
        <div
          className="flex h-12 w-12 items-center justify-center rounded-xl text-lg font-semibold"
          style={skillToneStyle(skill.name)}
        >
          {(skill.name || '?').charAt(0).toUpperCase()}
        </div>
        <div className="text-center">
          <p className="font-medium">{skill.name}</p>
          <p className="mt-1 max-w-md text-sm text-muted-foreground">
            {skill.description?.trim() || '团队共享技能'}
          </p>
        </div>
        <p className="text-sm text-muted-foreground">该技能为团队共享，仅创建者可查看详情</p>
        <Button variant="outline" onClick={() => navigate('/agent/skills')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回 Skills 中心
        </Button>
      </div>
    )
  }

  const isPrivate = skill?.visibilityScope === 'private'
  const fileCount = skill?.files?.length || 0

  // blank 脱壳整页：无 MainLayout 内边距，自带 padding + min-h-dvh
  return (
    <div className="min-h-dvh w-full space-y-5 bg-background px-6 py-5 md:px-8">
      {/* 返回条 */}
      <button
        type="button"
        onClick={() => navigate('/agent/skills')}
        className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="h-4 w-4" />
        Skills 中心
      </button>

      {isLoading || !skill ? (
        <div className="space-y-5">
          <div className="flex items-start gap-4">
            <Skeleton className="h-16 w-16 rounded-2xl" />
            <div className="flex-1 space-y-3">
              <Skeleton className="h-7 w-64" />
              <Skeleton className="h-4 w-96" />
              <Skeleton className="h-4 w-48" />
            </div>
          </div>
          <Skeleton className="h-[420px] w-full rounded-2xl" />
        </div>
      ) : (
        <>
          {/* Hero */}
          <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div className="flex min-w-0 items-start gap-4">
              <div
                className="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl text-2xl font-semibold"
                style={skillToneStyle(skill.name)}
              >
                {(skill.name || '?').charAt(0).toUpperCase()}
              </div>
              <div className="min-w-0 space-y-1.5">
                <div className="flex flex-wrap items-center gap-2.5">
                  <h1 className="truncate text-2xl font-semibold tracking-tight">{skill.name}</h1>
                  {isPrivate ? (
                    <Badge
                      variant="outline"
                      className="gap-1 border-border/70 font-normal text-muted-foreground"
                    >
                      <Lock className="h-3 w-3" />
                      个人
                    </Badge>
                  ) : (
                    <Badge className="gap-1 border-transparent bg-primary/10 font-normal text-primary hover:bg-primary/10">
                      <Users className="h-3 w-3" />
                      团队共享
                    </Badge>
                  )}
                  {skill.status === 0 ? (
                    <Badge variant="secondary" className="font-normal">
                      已禁用
                    </Badge>
                  ) : null}
                </div>
                <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
                  {skill.description?.trim() || '暂无描述'}
                </p>
                <div className="flex flex-wrap items-center gap-x-4 gap-y-1 pt-0.5 text-xs text-muted-foreground">
                  <span className="flex items-center gap-1">
                    <BookOpen className="h-3.5 w-3.5" />
                    被 {skill.usageCount || 0} 个智能体引用
                  </span>
                  <span className="flex items-center gap-1">
                    <FileText className="h-3.5 w-3.5" />
                    {fileCount + 1} 个文件
                  </span>
                  <span>更新于 {formatDateTime(skill.UpdatedAt)}</span>
                </div>
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-2">
              <Button variant="outline" size="sm" onClick={handleCopy}>
                <Copy className="mr-2 h-4 w-4" />
                复制 SKILL.md
              </Button>
              {manageable ? (
                <Button size="sm" onClick={() => navigate(`/agent/skill-edit?id=${skill.ID}`)}>
                  <Pencil className="mr-2 h-4 w-4" />
                  编辑
                </Button>
              ) : null}
            </div>
          </div>

          {/* 主体：左内容 + 右信息栏 */}
          <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_300px]">
            <div className="min-w-0 rounded-2xl border border-border/70 bg-background p-1">
              <SkillFilesViewer content={skill.content} files={skill.files || []} />
            </div>

            <div className="space-y-4">
              {manageable ? (
                <div className="rounded-2xl border border-border/70 bg-background p-4">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-sm font-medium">启用状态</p>
                      <p className="mt-0.5 text-xs text-muted-foreground">
                        关闭后不出现在技能选择器中
                      </p>
                    </div>
                    {toggleMutation.isPending ? (
                      <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                    ) : (
                      <Switch checked={skill.status !== 0} onCheckedChange={handleToggle} />
                    )}
                  </div>
                </div>
              ) : null}

              <div className="rounded-2xl border border-border/70 bg-background p-4">
                <p className="text-sm font-medium">使用方式</p>
                <ul className="mt-2 space-y-2 text-xs leading-5 text-muted-foreground">
                  {isPrivate ? (
                    <li>个人技能自动在你的所有会话中生效，无需额外配置。</li>
                  ) : (
                    <li>团队共享技能可在「智能体编辑 · Skills」中挂载，或在会话输入框「+」菜单临时开启。</li>
                  )}
                  <li>会话开启代码沙箱时，技能目录会物化到沙箱内，AI 可直接运行脚本文件。</li>
                  {isPrivate ? (
                    <li>把引用此技能的智能体共享给团队时，该技能会自动转为团队共享。</li>
                  ) : null}
                </ul>
              </div>

              <div className="rounded-2xl border border-border/70 bg-background p-4 text-xs text-muted-foreground">
                <div className="flex justify-between py-1">
                  <span>ID</span>
                  <span className="text-foreground">{skill.ID}</span>
                </div>
                <Separator className="my-1" />
                <div className="flex justify-between py-1">
                  <span>创建时间</span>
                  <span className="text-foreground">{formatDateTime(skill.CreatedAt)}</span>
                </div>
                <Separator className="my-1" />
                <div className="flex justify-between py-1">
                  <span>更新时间</span>
                  <span className="text-foreground">{formatDateTime(skill.UpdatedAt)}</span>
                </div>
              </div>

              {manageable ? (
                <button
                  type="button"
                  disabled={(skill.usageCount || 0) > 0}
                  onClick={() => setDeleteDialogOpen(true)}
                  className={cn(
                    'flex w-full items-center justify-center gap-2 rounded-2xl border border-border/70 px-4 py-2.5 text-sm transition-colors',
                    (skill.usageCount || 0) > 0
                      ? 'cursor-not-allowed text-muted-foreground/60'
                      : 'text-destructive hover:border-destructive/40 hover:bg-destructive/5'
                  )}
                >
                  <Trash2 className="h-4 w-4" />
                  {(skill.usageCount || 0) > 0
                    ? `被 ${skill.usageCount} 个智能体引用，不可删除`
                    : '删除技能'}
                </button>
              ) : null}
            </div>
          </div>

          <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
            <AlertDialogContent className="overflow-hidden p-0">
              <AlertDialogHeader className="border-b bg-muted/20 px-6 py-5">
                <AlertDialogTitle>确认删除技能？</AlertDialogTitle>
                <AlertDialogDescription>
                  删除后不可恢复，你将移除技能「{skill.name}」。
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter className="px-6 py-4">
                <AlertDialogCancel>取消</AlertDialogCancel>
                <AlertDialogAction
                  onClick={() => deleteMutation.mutate(skill.ID)}
                  disabled={deleteMutation.isPending}
                >
                  {deleteMutation.isPending ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : null}
                  确认删除
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </>
      )}
    </div>
  )
}

export default AgentSkillDetailPage
