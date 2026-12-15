import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  createAiVideo,
  getAiVideoList,
  getAiVideo,
  deleteAiVideo,
  deleteFailedAiVideos,
  batchDeleteAiVideos,
  getSupportedVideoModels,
} from '../api/ai-video'
import type { CreateAiVideoRequest, AiVideoSearch } from '../types'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

export const useAiVideos = (params: AiVideoSearch) => {
  return useQuery({
    queryKey: ['ai-videos', params],
    queryFn: () => getAiVideoList(params),
    // 有任务在排队/生成中时自动轮询：一个列表请求覆盖所有并发任务，无需逐个轮询
    refetchInterval: (query) => {
      const list = query.state.data?.list ?? []
      return list.some((i) => i.status === 'pending' || i.status === 'processing') ? 3000 : false
    },
  })
}

export const useBatchDeleteAiVideos = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (ids: number[]) => batchDeleteAiVideos(ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-videos'] })
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '批量删除失败'))
    },
  })
}

export const useDeleteFailedAiVideos = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: () => deleteFailedAiVideos(),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['ai-videos'] })
      toast.success(`已清除 ${res?.deleted ?? 0} 条失败记录`)
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '清除失败'))
    },
  })
}

export const useAiVideo = (id: number) => {
  return useQuery({
    queryKey: ['ai-video', id],
    queryFn: () => getAiVideo(id),
    enabled: !!id,
  })
}

export const useSupportedVideoModels = () => {
  return useQuery({
    queryKey: ['ai-video-models'],
    queryFn: getSupportedVideoModels,
  })
}

export const useCreateAiVideo = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateAiVideoRequest) => createAiVideo(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-videos'] })
      toast.success('视频生成任务已创建，请稍候...')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '创建失败'))
    },
  })
}

export const useDeleteAiVideo = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => deleteAiVideo(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai-videos'] })
      toast.success('删除成功')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '删除失败'))
    },
  })
}
