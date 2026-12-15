import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { ScrollArea } from '@/components/ui/scroll-area'
import type { TaskDetailParams } from '../types'
import { useTaskDetail } from '../hooks'
import { formatUnixSeconds, formatJson, taskStateBadgeVariant } from './task-utils'

interface TaskDetailSheetProps {
  open: boolean
  onOpenChange: (o: boolean) => void
  target: TaskDetailParams | null
}

const Field = ({ label, children }: { label: string; children: React.ReactNode }) => (
  <div className="grid grid-cols-[120px_1fr] gap-2 py-1.5 text-sm">
    <span className="text-muted-foreground">{label}</span>
    <span className="break-all">{children}</span>
  </div>
)

const CodeBlock = ({ content }: { content: string }) => (
  <pre className="max-h-72 overflow-auto rounded-md bg-muted p-3 font-mono text-xs whitespace-pre-wrap break-all">
    {content || '(空)'}
  </pre>
)

export const TaskDetailSheet = ({ open, onOpenChange, target }: TaskDetailSheetProps) => {
  const { data: task, isLoading } = useTaskDetail(open ? target : null)

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-[640px]">
        <SheetHeader>
          <SheetTitle>任务详情</SheetTitle>
          <SheetDescription>查看任务 payload、执行结果与错误信息</SheetDescription>
        </SheetHeader>

        {isLoading ? (
          <div className="space-y-3 px-4 py-6">
            <Skeleton className="h-5 w-full" />
            <Skeleton className="h-5 w-2/3" />
            <Skeleton className="h-40 w-full" />
          </div>
        ) : !task ? (
          <div className="px-4 py-10 text-center text-muted-foreground">无任务数据</div>
        ) : (
          <ScrollArea className="h-[calc(100vh-9rem)] px-4 py-4">
            <div className="space-y-4">
              <div>
                <Field label="任务 ID">
                  <span className="font-mono text-xs">{task.id}</span>
                </Field>
                <Field label="队列">
                  <Badge variant="outline">{task.queue}</Badge>
                </Field>
                <Field label="类型">
                  {task.typeName || task.type}
                  <span className="ml-2 font-mono text-xs text-muted-foreground">
                    ({task.type})
                  </span>
                </Field>
                <Field label="所属插件">{task.plugin || '-'}</Field>
                <Field label="状态">
                  <Badge variant={taskStateBadgeVariant(task.state)}>{task.state}</Badge>
                  {task.isOrphaned && (
                    <Badge variant="destructive" className="ml-2">
                      孤儿任务
                    </Badge>
                  )}
                </Field>
                <Field label="重试次数">
                  {task.retried} / {task.maxRetry}
                </Field>
                <Field label="下次执行">{formatUnixSeconds(task.nextProcessAt)}</Field>
                <Field label="最后失败">{formatUnixSeconds(task.lastFailedAt)}</Field>
                <Field label="完成时间">{formatUnixSeconds(task.completedAt)}</Field>
              </div>

              <div>
                <p className="mb-1.5 text-sm font-medium">Payload</p>
                <CodeBlock content={formatJson(task.payload)} />
              </div>

              {task.result && (
                <div>
                  <p className="mb-1.5 text-sm font-medium">执行结果</p>
                  <CodeBlock content={formatJson(task.result)} />
                </div>
              )}

              {task.lastErr && (
                <div>
                  <p className="mb-1.5 text-sm font-medium text-destructive">最后错误</p>
                  <pre className="max-h-72 overflow-auto rounded-md bg-destructive/10 p-3 font-mono text-xs whitespace-pre-wrap break-all text-destructive">
                    {task.lastErr}
                  </pre>
                </div>
              )}
            </div>
          </ScrollArea>
        )}
      </SheetContent>
    </Sheet>
  )
}
