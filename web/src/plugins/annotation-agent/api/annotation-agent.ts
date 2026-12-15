import type { AxiosResponse } from 'axios'
import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentMemberGrant,
  AnnotationEntryContext,
  AnnotationProfileSummary,
  AnnotationRecord,
  AnnotationSearch,
  AnnotationSessionContext,
  CreateAnnotationProfileInput,
  DeletionRequestRecord,
  MaintainerItem,
  MessageAnnotation,
  ProfileAccessSummary,
  PublishedSession,
  PromptVersion,
  ProfileVisibility,
  SourceAgentSummary,
  VersionFeedbackRecord,
  WorkspaceAgent,
  WorkspaceSession,
} from '../types'

const PREFIX = '/annotationAgent'

export const getAnnotationEntryContext = (): Promise<AnnotationEntryContext> =>
  service.get(`${PREFIX}/getEntryContext`, { donNotShowError: true } as never)

export const getAnnotationProfile = (
  profileID?: number
): Promise<AnnotationProfileSummary | null> =>
  service.get(`${PREFIX}/getProfile`, { params: { profileID }, donNotShowError: true } as never)

export const createAnnotationProfile = (
  input: CreateAnnotationProfileInput
): Promise<{ profileID: number; managedAgentUUID: string; versionID: number; versionNo: number }> =>
  service.post(`${PREFIX}/createProfile`, input)

export const getWorkspaceAgents = async (): Promise<WorkspaceAgent[]> =>
  (await service.get<never, WorkspaceAgent[]>(`${PREFIX}/getWorkspaceAgents`)) ?? []

export const getSourceAgents = async (): Promise<SourceAgentSummary[]> =>
  (await service.get<never, SourceAgentSummary[]>(`${PREFIX}/getSourceAgents`)) ?? []

export const getWorkspaceSessions = async (profileID: number): Promise<WorkspaceSession[]> =>
  (await service.get<never, WorkspaceSession[]>(`${PREFIX}/getWorkspaceSessions`, {
    params: { profileID },
  })) ?? []

export const getPublishedSession = (sessionID: string): Promise<PublishedSession> =>
  service.get(`${PREFIX}/getPublishedSession`, { params: { sessionID } })

export const getMaintainers = async (profileID: number): Promise<MaintainerItem[]> =>
  (await service.get<never, MaintainerItem[]>(`${PREFIX}/getMaintainers`, {
    params: { profileID },
  })) ?? []
export const setMaintainers = (profileID: number, userIDs: number[]): Promise<void> =>
  service.put(`${PREFIX}/setMaintainers`, { profileID, userIDs })

export const getPromptVersions = async (profileID: number): Promise<PromptVersion[]> =>
  (await service.get<never, PromptVersion[]>(`${PREFIX}/getPromptVersions`, {
    params: { profileID },
  })) ?? []
export const createPromptDraft = (input: {
  profileID: number
  parentVersionID?: number
  promptContent: string
  changeReason?: string
}): Promise<PromptVersion> => service.post(`${PREFIX}/createPromptDraft`, input)
export const updatePromptDraft = (input: {
  profileID: number
  ID: number
  promptContent: string
  changeReason?: string
}): Promise<PromptVersion> => service.put(`${PREFIX}/updatePromptDraft`, { ...input, id: input.ID })
export const startPromptGray = (input: {
  profileID: number
  versionID: number
  members: Array<{ orgNodeID: number; userID: number }>
  reason?: string
}): Promise<void> => service.post(`${PREFIX}/startPromptGray`, input)
export const publishPromptVersion = (
  profileID: number,
  versionID: number,
  reason = ''
): Promise<void> => service.post(`${PREFIX}/publishPromptVersion`, { profileID, versionID, reason })
export const stopPromptGray = (profileID: number, versionID: number, reason = ''): Promise<void> =>
  service.post(`${PREFIX}/stopPromptGray`, { profileID, versionID, reason })
export const rollbackPromptVersion = (
  profileID: number,
  versionID: number,
  reason = ''
): Promise<void> =>
  service.post(`${PREFIX}/rollbackPromptVersion`, { profileID, versionID, reason })

export const getAnnotationSessionContext = (sessionID: string): Promise<AnnotationSessionContext> =>
  service.get(`${PREFIX}/getSessionContext`, {
    params: { sessionID },
    donNotShowError: true,
  } as never)

export const updateSessionVisibility = (
  sessionID: string,
  visibilityScope: 'private' | 'agent_members'
): Promise<void> => service.put(`${PREFIX}/updateSessionVisibility`, { sessionID, visibilityScope })

