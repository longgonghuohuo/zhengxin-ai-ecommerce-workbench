import type { JobCardDraft, JobDefinitionDraft } from '../job-definition/job-definition-contract'
import { standaloneStorageKeys } from '../job-definition/standalone-job-definition-runtime'
import type {
  PrototypeCriterion,
  PrototypeJob,
  PrototypeMember,
  PrototypeView,
} from './prototype-types'

interface ReadableStorage {
  getItem: (key: string) => string | null
}

const normalize = (value: string) => value.trim().replace(/\s+/g, '').toLocaleLowerCase()

const isGeneratedJobCard = (value: unknown): value is JobCardDraft => {
  if (!value || typeof value !== 'object') return false
  const card = value as Partial<JobCardDraft>
  return (
    typeof card.id === 'string' &&
    typeof card.title === 'string' &&
    Boolean(card.title.trim()) &&
    typeof card.department === 'string' &&
    typeof card.jdText === 'string' &&
    typeof card.promptVersion === 'number' &&
    Array.isArray(card.criteria) &&
    card.criteria.length > 0 &&
    Boolean(card.owners)
  )
}

export const readGeneratedJobCard = (storage: ReadableStorage): JobCardDraft | null => {
  const value = storage.getItem(standaloneStorageKeys.draft)
  if (!value) return null
  try {
    const draft = JSON.parse(value) as Partial<JobDefinitionDraft>
    return isGeneratedJobCard(draft.card) ? draft.card : null
  } catch {
    return null
  }
}

const memberIdForOwner = (
  owner: JobCardDraft['owners']['hr'],
  members: PrototypeMember[],
  fallbackId: string
) => {
  if (!owner) return fallbackId
  const directMatch = members.find((member) => member.id === owner.id)
  if (directMatch) return directMatch.id
  const nameMatch = members.find((member) => normalize(owner.name).includes(normalize(member.name)))
  return nameMatch?.id ?? fallbackId
}

const mapCriterion = (criterion: JobCardDraft['criteria'][number]): PrototypeCriterion => ({
  id: criterion.id,
  label: criterion.label,
  type: criterion.type,
  weight: criterion.weight,
  description: criterion.description,
  verificationQuestion: criterion.verificationQuestion,
  anchors: { ...criterion.anchors },
})

const emptyFunnel = (): PrototypeJob['funnel'] => ({
  resumes: 0,
  hrScheduled: 0,
  hrPassed: 0,
  secondEntered: 0,
  secondPassed: 0,
  finalEntered: 0,
  hired: 0,
})

const generatedJobCode = (card: JobCardDraft) => {
  const source = card.id
    .replace(/[^a-zA-Z0-9]/g, '')
    .slice(-8)
    .toUpperCase()
  return `JOB-${source || 'NEW'}`
}

export const mergeJobCardIntoPrototypeJobs = (
  jobs: PrototypeJob[],
  members: PrototypeMember[],
  card: JobCardDraft
): { jobs: PrototypeJob[]; jobId: string } => {
  const existing = jobs.find(
    (job) =>
      normalize(job.title) === normalize(card.title) &&
      normalize(job.department) === normalize(card.department)
  )
  const recruitingOwner =
    existing?.ownerId ??
    members.find((member) => member.role.includes('招聘'))?.id ??
    members[0]?.id ??
    ''
  const hrOwner = memberIdForOwner(
    card.owners.hr,
    members,
    existing?.stageOwners.hr ?? recruitingOwner
  )
  const businessOwner = memberIdForOwner(
    card.owners.business,
    members,
    existing?.stageOwners.business ?? hrOwner
  )
  const finalOwner = memberIdForOwner(
    card.owners.final,
    members,
    existing?.stageOwners.final ?? businessOwner
  )
  const hiredOwner =
    existing?.stageOwners.hired ??
    members.find((member) => member.role.includes('招聘运营'))?.id ??
    recruitingOwner
  const jobId = existing?.id ?? `job-${card.id}`
  const merged: PrototypeJob = {
    id: jobId,
    code: existing?.code ?? generatedJobCode(card),
    title: card.title,
    department: card.department,
    targetHeadcount: existing?.targetHeadcount ?? 1,
    status: 'recruiting',
    ownerId: recruitingOwner || hrOwner,
    rawJd: card.jdText,
    criteriaVersion: card.promptVersion,
    criteria: card.criteria.map(mapCriterion),
    stageOwners: {
      hr: hrOwner,
      business: businessOwner,
      final: finalOwner,
      hired: hiredOwner,
    },
    funnel: existing?.funnel ?? emptyFunnel(),
  }

  return {
    jobId,
    jobs: existing ? jobs.map((job) => (job.id === existing.id ? merged : job)) : [merged, ...jobs],
  }
}

interface InitialStateOptions {
  jobs: PrototypeJob[]
  members: PrototypeMember[]
  storage: ReadableStorage
  search: string
}

export const createRecruitmentWorkspaceInitialState = ({
  jobs,
  members,
  storage,
  search,
}: InitialStateOptions): {
  jobs: PrototypeJob[]
  view: PrototypeView
  handedOffJobId: string | null
} => {
  const card = readGeneratedJobCard(storage)
  if (!card) return { jobs, view: { name: 'jobs' }, handedOffJobId: null }

  const merged = mergeJobCardIntoPrototypeJobs(jobs, members, card)
  const cameFromJobCard = new URLSearchParams(search).get('from') === 'job-card'
  return {
    jobs: merged.jobs,
    view: cameFromJobCard ? { name: 'pipeline', jobId: merged.jobId } : { name: 'jobs' },
    handedOffJobId: merged.jobId,
  }
}
