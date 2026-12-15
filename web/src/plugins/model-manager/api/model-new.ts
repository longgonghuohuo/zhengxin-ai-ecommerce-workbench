import service from '@/lib/axios'
import type { PageResult } from '@/types/api'
import type {
  Model,
  CreateModelRequest,
  UpdateModelRequest,
  ModelSearchParams,
  AllModelInfo,
} from '../types'

/**
 * 创建模型
 */
export const createModel = async (data: CreateModelRequest): Promise<Model> => {
  return service({
    url: '/MM/model/create',
    method: 'post',
    data,
  })
}

/**
 * 更新模型
 */
export const updateModel = async (data: UpdateModelRequest): Promise<Model> => {
  return service({
    url: '/MM/model/update',
    method: 'put',
    data,
  })
}

/**
 * 删除模型
 */
export const deleteModel = async (id: number): Promise<void> => {
  return service({
    url: '/MM/model/delete',
    method: 'delete',
    params: { id },
  })
}

/**
 * 按服务商+模型类型批量启停（模态相互独立）。
 * 关闭「图片」不会动到该服务商的「文本/视频」等其它模态。
 */
export const setModelTypeStatus = async (
  providerId: number,
  modelType: string,
  status: boolean
): Promise<void> => {
  return service({
    url: '/MM/model/setTypeStatus',
    method: 'put',
    data: { providerId, modelType, status },
  })
}

/** 在线测试单个模型是否可用 */
export interface TestModelResult {
  success: boolean
  latency: number
  error: string
  model: string
}

export const testModel = async (id: number): Promise<TestModelResult> => {
  return service({
    url: '/MM/model/test',
    method: 'get',
    params: { id },
  })
}

/**
 * 分页获取模型列表
 */
export const getModelList = async (params: ModelSearchParams): Promise<PageResult<Model>> => {
  return service({
    url: '/MM/model/list',
    method: 'get',
    params,
  })
}

/**
 * 获取所有启用的模型 (公开接口)
 */
export const getAllModels = async (modelType?: string): Promise<AllModelInfo[]> => {
  return service({
    url: '/MM/model/all',
    method: 'get',
    params: modelType ? { modelType } : undefined,
  })
}
