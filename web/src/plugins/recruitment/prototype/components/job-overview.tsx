import { ArrowRight, BriefcaseBusiness, Plus, Settings2, UserRound } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import type { PrototypeJob, PrototypeMember } from '../prototype-types'
import { FunnelStrip } from './funnel-strip'

interface JobOverviewProps {
  jobs: PrototypeJob[]
  members: PrototypeMember[]
  onCreateJob: () => void
  onOpenJob: (jobId: string) => void
  onClarifyJob: (jobId: string) => void
}

const memberName = (members: PrototypeMember[], memberId: string) =>
  members.find((member) => member.id === memberId)?.name ?? '待分配'

export const JobOverview = ({
  jobs,
  members,
  onCreateJob,
  onOpenJob,
  onClarifyJob,
}: JobOverviewProps) => (
  <div className="w-full space-y-5">
    <header className="flex flex-wrap items-end gap-4">
      <div>
        <h1 className="font-serif text-3xl font-semibold tracking-tight">招聘工作台</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          每个岗位是一条招聘任务，数字直接对应各阶段结果。
        </p>
      </div>
      <Button className="ml-auto" onClick={onCreateJob}>
        <Plus className="mr-2 size-4" />
        新建岗位
      </Button>
    </header>

    <section className="space-y-4" aria-label="招聘岗位">
      {jobs.map((job) => (
        <Card key={job.id} className="overflow-hidden transition-shadow hover:shadow-md">
          <CardContent className="p-0">
            <div className="flex flex-wrap items-start gap-4 px-5 py-4">
              <div className="flex size-11 items-center justify-center rounded-xl bg-muted">
                <BriefcaseBusiness className="size-5" />
              </div>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="text-lg font-semibold">{job.title}</h2>
                  <Badge variant={job.status === 'draft' ? 'secondary' : 'outline'}>
                    {job.status === 'draft'
                      ? '草稿'
                      : job.status === 'paused'
                        ? '已暂停'
                        : '招聘中'}
                  </Badge>
                  {job.criteriaVersion > 0 && (
                    <Badge variant="secondary" className="font-normal">
                      评分标准 v{job.criteriaVersion}
                    </Badge>
                  )}
                </div>
                <div className="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
                  <span>{job.department}</span>
                  <span>{job.code}</span>
                  <span className="flex items-center gap-1">
                    <UserRound className="size-3.5" />
                    负责人：{memberName(members, job.ownerId)}
                  </span>
                  <span>目标 {job.targetHeadcount} 人</span>
                </div>
              </div>
              <Button variant="outline" size="sm" onClick={() => onClarifyJob(job.id)}>
                <Settings2 className="mr-2 size-4" />
                {job.status === 'draft' ? '继续澄清' : '完善岗位'}
              </Button>
              {job.status !== 'draft' && (
                <Button size="sm" onClick={() => onOpenJob(job.id)}>
                  查看候选人
                  <ArrowRight className="ml-2 size-4" />
                </Button>
              )}
            </div>

            {job.status === 'draft' ? (
              <div className="border-t px-5 py-4 text-sm text-muted-foreground">
                JD 已形成，继续和 AI 完善评判标准后即可创建岗位卡。
              </div>
            ) : (
              <button
                type="button"
                className="block w-full border-t px-5 py-4 text-left transition-colors hover:bg-muted/30"
                onClick={() => onOpenJob(job.id)}
              >
                <FunnelStrip funnel={job.funnel} compact />
              </button>
            )}
          </CardContent>
        </Card>
      ))}
    </section>
  </div>
)
