import type { AxiosResponse } from 'axios'
import service from '@/lib/axios'
import type {
  SkillDetail,
  SkillFileCreateResponse,
  SkillFilePayload,
  SkillFileSavePayload,
  SkillGlobalConstraintResponse,
  SkillGlobalConstraintSavePayload,
  SkillMarkdownCreatePayload,
  SkillSaveRequest,
  SkillScriptCreatePayload,
  SkillTool,
} from '../types'

export const getSkillTools = async (): Promise<SkillTool[]> => {
  const response: { tools: SkillTool[] } = await service.get('/skills/getTools')
  return response.tools || []
}

export const getSkillList = async (tool: string): Promise<string[]> => {
  const response: { skills: string[] } = await service.post('/skills/getSkillList', { tool })
  return response.skills || []
}

export const getSkillDetail = async (tool: string, skill: string): Promise<SkillDetail> => {
  const response: { detail: SkillDetail } = await service.post('/skills/getSkillDetail', {
    tool,
    skill,
  })
  return response.detail
}

export const saveSkill = async (data: SkillSaveRequest): Promise<void> => {
  await service.post('/skills/saveSkill', data)
}

export const deleteSkill = async (tool: string, skill: string): Promise<void> => {
  await service.post('/skills/deleteSkill', { tool, skill })
}

export const createSkillScript = async (
  data: SkillScriptCreatePayload
): Promise<SkillFileCreateResponse> => {
  return service.post('/skills/createScript', data)
}

export const getSkillScript = async (data: SkillFilePayload): Promise<string> => {
  const response: { content: string } = await service.post('/skills/getScript', data)
  return response.content || ''
}

export const saveSkillScript = async (data: SkillFileSavePayload): Promise<void> => {
  await service.post('/skills/saveScript', data)
}

export const createSkillResource = async (
  data: SkillMarkdownCreatePayload
): Promise<SkillFileCreateResponse> => {
  return service.post('/skills/createResource', data)
}

export const getSkillResource = async (data: SkillFilePayload): Promise<string> => {
  const response: { content: string } = await service.post('/skills/getResource', data)
  return response.content || ''
}

export const saveSkillResource = async (data: SkillFileSavePayload): Promise<void> => {
  await service.post('/skills/saveResource', data)
}

export const createSkillReference = async (
  data: SkillMarkdownCreatePayload
): Promise<SkillFileCreateResponse> => {
  return service.post('/skills/createReference', data)
}

export const getSkillReference = async (data: SkillFilePayload): Promise<string> => {
  const response: { content: string } = await service.post('/skills/getReference', data)
  return response.content || ''
}

export const saveSkillReference = async (data: SkillFileSavePayload): Promise<void> => {
  await service.post('/skills/saveReference', data)
}

export const createSkillTemplate = async (
  data: SkillMarkdownCreatePayload
): Promise<SkillFileCreateResponse> => {
  return service.post('/skills/createTemplate', data)
}

export const getSkillTemplate = async (data: SkillFilePayload): Promise<string> => {
  const response: { content: string } = await service.post('/skills/getTemplate', data)
  return response.content || ''
}

export const saveSkillTemplate = async (data: SkillFileSavePayload): Promise<void> => {
  await service.post('/skills/saveTemplate', data)
}

export const getGlobalConstraint = async (tool: string): Promise<SkillGlobalConstraintResponse> => {
  return service.post('/skills/getGlobalConstraint', { tool })
}

export const saveGlobalConstraint = async (
  data: SkillGlobalConstraintSavePayload
): Promise<void> => {
  await service.post('/skills/saveGlobalConstraint', data)
}

export const packageSkill = async (tool: string, skill: string): Promise<AxiosResponse<Blob>> => {
  return service.post('/skills/packageSkill', { tool, skill }, { responseType: 'blob' })
}
