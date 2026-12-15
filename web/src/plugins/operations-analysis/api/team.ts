import service from '@/lib/axios'
import type {
  AnalysisProject,
  AnalysisSession,
  AnalysisTeam,
  CreateProjectRequest,
  CopyProjectRequest,
  CreateMemberRequest,
  DeleteMemberRequest,
  MemberConfig,
  MemberKey,
  ModelOption,
  ProjectListResponse,
  UpdateProjectRequest,
  TeamMember,
} from '../types'
const PREFIX = '/operationsAnalysis'
export async function getProjectList(): Promise<ProjectListResponse> {
  const result = await service.get<unknown, ProjectListResponse>(`${PREFIX}/getProjectList`)
  return { ...result, projects: result.projects ?? [] }
}
export const createProject = (input: CreateProjectRequest): Promise<AnalysisProject> =>
  service.post(`${PREFIX}/createProject`, input)
export const copyProject = (input: CopyProjectRequest): Promise<AnalysisProject> =>
  service.post(`${PREFIX}/copyProject`, input)
export const updateProject = (input: UpdateProjectRequest): Promise<void> =>
  service.put(`${PREFIX}/updateProject`, input)
export const createMember = (input: CreateMemberRequest): Promise<TeamMember> =>
  service.post(`${PREFIX}/createMember`, input)
export const deleteMember = async (input: DeleteMemberRequest): Promise<void> =>
  await service.delete(`${PREFIX}/deleteMember`, { data: input })
export async function getTeam(projectID: number): Promise<AnalysisTeam> {
  const result = await service.get<unknown, AnalysisTeam>(`${PREFIX}/getTeam`, {
    params: { projectID },
  })
  return { ...result, members: result.members ?? [] }
}
export const getMemberConfig = (projectID: number, memberKey: MemberKey): Promise<MemberConfig> =>
  service.get(`${PREFIX}/getMemberConfig`, { params: { projectID, memberKey } })
export const updateMemberConfig = (config: MemberConfig & { projectID: number }): Promise<void> =>
  service.put(`${PREFIX}/updateMemberConfig`, config)
export async function getModelOptions(): Promise<ModelOption[]> {
  return (await service.get<unknown, ModelOption[]>(`${PREFIX}/getModelOptions`)) ?? []
}
export const createConversation = (
  projectID: number,
  memberKey: MemberKey
): Promise<{ sessionID: string }> =>
  service.post(`${PREFIX}/createConversation`, { projectID, memberKey })
export async function getMemberSessions(
  projectID: number,
  memberKey: MemberKey
): Promise<AnalysisSession[]> {
  return (
    (await service.get<unknown, AnalysisSession[]>(`${PREFIX}/getConversations`, {
      params: { projectID, memberKey },
    })) ?? []
  )
}
