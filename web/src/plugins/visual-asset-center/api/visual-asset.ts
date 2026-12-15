import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AssetPublication,
  AssetVersion,
  AssetVersionItem,
  AssetVersionSearch,
  AssetVersionStatus,
  ClosedLoop,
  CreateAssetVersionInput,
  CreateDetailGenerationInput,
  CreatePublicationInput,
  DetailGeneration,
  DetailGenerationConfig,
  DetailGenerationSearch,
  DetailSection,
  MetricImportResult,
  Product,
  ProductDetail,
  ProductInput,
  ProductSearch,
  SectionInput,
  SKU,
  SKUInput,
} from '../types'

const PREFIX = '/visualAssetCenter'

const normalizePage = <T>(
  result: PageResult<T>,
  fallback: ProductSearch | AssetVersionSearch | DetailGenerationSearch
): PageResult<T> => ({
  ...result,
  list: result?.list ?? [],
  total: result?.total ?? 0,
  page: result?.page ?? fallback.page,
  pageSize: result?.pageSize ?? fallback.pageSize,
})

export const getProductList = async (params: ProductSearch): Promise<PageResult<Product>> =>
  normalizePage(await service.get(`${PREFIX}/getProductList`, { params }), params)

export const getProductDetail = async (id: number): Promise<ProductDetail> => {
  const result = await service.get<never, ProductDetail>(`${PREFIX}/getProductDetail`, {
    params: { id },
  })
  return { ...result, skus: result?.skus ?? [], sections: result?.sections ?? [] }
}

export const createProduct = async (input: ProductInput): Promise<Product> =>
  await service.post(`${PREFIX}/createProduct`, input)

export const updateProduct = async (
  input: ProductInput & { id: number; status: Product['status'] }
): Promise<Product> => await service.put(`${PREFIX}/updateProduct`, input)

export const deleteProduct = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteProduct`, { data: { id } })
}

export const createSKU = async (input: SKUInput): Promise<SKU> =>
  await service.post(`${PREFIX}/createSKU`, input)

export const updateSKU = async (
  input: SKUInput & { id: number; status: SKU['status'] }
): Promise<SKU> => await service.put(`${PREFIX}/updateSKU`, input)

export const deleteSKU = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteSKU`, { data: { id } })
}

export const createSection = async (input: SectionInput): Promise<DetailSection> =>
  await service.post(`${PREFIX}/createSection`, input)

export const updateSection = async (input: SectionInput & { id: number }): Promise<DetailSection> =>
  await service.put(`${PREFIX}/updateSection`, input)

export const deleteSection = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteSection`, { data: { id } })
}

export const getAssetVersionList = async (
  params: AssetVersionSearch
): Promise<PageResult<AssetVersionItem>> =>
  normalizePage(await service.get(`${PREFIX}/getAssetVersionList`, { params }), params)

export const createAssetVersion = async (input: CreateAssetVersionInput): Promise<AssetVersion> =>
  await service.post(`${PREFIX}/createAssetVersion`, input)

export const setAssetVersionStatus = async (input: {
  id: number
  status: AssetVersionStatus
}): Promise<AssetVersion> => await service.post(`${PREFIX}/setAssetVersionStatus`, input)

export const deleteAssetVersion = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteAssetVersion`, { data: { id } })
}

export const getPublicationList = async (productId: number): Promise<AssetPublication[]> =>
  (await service.get(`${PREFIX}/getPublicationList`, { params: { productId } })) ?? []

export const createPublication = async (input: CreatePublicationInput): Promise<AssetPublication> =>
  await service.post(`${PREFIX}/createPublication`, input)

export const deletePublication = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deletePublication`, { data: { id } })
}

export const downloadMetricTemplate = async (): Promise<Blob> =>
  await service.get(`${PREFIX}/downloadMetricTemplate`, { responseType: 'blob' })

export const importMetrics = async (file: File): Promise<MetricImportResult> => {
  const formData = new FormData()
  formData.append('file', file)
  return await service.post(`${PREFIX}/importMetrics`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export const getClosedLoop = async (productId: number): Promise<ClosedLoop> => {
  const result = await service.get<never, ClosedLoop>(`${PREFIX}/getClosedLoop`, {
    params: { productId },
  })
  return { ...result, versions: result?.versions ?? [] }
}

export const getDetailGenerationConfig = async (): Promise<DetailGenerationConfig> =>
  await service.get(`${PREFIX}/getDetailGenerationConfig`)

export const getDetailGenerationList = async (
  params: DetailGenerationSearch
): Promise<PageResult<DetailGeneration>> =>
  normalizePage(await service.get(`${PREFIX}/getDetailGenerationList`, { params }), params)

export const createDetailGeneration = async (
  input: CreateDetailGenerationInput
): Promise<DetailGeneration> => await service.post(`${PREFIX}/createDetailGeneration`, input)

export const retryDetailGeneration = async (id: number): Promise<DetailGeneration> =>
  await service.post(`${PREFIX}/retryDetailGeneration`, { id })
