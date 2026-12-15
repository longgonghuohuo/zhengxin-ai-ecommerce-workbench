import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import * as userAPI from '../api'
import type {
  NuwaUser,
  NuwaUserRequest,
  NuwaUserListParams,
  SetUserAuthorityRequest,
  SetUserAuthoritiesRequest,
  ResetPasswordRequest,
} from '../types'
import type { ApiError } from '@/types/error'

// 查询键工厂函数
export const userQueryKeys = {
  all: ['users'] as const,
  lists: () => [...userQueryKeys.all, 'list'] as const,
  list: (params: NuwaUserListParams) => [...userQueryKeys.lists(), params] as const,
  details: () => [...userQueryKeys.all, 'detail'] as const,
  detail: (id: number) => [...userQueryKeys.details(), id] as const,
  current: () => [...userQueryKeys.all, 'current'] as const,
}

// 获取用户列表
export const useUserList = (params: NuwaUserListParams) => {
  return useQuery({
    queryKey: userQueryKeys.list(params),
    queryFn: async () => {
      return await userAPI.getUserList(params) // axios拦截器已自动解包响应
    },
    retry: 2,
    staleTime: 30000,
  })
}

// 创建用户
export const useCreateUser = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: NuwaUserRequest) => userAPI.registerUser(data),
    onSuccess: () => {
      // 使列表缓存失效
      queryClient.invalidateQueries({ queryKey: userQueryKeys.lists() })
      toast.success('用户创建成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '创建用户失败')
    },
  })
}

// 更新用户
export const useUpdateUser = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: NuwaUserRequest) => userAPI.updateUserInfo(data),
    onSuccess: (_, variables) => {
      // 使列表缓存失效
      queryClient.invalidateQueries({ queryKey: userQueryKeys.lists() })
      // 如果有详情缓存，也使其失效
      if (variables.ID) {
        queryClient.invalidateQueries({ queryKey: userQueryKeys.detail(variables.ID) })
      }
      toast.success('用户更新成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '更新用户失败')
    },
  })
}

// 删除用户
export const useDeleteUser = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => userAPI.deleteUser(id),
    onSuccess: () => {
      // 使列表缓存失效
      queryClient.invalidateQueries({ queryKey: userQueryKeys.lists() })
      toast.success('用户删除成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '删除用户失败')
    },
  })
}

// 设置用户权限
export const useSetUserAuthority = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: SetUserAuthorityRequest) => userAPI.setUserAuthority(data),
    onSuccess: () => {
      // 使列表缓存失效
      queryClient.invalidateQueries({ queryKey: userQueryKeys.lists() })
      toast.success('权限设置成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '设置权限失败')
    },
  })
}

// 设置用户多权限
export const useSetUserAuthorities = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: SetUserAuthoritiesRequest) => userAPI.setUserAuthorities(data),
    onSuccess: () => {
      // 使列表缓存失效
      queryClient.invalidateQueries({ queryKey: userQueryKeys.lists() })
      toast.success('角色设置成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '设置角色失败')
    },
  })
}

// 重置密码
export const useResetPassword = () => {
  return useMutation({
    mutationFn: (data: ResetPasswordRequest) => userAPI.resetPassword(data),
    onSuccess: () => {
      toast.success('密码重置成功')
    },
    onError: (error: ApiError) => {
      toast.error(error.message || '重置密码失败')
    },
  })
}

// 获取当前用户信息
export const useCurrentUser = () => {
  return useQuery({
    queryKey: userQueryKeys.current(),
    queryFn: async () => {
      return await userAPI.getUserInfo() // axios拦截器已自动解包响应
    },
    staleTime: 5 * 60 * 1000, // 5分钟内不重新请求
  })
}
