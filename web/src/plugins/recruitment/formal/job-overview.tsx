import { useState } from 'react'
import {
  ArrowRight,
  BriefcaseBusiness,
  LoaderCircle,
  PauseCircle,
  Play,
  Plus,
  Settings2,
} from 'lucide-react'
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
import type { JobStatus, JobSummary } from '../types'

interface JobOverviewProps {
  jobs: JobSummary[]
  loading: boolean
  failed: boolean
  onRetry: () => void
  onCreate: () => void
  onOpen: (jobId: number) => void
  onEdit: (jobId: number) => void
  onStatusChange: (jobId: number, status: JobStatus, expectedStatus: JobStatus) => void
  statusChangingJobId: number | null
}

const statusLabel = (status: JobStatus) => {
  if (status === 'draft') return '草稿'
  if (status === 'paused' || status === 'closed') return '已暂停'
  return '招聘中'
}

const JobCard = ({
  job,
  archived,
  changing,
  onOpen,
  onEdit,
  onPause,
  onResume,
}: {
  job: JobSummary
  archived: boolean
  changing: boolean
  onOpen: () => void
  onEdit: () => void
  onPause: () => void
  onResume: () => void
}) => {
  const draft = job.status === 'draft'
  const open = draft ? onEdit : onOpen
  const openLabel = draft
    ? `继续完善 ${job.title}`
    : archived
      ? `查看 ${job.title}的历史候选人`
      : `查看 ${job.title}的候选人`

  return (
    <article className="group relative overflow-hidden rounded-2xl border bg-card shadow-sm transition-all hover:-translate-y-0.5 hover:border-foreground/20 hover:shadow-md has-[button[data-card-link]:focus-visible]:border-ring has-[button[data-card-link]:focus-visible]:ring-2 has-[button[data-card-link]:focus-visible]:ring-ring/30">
      <button
        type="button"
        data-card-link
        className="absolute inset-0 z-0 cursor-pointer rounded-2xl outline-none"
        onClick={open}
        aria-label={openLabel}
      />

      <div className="pointer-events-none relative z-10 p-5 sm:p-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start">
          <div className="flex min-w-0 flex-1 items-start gap-3">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-muted">
              <BriefcaseBusiness className="size-5" />
            </span>
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="text-lg font-semibold tracking-tight">{job.title}</h3>
                <Badge variant={draft || archived ? 'secondary' : 'outline'}>
                  {statusLabel(job.status)}
                </Badge>
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {job.department || '部门未填'} · {job.code} · 目标 {job.targetHeadcount} 人
              </p>
            </div>
          </div>

          <div className="pointer-events-auto flex w-full items-start gap-2 pl-[52px] sm:ml-auto sm:w-auto sm:pl-0">
            <Button variant="outline" size="sm" onClick={onEdit}>
              <Settings2 className="size-4" />
              {draft ? '继续完善' : '岗位设置'}
            </Button>
            {!draft &&
              (archived ? (
                <Button variant="outline" size="sm" onClick={onResume} disabled={changing}>
                  {changing ? (
                    <LoaderCircle className="size-4 animate-spin" />
                  ) : (
                    <Play className="size-4" />
                  )}
                  恢复招聘
                </Button>
              ) : (
                <Button variant="ghost" size="sm" onClick={onPause} disabled={changing}>
                  {changing ? (
                    <LoaderCircle className="size-4 animate-spin" />
                  ) : (
                    <PauseCircle className="size-4" />
                  )}
                  暂停招聘
                </Button>
              ))}
          </div>
        </div>

        <div className="mt-5 flex flex-wrap items-center gap-4 border-t pt-4">
          {draft ? (
            <p className="text-sm text-muted-foreground">JD、评判标准和流程负责人尚未确认</p>
          ) : (
            <dl className="grid grid-cols-3 divide-x">
              <div className="min-w-24 pr-5">
                <dt className="text-xs text-muted-foreground">候选人</dt>
                <dd className="mt-0.5 text-lg font-semibold tabular-nums">
                  {job.applicationCount}
                </dd>
              </div>
              <div className="min-w-24 px-5">
                <dt className="text-xs text-muted-foreground">流程中</dt>
                <dd className="mt-0.5 text-lg font-semibold tabular-nums">
                  {job.pendingTaskCount}
                </dd>
              </div>
              <div className="min-w-24 pl-5">
                <dt className="text-xs text-muted-foreground">拟录用</dt>
                <dd className="mt-0.5 text-lg font-semibold tabular-nums">{job.funnel.hired}</dd>
              </div>
            </dl>
          )}
          <div className="ml-auto flex items-center text-sm font-medium">
            <span>{draft ? '继续完善岗位' : archived ? '查看历史候选人' : '查看候选人'}</span>
            <ArrowRight className="ml-2 size-4 transition-transform group-hover:translate-x-1" />
          </div>
        </div>
      </div>
    </article>
  )
}