export const getProfileAccess = (
  profileID: number,
  orgNodeID: number
): Promise<ProfileAccessSummary> =>
  service.get(`${PREFIX}/getMemberAccess`, { params: { profileID, orgNodeID } })

export const setProfileAccess = (input: {
  profileID: number
  visibilityScope: ProfileVisibility
  orgNodeID: number
  userIDs: number[]
}): Promise<void> => service.put(`${PREFIX}/setMemberAccess`, input)

export const getVersionFeedback = async (params: {
  profileID: number
  versionID: number
  page: number
  pageSize: number
}): Promise<PageResult<VersionFeedbackRecord>> => {
  const result = await service.get<never, PageResult<VersionFeedbackRecord>>(
    `${PREFIX}/getVersionFeedback`,
    { params }
  )
  return { ...result, list: result?.list ?? [], total: result?.total ?? 0 }
}

export const requestProfileDeletion = (profileID: number, reason: string): Promise<void> =>
  service.post(`${PREFIX}/requestProfileDeletion`, { profileID, reason })

export const getDeletionRequests = async (params: {
  page: number
  pageSize: number
  status?: string
}): Promise<PageResult<DeletionRequestRecord>> => {
  const result = await service.get<never, PageResult<DeletionRequestRecord>>(
    `${PREFIX}/getDeletionRequests`,
    { params }
  )
  return { ...result, list: result?.list ?? [], total: result?.total ?? 0 }
}

export const reviewProfileDeletion = (
  requestID: number,
  decision: 'approve' | 'reject',
  reviewNote = ''
): Promise<void> =>
  service.post(`${PREFIX}/reviewProfileDeletion`, { requestID, decision, reviewNote })

export const getOwnMessageAnnotations = async (
  sessionID: string,
  messageID: string
): Promise<MessageAnnotation[]> =>
  (await service.get<never, MessageAnnotation[]>(`${PREFIX}/getOwnMessageAnnotations`, {
    params: { sessionID, messageID },
  })) ?? []

export const createMessageAnnotation = (input: {
  sessionID: string
  messageID: string
  quote?: string
  note: string
}): Promise<MessageAnnotation> => service.post(`${PREFIX}/createMessageAnnotation`, input)

export const updateMessageAnnotation = (input: {
  ID: number
  quote?: string
  note: string
}): Promise<MessageAnnotation> =>
  service.put(`${PREFIX}/updateMessageAnnotation`, { ...input, id: input.ID })

export const deleteMessageAnnotation = (ID: number): Promise<void> =>
  service.delete(`${PREFIX}/deleteMessageAnnotation`, { data: { id: ID } })

export const getAdminAnnotations = async (
  params: AnnotationSearch
): Promise<PageResult<AnnotationRecord>> => {
  const result = await service.get<never, PageResult<AnnotationRecord>>(
    `${PREFIX}/getAnnotationList`,
    { params }
  )
  return {
    ...result,
    list: result?.list ?? [],
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const exportAnnotations = async (
  input: AnnotationSearch & { format: 'excel' | 'json'; scope: 'turn' | 'full' }
): Promise<Blob> => {
  const response = (await service.post(`${PREFIX}/exportAnnotations`, input, {
    responseType: 'blob',
  })) as unknown as AxiosResponse<Blob>
  if (!response.headers['content-disposition']) {
    const contentType = response.data.type || String(response.headers['content-type'] ?? '')
    if (contentType.includes('json')) {
      let payload: { code?: number; msg?: string; exportedAt?: string }
      try {
        payload = JSON.parse(await response.data.text()) as {
          code?: number
          msg?: string
          exportedAt?: string
        }
      } catch {
        throw new Error('导出失败：服务端返回的 JSON 无法读取')
      }
      if (typeof payload.code !== 'undefined') throw new Error(payload.msg || '导出失败')
      if (input.format === 'json' && payload.exportedAt) return response.data
    }
    if (input.format === 'excel' && contentType.includes('spreadsheetml')) return response.data
    throw new Error('导出失败：服务端没有返回文件')
  }
  return response.data
}

export const getAgentMemberGrants = async (
  agentUuid: string,
  orgNodeID: number
): Promise<AgentMemberGrant[]> =>
  (await service.get<never, AgentMemberGrant[]>('/agent/getAgentMemberGrants', {
    params: { agentUuid, orgNodeID },
  })) ?? []

export const setAnnotationMemberAccess = (
  profileID: number,
  orgNodeID: number,
  visibilityScope: ProfileVisibility,
  userIDs: number[]
): Promise<void> =>
  service.put(`${PREFIX}/setMemberAccess`, { profileID, orgNodeID, visibilityScope, userIDs })
