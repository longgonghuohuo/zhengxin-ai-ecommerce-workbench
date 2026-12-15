import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  getMcpServerList,
  getMcpServer,
  getAllMCPType,
  createMcpServer,
  updateMcpServer,
  deleteMcpServer,
  deleteMcpServerByIds,
  refreshMcpServer
} from '../api'
import type {
  McpServer,
  McpServerSearchParams,
  CreateMcpServerRequest,
  UpdateMcpServerRequest,
} from '../types'

// ==================== 查询键管理 ====================

export const mcpQueryKeys = {
  all: ['mcp'] as const,
  servers: () => [...mcpQueryKeys.all, 'servers'] as const,
  serverList: (params: McpServerSearchParams) =>
    [...mcpQueryKeys.servers(), 'list', params] as const,
  serverDetail: (id: number) => [...mcpQueryKeys.servers(), 'detail', id] as const,
  types: () => [...mcpQueryKeys.all, 'types'] as const,
}

// ==================== MCP服务器相关Hooks ====================

/**
 * 获取MCP服务器列表
 */
export function useMcpServerList(params: McpServerSearchParams) {
  return useQuery({
    queryKey: mcpQueryKeys.serverList(params),
    queryFn: () => getMcpServerList(params),
    staleTime: 5 * 60 * 1000, // 5分钟
    gcTime: 10 * 60 * 1000, // 10分钟
  })
}

/**
 * 获取MCP服务器详情
 */
export function useMcpServerDetail(id: number, enabled = true) {
  return useQuery({
    queryKey: mcpQueryKeys.serverDetail(id),
    queryFn: () => getMcpServer(id),
    enabled: enabled && !!id,
    staleTime: 5 * 60 * 1000,
  })
}

/**
 * 获取所有MCP类型
 */
export function useMcpTypes() {
  return useQuery({
    queryKey: mcpQueryKeys.types(),
    queryFn: () => getAllMCPType(),
    staleTime: 30 * 60 * 1000, // 30分钟
    gcTime: 60 * 60 * 1000, // 1小时
  })
}

/**
 * 创建MCP服务器
 */
export function useCreateMcpServer() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: CreateMcpServerRequest) => createMcpServer(data),
    onSuccess: () => {
      toast.success('创建成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.servers() })
      // 刷新类型列表，因为可能创建了新的自定义类型
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.types() })
    },
    onError: (error: any) => {
      toast.error(error.message || '创建失败')
    },
  })
}

/**
 * 更新MCP服务器
 */
export function useUpdateMcpServer() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: UpdateMcpServerRequest) => updateMcpServer(data),
    onSuccess: (_, variables) => {
      toast.success('更新成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.servers() })
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.serverDetail(variables.id) })
      // 刷新类型列表，因为可能更新了类型
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.types() })
    },
    onError: (error: any) => {
      toast.error(error.message || '更新失败')
    },
  })
}

/**
 * 删除MCP服务器
 */
export function useDeleteMcpServer() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => deleteMcpServer(id),
    onSuccess: () => {
      toast.success('删除成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.servers() })
      // 刷新类型列表，因为删除服务器可能导致某些类型不再存在
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.types() })
    },
    onError: (error: any) => {
      toast.error(error.message || '删除失败')
    },
  })
}

/**
 * 批量删除MCP服务器
 */
export function useDeleteMcpServerByIds() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (ids: number[]) => deleteMcpServerByIds(ids),
    onSuccess: () => {
      toast.success('批量删除成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.servers() })
      // 刷新类型列表，因为批量删除服务器可能导致某些类型不再存在
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.types() })
    },
    onError: (error: any) => {
      toast.error(error.message || '批量删除失败')
    },
  })
}

/**
 * 刷新MCP服务器
 */
export function useRefreshMcpServer() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => refreshMcpServer(id),
    onSuccess: (_, variables) => {
      toast.success('刷新成功')
      // 使相关查询失效
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.servers() })
      queryClient.invalidateQueries({ queryKey: mcpQueryKeys.serverDetail(variables) })
    },
    onError: (error: any) => {
      toast.error(error.message || '刷新失败')
    },
  })
}