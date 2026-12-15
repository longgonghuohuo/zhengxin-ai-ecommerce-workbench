import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { createSubject, updateSubject, deleteSubject, listSubject } from '../api'
import type { CreateSubjectRequest, UpdateSubjectRequest, SubjectSearch } from '../types'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

export const useSubjects = (params: SubjectSearch) => {
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  return useQuery({
    queryKey: ['aig-subjects', ownerKey, params],
    queryFn: () => listSubject(params),
  })
}

export const useCreateSubject = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateSubjectRequest) => createSubject(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-subjects'] })
      toast.success('主体已创建')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '创建失败'))
    },
  })
}

export const useUpdateSubject = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: UpdateSubjectRequest) => updateSubject(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-subjects'] })
      toast.success('主体已保存')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '保存失败'))
    },
  })
}

export const useDeleteSubject = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => deleteSubject(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-subjects'] })
      toast.success('主体已删除')
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '删除失败'))
    },
  })
}
