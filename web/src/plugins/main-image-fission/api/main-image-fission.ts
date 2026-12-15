import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateFissionPlansRequest,
  CreateFissionTaskRequest,
  FissionConfig,
  FissionPlan,
  FissionTask,
  FissionTaskDetail,
  FissionTaskSearch,
  RulePack,
  RetryFissionTaskRequest,
  UpdateFissionPlanBriefRequest,
} from '../types'

const PREFIX = '/mainImageFission'

const emptyOptionMenus = { titles: [], benefits: [], prices: [], layouts: [] }

const normalizeRulePack = (pack: RulePack): RulePack => ({
  ...pack,
  directions: pack?.directions ?? [],
  copyRules: pack?.copyRules ?? [],
  visualRules: pack?.visualRules ?? [],
  fidelityRules: pack?.fidelityRules ?? [],
  bannedTerms: pack?.bannedTerms ?? [],
  bannedBackgroundTerms: pack?.bannedBackgroundTerms ?? [],
  optionMenus: {
    ...emptyOptionMenus,
    ...(pack?.optionMenus ?? {}),
    titles: pack?.optionMenus?.titles ?? [],
    benefits: pack?.optionMenus?.benefits ?? [],
    prices: pack?.optionMenus?.prices ?? [],
    layouts: pack?.optionMenus?.layouts ?? [],
  },
})

export const getFissionConfig = async (): Promise<FissionConfig> => {
  const result = await service.get<never, FissionConfig>(`${PREFIX}/getConfig`)
  return {
    ...result,
    planCounts: result?.planCounts ?? [3, 4, 5],
    rulePacks: (result?.rulePacks ?? []).map(normalizeRulePack),
  }
}

export const createFissionTask = (input: CreateFissionTaskRequest): Promise<FissionTask> =>
  service.post(`${PREFIX}/createTask`, input)

export const getFissionTask = async (id: number): Promise<FissionTaskDetail> => {
  const result = await service.get<never, FissionTaskDetail>(`${PREFIX}/getTaskDetail`, {
    params: { id },
  })
  return {
    ...result,
    plans: (result?.plans ?? []).map((item) => ({
      ...item,
      plan: {
        ...item.plan,
        textBlocks: item.plan?.textBlocks ?? [],
        validation: item.plan?.validation ?? [],
      },
    })),
  }
}

export const getFissionTasks = async (
  params: FissionTaskSearch
): Promise<PageResult<FissionTask>> => {
  const result = await service.get<never, PageResult<FissionTask>>(`${PREFIX}/getTaskList`, {
    params,
  })
  return {
    list: result?.list ?? [],
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const createFissionPlans = (input: CreateFissionPlansRequest): Promise<FissionTask> =>
  service.post(`${PREFIX}/createPlans`, input)

export const updateFissionPlanBrief = (
  input: UpdateFissionPlanBriefRequest
): Promise<FissionPlan> => service.post(`${PREFIX}/updatePlanBrief`, input)

export const generateFissionPlan = (id: number): Promise<FissionPlan> =>
  service.post(`${PREFIX}/generatePlan`, { id })

export const generateAllFissionPlans = async (id: number): Promise<FissionPlan[]> => {
  const result = await service.post<never, FissionPlan[]>(`${PREFIX}/generateAllPlans`, { id })
  return result ?? []
}

export const retryFissionTask = (request: RetryFissionTaskRequest): Promise<FissionTask> =>
  service.post(`${PREFIX}/retryTask`, request)

export const retryFissionPlan = (id: number): Promise<FissionPlan> =>
  service.post(`${PREFIX}/retryPlan`, { id })

export const deleteFissionTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
