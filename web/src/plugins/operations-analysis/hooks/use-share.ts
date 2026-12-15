import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { getErrorMessage } from '@/lib/http-error'
import {
  createConversationShare,
  createProjectShare,
  getMyShareList,
  getSharePreview,
  importShare,
  revokeShare,
} from '../api'
import type { CreateProjectShareRequest, MemberKey, TeamScope } from '../types'
import { teamKeys } from './use-team'

export const shareKeys = {
  preview: (scope: TeamScope, token: string) => [...teamKeys.scope(scope), 'share', token] as const,
  mine: (scope: TeamScope) => [...teamKeys.scope(scope), 'shares'] as const,
}

function report(error: unknown, fallback: string) {
  console.warn('[operations-analysis]', fallback, error)
  toast.error(getErrorMessage(error, fallback))
}

export function useCreateProjectShare() {
  return useMutation({
    mutationFn: (input: CreateProjectShareRequest) => createProjectShare(input),
    onError: (error) => report(error, '项目分享创建失败'),
  })
}

export function useCreateConversationShare() {
  return useMutation({
    mutationFn: (input: { projectID: number; memberKey: MemberKey; sessionID: string }) =>
      createConversationShare(input),
    onError: (error) => report(error, '对话分享创建失败'),
  })
}

export function useSharePreview(scope: TeamScope, token: string) {
  return useQuery({
    queryKey: shareKeys.preview(scope, token),
    queryFn: () => getSharePreview(token),
    enabled: scope.orgID > 0 && scope.userID > 0 && token.length > 0,
    retry: false,
  })
}

export function useImportShare(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (token: string) => importShare(token),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: teamKeys.projects(scope) })
      toast.success('分享内容已继承为新项目')
    },
    onError: (error) => report(error, '分享内容继承失败'),
  })
}

export function useRevokeShare(scope: TeamScope) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => revokeShare(id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: shareKeys.mine(scope) })
      toast.success('分享已撤销')
    },
    onError: (error) => report(error, '分享撤销失败'),
  })
}

export function useMyShares(scope: TeamScope) {
  return useQuery({
    queryKey: shareKeys.mine(scope),
    queryFn: getMyShareList,
    enabled: scope.orgID > 0 && scope.userID > 0,
    retry: false,
  })
}
