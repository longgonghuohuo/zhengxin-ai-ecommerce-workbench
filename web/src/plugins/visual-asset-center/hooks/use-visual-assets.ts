import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createAssetVersion,
  createDetailGeneration,
  createProduct,
  createPublication,
  createSection,
  createSKU,
  deleteAssetVersion,
  deleteProduct,
  deletePublication,
  deleteSection,
  deleteSKU,
  getAssetVersionList,
  getClosedLoop,
  getDetailGenerationConfig,
  getDetailGenerationList,
  getProductDetail,
  getProductList,
  getPublicationList,
  importMetrics,
  retryDetailGeneration,
  setAssetVersionStatus,
  updateProduct,
  updateSection,
  updateSKU,
} from '../api'
import type { AssetVersionSearch, DetailGenerationSearch, ProductSearch } from '../types'

export const VISUAL_ASSET_QUERY_KEY = 'visual-asset-center'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[visual-asset-center] ${scope}:`, error)
  toast.error(getErrorMessage(error, fallback))
}

const useOrgId = () => useAuthStore((state) => state.user?.org_id ?? null)

export const useProducts = (params: ProductSearch) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'products', params],
    queryFn: () => getProductList(params),
    enabled: orgId !== null,
  })
}

export const useProductDetail = (id: number | null) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'product-detail', id],
    queryFn: () => getProductDetail(id as number),
    enabled: orgId !== null && id !== null,
  })
}

export const useAssetVersions = (params: AssetVersionSearch, enabled = true) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'asset-versions', params],
    queryFn: () => getAssetVersionList(params),
    enabled: enabled && orgId !== null && params.productId > 0,
  })
}

export const usePublications = (productId: number | null) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'publications', productId],
    queryFn: () => getPublicationList(productId as number),
    enabled: orgId !== null && productId !== null,
  })
}

export const useClosedLoop = (productId: number | null) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'closed-loop', productId],
    queryFn: () => getClosedLoop(productId as number),
    enabled: orgId !== null && productId !== null,
  })
}

export const useDetailGenerationConfig = () =>
  useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, 'detail-generation-config'],
    queryFn: getDetailGenerationConfig,
    staleTime: 5 * 60_000,
  })

export const useDetailGenerations = (params: DetailGenerationSearch, enabled = true) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [VISUAL_ASSET_QUERY_KEY, orgId, 'detail-generations', params],
    queryFn: () => getDetailGenerationList(params),
    enabled: enabled && orgId !== null && params.productId > 0,
    refetchInterval: (query) =>
      query.state.data?.list.some((item) => ['queued', 'processing'].includes(item.status))
        ? 2500
        : false,
  })
}

const useInvalidate = () => {
  const queryClient = useQueryClient()
  const orgId = useOrgId()
  return () => queryClient.invalidateQueries({ queryKey: [VISUAL_ASSET_QUERY_KEY, orgId] })
}

const useCreateMutation = <TInput, TResult>(
  mutationFn: (input: TInput) => Promise<TResult>,
  successMessage: string,
  failureMessage: string,
  scope: string
) => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn,
    onSuccess: () => {
      toast.success(successMessage)
      void invalidate()
    },
    onError: reportError(scope, failureMessage),
  })
}

export const useCreateProduct = () =>
  useCreateMutation(createProduct, '商品已创建', '创建商品失败', 'create product')
export const useUpdateProduct = () =>
  useCreateMutation(updateProduct, '商品已更新', '更新商品失败', 'update product')
export const useDeleteProduct = () =>
  useCreateMutation(deleteProduct, '商品已删除', '删除商品失败', 'delete product')
export const useCreateSKU = () =>
  useCreateMutation(createSKU, 'SKU 已创建', '创建 SKU 失败', 'create sku')
export const useUpdateSKU = () =>
  useCreateMutation(updateSKU, 'SKU 已更新', '更新 SKU 失败', 'update sku')
export const useDeleteSKU = () =>
  useCreateMutation(deleteSKU, 'SKU 已删除', '删除 SKU 失败', 'delete sku')
export const useCreateSection = () =>
  useCreateMutation(createSection, '详情区块已创建', '创建详情区块失败', 'create section')
export const useUpdateSection = () =>
  useCreateMutation(updateSection, '详情区块已更新', '更新详情区块失败', 'update section')
export const useDeleteSection = () =>
  useCreateMutation(deleteSection, '详情区块已删除', '删除详情区块失败', 'delete section')
export const useCreateAssetVersion = () =>
  useCreateMutation(
    createAssetVersion,
    '素材版本已创建',
    '创建素材版本失败',
    'create asset version'
  )
export const useSetAssetVersionStatus = () =>
  useCreateMutation(
    setAssetVersionStatus,
    '版本状态已更新',
    '更新版本状态失败',
    'set asset version status'
  )
export const useDeleteAssetVersion = () =>
  useCreateMutation(
    deleteAssetVersion,
    '素材版本已删除',
    '删除素材版本失败',
    'delete asset version'
  )
export const useCreatePublication = () =>
  useCreateMutation(createPublication, '投放记录已创建', '创建投放记录失败', 'create publication')
export const useDeletePublication = () =>
  useCreateMutation(deletePublication, '投放记录已删除', '删除投放记录失败', 'delete publication')
export const useImportMetrics = () =>
  useCreateMutation(importMetrics, '经营数据导入完成', '导入经营数据失败', 'import metrics')
export const useCreateDetailGeneration = () =>
  useCreateMutation(
    createDetailGeneration,
    '详情图任务已提交',
    '提交详情图任务失败',
    'create detail generation'
  )
export const useRetryDetailGeneration = () =>
  useCreateMutation(
    retryDetailGeneration,
    '任务已重新提交',
    '重试详情图任务失败',
    'retry detail generation'
  )
