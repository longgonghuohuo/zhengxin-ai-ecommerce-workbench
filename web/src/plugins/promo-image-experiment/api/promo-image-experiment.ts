import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CheckPromoPowerRequest,
  ConfirmPromoIntakeRequest,
  CreatePromoExperimentRequest,
  CreatePromoIntakeInput,
  CreatePromoProductRequest,
  CreatePromoVariantRequest,
  FillPromoMetricsRequest,
  FissionPlanOption,
  FissionTaskOption,
  ImportFissionPlansRequest,
  PromoExperiment,
  PromoExperimentSearch,
  PromoIntake,
  PromoIntakeSearch,
  PromoPowerCheck,
  PromoProduct,
  PromoProductSearch,
  PromoVariant,
  UpdatePromoExperimentRequest,
  UpdatePromoProductRequest,
} from '../types'

const PREFIX = '/promoImageExperiment'

/** 分页响应统一兜底，避免后端返回 null 时页面 .map 直接崩。 */
const normalizePage = <T>(result: PageResult<T> | null, params: { page: number; pageSize: number }) => ({
  list: result?.list ?? [],
  total: result?.total ?? 0,
  page: result?.page ?? params.page,
  pageSize: result?.pageSize ?? params.pageSize,
})

export const createPromoProduct = async (
  input: CreatePromoProductRequest
): Promise<PromoProduct> => await service.post(`${PREFIX}/createProduct`, input)

export const updatePromoProduct = async (
  input: UpdatePromoProductRequest
): Promise<PromoProduct> => await service.post(`${PREFIX}/updateProduct`, input)

export const findPromoProduct = async (id: number): Promise<PromoProduct> =>
  await service.get(`${PREFIX}/findProduct`, { params: { id } })

export const getPromoProductList = async (
  params: PromoProductSearch
): Promise<PageResult<PromoProduct>> => {
  const result = await service.get<never, PageResult<PromoProduct>>(`${PREFIX}/getProductList`, {
    params,
  })
  return normalizePage(result, params)
}

/** 进料走 multipart：同一个入口同时接受表格、图片和纯文本。 */
export const createPromoIntake = async (input: CreatePromoIntakeInput): Promise<PromoIntake> => {
  const form = new FormData()
  form.append('kind', input.kind)
  if (input.productId) form.append('productId', String(input.productId))
  if (input.rawText) form.append('rawText', input.rawText)
  if (input.file) form.append('file', input.file)
  return await service.post(`${PREFIX}/createIntake`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export const findPromoIntake = async (id: number): Promise<PromoIntake> => {
  const result = await service.get<never, PromoIntake>(`${PREFIX}/findIntake`, { params: { id } })
  return {
    ...result,
    issues: result?.issues ?? [],
    parsedResult: {
      ...result?.parsedResult,
      sourceRows: result?.parsedResult?.sourceRows ?? 0,
      duplicateRows: result?.parsedResult?.duplicateRows ?? 0,
      analysisRows: result?.parsedResult?.analysisRows ?? 0,
      experimentCount: result?.parsedResult?.experimentCount ?? 0,
      uniqueImages: result?.parsedResult?.uniqueImages ?? 0,
      experiments: result?.parsedResult?.experiments ?? [],
    },
  }
}

export const getPromoIntakeList = async (
  params: PromoIntakeSearch
): Promise<PageResult<PromoIntake>> => {
  const result = await service.get<never, PageResult<PromoIntake>>(`${PREFIX}/getIntakeList`, {
    params,
  })
  return normalizePage(result, params)
}

export const confirmPromoIntake = async (input: ConfirmPromoIntakeRequest): Promise<void> => {
  await service.post(`${PREFIX}/confirmIntake`, input)
}

export const createPromoExperiment = async (
  input: CreatePromoExperimentRequest
): Promise<PromoExperiment> => await service.post(`${PREFIX}/createExperiment`, input)

export const updatePromoExperiment = async (
  input: UpdatePromoExperimentRequest
): Promise<PromoExperiment> => await service.post(`${PREFIX}/updateExperiment`, input)

export const findPromoExperiment = async (id: number): Promise<PromoExperiment> =>
  await service.get(`${PREFIX}/findExperiment`, { params: { id } })

export const getPromoExperimentList = async (
  params: PromoExperimentSearch
): Promise<PageResult<PromoExperiment>> => {
  const result = await service.get<never, PageResult<PromoExperiment>>(
    `${PREFIX}/getExperimentList`,
    { params }
  )
  return normalizePage(result, params)
}

export const deletePromoExperiment = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteExperiment`, { data: { id } })
}

export const checkPromoPower = async (input: CheckPromoPowerRequest): Promise<PromoPowerCheck> =>
  await service.post(`${PREFIX}/checkExperimentPower`, input)

export const settlePromoExperiment = async (id: number): Promise<PromoExperiment> =>
  await service.post(`${PREFIX}/settleExperiment`, { id })

export const createPromoVariant = async (
  input: CreatePromoVariantRequest
): Promise<PromoVariant> => await service.post(`${PREFIX}/createVariant`, input)

export const getFissionTaskOptions = async (limit = 30): Promise<FissionTaskOption[]> => {
  const result = await service.get<never, FissionTaskOption[]>(
    `${PREFIX}/getFissionTaskOptions`,
    { params: { limit } }
  )
  return result ?? []
}

export const getFissionPlanOptions = async (taskId: number): Promise<FissionPlanOption[]> => {
  const result = await service.get<never, FissionPlanOption[]>(
    `${PREFIX}/getFissionPlanOptions`,
    { params: { taskId } }
  )
  return result ?? []
}

export const importFissionPlans = async (input: ImportFissionPlansRequest): Promise<void> => {
  await service.post(`${PREFIX}/importFissionPlans`, input)
}

export const getPromoVariantList = async (experimentId: number): Promise<PromoVariant[]> => {
  const result = await service.get<never, PromoVariant[]>(`${PREFIX}/getVariantList`, {
    params: { experimentId },
  })
  return result ?? []
}

export const deletePromoVariant = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteVariant`, { data: { id } })
}

export const fillPromoMetrics = async (input: FillPromoMetricsRequest): Promise<PromoVariant> =>
  await service.post(`${PREFIX}/fillVariantMetrics`, input)
