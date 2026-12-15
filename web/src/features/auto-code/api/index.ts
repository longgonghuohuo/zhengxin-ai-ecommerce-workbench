import service from '@/lib/axios'
import type {
  AutoCodePackage,
  CreatePackageRequest,
  DeletePackageRequest,
  CommonResponse,
} from '../types'

const API_PREFIX = '/autoCode'

/**
 * @description 创建模板包
 * @param {CreatePackageRequest} data - 模板包信息
 */
export const createPackage = async (data: CreatePackageRequest): Promise<CommonResponse> => {
  return service.post(`${API_PREFIX}/createPackage`, data)
}

/**
 * @description 获取所有模板包列表
 */
export const getPackageList = async (): Promise<AutoCodePackage[]> => {
  const response: { pkgs: AutoCodePackage[] } = await service.post(`${API_PREFIX}/getPackage`)
  return response.pkgs
}

/**
 * @description 删除模板包
 * @param {DeletePackageRequest} data - 包含要删除的包ID
 */
export const deletePackage = async (data: DeletePackageRequest): Promise<CommonResponse> => {
  return service.post(`${API_PREFIX}/delPackage`, data)
}

/**
 * @description 获取模板文件列表
 */
export const getTemplates = async (): Promise<string[]> => {
  return service.get(`${API_PREFIX}/getTemplates`)
}
