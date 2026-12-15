import { useEffect, useRef } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { getKnowledgeBaseList } from '@/plugins/knowledge/api'
import type { KnowledgeBaseResponse } from '@/plugins/knowledge/types'
import {
  createMeetingMinutes,
  deleteMeetingMinutes,
  generateMeetingMinutes,
  getMeetingMinutesDetail,
  getMeetingMinutesList,
  markMeetingMinutesImported,
  retryTranscribeMeeting,
  updateMeetingMinutes,
} from '../api'
import { MEETING_ACTIVE_STATUSES, type MeetingMinutesSearch } from '../types'

// query key 命名空间，插件内共用；第二段固定放 orgId（切组织后不能读到旧缓存）
export const MEETING_QUERY_KEY = 'meeting-assistant'

/** 当前登录用户所属组织：影响查询结果，必须进 queryKey */
export const useOrgId = () => useAuthStore((state) => state.user?.org_id ?? null)

type OrgId = number | null

const listKey = (orgId: OrgId) => [MEETING_QUERY_KEY, orgId, 'list']
const detailKey = (orgId: OrgId, id?: number) => [MEETING_QUERY_KEY, orgId, 'detail', id]
const kbOptionsKey = (orgId: OrgId) => [MEETING_QUERY_KEY, orgId, 'kb-options']

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

/** 历史列表（分页 + 关键词，参数与 orgId 全部进 queryKey） */
export const useMeetingMinutesList = (params: MeetingMinutesSearch) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [...listKey(orgId), params],
    queryFn: () => getMeetingMinutesList(params),
  })
}

/**
 * 详情轮询策略：
 * - 转写中 / 生成中：3s 一轮
 * - transcribed 且纪要为空：后端「转写完成→自动串生成」之间有毫秒级窗口，恰好取到
 *   transcribed 就停轮询会卡住画面——宽限再轮询 3 个周期覆盖该窗口
 * 状态每变化一次就失效列表缓存，让左侧历史的状态徽标与回填标题同步刷新。
 */
export const useMeetingMinutesDetail = (id?: number) => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  // 详情视图按 key={id} 重挂载，本 ref 天然按记录重置
  const transcribedGraceRef = useRef(0)
  const query = useQuery({
    queryKey: detailKey(orgId, id),
    queryFn: () => getMeetingMinutesDetail(id!),
    enabled: Boolean(id),
    refetchInterval: (q) => {
      const data = q.state.data
      if (!data) return false
      if (MEETING_ACTIVE_STATUSES.includes(data.status)) {
        transcribedGraceRef.current = 0
        return 3000
      }
      if (data.status === 'transcribed' && !data.minutesMd && transcribedGraceRef.current < 3) {
        transcribedGraceRef.current += 1
        return 3000
      }
      return false
    },
  })

  const status = query.data?.status
  const prevStatusRef = useRef(status)
  useEffect(() => {
    if (prevStatusRef.current === status) return
    prevStatusRef.current = status
    if (status) qc.invalidateQueries({ queryKey: listKey(orgId) })
  }, [status, qc, orgId])

  return query
}

export const useCreateMeetingMinutes = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: createMeetingMinutes,
    onSuccess: () => {
      toast.success('会议记录已创建')
      qc.invalidateQueries({ queryKey: listKey(orgId) })
    },
    onError: (e) => toast.error(errMsg(e, '创建失败')),
  })
}

export const useUpdateMeetingMinutes = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: updateMeetingMinutes,
    onSuccess: (_data, variables) => {
      toast.success('已保存')
      qc.invalidateQueries({ queryKey: listKey(orgId) })
      qc.invalidateQueries({ queryKey: detailKey(orgId, variables.id) })
    },
    onError: (e) => toast.error(errMsg(e, '保存失败')),
  })
}

export const useDeleteMeetingMinutes = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: deleteMeetingMinutes,
    onSuccess: () => {
      toast.success('删除成功')
      qc.invalidateQueries({ queryKey: listKey(orgId) })
    },
    onError: (e) => toast.error(errMsg(e, '删除失败')),
  })
}

export const useGenerateMeetingMinutes = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: generateMeetingMinutes,
    onSuccess: (_data, variables) => {
      toast.success('已开始生成纪要')
      qc.invalidateQueries({ queryKey: detailKey(orgId, variables.id) })
      qc.invalidateQueries({ queryKey: listKey(orgId) })
    },
    onError: (e, variables) => {
      toast.error(errMsg(e, '触发生成失败'))
      // 失败也刷详情：轮询停在过期状态（如 transcribed 窗口）时借失败请求自愈
      qc.invalidateQueries({ queryKey: detailKey(orgId, variables.id) })
    },
  })
}

export const useRetryTranscribeMeeting = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: retryTranscribeMeeting,
    onSuccess: (_data, variables) => {
      toast.success('已重新开始转写')
      qc.invalidateQueries({ queryKey: detailKey(orgId, variables.id) })
      qc.invalidateQueries({ queryKey: listKey(orgId) })
    },
    onError: (e) => toast.error(errMsg(e, '重试失败')),
  })
}

export const useMarkMeetingMinutesImported = () => {
  const qc = useQueryClient()
  const orgId = useOrgId()
  return useMutation({
    mutationFn: markMeetingMinutesImported,
    onSuccess: (_data, variables) => {
      toast.success('已导入知识库')
      qc.invalidateQueries({ queryKey: detailKey(orgId, variables.id) })
      qc.invalidateQueries({ queryKey: listKey(orgId) })
    },
    onError: (e) => toast.error(errMsg(e, '导入状态回写失败')),
  })
}

/**
 * 可导入的知识库选项（复用 knowledge 插件列表 API）。
 * 过滤掉 QA 型知识库（文档导入只对 document 型有意义）。
 * 导入 Dialog 与「已导入」信息条共用同一份缓存。
 */
export const useKnowledgeBaseOptions = (enabled = true) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: kbOptionsKey(orgId),
    queryFn: () => getKnowledgeBaseList({ page: 1, pageSize: 100 }),
    enabled,
    select: (data): KnowledgeBaseResponse[] =>
      (data?.list ?? []).filter((kb) => kb.contentType !== 'qa'),
  })
}
