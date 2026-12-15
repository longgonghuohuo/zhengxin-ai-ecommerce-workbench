import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { LoaderCircle } from 'lucide-react'
import { toast } from 'sonner'
import {
  getCandidateDossier,
  getRecruitmentJobBoard,
  getRecruitmentMemberOptions,
  getRecruitmentWorkspace,
  updateRecruitmentJobStatus,
} from '../api'
import type { ApplicationStage, CandidateDossier, JobStatus } from '../types'
import { createFormalJobDefinitionRuntime } from '../job-definition/formal-job-definition-runtime'
import { JobDefinitionWorkbench } from '../job-definition/job-definition-workbench'
import { CandidateBoard } from './candidate-board'
import { CandidateDossierSheet } from './candidate-dossier-sheet'
import { JobOverview } from './job-overview'
import { ResumeImportSheet } from './resume-import-sheet'

type WorkspaceView = 'jobs' | 'board' | 'clarification'

export const FormalRecruitmentWorkspace = () => {
  const queryClient = useQueryClient()
  const [view, setView] = useState<WorkspaceView>('jobs')
  const [jobId, setJobId] = useState<number | null>(null)
  const [applicationId, setApplicationId] = useState<number | null>(null)
  const [intendedStage, setIntendedStage] = useState<ApplicationStage | undefined>()
  const [importOpen, setImportOpen] = useState(false)

  const workspace = useQuery({
    queryKey: ['recruitment', 'formal-workspace'],
    queryFn: () => getRecruitmentWorkspace(),
  })
  const board = useQuery({
    queryKey: ['recruitment', 'job-board', jobId],
    queryFn: () => getRecruitmentJobBoard(jobId!),
    enabled: Boolean(jobId),
  })
  const members = useQuery({
    queryKey: ['recruitment', 'member-options'],
    queryFn: getRecruitmentMemberOptions,
  })
  const dossier = useQuery({
    queryKey: ['recruitment', 'candidate-dossier', applicationId],
    queryFn: () => getCandidateDossier(applicationId!),
    enabled: Boolean(applicationId),
  })
  const updateJobStatus = useMutation({
    mutationFn: ({
      jobId: targetJobId,
      status,
      expectedStatus,
    }: {
      jobId: number
      status: JobStatus
      expectedStatus: JobStatus
    }) => updateRecruitmentJobStatus({ jobId: targetJobId, status, expectedStatus }),
    onSuccess: async (job) => {
      await queryClient.invalidateQueries({ queryKey: ['recruitment', 'formal-workspace'] })
      await queryClient.invalidateQueries({ queryKey: ['recruitment', 'job-board', job.ID] })
      toast.success(job.status === 'recruiting' ? '岗位已恢复招聘' : '岗位已暂停招聘')
    },
  })
  const jobDefinitionRuntime = useMemo(
    () =>
      createFormalJobDefinitionRuntime({
        board: jobId ? (board.data ?? null) : null,
        members: members.data ?? [],
      }),
    [board.data, jobId, members.data]
  )

  const refreshAll = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['recruitment', 'formal-workspace'] }),
      queryClient.invalidateQueries({ queryKey: ['recruitment', 'job-board', jobId] }),
    ])
  }

  const openBoard = (id: number) => {
    setJobId(id)
    setView('board')
  }

  const openClarification = (id?: number) => {
    setJobId(id ?? null)
    setView('clarification')
  }

  const openDossier = (id: number, targetStage?: ApplicationStage) => {
    setIntendedStage(targetStage)
    setApplicationId(id)
  }

  const handlePublished = async (publishedJobId: number) => {
    setJobId(publishedJobId)
    await refreshAll()
    setView('jobs')
  }

  const handleCandidateUpdated = async (updated: CandidateDossier) => {
    queryClient.setQueryData(['recruitment', 'candidate-dossier', updated.application.ID], updated)
    await refreshAll()
  }

  let content
  if (view === 'jobs') {
    content = (
      <JobOverview
        jobs={workspace.data?.jobs ?? []}
        loading={workspace.isLoading}
        failed={workspace.isError}
        onRetry={() => void workspace.refetch()}
        onCreate={() => openClarification()}
        onOpen={openBoard}
        onEdit={(id) => openClarification(id)}
        onStatusChange={(id, status, expectedStatus) =>
          updateJobStatus.mutate({ jobId: id, status, expectedStatus })
        }
        statusChangingJobId={
          updateJobStatus.isPending ? (updateJobStatus.variables?.jobId ?? null) : null
        }
      />
    )
  } else if (view === 'board') {
    content = board.data ? (
      <CandidateBoard
        board={board.data}
        onBack={() => setView('jobs')}
        onEdit={() => setView('clarification')}
        onImport={() => setImportOpen(true)}
        onOpenCandidate={openDossier}
      />
    ) : (
      <div className="flex min-h-96 items-center justify-center">
        <LoaderCircle className="size-6 animate-spin" />
      </div>
    )
  } else {
    content =
      (jobId && !board.data) || members.isLoading ? (
        <div className="flex min-h-96 items-center justify-center">
          <LoaderCircle className="size-6 animate-spin" />
        </div>
      ) : (
        <JobDefinitionWorkbench
          runtime={jobDefinitionRuntime}
          onExit={() => setView(jobId && board.data?.job.status !== 'draft' ? 'board' : 'jobs')}
          onPublished={(publishedJobId) => void handlePublished(publishedJobId)}
        />
      )
  }

  return (
    <div className="w-full">
      {content}
      <ResumeImportSheet
        open={importOpen}
        job={board.data?.job ?? null}
        onOpenChange={setImportOpen}
        onConfirmed={(created) => {
          void handleCandidateUpdated(created)
          setApplicationId(created.application.ID)
        }}
      />
      <CandidateDossierSheet
        open={Boolean(applicationId)}
        dossier={dossier.data ?? null}
        members={members.data ?? []}
        loading={dossier.isLoading}
        intendedStage={intendedStage}
        onOpenChange={(open) => {
          if (!open) {
            setApplicationId(null)
            setIntendedStage(undefined)
          }
        }}
        onSubmitted={handleCandidateUpdated}
      />
    </div>
  )
}
