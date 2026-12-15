import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentSkill,
  AgentSkillSearch,
  CreateAgentSkillRequest,
  UpdateAgentSkillRequest,
} from '../types'

export const createAgentSkill = async (data: CreateAgentSkillRequest): Promise<AgentSkill> => {
  return service.post('/agent/skill/createAgentSkill', data)
}

export const updateAgentSkill = async (data: UpdateAgentSkillRequest): Promise<void> => {
  return service.put('/agent/skill/updateAgentSkill', data)
}

export const deleteAgentSkill = async (id: number): Promise<void> => {
  return service.delete('/agent/skill/deleteAgentSkill', { data: { id } })
}

export const deleteAgentSkillByIds = async (ids: number[]): Promise<void> => {
  return service.delete('/agent/skill/deleteAgentSkillByIds', { data: { ids } })
}

/**
 * 批量把技能移到同一一级分类。categoryID=0 = 清空归入「其他」。
 * 权限在后端逐个校验（仅创建者或超管），批里混入别人的技能会整批拒绝。
 */
export const assignAgentSkillCategory = async (data: {
  ids: number[]
  categoryID: number
}): Promise<void> => {
  return service.put('/agent/skill/assignAgentSkillCategory', data)
}

export const getAgentSkill = async (id: number): Promise<AgentSkill> => {
  return service.get('/agent/skill/getAgentSkill', { params: { id } })
}

export const getAgentSkillList = async (
  params: AgentSkillSearch
): Promise<PageResult<AgentSkill>> => {
  return service.get('/agent/skill/getAgentSkillList', { params })
}

export const getAllAgentSkills = async (): Promise<AgentSkill[]> => {
  return service.get('/agent/skill/getAllAgentSkills')
}
