import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  AlertTriangle,
  ExternalLink,
  FileText,
  Folder,
  Loader2,
  SkipForward,
  X,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import useArtifactStore from '../store/use-artifact-store'
import {
  getScheduledTaskDetail,
  getScheduledTaskWorkFileURL,
  listScheduledTaskWorkFiles,
} from '../api/scheduled-task'
import type { ScheduledTask } from '../types/scheduled-task'

function runTimeText(iso: string): string {
  const d = new Date(iso)
  const hm = d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
  return `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`
}

function fileSizeText(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

/**
 * 任务会话右侧面板(类 Claude 定时对话的右栏)：运行记录(Runs) + 工作文件夹产出。
 * 只在当前会话是某个定时任务的专属会话时可打开。
 */
export function ScheduledTaskChatPanel({ task }: { task: ScheduledTask }) {
  const setArtifactsVisible = useArtifactStore((s) => s.setArtifactsVisible)
  const [loadingFile, setLoadingFile] = useState('')

  const { data } = useQuery({
    queryKey: ['agentScheduledTaskDetail', task.ID],
    queryFn: () => getScheduledTaskDetail(task.ID),
    refetchInterval: 30_000,
  })
  const runs = data?.runs ?? []

  const { data: workFiles = [] } = useQuery({
    queryKey: ['agentScheduledTaskWorkFiles', task.ID],
    queryFn: () => listScheduledTaskWorkFiles(task.ID),
    staleTime: 30_000,
  })

  const openWorkFile = async (name: string) => {
    setLoadingFile(name)
    try {
      const url = await getScheduledTaskWorkFileURL(task.ID, name)
      window.open(url, '_blank', 'noopener')
    } catch {
      /* 全局错误提示已覆盖 */
    } finally {
      setLoadingFile('')
    }
  }

  return (
    <div className="flex h-full flex-col overflow-hidden border-l bg-background">
      {/* 头部 */}
      <div className="flex items-center justify-between gap-2 border-b px-4 py-3">
        <div className="min-w-0">
          <div className="truncate text-sm font-medium">{task.name}</div>
          <div className="text-xs text-muted-foreground">定时任务</div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7 shrink-0"
          onClick={() => setArtifactsVisible(false)}
        >
          <X className="h-4 w-4" />
        </Button>
      </div>

      <div className="flex-1 overflow-y-auto px-4 py-4">
        {/* Runs */}
        <section>
          <h3 className="text-xs font-medium text-muted-foreground">运行记录</h3>
          <div className="mt-2 space-y-0.5">
            {runs.length === 0 && (
              <p className="py-2 text-xs text-muted-foreground">还没有运行记录</p>
            )}
            {runs.slice(0, 10).map((r) => (
              <div
                key={r.ID}
                className="flex items-center justify-between rounded-md px-2 py-1.5 text-sm hover:bg-muted/50"
              >
                <span className="flex items-center gap-2">
                  Run · {runTimeText(r.startedAt)}
                  {r.triggerType === 'manual' && (
                    <span className="rounded bg-muted px-1 py-0.5 text-[10px] text-muted-foreground">
                      手动
                    </span>
                  )}
                </span>
                {r.status === 'success' && <span className="h-1.5 w-1.5 rounded-full bg-primary" />}
                {r.status === 'running' && (
                  <Loader2 className="h-3 w-3 animate-spin text-muted-foreground" />
                )}
                {r.status === 'failed' && (
                  <span title={r.error}>
                    <AlertTriangle className="h-3 w-3 text-amber-500" />
                  </span>
                )}
                {r.status === 'skipped' && (
                  <SkipForward className="h-3 w-3 text-muted-foreground" />
                )}
              </div>
            ))}
          </div>
        </section>

        {/* Working folder */}
        <section className="mt-6">
          <h3 className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
            <Folder className="h-3.5 w-3.5" /> 工作文件夹
          </h3>
          <p className="mt-1.5 break-all font-mono text-[11px] text-muted-foreground/80">
            {task.workDir || '—'}
          </p>
          {workFiles.length > 0 ? (
            <div className="mt-2 space-y-1">
              {workFiles.map((f) => (
                <button
                  key={f.name}
                  type="button"
                  className="flex w-full items-center gap-2 rounded-lg border border-border/60 px-2.5 py-2 text-left transition-colors hover:bg-muted/50"
                  onClick={() => openWorkFile(f.name)}
                >
                  <FileText className="h-4 w-4 shrink-0 text-muted-foreground" />
                  <span className="min-w-0 flex-1 truncate text-sm">{f.name}</span>
                  <span className="shrink-0 text-[11px] text-muted-foreground">
                    {fileSizeText(f.size)}
                  </span>
                  {loadingFile === f.name ? (
                    <Loader2 className="h-3 w-3 animate-spin text-muted-foreground" />
                  ) : (
                    <ExternalLink className="h-3 w-3 text-muted-foreground/60" />
                  )}
                </button>
              ))}
            </div>
          ) : (
            <p className="mt-2 text-xs text-muted-foreground">暂无产出文件</p>
          )}
        </section>
      </div>
    </div>
  )
}
