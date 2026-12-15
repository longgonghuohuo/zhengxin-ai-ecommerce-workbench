import { useState } from 'react'
import { Ellipsis, Settings2, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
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
import { useDeleteMember } from '../hooks'
import type { TeamMember, TeamScope } from '../types'

export function MemberDeleteMenu({
  scope,
  member,
  onConfigure,
  onDeleted,
}: {
  scope: TeamScope
  member: TeamMember
  onConfigure: () => void
  onDeleted: () => void
}) {
  const [confirming, setConfirming] = useState(false)
  const remove = useDeleteMember(scope)

  async function confirmDelete() {
    try {
      await remove.mutateAsync(member.memberKey)
      setConfirming(false)
      onDeleted()
    } catch (error) {
      console.warn('[operations-analysis] 成员删除失败，保留确认框', {
        projectID: scope.projectID,
        memberKey: member.memberKey,
        error,
      })
    }
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="mr-1 size-8 shrink-0 text-muted-foreground"
            aria-label={`更多操作 ${member.name}`}
          >
            <Ellipsis className="size-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onSelect={onConfigure}>
            <Settings2 className="size-4" />
            配置指令
          </DropdownMenuItem>
          {member.memberKey !== 'leader' && (
            <DropdownMenuItem variant="destructive" onSelect={() => setConfirming(true)}>
              <Trash2 className="size-4" />
              删除成员
            </DropdownMenuItem>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      {member.memberKey !== 'leader' && (
        <AlertDialog open={confirming} onOpenChange={setConfirming}>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>{`删除“${member.name}”？`}</AlertDialogTitle>
              <AlertDialogDescription>
                该成员将从当前项目移除，不再接收组长分配的任务，也不能再发起新对话。历史对话将保留。
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={remove.isPending}>取消</AlertDialogCancel>
              <AlertDialogAction
                disabled={remove.isPending}
                className="bg-destructive text-white hover:bg-destructive/90"
                onClick={(event) => {
                  event.preventDefault()
                  void confirmDelete()
                }}
              >
                {remove.isPending ? '正在删除…' : '确认删除'}
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      )}
    </>
  )
}
