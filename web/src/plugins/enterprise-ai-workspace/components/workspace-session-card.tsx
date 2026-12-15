import { ArrowRight, MessageSquareText } from 'lucide-react'
import { Card, CardContent } from '@/components/ui/card'
import type { SessionResponse } from '@/plugins/agent/types/session'
import { formatRelativeDay } from '../lib/workspace-format'

interface WorkspaceSessionCardProps {
  session: SessionResponse
  onOpen: (session: SessionResponse) => void
}

/** 首页「进行中事项」卡：一条真实会话，点击回到对话继续。 */
export function WorkspaceSessionCard({ session, onOpen }: WorkspaceSessionCardProps) {
  const title =
    session.title || `对话 ${(session.sessionID || '').slice(0, 8) || '未命名'}`
  const agentName = session.agent?.name || ''
  const updatedAt = formatRelativeDay(session.UpdatedAt)

  return (
    <Card className="h-full border-border/70 shadow-sm transition hover:border-primary/30 hover:shadow-md">
      <button
        type="button"
        className="block h-full w-full text-left"
        onClick={() => onOpen(session)}
        aria-label={`继续事项：${title}`}
      >
        <CardContent className="flex h-full flex-col gap-3 p-5">
          <div className="flex items-center gap-2">
            <div className="rounded-lg bg-primary/10 p-1.5 text-primary">
              <MessageSquareText className="size-4" aria-hidden="true" />
            </div>
            {agentName && (
              <span className="truncate rounded-full border bg-muted/60 px-2.5 py-0.5 text-xs text-muted-foreground">
                {agentName}
              </span>
            )}
            <span className="ml-auto shrink-0 text-xs tabular-nums text-muted-foreground">
              {updatedAt}
            </span>
          </div>
          <h3 className="line-clamp-2 font-medium leading-6">{title}</h3>
          <div className="mt-auto flex items-center gap-2 text-sm">
            {session.hasUnread ? (
              <span className="flex items-center gap-1.5 font-medium text-primary">
                <span className="size-2 rounded-full bg-primary" aria-hidden="true" />
                有新进展
              </span>
            ) : (
              <span className="text-muted-foreground">上次到这里</span>
            )}
            <span className="ml-auto flex items-center gap-1 font-medium text-primary">
              继续
              <ArrowRight className="size-4" aria-hidden="true" />
            </span>
          </div>
        </CardContent>
      </button>
    </Card>
  )
}
