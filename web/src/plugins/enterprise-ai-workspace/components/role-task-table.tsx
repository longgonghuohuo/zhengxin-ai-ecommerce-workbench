import { Pencil, Trash2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { Role } from '@/features/role/types'
import type { WorkspaceRoleTask } from '../types'

const TYPE_LABEL: Record<WorkspaceRoleTask['capabilityType'], string> = {
  agent: '智能体',
  skill: 'Skill',
  tool: '页面工具',
  scheduled: '定时任务',
}

interface RoleTaskTableProps {
  tasks: WorkspaceRoleTask[]
  roles: Role[]
  /** uuid → 名称，用于显示绑定的智能体 */
  agentNames: Map<string, string>
  onEdit: (task: WorkspaceRoleTask) => void
  onDelete: (task: WorkspaceRoleTask) => void
  onToggleEnabled: (task: WorkspaceRoleTask, enabled: boolean) => void
}

/** 岗位工作模板列表（管理员）。 */
export function RoleTaskTable({
  tasks,
  roles,
  agentNames,
  onEdit,
  onDelete,
  onToggleEnabled,
}: RoleTaskTableProps) {
  const roleName = (authorityId: number) =>
    roles.find((role) => role.authorityId === authorityId)?.authorityName ?? `角色 ${authorityId}`

  const binding = (task: WorkspaceRoleTask) => {
    switch (task.capabilityType) {
      case 'agent':
        return (task.agentUUID && agentNames.get(task.agentUUID)) || task.agentUUID || '-'
      case 'skill':
        return task.skillID ? `Skill #${task.skillID}` : '-'
      case 'tool':
        return task.menuName || '-'
      case 'scheduled':
        return task.taskKeyword ? `关键词「${task.taskKeyword}」` : '-'
      default:
        return '-'
    }
  }

  return (
    <div className="overflow-x-auto rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[140px]">岗位</TableHead>
            <TableHead>事项</TableHead>
            <TableHead className="w-[110px]">载体</TableHead>
            <TableHead>绑定</TableHead>
            <TableHead className="w-[70px] text-right">排序</TableHead>
            <TableHead className="w-[80px]">启用</TableHead>
            <TableHead className="w-[100px] text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {tasks.map((task) => (
            <TableRow key={task.ID}>
              <TableCell className="font-medium">{roleName(task.authorityId)}</TableCell>
              <TableCell>
                <div className="font-medium">{task.title}</div>
                {task.description && (
                  <div className="mt-0.5 line-clamp-1 text-xs text-muted-foreground">{task.description}</div>
                )}
              </TableCell>
              <TableCell>
                <Badge variant="secondary">{TYPE_LABEL[task.capabilityType] ?? task.capabilityType}</Badge>
              </TableCell>
              <TableCell className="text-sm text-muted-foreground">{binding(task)}</TableCell>
              <TableCell className="text-right tabular-nums">{task.sortOrder}</TableCell>
              <TableCell>
                <Switch
                  checked={task.enabled}
                  onCheckedChange={(checked) => onToggleEnabled(task, checked)}
                  aria-label={`${task.enabled ? '停用' : '启用'}：${task.title}`}
                />
              </TableCell>
              <TableCell className="text-right">
                <div className="flex justify-end gap-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() => onEdit(task)}
                    aria-label={`编辑：${task.title}`}
                  >
                    <Pencil className="size-4" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="text-destructive hover:text-destructive"
                    onClick={() => onDelete(task)}
                    aria-label={`删除：${task.title}`}
                  >
                    <Trash2 className="size-4" />
                  </Button>
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
