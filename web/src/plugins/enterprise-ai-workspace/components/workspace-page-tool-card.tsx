import { ArrowUpRight } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import type { ResolvedWorkspacePageTool } from '../config/workspace-page-tools'

interface WorkspacePageToolCardProps {
  tool: ResolvedWorkspacePageTool
  onOpen: (tool: ResolvedWorkspacePageTool) => void
}

/** 能力中心「页面工具」卡：与智能体/Skill 卡同构，主操作是打开工具页。 */
export function WorkspacePageToolCard({ tool, onOpen }: WorkspacePageToolCardProps) {
  const Icon = tool.icon

  return (
    <Card className="h-full border-border/70 shadow-sm">
      <CardContent className="flex h-full flex-col gap-4 p-5">
        <div className="flex items-start gap-3">
          <div className="rounded-xl bg-primary/10 p-2.5 text-primary">
            <Icon className="size-5" aria-hidden="true" />
          </div>
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="font-semibold text-foreground">{tool.label}</h3>
              <Badge variant="outline">页面工具</Badge>
            </div>
            <p className="mt-1 text-sm text-muted-foreground">{tool.businessModule}</p>
          </div>
        </div>
        <p className="line-clamp-3 text-sm leading-6 text-muted-foreground">{tool.description}</p>
        <Button
          type="button"
          variant="outline"
          className="mt-auto w-full justify-between"
          onClick={() => onOpen(tool)}
        >
          打开工具
          <ArrowUpRight className="size-4" aria-hidden="true" />
        </Button>
      </CardContent>
    </Card>
  )
}
