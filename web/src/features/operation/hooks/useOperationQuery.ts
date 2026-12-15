import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import * as operationService from '../api'
import type {
  OperationRecordSearchParams,
  DeleteOperationRecordRequest,
  DeleteOperationRecordByIdsRequest,
} from '../types'

// 查询键
export const operationKeys = {
  all: ['operation'] as const,
  lists: () => [...operationKeys.all, 'list'] as const,
  list: (params: OperationRecordSearchParams) => [...operationKeys.lists(), params] as const,
  details: () => [...operationKeys.all, 'detail'] as const,
  detail: (id: number) => [...operationKeys.details(), id] as const,
}

// 获取操作记录列表
export const useOperationRecordList = (params: OperationRecordSearchParams) => {
  return useQuery({
    queryKey: operationKeys.list(params),
    queryFn: () => operationService.getOperationRecordList(params),
    staleTime: 5 * 60 * 1000, // 5分钟
  })
}

// 获取操作记录详情
export const useOperationRecord = (id: number) => {
  return useQuery({
    queryKey: operationKeys.detail(id),
    queryFn: () => operationService.getOperationRecord({ ID: id }),
    enabled: !!id,
  })
}

// 删除操作记录
export const useDeleteOperationRecord = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: DeleteOperationRecordRequest) =>
      operationService.deleteOperationRecord(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: operationKeys.lists() })
      toast.success('删除操作记录成功')
    },
    onError: (error: any) => {
      toast.error(error?.message || '删除操作记录失败')
    },
  })
}

// 批量删除操作记录
export const useDeleteOperationRecordByIds = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: DeleteOperationRecordByIdsRequest) =>
      operationService.deleteOperationRecordByIds(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: operationKeys.lists() })
      toast.success('批量删除操作记录成功')
    },
    onError: (error: any) => {
      toast.error(error?.message || '批量删除操作记录失败')
    },
  })
}
