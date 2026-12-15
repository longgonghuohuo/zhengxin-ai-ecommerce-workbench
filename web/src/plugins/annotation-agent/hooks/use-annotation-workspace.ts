import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { getOrganizationalMember } from '@/plugins/organizational/api'
import {
  createAnnotationProfile,
  createPromptDraft,
  getDeletionRequests,
  getProfileAccess,
  getPublishedSession,
  getSourceAgents,
  getPromptVersions,
  getVersionFeedback,
  getWorkspaceAgents,
  getWorkspaceSessions,
  requestProfileDeletion,
  reviewProfileDeletion,
  rollbackPromptVersion,
  setProfileAccess,
  startPromptGray,
  stopPromptGray,
  publishPromptVersion,
  updatePromptDraft,
  updateSessionVisibility,
} from '../api'
import type {
  ConversationVisibility,
  CreateAnnotationProfileInput,
  ProfileVisibility,
} from '../types'

export const annotationWorkspaceKey = ['annotation-agent', 'workspace'] as const

const messageOf = (error: unknown, fallback: string) =>
  error instanceof Error && error.message ? error.message : fallback

export const useWorkspaceAgents = () =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'agents'],
    queryFn: getWorkspaceAgents,
    retry: false,
  })

export const useWorkspaceSessions = (profileID?: number) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'sessions', profileID],
    queryFn: () => getWorkspaceSessions(profileID!),
    enabled: Boolean(profileID),
    retry: false,
    refetchInterval: 15_000,
  })

export const usePublishedSession = (sessionID?: string, enabled = true) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'published-session', sessionID],
    queryFn: () => getPublishedSession(sessionID!),
    enabled: enabled && Boolean(sessionID),
    retry: false,
  })

export const useSourceAgents = (enabled: boolean) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'source-agents'],
    queryFn: getSourceAgents,
    enabled,
  })

export const useWorkspaceOrgMembers = (orgID: number, enabled = true) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'org-members', orgID],
    queryFn: () => getOrganizationalMember({ ID: orgID, page: 1, pageSize: 200 }),
    enabled: enabled && orgID > 0,
  })

export const useCreateWorkspaceAgent = () => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateAnnotationProfileInput) => createAnnotationProfile(input),
    onSuccess: () => {
      toast.success('智能体已创建')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
    },
    onError: (error) => toast.error(messageOf(error, '创建智能体失败')),
  })
}

export const useProfileAccess = (profileID: number | undefined, orgID: number, enabled: boolean) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'access', profileID, orgID],
    queryFn: () => getProfileAccess(profileID!, orgID),
    enabled: enabled && Boolean(profileID) && orgID > 0,
    retry: false,
  })

export const useSaveProfileAccess = (profileID: number | undefined, orgID: number) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: { visibilityScope: ProfileVisibility; userIDs: number[] }) => {
      if (!profileID || !orgID) throw new Error('智能体或组织信息缺失')
      return setProfileAccess({ profileID, orgNodeID: orgID, ...input })
    },
    onSuccess: () => {
      toast.success('可见范围已更新')
      client.invalidateQueries({
        queryKey: [...annotationWorkspaceKey, 'access', profileID, orgID],
      })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
    },
    onError: (error) => toast.error(messageOf(error, '更新可见范围失败')),
  })
}

export const usePromptVersions = (profileID?: number, enabled = true) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'versions', profileID],
    queryFn: () => getPromptVersions(profileID!),
    enabled: enabled && Boolean(profileID),
    retry: false,
  })

export const useCreatePromptVersion = (profileID?: number) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: {
      parentVersionID?: number
      promptContent: string
      changeReason?: string
    }) => {
      if (!profileID) throw new Error('请先选择智能体')
      return createPromptDraft({ profileID, ...input })
    },
    onSuccess: () => {
      toast.success('新提示词版本已保存为草稿')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'versions', profileID] })
    },
    onError: (error) => toast.error(messageOf(error, '创建提示词草稿失败')),
  })
}

