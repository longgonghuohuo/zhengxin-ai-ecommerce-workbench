import service from '@/lib/axios'
import type { PageResult } from '@/types/api'
import type {
  ExportTemplate,
  GetExportTemplateListRequest,
  DeleteExportTemplateRequest,
  DeleteExportTemplateByIdsRequest,
  ExportExcelRequest,
  ExportTemplateRequest,
} from '../types'

const API_PREFIX = '/sysExportTemplate'

/**
 * @description 分页获取导出模板列表
 */
export const getSysExportTemplateList = async (
  params: GetExportTemplateListRequest
): Promise<PageResult<ExportTemplate>> => {
  return service.get(`${API_PREFIX}/getSysExportTemplateList`, { params })
}

/**
 * @description 用ID查询导出模板
 */
export const findSysExportTemplate = async (params: { ID: number }): Promise<ExportTemplate> => {
  return service.get(`${API_PREFIX}/findSysExportTemplate`, { params })
}

/**
 * @description 创建导出模板
 */
export const createSysExportTemplate = async (data: ExportTemplate): Promise<ExportTemplate> => {
  return service.post(`${API_PREFIX}/createSysExportTemplate`, data)
}

/**
 * @description 更新导出模板
 */
export const updateSysExportTemplate = async (data: ExportTemplate): Promise<ExportTemplate> => {
  return service.put(`${API_PREFIX}/updateSysExportTemplate`, data)
}

/**
 * @description 删除导出模板
 */
export const deleteSysExportTemplate = async (data: DeleteExportTemplateRequest): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysExportTemplate`, { data })
}

/**
 * @description 批量删除导出模板
 */
export const deleteSysExportTemplateByIds = async (
  data: DeleteExportTemplateByIdsRequest
): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysExportTemplateByIds`, { data })
}

/**
 * @description 导出Excel
 */
export const exportExcel = async (params: ExportExcelRequest) => {
  return service.get(`${API_PREFIX}/exportExcel`, {
    params,
    responseType: 'blob', // 用于文件下载
  })
}

/**
 * @description 导出模板
 */
export const exportTemplate = async (params: ExportTemplateRequest) => {
  return service.get(`${API_PREFIX}/exportTemplate`, {
    params,
    responseType: 'blob', // 用于文件下载
  })
}
