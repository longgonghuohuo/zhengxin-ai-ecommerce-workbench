import { useQuery } from '@tanstack/react-query'
import { getAuthorityList } from '../api'
import type { Authority } from '../types'
import type { CascaderOption } from '@/components/ui/cascader'

/**
 * 角色权限查询键
 */
export const authorityQueryKeys = {
  all: ['authorities'] as const,
  list: () => [...authorityQueryKeys.all, 'list'] as const,
  flat: () => [...authorityQueryKeys.all, 'flat'] as const,
  cascader: () => [...authorityQueryKeys.all, 'cascader'] as const,
}

/**
 * 扁平化角色数据，将层级结构转换为平铺列表
 */
const flattenAuthorities = (authorities: Authority[]): Authority[] => {
  const result: Authority[] = []

  const flatten = (auths: Authority[], level = 0) => {
    auths.forEach((auth) => {
      // 添加当前角色，可以根据层级添加缩进标识
      result.push({
        ...auth,
        authorityName:
          level > 0 ? `${'  '.repeat(level)}${auth.authorityName}` : auth.authorityName,
      })

      // 递归处理子角色
      if (auth.children && auth.children.length > 0) {
        flatten(auth.children, level + 1)
      }
    })
  }

  flatten(authorities)
  return result
}

/**
 * 将角色数据转换为级联选择器格式
 * 修复：确保所有层级的角色都可以被选择，不仅仅是叶子节点
 */
const convertToCascaderOptions = (authorities: Authority[]): CascaderOption[] => {
  return authorities.map((auth) => {
    const option: CascaderOption = {
      value: auth.authorityId,
      label: auth.authorityName,
      // 即使有子节点，当前节点也应该是可选择的
      children:
        auth.children && auth.children.length > 0
          ? convertToCascaderOptions(auth.children)
          : undefined,
    }

    return option
  })
}

/**
 * 扁平化所有角色为简单的选项列表（用于多选组件）
 */
const convertToFlatOptions = (authorities: Authority[]): CascaderOption[] => {
  const flatOptions: CascaderOption[] = []

  const flatten = (auths: Authority[], level = 0) => {
    auths.forEach((auth) => {
      // 添加当前角色，根据层级添加缩进标识
      flatOptions.push({
        value: auth.authorityId,
        label: level > 0 ? `${'  '.repeat(level)}${auth.authorityName}` : auth.authorityName,
      })

      // 递归处理子角色
      if (auth.children && auth.children.length > 0) {
        flatten(auth.children, level + 1)
      }
    })
  }

  flatten(authorities)
  return flatOptions
}

/**
 * 获取角色权限列表（扁平化）
 */
export const useAuthorityList = () => {
  return useQuery({
    queryKey: authorityQueryKeys.flat(),
    queryFn: async () => {
      const response = await getAuthorityList()
      // 处理API响应：如果response直接是数组，使用response；如果是PageResult格式，使用response.list
      const authorities = Array.isArray(response) ? response : response.list || []
      return flattenAuthorities(authorities)
    },
    staleTime: 5 * 60 * 1000, // 5分钟内数据不过期
    gcTime: 10 * 60 * 1000, // 10分钟后清理缓存
  })
}

/**
 * 获取角色权限列表（级联选择器格式）
 */
export const useAuthorityCascaderOptions = () => {
  return useQuery({
    queryKey: authorityQueryKeys.cascader(),
    queryFn: async () => {
      const response = await getAuthorityList()
      // 处理API响应：如果response直接是数组，使用response；如果是PageResult格式，使用response.list
      const authorities = Array.isArray(response) ? response : response.list || []
      return convertToCascaderOptions(authorities)
    },
    staleTime: 5 * 60 * 1000, // 5分钟内数据不过期
    gcTime: 10 * 60 * 1000, // 10分钟后清理缓存
  })
}

/**
 * 获取角色权限列表（扁平化选项格式，适用于多选组件）
 */
export const useAuthorityFlatOptions = () => {
  return useQuery({
    queryKey: [...authorityQueryKeys.all, 'flat-options'],
    queryFn: async () => {
      const response = await getAuthorityList()
      // 处理API响应：如果response直接是数组，使用response；如果是PageResult格式，使用response.list
      const authorities = Array.isArray(response) ? response : response.list || []
      return convertToFlatOptions(authorities)
    },
    staleTime: 5 * 60 * 1000, // 5分钟内数据不过期
    gcTime: 10 * 60 * 1000, // 10分钟后清理缓存
  })
}

/**
 * 获取原始角色权限数据（保持层级结构）
 */
export const useAuthorityRawData = () => {
  return useQuery({
    queryKey: authorityQueryKeys.list(),
    queryFn: async () => {
      const response = await getAuthorityList()
      // 处理API响应：如果response直接是数组，使用response；如果是PageResult格式，使用response.list
      return Array.isArray(response) ? response : response.list || []
    },
    staleTime: 5 * 60 * 1000, // 5分钟内数据不过期
    gcTime: 10 * 60 * 1000, // 10分钟后清理缓存
  })
}
