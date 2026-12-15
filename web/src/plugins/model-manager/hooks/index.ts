import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  getModelManagerList,
  findModelManager,
  getModelManagerPublic,
  createModelManager,
  updateModelManager,
  deleteModelManager,
  deleteModelManagerByIds
} from '../api'
import type {
  ModelManager,
  ModelManagerSearchParams,
  CreateModelManagerRequest,
  UpdateModelManagerRequest
} from '../types'

// ==================== 查询键管理 ====================

export const modelManagerQueryKeys = {
  all: ['model-manager'] as const,
  models: () => [...modelManagerQueryKeys.all, 'models'] as const,
  modelList: (params: ModelManagerSearchParams) => [...modelManagerQueryKeys.models(), 'list', params] as const,
  modelDetail: (id: number) => [...modelManagerQueryKeys.models(), 'detail', id] as const,
  publicModels: (params: ModelManagerSearchParams) => [...modelManagerQueryKeys.all, 'public', params] as const
}

// ==================== 模型管理相关Hooks ====================

/**
 * 获取模型管理列表
 */
export function useModelManagerList(params: ModelManagerSearchParams) {
  return useQuery({
    queryKey: modelManagerQueryKeys.modelList(params),
    queryFn: () => getModelManagerList(params),
    staleTime: 5 * 60 * 1000, // 5分钟
    gcTime: 10 * 60 * 1000 // 10分钟
  })
}

/**
 * 获取模型管理详情
 */
export function useModelManagerDetail(id: number, enabled = true) {
  return useQuery({
    queryKey: modelManagerQueryKeys.modelDetail(id),
    queryFn: () => findModelManager(id),
    enabled: enabled && !!id,
    staleTime: 5 * 60 * 1000
  })
}

/**
 * 获取公开的模型管理列表（无需鉴权）
 */
export function usePublicModelManagerList(params: ModelManagerSearchParams) {
  return useQuery({
    queryKey: modelManagerQueryKeys.publicModels(params),
    queryFn: () => getModelManagerPublic(params),
    staleTime: 10 * 60 * 1000, // 10分钟
    gcTime: 30 * 60 * 1000 // 30分钟
  })
}

/**
 * 创建模型管理
 */
export function useCreateModelManager() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateModelManagerRequest) => createModelManager(data),
    onSuccess: () => {
      toast.success('创建成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.models() })
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.all })
    },
    onError: (error: any) => {
      toast.error(error.message || '创建失败')
    }
  })
}

/**
 * 更新模型管理
 */
export function useUpdateModelManager() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: UpdateModelManagerRequest) => updateModelManager(data),
    onSuccess: (_, variables) => {
      toast.success('更新成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.models() })
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.modelDetail(variables.ID) })
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.all })
    },
    onError: (error: any) => {
      toast.error(error.message || '更新失败')
    }
  })
}

/**
 * 删除模型管理
 */
export function useDeleteModelManager() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => deleteModelManager(id),
    onSuccess: () => {
      toast.success('删除成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.models() })
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.all })
    },
    onError: (error: any) => {
      toast.error(error.message || '删除失败')
    }
  })
}

/**
 * 批量删除模型管理
 */
export function useDeleteModelManagerByIds() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (ids: number[]) => deleteModelManagerByIds(ids),
    onSuccess: () => {
      toast.success('批量删除成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.models() })
      queryClient.invalidateQueries({ queryKey: modelManagerQueryKeys.all })
    },
    onError: (error: any) => {
      toast.error(error.message || '批量删除失败')
    }
  })
}
