import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { CandidateTaskView, ContextUploadSheet, EvidenceEditSheet } from '../components'
import {
  useCandidateTask,
  useSaveCriterionEvidence,
  useSubmitRecruitmentDecision,
  useUploadCandidateContext,
} from '../hooks'
import type { CriterionAssessment } from '../types'

export const CandidateTaskPage = () => {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const id = Number(searchParams.get('id') ?? 0)
  const task = useCandidateTask(Number.isFinite(id) ? id : 0)
  const submitDecision = useSubmitRecruitmentDecision()
  const saveEvidence = useSaveCriterionEvidence()
  const uploadContext = useUploadCandidateContext()
  const [uploadOpen, setUploadOpen] = useState(false)
  const [evidenceTarget, setEvidenceTarget] = useState<CriterionAssessment | null>(null)

  return (
    <div className="space-y-4">
      <Button variant="ghost" className="-ml-2" onClick={() => navigate('/recruitment/workspace')}>
        <ArrowLeft className="mr-2 h-4 w-4" />
        返回招聘工作台
      </Button>

      {id <= 0 ? (
        <Card><CardContent className="py-8 text-sm text-muted-foreground">缺少候选人任务编号，请从招聘工作台进入。</CardContent></Card>
      ) : task.isLoading ? (
        <div className="space-y-4">
          <Skeleton className="h-36 w-full" />
          <div className="grid gap-4 lg:grid-cols-[1.55fr_0.75fr]">
            <Skeleton className="h-96 w-full" />
            <Skeleton className="h-96 w-full" />
          </div>
        </div>
      ) : task.isError || !task.data ? (
        <Card>
          <CardContent className="flex items-center justify-between gap-4 py-6">
            <p className="text-sm text-muted-foreground">候选人任务不存在、无权访问或读取失败。</p>
            <Button variant="outline" onClick={() => task.refetch()}>重试</Button>
          </CardContent>
        </Card>
      ) : (
        <>
          <CandidateTaskView
            task={task.data}
            submitting={submitDecision.isPending}
            onSubmitDecision={(input) => submitDecision.mutate(input)}
            onUploadContext={() => setUploadOpen(true)}
            onEditEvidence={setEvidenceTarget}
          />
          <ContextUploadSheet
            open={uploadOpen}
            onOpenChange={setUploadOpen}
            applicationId={task.data.application.ID}
            stage={task.data.application.stage}
            uploading={uploadContext.isPending}
            onUpload={(input) =>
              uploadContext.mutate(input, { onSuccess: () => setUploadOpen(false) })
            }
          />
          <EvidenceEditSheet
            open={evidenceTarget !== null}
            onOpenChange={(open) => {
              if (!open) setEvidenceTarget(null)
            }}
            applicationId={task.data.application.ID}
            assessment={evidenceTarget}
            saving={saveEvidence.isPending}
            onSave={(input) =>
              saveEvidence.mutate(input, { onSuccess: () => setEvidenceTarget(null) })
            }
          />
        </>
      )}
    </div>
  )
}
