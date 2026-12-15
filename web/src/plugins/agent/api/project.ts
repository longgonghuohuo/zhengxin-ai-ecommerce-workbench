import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  Project,
  ProjectMemory,
  CreateProjectRequest,
  UpdateProjectRequest,
  ProjectSearch,
  CreateProjectMemoryRequest,
  UpdateProjectMemoryRequest,
  ProjectMemorySearch,
  AgentSession,
} from '../types'

// ===== 项目 =====

export const createProject = async (data: CreateProjectRequest): Promise<Project> => {
  return service.post('/agent/createProject', data)
}

export const updateProject = async (data: UpdateProjectRequest): Promise<void> => {
  return service.put('/agent/updateProject', data)
}

export const deleteProject = async (uuid: string): Promise<void> => {
  return service.delete('/agent/deleteProject', { data: { uuid } })
}

export const getProjectById = async (uuid: string): Promise<Project> => {
  return service.get('/agent/getProjectById', { params: { uuid } })
}

export const getProjectList = async (params: ProjectSearch): Promise<PageResult<Project>> => {
  return service.get('/agent/getProjectList', { params })
}

// ===== 项目记忆 =====

export const createProjectMemory = async (
  data: CreateProjectMemoryRequest
): Promise<ProjectMemory> => {
  return service.post('/agent/createProjectMemory', data)
}

export const updateProjectMemory = async (data: UpdateProjectMemoryRequest): Promise<void> => {
  return service.put('/agent/updateProjectMemory', data)
}

/** 用快速模型按一句话指令改写/补充项目记忆（对齐 Claude），返回更新后的记忆 */
export const rewriteProjectMemory = async (data: {
  projectID: number
  instruction: string
}): Promise<ProjectMemory> => {
  return service.post('/agent/rewriteProjectMemory', data)
}

export const deleteProjectMemory = async (id: number): Promise<void> => {
  return service.delete('/agent/deleteProjectMemory', { data: { ID: id } })
}

export const getProjectMemoryList = async (
  params: ProjectMemorySearch
): Promise<PageResult<ProjectMemory>> => {
  return service.get('/agent/getProjectMemoryList', { params })
}

// ===== 项目会话 =====

export const getProjectSessionList = async (params: {
  projectID: number
  page: number
  pageSize: number
}): Promise<PageResult<AgentSession>> => {
  return service.get('/agent/getProjectSessionList', { params })
}
