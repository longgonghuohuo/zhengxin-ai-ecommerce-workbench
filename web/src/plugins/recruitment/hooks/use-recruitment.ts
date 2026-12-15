import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  createCandidateApplication,
  createRecruitmentJob,
  getCandidateTask,
  getRecruitmentWorkspace,
  saveCriterionEvidence,
  submitRecruitmentDecision,
  uploadCandidateContext,
} from '../api'

export const RECRUITMENT_QUERY_KEY = 'recruitment'

const errorMessage = (error: unknown, fallback: string) =>
  error instanceof Error ? error.message : fallback

export const useRecruitmentWorkspace = (jobId?: number) =>
  useQuery({
    queryKey: [RECRUITMENT_QUERY_KEY, 'workspace', jobId ?? 'all'],
    queryFn: () => getRecruitmentWorkspace(jobId),
  })

export const useCandidateTask = (id: number) =>
  useQuery({
    queryKey: [RECRUITMENT_QUERY_KEY, 'candidate-task', id],
    queryFn: () => getCandidateTask(id),
    enabled: id > 0,
  })

export const useCreateRecruitmentJob = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createRecruitmentJob,
    onSuccess: () => {
      toast.success('岗位主任务和标准 v1 已创建')
      queryClient.invalidateQueries({ queryKey: [RECRUITMENT_QUERY_KEY, 'workspace'] })
    },
    onError: (error) => toast.error(errorMessage(error, '创建岗位失败')),
  })
}

export const useCreateCandidateApplication = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createCandidateApplication,
    onSuccess: () => {
      toast.success('候选人任务已创建')
      queryClient.invalidateQueries({ queryKey: [RECRUITMENT_QUERY_KEY, 'workspace'] })
    },
    onError: (error) => toast.error(errorMessage(error, '创建候选人失败')),
  })
}

export const useSubmitRecruitmentDecision = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: submitRecruitmentDecision,
    onSuccess: (task) => {
      toast.success('内部决定已保存，未向候选人发送消息')
      queryClient.setQueryData(
        [RECRUITMENT_QUERY_KEY, 'candidate-task', task.application.ID],
        task
      )
      queryClient.invalidateQueries({ queryKey: [RECRUITMENT_QUERY_KEY, 'workspace'] })
    },
    onError: (error) => toast.error(errorMessage(error, '保存决定失败')),
  })
}

export const useSaveCriterionEvidence = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: saveCriterionEvidence,
    onSuccess: (task) => {
      toast.success('判断证据已保存')
      queryClient.setQueryData(
        [RECRUITMENT_QUERY_KEY, 'candidate-task', task.application.ID],
        task
      )
    },
    onError: (error) => toast.error(errorMessage(error, '保存判断证据失败')),
  })
}

export const useUploadCandidateContext = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: uploadCandidateContext,
    onSuccess: (asset) => {
      toast.success('候选人上下文已上传')
      queryClient.invalidateQueries({
        queryKey: [RECRUITMENT_QUERY_KEY, 'candidate-task', asset.applicationId],
      })
    },
    onError: (error) => toast.error(errorMessage(error, '上传材料失败')),
  })
}
