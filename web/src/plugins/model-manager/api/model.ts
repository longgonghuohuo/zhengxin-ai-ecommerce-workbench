import service from "@/lib/axios";
import type { PageResult } from '@/types/api';
import type {
  ModelManager,
  ModelManagerSearchParams,
  CreateModelManagerRequest,
  UpdateModelManagerRequest,
} from '../types';

// ==================== 模型管理API ====================

/**
 * 创建模型管理
 */
export const createModelManager = async (data: CreateModelManagerRequest): Promise<ModelManager> => {
  return service({
    url: "/MM/createModelManager",
    method: "post",
    data,
  });
};

/**
 * 删除模型管理
 */
export const deleteModelManager = async (id: number): Promise<void> => {
  return service({
    url: "/MM/deleteModelManager",
    method: "delete",
    params: { ID: id },
  });
};

/**
 * 批量删除模型管理
 */
export const deleteModelManagerByIds = async (ids: number[]): Promise<void> => {
  return service({
    url: "/MM/deleteModelManagerByIds",
    method: "delete",
    params: { IDs: ids },
  });
};

/**
 * 更新模型管理
 */
export const updateModelManager = async (data: UpdateModelManagerRequest): Promise<ModelManager> => {
  return service({
    url: "/MM/updateModelManager",
    method: "put",
    data,
  });
};

/**
 * 根据ID查询模型管理
 */
export const findModelManager = async (id: number): Promise<ModelManager> => {
  return service({
    url: "/MM/findModelManager",
    method: "get",
    params: { ID: id },
  });
};

/**
 * 分页获取模型管理列表
 */
export const getModelManagerList = async (params: ModelManagerSearchParams): Promise<PageResult<ModelManager>> => {
  return service({
    url: "/MM/getModelManagerList",
    method: "get",
    params,
  });
};

/**
 * 获取公开的模型管理列表（无需鉴权）
 */
export const getModelManagerPublic = async (params: ModelManagerSearchParams): Promise<PageResult<ModelManager>> => {
  return service({
    url: "/MM/getModelManagerPublic",
    method: "get",
    params,
  });
};