import {
  createRecruitmentPromptVersion,
  getRecruitmentAIModels,
  getRecruitmentPromptVersion,
  publishRecruitmentJob,
  saveRecruitmentJobDraft,
} from '../api'
import type { JobBoard, MemberOption as FormalMemberOption, SaveJobDraftInput } from '../types'
import type {
  JobCardDraft,
  JobDefinitionDraft,
  JobDefinitionRuntime,
  MemberOption,
} from './job-definition-contract'
import { createEmptyJobDefinitionDraft } from './job-definition-contract'
import { generateJobCardWithAI } from './job-definition-api'
import { prefillClarificationWithAI } from './job-definition-api'

interface FormalJobDefinitionServices {
  loadPrompt: typeof getRecruitmentPromptVersion
  savePrompt: typeof createRecruitmentPromptVersion
  generateJobCard: typeof generateJobCardWithAI
  prefillClarification: typeof prefillClarificationWithAI
  listAIModels: typeof getRecruitmentAIModels
  saveJobDraft: typeof saveRecruitmentJobDraft
  publishJob: typeof publishRecruitmentJob
}

interface FormalJobDefinitionRuntimeOptions {
  board: JobBoard | null
  members: FormalMemberOption[]
  storage?: Storage
  services?: FormalJobDefinitionServices
}

const defaultServices: FormalJobDefinitionServices = {
  loadPrompt: getRecruitmentPromptVersion,
  savePrompt: createRecruitmentPromptVersion,
  generateJobCard: generateJobCardWithAI,
  prefillClarification: prefillClarificationWithAI,
  listAIModels: getRecruitmentAIModels,
  saveJobDraft: saveRecruitmentJobDraft,
  publishJob: publishRecruitmentJob,
}

const parseDraft = (value: string | null): JobDefinitionDraft | null => {
  if (!value) return null
  try {
    const draft = JSON.parse(value) as Partial<JobDefinitionDraft>
    return draft.schemaVersion === 1 && typeof draft.jdText === 'string'
      ? (draft as JobDefinitionDraft)
      : null
  } catch {
    return null
  }
}

const memberForStage = (
  board: JobBoard,
  members: MemberOption[],
  stage: 'hr_interview' | 'business_interview' | 'final_interview'
) => {
  const configured = board.stageOwners?.find((owner) => owner.stage === stage)
  if (!configured) return null
  return (
    members.find((member) => member.id === String(configured.userId)) ?? {
      id: String(configured.userId),
      name: configured.userName,
    }
  )
}

const draftFromBoard = (board: JobBoard, members: MemberOption[]): JobDefinitionDraft => ({
  ...createEmptyJobDefinitionDraft(),
  step: 'clarification',
  jdText: board.job.rawJd,
  title: board.job.title,
  department: board.job.department,
  owners: {
    hr: memberForStage(board, members, 'hr_interview'),
    business: memberForStage(board, members, 'business_interview'),
    final: memberForStage(board, members, 'final_interview'),
  },
})

const publicationInput = (card: JobCardDraft, board: JobBoard | null): SaveJobDraftInput => {
  const hrOwner = Number(card.owners.hr?.id)
  const businessOwner = Number(card.owners.business?.id)
  const finalOwner = Number(card.owners.final?.id)
  if (![hrOwner, businessOwner, finalOwner].every(Number.isInteger)) {
    throw new Error('面试负责人无效，请返回招聘需求澄清重新选择')
  }
  return {
    ...(board ? { jobId: board.job.ID } : {}),
    ...(board?.clarificationSession ? { sessionId: board.clarificationSession.ID } : {}),
    title: card.title,
    department: card.department,
    rawJd: card.jdText,
    targetHeadcount: board?.job.targetHeadcount ?? 1,
    priority: board?.job.priority ?? 'normal',
    hasFinalInterview: true,
    criteriaSummary: card.analysisSummary ?? '',
    criteria: card.criteria.map((criterion) => ({
      type: criterion.type,
      label: criterion.label,
      verificationQuestion: criterion.verificationQuestion,
      description: criterion.description,
      weight: criterion.weight,
      anchorLow: criterion.anchors.low,
      anchorMedium: criterion.anchors.medium,
      anchorHigh: criterion.anchors.high,
      mustScore: false,
    })),
    stageOwners: [
      { stage: 'resume_screening', userId: hrOwner },
      { stage: 'hr_interview', userId: hrOwner },
      { stage: 'business_interview', userId: businessOwner },
      { stage: 'final_interview', userId: finalOwner },
      { stage: 'final_decision', userId: hrOwner },
    ],
  }
}

export const createFormalJobDefinitionRuntime = ({
  board,
  members: formalMembers,
  storage = window.localStorage,
  services = defaultServices,
}: FormalJobDefinitionRuntimeOptions): JobDefinitionRuntime => {
  const members = formalMembers.map((member) => ({ id: String(member.ID), name: member.name }))
  const storageKey = `nuwa.recruitment.formal-job-definition.${board?.job.ID ?? 'new'}.v1`

  return {
    loadDraft: async () =>
      parseDraft(storage.getItem(storageKey)) ?? (board ? draftFromBoard(board, members) : null),
    saveDraft: async (draft) => storage.setItem(storageKey, JSON.stringify(draft)),
    clearDraft: async () => storage.removeItem(storageKey),
    loadPrompt: async () => {
      const prompt = await services.loadPrompt('job_card_generation')
      return { version: prompt.version, content: prompt.content }
    },
    savePrompt: async (content) => {
      const prompt = await services.savePrompt({ scene: 'job_card_generation', content })
      return { version: prompt.version, content: prompt.content }
    },
    loadClarificationPrompt: async () => {
      const prompt = await services.loadPrompt('clarification_prefill')
      return { version: prompt.version, content: prompt.content }
    },
    saveClarificationPrompt: async (content) => {
      const prompt = await services.savePrompt({ scene: 'clarification_prefill', content })
      return { version: prompt.version, content: prompt.content }
    },
    listAIModels: async () => services.listAIModels('job_definition'),
    prefillClarification: services.prefillClarification,
    listMembers: async () => members,
    generateJobCard: services.generateJobCard,
    publishJobCard: async (card) => {
      const saved = await services.saveJobDraft(publicationInput(card, board))
      const published = await services.publishJob({
        ...publicationInput(card, board),
        jobId: saved.job.ID,
        sessionId: saved.session.ID,
      })
      storage.removeItem(storageKey)
      return { jobId: published.job.ID }
    },
  }
}
