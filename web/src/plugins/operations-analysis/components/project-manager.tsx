import { useEffect, useMemo, useState } from 'react'
import {
  Archive,
  ArrowRight,
  Copy,
  FolderOpen,
  Plus,
  RotateCcw,
  Settings2,
  Share2,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { PageHeader } from '@/components/ui/page-header'
import { useProjects, useUpdateProject } from '../hooks'
import type { AnalysisProject, MemberKey, TeamScope } from '../types'
import { ProjectFormSheet } from './project-form-sheet'
import { ProjectCopySheet } from './project-copy-sheet'
import { TeamWorkspace } from './team-workspace'
import { ShareDialog } from './share-dialog'
import { ProductAnalysisEntry } from './product-analysis-entry'
export function ProjectManager({
  scope,
  onProjectOpen,
}: {
  scope: TeamScope
  onProjectOpen?: () => void
}) {
  const [entryTarget, setEntryTarget] = useState<{
    projectID: number
    memberKey?: MemberKey
    sessionID?: string
  } | null>(() => {
    const params = new URLSearchParams(window.location.search)
    const projectID = Number(params.get('projectID'))
    if (!Number.isInteger(projectID) || projectID <= 0) return null
    return {
      projectID,
      memberKey: (params.get('memberKey') || undefined) as MemberKey | undefined,
      sessionID: params.get('sessionID') || undefined,
    }
  })
  const { data: result, isPending, isError, refetch } = useProjects(scope)
  const update = useUpdateProject(scope)
  const [selectedID, setSelectedID] = useState<number | null>(null)
  const [editingID, setEditingID] = useState<number | null>(null)
  const [copyingID, setCopyingID] = useState<number | null>(null)
  const [formOpen, setFormOpen] = useState(false)
  const [copyOpen, setCopyOpen] = useState(false)
  const [sharing, setSharing] = useState<AnalysisProject | null>(null)
  const [filter, setFilter] = useState('')
  const [archived, setArchived] = useState(false)
  const projects = useMemo(() => result?.projects ?? [], [result?.projects])
  const canConfigure = result?.canConfigure ?? false
  const selected = projects.find((project) => project.ID === selectedID && project.status === 1)
  const editing = projects.find((project) => project.ID === editingID)
  const copying = projects.find((project) => project.ID === copyingID)
  const visible = projects.filter(
    (project) =>
      project.status === (archived ? 2 : 1) &&
      `${project.name} ${project.description}`.toLowerCase().includes(filter.toLowerCase())
  )
  useEffect(() => {
    if (
      !selectedID &&
      entryTarget &&
      projects.some((item) => item.ID === entryTarget.projectID && item.status === 1)
    ) {
      onProjectOpen?.()
      setSelectedID(entryTarget.projectID)
    }
  }, [entryTarget, onProjectOpen, projects, selectedID])
  function openForm(project?: AnalysisProject) {
    setEditingID(project?.ID ?? null)
    setFormOpen(true)
  }
  function openCopy(project: AnalysisProject) {
    setCopyingID(project.ID)
    setCopyOpen(true)
  }
  function enterProject(projectID: number) {
    onProjectOpen?.()
    setSelectedID(projectID)
  }
  if (selected)
    return (
      <TeamWorkspace
        key={selected.ID}
        scope={{ ...scope, projectID: selected.ID }}
        project={selected}
        initialMemberKey={entryTarget?.memberKey}
        initialSessionID={entryTarget?.sessionID}
        onBack={() => {
          setEntryTarget(null)
          setSelectedID(null)
          window.history.replaceState(null, '', window.location.pathname)
        }}
      />
    )
  return (
    <div className="w-full space-y-5">
      <PageHeader
        title="运营分析项目"
        description="一个项目，一个分析小组。把资料交给组长，由组长组织分析并汇总结果。"
      >
        {canConfigure && projects.length > 0 && (
          <Button onClick={() => openForm()}>
            <Plus className="mr-2 size-4" />
            新建项目
          </Button>
        )}
      </PageHeader>
      <ProductAnalysisEntry />
      {scope.orgID === 0 ? (
        <p className="rounded-xl border p-8 text-sm">请先选择组织，再管理分析项目。</p>
      ) : isPending ? (
        <div
          className="grid gap-4 md:grid-cols-2 xl:grid-cols-3"
          aria-label="正在加载项目"
          role="status"
        >
          {[1, 2, 3].map((id) => (
            <Skeleton key={id} className="h-56" />
          ))}
        </div>
      ) : isError ? (
        <div className="rounded-xl border p-8" role="alert">
          <p>项目加载失败，请重试。</p>
          <Button variant="outline" className="mt-4" onClick={() => void refetch()}>
            重新加载
          </Button>
        </div>
      ) : projects.length === 0 ? (
        <div className="flex min-h-[55dvh] flex-col items-center justify-center gap-4 rounded-xl border text-center px-5">
          <FolderOpen className="size-10 text-muted-foreground" />
          <h2 className="text-xl font-semibold">创建第一个分析项目</h2>
          <p className="max-w-lg text-sm leading-7 text-muted-foreground">
            组长负责接收需求与资料，创建时可按项目需要选择分析员协作。你也可以与任意已选成员单独对话。
          </p>
          {canConfigure ? (
            <Button onClick={() => openForm()}>
              <Plus className="mr-2 size-4" />
              新建项目
            </Button>
          ) : (
            <p className="text-sm text-muted-foreground">请联系管理员创建项目。</p>
          )}
        </div>
      ) : (
        <>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex gap-1 rounded-lg bg-muted p-1">
              <Button
                size="sm"
                variant={archived ? 'ghost' : 'secondary'}
                aria-pressed={!archived}
                onClick={() => setArchived(false)}
              >
                进行中
              </Button>
              <Button
                size="sm"
                variant={archived ? 'secondary' : 'ghost'}
                aria-pressed={archived}
                onClick={() => setArchived(true)}
              >
                已归档
              </Button>
            </div>
            <Input
              aria-label="搜索项目"
              placeholder="搜索项目"
              value={filter}
              onChange={(event) => setFilter(event.target.value)}
              className="w-full sm:w-64"
            />
          </div>
          {visible.length === 0 ? (
            <div className="rounded-xl border py-16 text-center">
              <p className="text-sm text-muted-foreground">
                {filter ? '没有匹配的项目' : archived ? '还没有归档项目' : '暂无进行中的项目'}
              </p>
              {filter && (
                <Button variant="ghost" className="mt-3" onClick={() => setFilter('')}>
                  清空搜索
                </Button>
              )}
            </div>
          ) : (
            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              {visible.map((project) => (
                <article
                  key={project.ID}
                  className="flex min-w-0 flex-col rounded-xl border bg-card p-5"
                >
                  <div className="flex items-start justify-between gap-3">
                    <h2 className="min-w-0 break-words text-lg font-semibold">{project.name}</h2>
                    <div className="flex shrink-0 flex-wrap justify-end gap-1.5">
                      {project.isDefault && <Badge variant="secondary">默认项目</Badge>}
                      <Badge variant="outline">{project.status === 1 ? '进行中' : '已归档'}</Badge>
                    </div>
                  </div>
                  <p className="mt-3 min-h-12 whitespace-pre-wrap break-words text-sm leading-6 text-muted-foreground">
                    {project.description || '在组长对话中补充产品背景、目标和资料。'}
                  </p>
                  <p className="mt-5 text-xs text-muted-foreground">组长 · 按项目配置的分析员</p>
                  <div className="mt-5 flex flex-wrap items-center justify-between gap-2 border-t pt-4">
                    {project.status === 1 ? (
                      <Button
                        variant="outline"
                        aria-label={`进入项目 ${project.name}`}
                        onClick={() => enterProject(project.ID)}
                      >
                        进入项目
                        <ArrowRight className="ml-2 size-4" />
                      </Button>
                    ) : (
                      <span className="text-xs text-muted-foreground">恢复后可继续对话</span>
                    )}
                    {canConfigure && (
                      <div className="flex gap-1">
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={`分享项目 ${project.name}`}
                          onClick={() => setSharing(project)}
                        >
                          <Share2 className="size-4" />
                        </Button>
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={`创建副本 ${project.name}`}
                          onClick={() => openCopy(project)}
                        >
                          <Copy className="size-4" />
                        </Button>
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={`编辑项目 ${project.name}`}
                          onClick={() => openForm(project)}
                        >
                          <Settings2 className="size-4" />
                        </Button>
                        <Button
                          size="icon"
                          variant="ghost"
                          disabled={update.isPending}
                          aria-label={`${project.status === 1 ? '归档' : '恢复'}项目 ${project.name}`}
                          onClick={() =>
                            update.mutate({
                              projectID: project.ID,
                              name: project.name,
                              description: project.description,
                              status: project.status === 1 ? 2 : 1,
                            })
                          }
                        >
                          {project.status === 1 ? (
                            <Archive className="size-4" />
                          ) : (
                            <RotateCcw className="size-4" />
                          )}
                        </Button>
                      </div>
                    )}
                  </div>
                </article>
              ))}
            </div>
          )}
        </>
      )}
      {formOpen && (
        <ProjectFormSheet
          scope={scope}
          project={editing}
          open
          onOpenChange={setFormOpen}
          onCreated={(project) => {
            enterProject(project.ID)
            setArchived(false)
          }}
        />
      )}
      {copyOpen && copying && (
        <ProjectCopySheet
          scope={scope}
          source={copying}
          open
          onOpenChange={setCopyOpen}
          onCopied={(project) => {
            enterProject(project.ID)
            setArchived(false)
          }}
        />
      )}
      {sharing && (
        <ShareDialog
          scope={scope}
          target={{ scope: 'project', projectID: sharing.ID, title: sharing.name }}
          open
          onOpenChange={(open) => {
            if (!open) setSharing(null)
          }}
        />
      )}
    </div>
  )
}