export const JobOverview = ({
  jobs,
  loading,
  failed,
  onRetry,
  onCreate,
  onOpen,
  onEdit,
  onStatusChange,
  statusChangingJobId,
}: JobOverviewProps) => {
  const [pauseJob, setPauseJob] = useState<JobSummary | null>(null)
  const activeJobs = jobs.filter((job) => job.status !== 'paused' && job.status !== 'closed')
  const archivedJobs = jobs.filter((job) => job.status === 'paused' || job.status === 'closed')

  return (
    <div className="space-y-7 font-sans">
      <header className="flex flex-wrap items-center gap-3 border-b pb-5">
        <h1 className="text-2xl font-semibold tracking-tight">招聘工作台</h1>
        <Button className="ml-auto" onClick={onCreate}>
          <Plus className="size-4" />
          新建岗位
        </Button>
      </header>

      {loading && (
        <div className="grid gap-4">
          <div className="h-52 animate-pulse rounded-2xl border bg-muted/40" />
          <div className="h-52 animate-pulse rounded-2xl border bg-muted/40" />
        </div>
      )}

      {failed && (
        <div className="flex items-center justify-between rounded-xl border bg-card p-5">
          <span className="text-sm">招聘数据暂时无法读取。</span>
          <Button variant="outline" onClick={onRetry}>
            重试
          </Button>
        </div>
      )}

      {!loading && !failed && jobs.length === 0 && (
        <button
          type="button"
          className="flex min-h-64 w-full flex-col items-center justify-center rounded-2xl border border-dashed bg-card p-8 text-center transition-colors hover:bg-muted/30"
          onClick={onCreate}
        >
          <BriefcaseBusiness className="mb-3 size-8 text-muted-foreground" />
          <span className="font-medium">新建第一个岗位</span>
        </button>
      )}

      {!loading && !failed && jobs.length > 0 && (
        <>
          <section className="space-y-4" aria-labelledby="active-jobs-title">
            <div className="flex items-center gap-2">
              <h2 id="active-jobs-title" className="text-lg font-semibold">
                正在招聘
              </h2>
              <span className="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums">
                {activeJobs.length}
              </span>
            </div>
            {activeJobs.length > 0 ? (
              <div className="grid gap-4">
                {activeJobs.map((job) => (
                  <JobCard
                    key={job.id}
                    job={job}
                    archived={false}
                    changing={statusChangingJobId === job.id}
                    onOpen={() => onOpen(job.id)}
                    onEdit={() => onEdit(job.id)}
                    onPause={() => setPauseJob(job)}
                    onResume={() => undefined}
                  />
                ))}
              </div>
            ) : (
              <div className="rounded-2xl border border-dashed bg-card px-5 py-8 text-center text-sm text-muted-foreground">
                当前没有正在招聘的岗位
              </div>
            )}
          </section>

          <section className="space-y-4 border-t pt-6" aria-labelledby="archived-jobs-title">
            <div className="flex items-center gap-2">
              <h2 id="archived-jobs-title" className="text-lg font-semibold">
                已暂停招聘
              </h2>
              <span className="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums">
                {archivedJobs.length}
              </span>
            </div>
            {archivedJobs.length > 0 ? (
              <div className="grid gap-4">
                {archivedJobs.map((job) => (
                  <JobCard
                    key={job.id}
                    job={job}
                    archived
                    changing={statusChangingJobId === job.id}
                    onOpen={() => onOpen(job.id)}
                    onEdit={() => onEdit(job.id)}
                    onPause={() => undefined}
                    onResume={() => onStatusChange(job.id, 'recruiting', job.status)}
                  />
                ))}
              </div>
            ) : (
              <div className="rounded-2xl border border-dashed bg-card px-5 py-6 text-sm text-muted-foreground">
                暂无已暂停岗位
              </div>
            )}
          </section>
        </>
      )}

      <AlertDialog open={Boolean(pauseJob)} onOpenChange={(open) => !open && setPauseJob(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>暂停“{pauseJob?.title}”的招聘？</AlertDialogTitle>
            <AlertDialogDescription>
              暂停后不能导入新简历；已有候选人、面试记录和交接材料都会保留，之后可以恢复招聘。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (!pauseJob) return
                onStatusChange(pauseJob.id, 'paused', pauseJob.status)
                setPauseJob(null)
              }}
            >
              确认暂停
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
