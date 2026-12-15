import service, { type CustomAxiosRequestConfig } from '@/lib/axios'
import type {
  WorkspaceRoleTask,
  WorkspaceRoleTaskInput,
  WorkspaceRoleTaskSearch,
  WorkspaceToday,
} from '../types'

const PREFIX = '/enterpriseWorkspace'

/** 首页区块读取失败由页面自行降级展示，不弹全局 toast、不触发全局 loading。 */
const SILENT: CustomAxiosRequestConfig = {
  donNotShowError: true,
  donNotShowLoading: true,
}

/** 当前用户角色的今日工作（模板 + 推导状态） */
export const getWorkspaceToday = async (): Promise<WorkspaceToday> => {
  const today: WorkspaceToday = await service.get(`${PREFIX}/getWorkspaceToday`, { ...SILENT })
  return { ...today, items: today?.items ?? [] }
}

/** 岗位工作模板列表（管理员） */
export const getWorkspaceRoleTaskList = async (
  params: WorkspaceRoleTaskSearch = {}
): Promise<WorkspaceRoleTask[]> => {
  const list: WorkspaceRoleTask[] = await service.get(`${PREFIX}/getWorkspaceRoleTaskList`, {
    params,
  })
  return list ?? []
}

export const createWorkspaceRoleTask = async (
  data: WorkspaceRoleTaskInput
): Promise<WorkspaceRoleTask> => service.post(`${PREFIX}/createWorkspaceRoleTask`, data)

export const updateWorkspaceRoleTask = async (
  data: WorkspaceRoleTaskInput & { ID: number }
): Promise<WorkspaceRoleTask> => service.put(`${PREFIX}/updateWorkspaceRoleTask`, data)

export const deleteWorkspaceRoleTask = async (id: number): Promise<void> =>
  service.delete(`${PREFIX}/deleteWorkspaceRoleTask`, { params: { id } })
