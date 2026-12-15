import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CapabilityAsset,
  CapabilityAssetInput,
  CapabilityAssetSearch,
  CapabilityFilterOptions,
  CapabilityImportEnvelope,
  CapabilityImportResult,
  ClientPlan,
  ClientPlanInput,
  ClientPlanSearch,
  UpdateCapabilityAssetRequest,
  UpdateClientPlanRequest,
} from '../types'

const PREFIX = '/capabilityLibrary'

const normalizeAsset = (asset: CapabilityAsset): CapabilityAsset => ({
  ...asset,
  primaryCategory: asset.primaryCategory ?? '',
  secondaryCategory: asset.secondaryCategory ?? '',
  platforms: asset.platforms ?? [],
  tags: asset.tags ?? [],
  files: asset.files ?? [],
  matchScore: asset.matchScore ?? 0,
  matchGroup: asset.matchGroup ?? '',
  matchReasons: asset.matchReasons ?? [],
})

const emptyMatchContext = () => ({
  customerProfiles: [],
  platforms: [],
  businessModules: [],
  scenes: [],
  primaryScene: '',
  primaryCategories: [],
  secondaryCategories: [],
  products: [],
  currentStage: 'pilot' as const,
  owner: '',
  successMetric: '',
  availableMaterials: '',
})

const normalizePlan = (plan: ClientPlan): ClientPlan => ({
  ...plan,
  matchContext: {
    ...emptyMatchContext(),
    ...(plan.matchContext ?? {}),
    customerProfiles: plan.matchContext?.customerProfiles ?? [],
    platforms: plan.matchContext?.platforms ?? [],
    businessModules: plan.matchContext?.businessModules ?? [],
    scenes: plan.matchContext?.scenes ?? [],
    primaryCategories: plan.matchContext?.primaryCategories ?? [],
    secondaryCategories: plan.matchContext?.secondaryCategories ?? [],
    products: plan.matchContext?.products ?? [],
  },
  items: (plan.items ?? []).map((item) => ({
    ...item,
    primaryCategory: item.primaryCategory ?? '',
    secondaryCategory: item.secondaryCategory ?? '',
    tags: item.tags ?? [],
    files: item.files ?? [],
  })),
})

const capabilitySearchParams = (params: CapabilityAssetSearch): URLSearchParams => {
  const searchParams = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value == null || value === '') return
    if (Array.isArray(value)) {
      value.filter(Boolean).forEach((item) => searchParams.append(key, String(item)))
      return
    }
    searchParams.set(key, String(value))
  })
  return searchParams
}

export const createCapabilityAsset = async (
  data: CapabilityAssetInput
): Promise<CapabilityAsset> => {
  const response: CapabilityAsset = await service({
    url: `${PREFIX}/createCapabilityAsset`,
    method: 'post',
    data,
  })
  return normalizeAsset(response)
}

export const updateCapabilityAsset = async (
  data: UpdateCapabilityAssetRequest
): Promise<CapabilityAsset> => {
  const response: CapabilityAsset = await service({
    url: `${PREFIX}/updateCapabilityAsset`,
    method: 'put',
    data,
  })
  return normalizeAsset(response)
}

export const deleteCapabilityAsset = async (id: number): Promise<void> =>
  service({ url: `${PREFIX}/deleteCapabilityAsset`, method: 'delete', data: { id } })

export const findCapabilityAsset = async (id: number): Promise<CapabilityAsset> => {
  const response: CapabilityAsset = await service({
    url: `${PREFIX}/findCapabilityAsset`,
    method: 'get',
    params: { id },
  })
  return normalizeAsset(response)
}

export const getCapabilityAssetList = async (
  params: CapabilityAssetSearch
): Promise<PageResult<CapabilityAsset>> => {
  const response: PageResult<CapabilityAsset> = await service({
    url: `${PREFIX}/getCapabilityAssetList`,
    method: 'get',
    params: capabilitySearchParams(params),
  })
  return {
    list: (response?.list ?? []).map(normalizeAsset),
    total: response?.total ?? 0,
    page: response?.page ?? params.page,
    pageSize: response?.pageSize ?? params.pageSize,
  }
}

export const getAllCapabilityAssetsForExport = async (
  filters: CapabilityAssetSearch
): Promise<CapabilityAsset[]> => {
  const first = await getCapabilityAssetList({ ...filters, page: 1, pageSize: 100 })
  const assets = [...first.list]
  const totalPages = Math.ceil(first.total / 100)
  for (let page = 2; page <= totalPages; page += 1) {
    const next = await getCapabilityAssetList({ ...filters, page, pageSize: 100 })
    assets.push(...next.list)
  }
  return assets
}

export const getCapabilityFilters = async (): Promise<CapabilityFilterOptions> => {
  const response: CapabilityFilterOptions = await service({
    url: `${PREFIX}/getCapabilityFilters`,
    method: 'get',
  })
  return {
    businessModules: response?.businessModules ?? [],
    scenes: response?.scenes ?? [],
    platforms: response?.platforms ?? [],
    tags: response?.tags ?? [],
    categoryTree: (response?.categoryTree ?? []).map((option) => ({
      primaryCategory: option.primaryCategory,
      secondaryCategories: option.secondaryCategories ?? [],
    })),
    agentCount: response?.agentCount ?? 0,
    skillCount: response?.skillCount ?? 0,
    moduleOptions: response?.moduleOptions ?? [],
    sceneGroups: response?.sceneGroups ?? {},
  }
}

export const importCapabilityAssets = async (
  data: CapabilityImportEnvelope
): Promise<CapabilityImportResult> =>
  service({ url: `${PREFIX}/importCapabilityAssets`, method: 'post', data })

export const createClientPlan = async (data: ClientPlanInput): Promise<ClientPlan> => {
  const response: ClientPlan = await service({
    url: `${PREFIX}/createClientPlan`,
    method: 'post',
    data,
  })
  return normalizePlan(response)
}

export const updateClientPlan = async (data: UpdateClientPlanRequest): Promise<ClientPlan> => {
  const response: ClientPlan = await service({
    url: `${PREFIX}/updateClientPlan`,
    method: 'put',
    data,
  })
  return normalizePlan(response)
}

export const deleteClientPlan = async (id: number): Promise<void> =>
  service({ url: `${PREFIX}/deleteClientPlan`, method: 'delete', data: { id } })

export const findClientPlan = async (id: number): Promise<ClientPlan> => {
  const response: ClientPlan = await service({
    url: `${PREFIX}/findClientPlan`,
    method: 'get',
    params: { id },
  })
  return normalizePlan(response)
}

export const getClientPlanList = async (
  params: ClientPlanSearch
): Promise<PageResult<ClientPlan>> => {
  const response: PageResult<ClientPlan> = await service({
    url: `${PREFIX}/getClientPlanList`,
    method: 'get',
    params,
  })
  return {
    list: (response?.list ?? []).map(normalizePlan),
    total: response?.total ?? 0,
    page: response?.page ?? params.page,
    pageSize: response?.pageSize ?? params.pageSize,
  }
}
