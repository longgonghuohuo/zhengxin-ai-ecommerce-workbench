import service from '@/lib/axios'
import type {
  CreateProjectShareRequest,
  MemberKey,
  ShareImportResult,
  ShareItem,
  SharePreview,
} from '../types'

const PREFIX = '/operationsAnalysis'

export const createProjectShare = (input: CreateProjectShareRequest): Promise<ShareItem> =>
  service.post(`${PREFIX}/createProjectShare`, input)

export const createConversationShare = (input: {
  projectID: number
  memberKey: MemberKey
  sessionID: string
}): Promise<ShareItem> => service.post(`${PREFIX}/createConversationShare`, input)

export const getSharePreview = (token: string): Promise<SharePreview> =>
  service.get(`${PREFIX}/getSharePreview`, { params: { token } })

export const importShare = (token: string): Promise<ShareImportResult> =>
  service.post(`${PREFIX}/importShare`, { token })

export const revokeShare = (id: number): Promise<void> =>
  service.post(`${PREFIX}/revokeShare`, { id })

export async function getMyShareList(): Promise<ShareItem[]> {
  return (await service.get<unknown, ShareItem[]>(`${PREFIX}/getMyShareList`)) ?? []
}
