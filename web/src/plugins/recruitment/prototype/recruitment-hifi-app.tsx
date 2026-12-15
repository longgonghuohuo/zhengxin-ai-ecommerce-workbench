import { useMemo, useState } from 'react'
import { toast } from 'sonner'
import {
  CandidateBoard,
  CandidateDossierSheet,
  CandidateImportSheet,
  JobClarificationWorkspace,
  JobOverview,
  PrototypeShell,
  StageTransitionSheet,
} from './components'
import {
  initialPrototypeCandidates,
  initialPrototypeJobs,
  prototypeMemberName,
  prototypeMembers,
  prototypeStages,
} from './prototype-data'
import type {
  PrototypeCandidate,
  PrototypeJob,
  PrototypeStage,
  PrototypeView,
} from './prototype-types'
import { createRecruitmentWorkspaceInitialState } from './job-definition-handoff'

const stageLabel = (stage: PrototypeStage) =>
  prototypeStages.find((item) => item.id === stage)?.label ?? ''

const updateFunnelForAdvance = (
  job: PrototypeJob,
  fromStage: PrototypeStage,
  toStage: PrototypeStage
): PrototypeJob => {
  const funnel = { ...job.funnel }
  if (fromStage === 'resume' && toStage === 'hr') funnel.hrScheduled += 1
  if (fromStage === 'hr' && toStage === 'business') {
    funnel.hrPassed += 1
    funnel.secondEntered += 1
  }
  if (fromStage === 'business' && toStage === 'final') {
    funnel.secondPassed += 1
    funnel.finalEntered += 1
  }
  if (fromStage === 'final' && toStage === 'hired') funnel.hired += 1
  return { ...job, funnel }
}

