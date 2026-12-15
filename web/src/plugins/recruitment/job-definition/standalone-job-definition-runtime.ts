import type {
  GenerateJobCardInput,
  JobCardDraft,
  JobDefinitionDraft,
  JobDefinitionRuntime,
  MemberOption,
} from './job-definition-contract'
import { generateJobCardWithAI, prefillClarificationWithAI } from './job-definition-api'
import {
  createRecruitmentPromptVersion,
  getRecruitmentAIModels,
  getRecruitmentPromptVersion,
} from '../api'

const DRAFT_STORAGE_KEY = 'nuwa.recruitment.job-definition.draft.v2'

const defaultMembers: MemberOption[] = [
  { id: 'member-hr', name: '传忻 · HRBP' },
  { id: 'member-fde', name: '林然 · FDE 负责人' },
  { id: 'member-business', name: '周嘉 · 业务负责人' },
  { id: 'member-recruiting', name: '徐婷 · 招聘运营' },
]

const wait = (milliseconds: number) =>
  milliseconds > 0
    ? new Promise<void>((resolve) => window.setTimeout(resolve, milliseconds))
    : Promise.resolve()

const parseDraft = (value: string | null): JobDefinitionDraft | null => {
  if (!value) return null
  try {
    const parsed = JSON.parse(value) as Partial<JobDefinitionDraft>
    if (parsed.schemaVersion !== 1 || !parsed.step || typeof parsed.jdText !== 'string') return null
    return parsed as JobDefinitionDraft
  } catch {
    return null
  }
}

interface StandaloneRuntimeOptions {
  storage?: Storage
  delayMs?: number
  members?: MemberOption[]
  generateJobCard?: (input: GenerateJobCardInput) => Promise<JobCardDraft>
  services?: {
    loadPrompt: typeof getRecruitmentPromptVersion
    savePrompt: typeof createRecruitmentPromptVersion
    listAIModels: typeof getRecruitmentAIModels
    prefillClarification: typeof prefillClarificationWithAI
  }
}

export const createStandaloneJobDefinitionRuntime = (
  options: StandaloneRuntimeOptions = {}
): JobDefinitionRuntime => {
  const storage = options.storage ?? window.localStorage
  const delayMs = options.delayMs ?? 420
  const members = options.members ?? defaultMembers
  const generateJobCard = options.generateJobCard ?? generateJobCardWithAI
  const services = options.services ?? {
    loadPrompt: getRecruitmentPromptVersion,
    savePrompt: createRecruitmentPromptVersion,
    listAIModels: getRecruitmentAIModels,
    prefillClarification: prefillClarificationWithAI,
  }

  return {
    loadDraft: async () => parseDraft(storage.getItem(DRAFT_STORAGE_KEY)),
    saveDraft: async (draft) => {
      storage.setItem(DRAFT_STORAGE_KEY, JSON.stringify(draft))
    },
    clearDraft: async () => {
      storage.removeItem(DRAFT_STORAGE_KEY)
    },
    loadPrompt: async () => {
      const remote = await services.loadPrompt('job_card_generation')
      return { version: remote.version, content: remote.content }
    },
    savePrompt: async (content) => {
      const remote = await services.savePrompt({
        scene: 'job_card_generation',
        content,
      })
      return { version: remote.version, content: remote.content }
    },
    loadClarificationPrompt: async () => {
      const remote = await services.loadPrompt('clarification_prefill')
      return { version: remote.version, content: remote.content }
    },
    saveClarificationPrompt: async (content) => {
      const remote = await services.savePrompt({ scene: 'clarification_prefill', content })
      return { version: remote.version, content: remote.content }
    },
    listAIModels: async () => services.listAIModels('job_definition'),
    prefillClarification: services.prefillClarification,
    listMembers: async () => members,
    generateJobCard: async (input) => {
      await wait(delayMs)
      return generateJobCard(input)
    },
  }
}

export const standaloneStorageKeys = {
  draft: DRAFT_STORAGE_KEY,
}