export const useUpdatePromptVersion = (profileID?: number) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: { ID: number; promptContent: string; changeReason?: string }) => {
      if (!profileID) throw new Error('请先选择智能体')
      return updatePromptDraft({ profileID, ...input })
    },
    onSuccess: () => {
      toast.success('提示词草稿已保存')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'versions', profileID] })
    },
    onError: (error) => toast.error(messageOf(error, '保存提示词草稿失败')),
  })
}

export const useStartPromptGray = (profileID?: number, orgNodeID?: number) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: { versionID: number; userIDs: number[]; reason?: string }) => {
      if (!profileID || !orgNodeID) throw new Error('智能体或组织信息缺失')
      return startPromptGray({
        profileID,
        versionID: input.versionID,
        members: input.userIDs.map((userID) => ({ orgNodeID, userID })),
        reason: input.reason,
      })
    },
    onSuccess: () => {
      toast.success('已开始灰度')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'versions', profileID] })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
    },
    onError: (error) => toast.error(messageOf(error, '开始灰度失败')),
  })
}

export const usePromptVersionAction = (profileID?: number) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: {
      action: 'publish' | 'stop-gray' | 'rollback'
      versionID: number
      reason?: string
    }) => {
      if (!profileID) throw new Error('请先选择智能体')
      if (input.action === 'publish')
        return publishPromptVersion(profileID, input.versionID, input.reason)
      if (input.action === 'stop-gray')
        return stopPromptGray(profileID, input.versionID, input.reason)
      return rollbackPromptVersion(profileID, input.versionID, input.reason)
    },
    onSuccess: (_, input) => {
      toast.success(
        input.action === 'publish'
          ? '提示词版本已发布'
          : input.action === 'rollback'
            ? '已回滚到选定版本'
            : '灰度已停止'
      )
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'versions', profileID] })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
    },
    onError: (error) => toast.error(messageOf(error, '版本状态更新失败')),
  })
}

export const useSessionVisibility = (sessionID?: string) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (visibilityScope: ConversationVisibility) => {
      if (!sessionID) throw new Error('请先选择对话')
      return updateSessionVisibility(sessionID, visibilityScope)
    },
    onSuccess: () => {
      toast.success('对话可见范围已更新')
      client.invalidateQueries({ queryKey: ['annotation-agent', 'session', sessionID] })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'sessions'] })
    },
    onError: (error) => toast.error(messageOf(error, '更新对话可见范围失败')),
  })
}

export const useVersionFeedback = (profileID?: number, versionID?: number, enabled = true) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'feedback', profileID, versionID],
    queryFn: () =>
      getVersionFeedback({ profileID: profileID!, versionID: versionID!, page: 1, pageSize: 100 }),
    enabled: enabled && Boolean(profileID && versionID),
    retry: false,
  })

export const useRequestProfileDeletion = () => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: { profileID: number; reason: string }) =>
      requestProfileDeletion(input.profileID, input.reason),
    onSuccess: () => {
      toast.success('删除申请已提交')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'deletions'] })
    },
    onError: (error) => toast.error(messageOf(error, '提交删除申请失败')),
  })
}

export const useDeletionRequests = (enabled: boolean) =>
  useQuery({
    queryKey: [...annotationWorkspaceKey, 'deletions'],
    queryFn: () => getDeletionRequests({ page: 1, pageSize: 100 }),
    enabled,
    retry: false,
  })

export const useReviewProfileDeletion = () => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: {
      requestID: number
      decision: 'approve' | 'reject'
      reviewNote?: string
    }) => reviewProfileDeletion(input.requestID, input.decision, input.reviewNote),
    onSuccess: () => {
      toast.success('删除申请已审核')
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'agents'] })
      client.invalidateQueries({ queryKey: [...annotationWorkspaceKey, 'deletions'] })
    },
    onError: (error) => toast.error(messageOf(error, '审核删除申请失败')),
  })
}