export const RecruitmentHifiApp = () => {
  const [initialState] = useState(() =>
    createRecruitmentWorkspaceInitialState({
      jobs: initialPrototypeJobs,
      members: prototypeMembers,
      storage: window.localStorage,
      search: window.location.search,
    })
  )
  const [jobs, setJobs] = useState<PrototypeJob[]>(initialState.jobs)
  const [candidates, setCandidates] = useState<PrototypeCandidate[]>(initialPrototypeCandidates)
  const [view, setView] = useState<PrototypeView>(initialState.view)
  const [importJobId, setImportJobId] = useState<string | null>(null)
  const [dossierCandidateId, setDossierCandidateId] = useState<string | null>(null)
  const [transition, setTransition] = useState<{
    candidateId: string
    toStage: PrototypeStage
  } | null>(null)

  const activeJobId = view.name === 'pipeline' ? view.jobId : null
  const activeJob = jobs.find((job) => job.id === activeJobId) ?? null
  const clarificationJob =
    view.name === 'clarification' && view.jobId
      ? (jobs.find((job) => job.id === view.jobId) ?? null)
      : null
  const importJob = jobs.find((job) => job.id === importJobId) ?? null
  const dossierCandidate =
    candidates.find((candidate) => candidate.id === dossierCandidateId) ?? null
  const dossierJob = dossierCandidate
    ? (jobs.find((job) => job.id === dossierCandidate.jobId) ?? null)
    : null
  const transitionCandidate = transition
    ? (candidates.find((candidate) => candidate.id === transition.candidateId) ?? null)
    : null
  const transitionJob = transitionCandidate
    ? (jobs.find((job) => job.id === transitionCandidate.jobId) ?? null)
    : null

  const activeJobCandidates = useMemo(
    () => (activeJob ? candidates.filter((candidate) => candidate.jobId === activeJob.id) : []),
    [activeJob, candidates]
  )

  const upsertJob = (updated: PrototypeJob) => {
    setJobs((current) => {
      const exists = current.some((job) => job.id === updated.id)
      return exists
        ? current.map((job) => (job.id === updated.id ? updated : job))
        : [updated, ...current]
    })
  }

  const saveJobDraft = (updated: PrototypeJob) => {
    upsertJob(updated)
    setView({ name: 'jobs' })
    toast.success(`${updated.title}岗位草稿已保存（本地演示）`)
  }

  const createJob = (updated: PrototypeJob) => {
    upsertJob(updated)
    setView({ name: 'jobs' })
    toast.success(`${updated.title}岗位招聘卡已创建（本地演示）`)
  }

  const createCandidate = (candidate: PrototypeCandidate) => {
    setCandidates((current) => [candidate, ...current])
    setJobs((current) =>
      current.map((job) =>
        job.id === candidate.jobId
          ? { ...job, funnel: { ...job.funnel, resumes: job.funnel.resumes + 1 } }
          : job
      )
    )
    toast.success(`${candidate.name} 已进入简历初筛`)
  }

  const confirmTransition = (updated: PrototypeCandidate) => {
    const previous = candidates.find((candidate) => candidate.id === updated.id)
    if (!previous) return
    setCandidates((current) =>
      current.map((candidate) => (candidate.id === updated.id ? updated : candidate))
    )
    setJobs((current) =>
      current.map((job) =>
        job.id === updated.jobId ? updateFunnelForAdvance(job, previous.stage, updated.stage) : job
      )
    )
    toast.success(
      `${updated.name} 已进入${stageLabel(updated.stage)}，任务已分配给${prototypeMemberName(updated.ownerId)}`
    )
    setTransition(null)
  }

  const submitCandidate = (
    updated: PrototypeCandidate,
    decision: 'advance' | 'hold' | 'reject'
  ) => {
    const previous = candidates.find((candidate) => candidate.id === updated.id)
    if (!previous) return

    if (decision === 'reject') {
      setCandidates((current) => current.filter((candidate) => candidate.id !== updated.id))
      toast.success(`${updated.name} 已记录本轮不通过，并从进行中看板移出`)
    } else {
      setCandidates((current) =>
        current.map((candidate) => (candidate.id === updated.id ? updated : candidate))
      )
      if (decision === 'advance') {
        setJobs((current) =>
          current.map((job) =>
            job.id === updated.jobId
              ? updateFunnelForAdvance(job, previous.stage, updated.stage)
              : job
          )
        )
        toast.success(
          `${updated.name} 已进入${stageLabel(updated.stage)}；下一负责人：${prototypeMemberName(updated.ownerId)}；截止：${updated.dueAt}`
        )
      } else {
        toast.success(`${updated.name} 已暂缓，仍停留在${stageLabel(updated.stage)}`)
      }
    }
  }

  let content
  if (view.name === 'jobs') {
    content = (
      <JobOverview
        jobs={jobs}
        members={prototypeMembers}
        onCreateJob={() => setView({ name: 'clarification' })}
        onOpenJob={(jobId) => setView({ name: 'pipeline', jobId })}
        onClarifyJob={(jobId) => setView({ name: 'clarification', jobId })}
      />
    )
  } else if (view.name === 'pipeline' && activeJob) {
    content = (
      <CandidateBoard
        job={activeJob}
        candidates={activeJobCandidates}
        onBack={() => setView({ name: 'jobs' })}
        onOpenCandidate={setDossierCandidateId}
        onImportCandidate={() => setImportJobId(activeJob.id)}
        onOpenSettings={() => setView({ name: 'clarification', jobId: activeJob.id })}
        onRequestTransition={(candidateId, toStage) => setTransition({ candidateId, toStage })}
      />
    )
  } else if (view.name === 'clarification') {
    content = (
      <JobClarificationWorkspace
        job={clarificationJob}
        members={prototypeMembers}
        onBack={() => setView({ name: 'jobs' })}
        onSaveDraft={saveJobDraft}
        onCreate={createJob}
      />
    )
  } else {
    content = (
      <div className="rounded-xl border bg-card p-8 text-center">
        <p className="font-medium">当前原型对象不存在</p>
        <button
          className="mt-2 text-sm underline"
          type="button"
          onClick={() => setView({ name: 'jobs' })}
        >
          返回招聘工作台
        </button>
      </div>
    )
  }

  return (
    <PrototypeShell>
      {content}

      <CandidateDossierSheet
        open={Boolean(dossierCandidateId)}
        onOpenChange={(open) => {
          if (!open) setDossierCandidateId(null)
        }}
        job={dossierJob}
        candidate={dossierCandidate}
        members={prototypeMembers}
        onSubmit={submitCandidate}
      />
      <CandidateImportSheet
        open={Boolean(importJobId)}
        onOpenChange={(open) => {
          if (!open) setImportJobId(null)
        }}
        job={importJob}
        members={prototypeMembers}
        onCreate={createCandidate}
      />
      <StageTransitionSheet
        open={Boolean(transition)}
        onOpenChange={(open) => {
          if (!open) setTransition(null)
        }}
        candidate={transitionCandidate}
        toStage={transition?.toStage ?? null}
        job={transitionJob}
        members={prototypeMembers}
        onConfirm={confirmTransition}
      />
    </PrototypeShell>
  )
}

export default RecruitmentHifiApp
