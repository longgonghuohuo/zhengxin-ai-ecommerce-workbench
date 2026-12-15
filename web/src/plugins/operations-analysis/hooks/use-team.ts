import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { getErrorMessage } from '@/lib/http-error'
import { updateAgentSession, deleteAgentSession } from '@/plugins/agent/api'
import {
  getTeam,
  getMemberConfig,
  updateMemberConfig,
  getModelOptions,
  getMemberSessions,
  getProjectList,
  createProject,
  copyProject,
  updateProject,
  createConversation,
  createMember,
  deleteMember,
} from '../api'
import type {
  CopyProjectRequest,
  CreateMemberRequest,
  MemberConfig,
  MemberKey,
  TeamScope,
} from '../types'
export const teamKeys = {
  scope: (s: TeamScope) => ['operations-analysis', s.tenantID, s.orgID, s.userID] as const,
  projects: (s: TeamScope) => [...teamKeys.scope(s), 'projects'] as const,
  project: (s: TeamScope) => [...teamKeys.scope(s), 'project', s.projectID] as const,
  team: (s: TeamScope) => [...teamKeys.project(s), 'team'] as const,
  config: (s: TeamScope, key: MemberKey) => [...teamKeys.project(s), 'config', key] as const,
  sessions: (s: TeamScope, key: MemberKey) => [...teamKeys.project(s), 'sessions', key] as const,
}
function report(error: unknown, message: string) {
  console.warn('[operations-analysis]', message, error)
  toast.error(getErrorMessage(error, message))
}
interface ConversationTarget {
  scope: TeamScope
  memberKey: MemberKey
  sessionID: string
}
export function useRenameConversation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ sessionID, title }: ConversationTarget & { title: string }) =>
      updateAgentSession({ sessionID, title }),
    onSuccess: async (_, target) => {
      await client.invalidateQueries({
        queryKey: teamKeys.sessions(target.scope, target.memberKey),
      })
      await client.invalidateQueries({ queryKey: ['agentSession', target.sessionID] })
      toast.success('对话已重命名')
    },
    onError: (error, target) => {
      console.warn('[operations-analysis] 重命名失败', target.sessionID, error)
      report(error, '重命名失败，请重试')
    },
  })
}
export function useDeleteConversation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ sessionID }: ConversationTarget) => deleteAgentSession({ sessionID }),
    onSuccess: async (_, target) => {
      await client.invalidateQueries({
        queryKey: teamKeys.sessions(target.scope, target.memberKey),
      })
      toast.success('对话已删除')
    },
    onError: (error, target) => {
      console.warn('[operations-analysis] 删除失败', target.sessionID, error)
      report(error, '删除失败，请重试')
    },
  })
}
export function useProjects(scope: TeamScope) {
  return useQuery({
    queryKey: teamKeys.projects(scope),
    queryFn: getProjectList,
    enabled: scope.orgID > 0,
    retry: false,
  })
}
export function useCreateProject(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: Parameters<typeof createProject>[0]) => createProject(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.projects(scope) })
      toast.success('项目已创建，初始小组成员已就位')
    },
    onError: (error) => report(error, '项目创建失败'),
  })
}
export function useCopyProject(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: CopyProjectRequest) => copyProject(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.projects(scope) })
      toast.success('项目副本已创建，成员配置已复制')
    },
    onError: (error) => report(error, '项目复制失败'),
  })
}
export function useUpdateProject(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: updateProject,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.scope(scope) })
      toast.success('项目已更新')
    },
    onError: (error) => report(error, '项目更新失败'),
  })
}
export function useTeam(scope: TeamScope) {
  return useQuery({
    queryKey: teamKeys.team(scope),
    queryFn: () => getTeam(scope.projectID!),
    enabled: scope.orgID > 0 && !!scope.projectID,
    retry: false,
  })
}
export function useCreateMember(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: Omit<CreateMemberRequest, 'projectID'>) =>
      createMember({ ...input, projectID: scope.projectID! }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.team(scope) })
      toast.success('组员已添加')
    },
    onError: (error) => report(error, '添加组员失败'),
  })
}
export function useDeleteMember(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (memberKey: MemberKey) => deleteMember({ projectID: scope.projectID!, memberKey }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.team(scope) })
      toast.success('成员已从项目移除，历史对话仍保留')
    },
    onError: (error) => report(error, '删除成员失败'),
  })
}
export function useMemberConfig(scope: TeamScope, key: MemberKey, enabled: boolean) {
  return useQuery({
    queryKey: teamKeys.config(scope, key),
    queryFn: () => getMemberConfig(scope.projectID!, key),
    enabled: enabled && !!scope.projectID,
    retry: false,
  })
}
export function useModelOptions(scope: TeamScope, enabled: boolean) {
  return useQuery({
    queryKey: [...teamKeys.scope(scope), 'models'],
    queryFn: getModelOptions,
    enabled,
    retry: false,
  })
}
export function useSaveMemberConfig(scope: TeamScope, agentUUID: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (config: MemberConfig) =>
      updateMemberConfig({ ...config, projectID: scope.projectID! }),
    onSuccess: async () => {
      await Promise.all([
        client.invalidateQueries({ queryKey: teamKeys.project(scope) }),
        client.invalidateQueries({ queryKey: ['agent', agentUUID] }),
      ])
      toast.success('成员配置已保存')
    },
    onError: (error) => report(error, '配置保存失败'),
  })
}
export function useMemberSessions(scope: TeamScope, memberKey: MemberKey) {
  return useQuery({
    queryKey: teamKeys.sessions(scope, memberKey),
    queryFn: () => getMemberSessions(scope.projectID!, memberKey),
    enabled: !!scope.projectID,
    retry: false,
  })
}
export function useCreateConversation(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (key: MemberKey) => createConversation(scope.projectID!, key),
    onSuccess: async (_session, key) => {
      await client.invalidateQueries({ queryKey: teamKeys.sessions(scope, key) })
      toast.success('对话已创建')
    },
    onError: (error) => report(error, '对话创建失败'),
  })
}
