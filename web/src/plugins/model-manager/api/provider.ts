import service from '@/lib/axios'
import type { PageResult } from '@/types/api'
import type {
  ModelProvider,
  CreateProviderRequest,
  UpdateProviderRequest,
  ProviderSearchParams,
  CheckProviderRequest,
  CheckProviderResponse,
  ProviderBalance,
} from '../types'

/**
 * 创建服务商
 */
export const createProvider = async (data: CreateProviderRequest): Promise<ModelProvider> => {
  return service({
    url: '/MM/provider/create',
    method: 'post',
    data,
  })
}

/**
 * 更新服务商
 */
export const updateProvider = async (data: UpdateProviderRequest): Promise<ModelProvider> => {
  return service({
    url: '/MM/provider/update',
    method: 'put',
    data,
  })
}

/**
 * 删除服务商
 */
export const deleteProvider = async (id: number): Promise<void> => {
  return service({
    url: '/MM/provider/delete',
    method: 'delete',
    params: { id },
  })
}

/**
 * 获取服务商详情
 */
export const findProvider = async (id: number): Promise<ModelProvider> => {
  return service({
    url: '/MM/provider/find',
    method: 'get',
    params: { id },
  })
}

/**
 * 分页获取服务商列表
 */
export const getProviderList = async (params: ProviderSearchParams): Promise<PageResult<ModelProvider>> => {
  return service({
    url: '/MM/provider/list',
    method: 'get',
    params,
  })
}

/**
 * 检测服务商连接
 */
export const checkProvider = async (data: CheckProviderRequest): Promise<CheckProviderResponse> => {
  return service({
    url: '/MM/provider/check',
    method: 'post',
    data,
  })
}

/**
 * 查询服务商账户余额（仅部分支持余额接口的服务商）
 */
export const getProviderBalance = async (id: number): Promise<ProviderBalance> => {
  return service({
    url: '/MM/provider/balance',
    method: 'get',
    params: { id },
  })
}
