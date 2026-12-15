import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  createAiImage,
  batchCreateAiImage,
  getAiImageList,
  getAiImage,
  deleteAiImage,
  deleteFailedAiImages,
  batchDeleteAiImages,
  getSupportedModels,
} from '../api'
import type { CreateAiImageRequest, AiImageSearch, BatchCreateAiImageRequest } from '../types'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

export const useAiImages = (params: AiImageSearch) => {
  return useQuery({
    queryKey: ['ai-images', params],
    queryFn: () => getAiImageList(params),
    // 有任务在排队/生成中时自动轮询：一个列表请求即可覆盖所有并发任务，无需逐个轮询
    refetchInterval: (query) => {
      const list = query.state.data?.list ?? []
      return list.some((i) => i.status === 'pending' || i.status === 'processing') ? 2500 : false
    },
  })
}

export const useAiImage = (id: number) => {
  return useQuery({
    queryKey: ['ai-image', id],
    queryFn: () => getAiImage(id),
    enabled: !!id,
  })
}

export const useSupportedModels = () => {
  return useQuery({
    queryKey: ['ai-image-models'],
    queryFn: getSupportedModels,
  })
}

export const useCreateAiImage = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateAiImageRequest) => createAiImage(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
      // 固定 toast id：一次生成 N 张会触发 N 次 mutate，复用同一条 toast 而非堆叠 N 条
      toast.success('图片生成任务已创建，请稍候...', { id: 'ai-image-create' })
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '创建失败'), { id: 'ai-image-create' })
    },
  })
}

export const useDeleteAiImage = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => deleteAiImage(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
      toast.success('删除成功')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '删除失败'))
    },
  })
}

export const useDeleteFailedAiImages = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: () => deleteFailedAiImages(),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
      toast.success(`已清除 ${res?.deleted ?? 0} 条失败记录`)
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '清除失败'))
    },
  })
}

export const useBatchDeleteAiImages = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (ids: number[]) => batchDeleteAiImages(ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '批量删除失败'))
    },
  })
}

export const useBatchCreateAiImage = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: BatchCreateAiImageRequest) => batchCreateAiImage(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
      toast.success('批量生成任务已创建')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '批量创建失败'))
    },
  })
}
