import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import * as systemParamService from '../api'
import type {
  SystemParamSearchParams,
  CreateSystemParamRequest,
  UpdateSystemParamRequest,
  DeleteSystemParamRequest,
  DeleteSystemParamByIdsRequest,
} from '../types'

// 查询键
export const systemParamKeys = {
  all: ['systemParam'] as const,
  lists: () => [...systemParamKeys.all, 'list'] as const,
  list: (params: SystemParamSearchParams) => [...systemParamKeys.lists(), params] as const,
  details: () => [...systemParamKeys.all, 'detail'] as const,
  detail: (id: number) => [...systemParamKeys.details(), id] as const,
}

// 获取系统参数列表
export const useSystemParamList = (params: SystemParamSearchParams) => {
  return useQuery({
    queryKey: systemParamKeys.list(params),
    queryFn: () => systemParamService.getSystemParamList(params),
    staleTime: 30000,
  })
}

// 获取系统参数详情
export const useSystemParam = (id: number) => {
  return useQuery({
    queryKey: systemParamKeys.detail(id),
    queryFn: () => systemParamService.getSystemParam({ ID: id }),
    enabled: !!id,
  })
}

// 创建系统参数
export const useCreateSystemParam = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateSystemParamRequest) => systemParamService.createSystemParam(data),
    onSuccess: () => {
      toast.success('创建参数成功')
      queryClient.invalidateQueries({ queryKey: systemParamKeys.lists() })
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.msg || '创建参数失败')
    },
  })
}

// 更新系统参数
export const useUpdateSystemParam = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: UpdateSystemParamRequest) => systemParamService.updateSystemParam(data),
    onSuccess: () => {
      toast.success('更新参数成功')
      queryClient.invalidateQueries({ queryKey: systemParamKeys.lists() })
      queryClient.invalidateQueries({ queryKey: systemParamKeys.details() })
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.msg || '更新参数失败')
    },
  })
}

// 删除系统参数
export const useDeleteSystemParam = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: DeleteSystemParamRequest) => systemParamService.deleteSystemParam(data),
    onSuccess: () => {
      toast.success('删除参数成功')
      queryClient.invalidateQueries({ queryKey: systemParamKeys.lists() })
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.msg || '删除参数失败')
    },
  })
}

// 批量删除系统参数
export const useDeleteSystemParamByIds = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: DeleteSystemParamByIdsRequest) =>
      systemParamService.deleteSystemParamByIds(data),
    onSuccess: () => {
      toast.success('批量删除参数成功')
      queryClient.invalidateQueries({ queryKey: systemParamKeys.lists() })
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.msg || '批量删除参数失败')
    },
  })
}
