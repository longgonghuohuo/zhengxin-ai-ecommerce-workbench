import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createSchemePlan,
  deleteSchemePlan,
  generateSchemes,
  getSchemePlan,
  getSchemePlanList,
  getSchemeScenes,
  previewAssembledPrompt,
  updateScheme,
} from '../api'
import type {
  AssemblePromptRequest,
  CreateSchemePlanRequest,
  GenerateSchemesRequest,
  SchemePlanSearch,
  UpdateSchemeRequest,
} from '../types'

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  return fallback
}

export const useSchemeScenes = () => {
  return useQuery({
    queryKey: ['aig-scheme-scenes'],
    queryFn: getSchemeScenes,
    staleTime: 30 * 60 * 1000,
  })
}

export const useSchemePlans = (params: SchemePlanSearch) => {
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  return useQuery({
    queryKey: ['aig-scheme-plans', ownerKey, params],
    queryFn: () => getSchemePlanList(params),
  })
}

/**
 * 单个策划批次。策划与生图都是异步的，这里在「策划中 / 有方案正在生图」时自动轮询，
 * 落到终态后停轮询——后端 findSchemePlan 会顺带把生图结果回写到方案卡。
 */
export const useSchemePlan = (id?: number) => {
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  return useQuery({
    queryKey: ['aig-scheme-plan', ownerKey, id],
    queryFn: () => getSchemePlan(id as number),
    enabled: Boolean(id),
    refetchInterval: (query) => {
      const plan = query.state.data
      if (!plan) return 3000
      if (plan.status === 'planning') return 3000
      const busy = (plan.schemes || []).some((item) => item.status === 'generating')
      return busy ? 4000 : false
    },
  })
}

export const useCreateSchemePlan = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateSchemePlanRequest) => createSchemePlan(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-scheme-plans'] })
      toast.success('策划已提交，正在生成方案')
    },
    onError: (error) => toast.error(getErrorMessage(error, '发起策划失败')),
  })
}

export const useDeleteSchemePlan = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deleteSchemePlan(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-scheme-plans'] })
      toast.success('已删除')
    },
    onError: (error) => toast.error(getErrorMessage(error, '删除失败')),
  })
}

export const useUpdateScheme = (planId?: number) => {
  const queryClient = useQueryClient()
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  return useMutation({
    mutationFn: (data: UpdateSchemeRequest) => updateScheme(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['aig-scheme-plan', ownerKey, planId] })
      toast.success('方案已更新')
    },
    onError: (error) => toast.error(getErrorMessage(error, '更新失败')),
  })
}

export const useGenerateSchemes = (planId?: number) => {
  const queryClient = useQueryClient()
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  return useMutation({
    mutationFn: (data: GenerateSchemesRequest) => generateSchemes(data),
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: ['aig-scheme-plan', ownerKey, planId] })
      toast.success(`已提交 ${result.submitted} 条方案生图`)
    },
    onError: (error) => toast.error(getErrorMessage(error, '提交生图失败')),
  })
}

/**
 * 预览最终喂给生图模型的提示词。
 * 模板 + 占位符 + 素材角色块是后端拼的，前端只看得到片段；
 * 没有这个入口，用户改了变量或换了素材顺序都无从确认结果对不对。
 */
export const usePreviewAssembledPrompt = () => {
  return useMutation({
    mutationFn: (data: AssemblePromptRequest) => previewAssembledPrompt(data),
    onError: (error) => toast.error(getErrorMessage(error, '生成预览失败')),
  })
}
