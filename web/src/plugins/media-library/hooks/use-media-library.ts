import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { getMediaAssetList, uploadMediaAssets } from '../api'
import type { MediaAssetListSearch } from '../types'
import { getMediaAssetPreviewUrl } from '../utils'

export const MEDIA_LIBRARY_QUERY_KEY = 'media-library'

const useOrgId = () => useAuthStore((state) => state.user?.org_id ?? null)

// 预览端点走 JWT+Casbin(组织内校验),img 标签带不了 token,
// 用 fetch 取 blob 后以 object URL 渲染;query 缓存按会话长期保留。
const fetchPreviewObjectUrl = async (assetId: number): Promise<string> => {
  const token = useAuthStore.getState().token
  const response = await fetch(getMediaAssetPreviewUrl(assetId), {
    headers: token ? { 'x-token': token } : undefined,
  })
  if (!response.ok) {
    throw new Error(`预览加载失败: HTTP ${response.status}`)
  }
  const contentType = response.headers.get('content-type') ?? ''
  if (!contentType.startsWith('image/')) {
    throw new Error(`预览响应不是图片: ${contentType}`)
  }
  return URL.createObjectURL(await response.blob())
}

export const useMediaAssetPreview = (assetId: number | null) =>
  useQuery({
    queryKey: [MEDIA_LIBRARY_QUERY_KEY, 'preview', assetId],
    queryFn: async () => {
      try {
        return await fetchPreviewObjectUrl(assetId as number)
      } catch (error) {
        console.warn('[media-library] preview fetch failed:', assetId, error)
        throw error
      }
    },
    enabled: assetId !== null && assetId > 0,
    staleTime: Infinity,
    gcTime: Infinity,
    retry: 1,
  })

export const useMediaAssets = (params: MediaAssetListSearch, enabled: boolean = true) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MEDIA_LIBRARY_QUERY_KEY, orgId, 'assets', params],
    queryFn: () => getMediaAssetList(params),
    enabled: enabled && orgId !== null,
  })
}

export const useUploadMediaAssets = () => {
  const queryClient = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: uploadMediaAssets,
    onSuccess: (result) => {
      // 逐文件上报失败:上传是批量 best-effort,部分失败不能静默
      result.items.forEach((item) => {
        if (item.error) toast.error(item.error)
      })
      void queryClient.invalidateQueries({ queryKey: [MEDIA_LIBRARY_QUERY_KEY, orgId] })
    },
    onError: (error) => {
      console.warn('[media-library] upload failed:', error)
      toast.error(error instanceof Error && error.message ? error.message : '素材上传失败')
    },
  })
}
