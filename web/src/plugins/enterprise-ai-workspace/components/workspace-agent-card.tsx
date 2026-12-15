import { ArrowUpRight, Bot } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'

export interface WorkspaceAgentCardData {
  uuid: string
  name: string
  description: string
  avatar: string
  /** 右上角小标签：分类名 / 最近使用 / 自建 */
  tag?: string
}

interface WorkspaceAgentCardProps {
  agent: WorkspaceAgentCardData
  /** 紧凑模式用于「我的智能体」横排；默认模式用于目录网格 */
  compact?: boolean
  onOpen: (agent: WorkspaceAgentCardData) => void
}

/** 智能体卡：我的智能体与企业能力目录共用，主操作永远是「对话」。 */
export function WorkspaceAgentCard({ agent, compact = false, onOpen }: WorkspaceAgentCardProps) {
  const isImage = /^(https?:)?\/\//.test(agent.avatar) || agent.avatar.startsWith('/')

  return (
    <Card className="h-full border-border/70 shadow-sm transition hover:border-primary/30 hover:shadow-md">
      <CardContent className={compact ? 'flex h-full flex-col gap-3 p-4' : 'flex h-full flex-col gap-3 p-5'}>
        <div className="flex items-start gap-3">
          <div className="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-primary/10 text-primary">
            {isImage ? (
              <img src={agent.avatar} alt="" className="size-full object-cover" />
            ) : agent.avatar ? (
              <span className="text-lg leading-none">{agent.avatar}</span>
            ) : (
              <Bot className="size-5" aria-hidden="true" />
            )}
          </div>
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <h3 className="truncate font-semibold">{agent.name}</h3>
              {agent.tag && (
                <Badge variant="outline" className="shrink-0 text-xs">
                  {agent.tag}
                </Badge>
              )}
            </div>
            {!compact && (
              <p className="mt-1 line-clamp-2 text-sm leading-6 text-muted-foreground">
                {agent.description || '点击开始对话，在过程中了解它能做什么。'}
              </p>
            )}
          </div>
        </div>
        <Button
          type="button"
          variant="outline"
          size={compact ? 'sm' : 'default'}
          className="mt-auto w-full justify-between"
          onClick={() => onOpen(agent)}
        >
          对话
          <ArrowUpRight className="size-4" aria-hidden="true" />
        </Button>
      </CardContent>
    </Card>
  )
}
