import service from '@/lib/axios'
import type {
  AgentCategory,
  AgentCategoryInput,
  AssignAgentCategoryRequest,
  AssignAgentCategoryResult,
} from '../types'

export const getAgentCategoryList = async (includeDisabled = false): Promise<AgentCategory[]> => {
  const data = await service.get<unknown, AgentCategory[]>('/agent/category/getAgentCategoryList', {
    params: { includeDisabled },
  })
  return Array.isArray(data) ? data : []
}

export const createAgentCategory = async (data: AgentCategoryInput): Promise<AgentCategory> => {
  return service.post('/agent/category/createAgentCategory', data)
}

export const updateAgentCategory = async (
  data: AgentCategoryInput & { id: number }
): Promise<void> => {
  return service.put('/agent/category/updateAgentCategory', data)
}

export const deleteAgentCategory = async (id: number): Promise<void> => {
  return service.delete('/agent/category/deleteAgentCategory', { params: { id } })
}

export const reorderAgentCategories = async (ids: number[]): Promise<void> => {
  return service.put('/agent/category/reorderAgentCategories', { ids })
}

export const assignAgentCategory = async (
  data: AssignAgentCategoryRequest
): Promise<AssignAgentCategoryResult> => {
  return service.put('/agent/category/assignAgentCategory', data)
}
