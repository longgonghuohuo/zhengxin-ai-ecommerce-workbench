import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  createMessageAnnotation,
  deleteMessageAnnotation,
  getAnnotationSessionContext,
  getOwnMessageAnnotations,
  updateMessageAnnotation,
} from '../api'

export const annotationMessageKey = (sessionID: string, messageID: string) =>
  ['annotation-agent', 'message', sessionID, messageID] as const

export const useAnnotationSessionContext = (sessionID: string, enabled: boolean) =>
  useQuery({
    queryKey: ['annotation-agent', 'session', sessionID],
    queryFn: () => getAnnotationSessionContext(sessionID),
    enabled: enabled && Boolean(sessionID),
    staleTime: Number.POSITIVE_INFINITY,
    retry: false,
  })

export const useOwnMessageAnnotations = (sessionID: string, messageID: string, enabled: boolean) =>
  useQuery({
    queryKey: annotationMessageKey(sessionID, messageID),
    queryFn: () => getOwnMessageAnnotations(sessionID, messageID),
    enabled: enabled && Boolean(sessionID && messageID),
  })

export const useCreateMessageAnnotation = (sessionID: string, messageID: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createMessageAnnotation,
    onSuccess: () => {
      toast.success('批注已保存')
      queryClient.invalidateQueries({ queryKey: annotationMessageKey(sessionID, messageID) })
      queryClient.invalidateQueries({ queryKey: ['annotation-agent', 'workspace', 'feedback'] })
    },
    onError: (error) => {
      console.warn('[annotation-agent] create annotation rejected:', error)
      toast.error(error instanceof Error ? error.message : '保存批注失败')
    },
  })
}

export const useDeleteMessageAnnotation = (sessionID: string, messageID: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deleteMessageAnnotation,
    onSuccess: () => {
      toast.success('批注已删除')
      queryClient.invalidateQueries({ queryKey: annotationMessageKey(sessionID, messageID) })
      queryClient.invalidateQueries({ queryKey: ['annotation-agent', 'workspace', 'feedback'] })
    },
    onError: (error) => {
      console.warn('[annotation-agent] delete annotation rejected:', error)
      toast.error(error instanceof Error ? error.message : '删除批注失败')
    },
  })
}

export const useUpdateMessageAnnotation = (sessionID: string, messageID: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: updateMessageAnnotation,
    onSuccess: () => {
      toast.success('批注已更新')
      queryClient.invalidateQueries({ queryKey: annotationMessageKey(sessionID, messageID) })
      queryClient.invalidateQueries({ queryKey: ['annotation-agent', 'workspace', 'feedback'] })
    },
    onError: (error) => {
      console.warn('[annotation-agent] update annotation rejected:', error)
      toast.error(error instanceof Error ? error.message : '更新批注失败')
    },
  })
}
