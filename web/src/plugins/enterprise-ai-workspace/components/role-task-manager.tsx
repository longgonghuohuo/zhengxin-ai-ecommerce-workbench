import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ClipboardList, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { getRoleList } from '@/features/role/api'
import type { Role } from '@/features/role/types'
import { getAllAgentSkills } from '@/plugins/agent/api'
import type { AgentCategoryGroup } from '@/plugins/agent/types/agent'
import { useWorkspaceRoleTaskMutations, useWorkspaceRoleTasks } from '../hooks'
import type { WorkspaceRoleTask, WorkspaceRoleTaskInput } from '../types'
import { RoleTaskFormSheet, type RoleTaskAgentOption } from './role-task-form-sheet'
import { RoleTaskTable } from './role-task-table'

const ALL_ROLES = 'all'

interface RoleTaskManagerProps {
  /** 智能体货架，用于表单里的智能体选项与表格里的名称显示 */
  agentGroups: AgentCategoryGroup[]
}

/** 把角色树展平成一维列表（角色管理接口返回的是树） */
function flattenRoles(roles: Role[]): Role[] {
  const result: Role[] = []
  const walk = (items: Role[]) => {
    for (const role of items) {
      result.push(role)
      if (role.children?.length) walk(role.children)
    }
  }
  walk(roles)
  return result
}

/** 企业管理 → 岗位工作模板：按角色维护日常事项与绑定载体。 */
export function RoleTaskManager({ agentGroups }: RoleTaskManagerProps) {
  const [roleFilter, setRoleFilter] = useState<string>(ALL_ROLES)
  const [sheetOpen, setSheetOpen] = useState(false)
  const [editing, setEditing] = useState<WorkspaceRoleTask | null>(null)
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const authorityId = roleFilter === ALL_ROLES ? undefined : Number(roleFilter)
  const tasksQuery = useWorkspaceRoleTasks(authorityId)
  const { create, update, remove } = useWorkspaceRoleTaskMutations()

  const rolesQuery = useQuery({
    queryKey: ['enterprise-ai-workspace', 'roles'],
    queryFn: () => getRoleList(),
    staleTime: 1000 * 60 * 5,
  })
  const skillsQuery = useQuery({
    queryKey: ['enterprise-ai-workspace', 'skills'],
    queryFn: getAllAgentSkills,
    staleTime: 1000 * 60 * 5,
  })

  const roles = useMemo(() => flattenRoles(rolesQuery.data ?? []), [rolesQuery.data])
  const agents = useMemo<RoleTaskAgentOption[]>(
    () =>
      agentGroups
        .flatMap((group) => group.agents ?? [])
        .filter((agent) => Boolean(agent.uuid))
        .map((agent) => ({ uuid: agent.uuid as string, name: agent.name || '未命名智能体' })),
    [agentGroups]
  )
  const agentNames = useMemo(() => new Map(agents.map((agent) => [agent.uuid, agent.name])), [agents])
  const tasks = tasksQuery.data ?? []

  const openCreate = () => {
    setEditing(null)
    setSheetOpen(true)
  }
  const openEdit = (task: WorkspaceRoleTask) => {
    setEditing(task)
    setSheetOpen(true)
  }

  const handleSubmit = async (data: WorkspaceRoleTaskInput, id?: number) => {
    if (id) {
      await update.mutateAsync({ ...data, ID: id })
    } else {
      await create.mutateAsync(data)
    }
    setSheetOpen(false)
  }

  const handleDelete = async (task: WorkspaceRoleTask) => {
    const ok = await confirm({
      title: '删除工作模板',
      description: `删除后「${task.title}」将不再出现在该岗位的今日工作中，此操作不可撤销。`,
      confirmText: '删除',
    })
    if (!ok) return
    await remove.mutateAsync(task.ID)
  }

  const handleToggle = (task: WorkspaceRoleTask, enabled: boolean) => {
    update.mutate({
      ID: task.ID,
      authorityId: task.authorityId,
      title: task.title,
      description: task.description,
      capabilityType: task.capabilityType,
      agentUUID: task.agentUUID ?? undefined,
      skillID: task.skillID,
      menuName: task.menuName,
      taskKeyword: task.taskKeyword,
      sortOrder: task.sortOrder,
      enabled,
    })
  }

  return (
    <section aria-label="岗位工作模板" className="mt-10">
      <div className="mb-4 flex flex-wrap items-center gap-3">
        <div>
          <h2 className="text-lg font-semibold">岗位工作模板</h2>
          <p className="text-sm text-muted-foreground">
            为每个岗位预置 3–6 条日常事项，员工首页「今日工作」按模板展示，完成态由系统从真实数据推导。
          </p>
        </div>
        <div className="ml-auto flex items-center gap-2">
          <Select value={roleFilter} onValueChange={setRoleFilter}>
            <SelectTrigger className="w-[180px]" aria-label="按岗位筛选">
              <SelectValue placeholder="全部岗位" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL_ROLES}>全部岗位</SelectItem>
              {roles.map((role) => (
                <SelectItem key={role.authorityId} value={String(role.authorityId)}>
                  {role.authorityName}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button type="button" onClick={openCreate}>
            <Plus className="mr-2 size-4" aria-hidden="true" />
            新建模板
          </Button>
        </div>
      </div>

      {tasksQuery.isLoading && <Skeleton className="h-40 rounded-xl" />}
      {tasksQuery.isError && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-dashed p-5 text-sm text-muted-foreground">
          <span>模板读取失败，请稍后重试。</span>
          <Button type="button" variant="outline" size="sm" onClick={() => tasksQuery.refetch()}>
            重新加载
          </Button>
        </div>
      )}
      {!tasksQuery.isLoading && !tasksQuery.isError && tasks.length === 0 && (
        <div className="rounded-xl border border-dashed p-8 text-center">
          <ClipboardList className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
          <p className="mt-3 font-medium">还没有工作模板</p>
          <p className="mt-1 text-sm text-muted-foreground">
            从一个岗位开始：把它每天要做的事拆成 3–6 条，各绑定一个智能体、Skill、页面工具或定时任务。
          </p>
          <Button type="button" variant="outline" className="mt-4" onClick={openCreate}>
            新建第一条模板
          </Button>
        </div>
      )}
      {tasks.length > 0 && (
        <RoleTaskTable
          tasks={tasks}
          roles={roles}
          agentNames={agentNames}
          onEdit={openEdit}
          onDelete={handleDelete}
          onToggleEnabled={handleToggle}
        />
      )}

      <RoleTaskFormSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        initialData={editing}
        defaultAuthorityId={authorityId}
        roles={roles}
        agents={agents}
        skills={skillsQuery.data ?? []}
        submitting={create.isPending || update.isPending}
        onSubmit={handleSubmit}
      />
      <ConfirmDialog />
    </section>
  )
}
