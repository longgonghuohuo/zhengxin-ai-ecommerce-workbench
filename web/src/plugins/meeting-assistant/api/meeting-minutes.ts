import service, { type CustomAxiosRequestConfig } from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateMeetingMinutesRequest,
  MarkMeetingMinutesImportedRequest,
  MeetingAgentInfo,
  MeetingMinutes,
  MeetingMinutesSearch,
  UpdateMeetingMinutesRequest,
} from '../types'

// 路由前缀集中一处（与后端 router 对齐）
const PREFIX = '/meetingAssistant'

/** 静默配置：列表/详情属于工作区常驻轮询查询，不触发全局 loading */
const SILENT: CustomAxiosRequestConfig = { donNotShowLoading: true }

/**
 * 创建会议纪要记录。
 * paste：带 transcript，落库即 transcribed；file/recording：带 sourceFileUrl，入队转写。
 * 返回完整记录。
 */
export const createMeetingMinutes = (
  data: CreateMeetingMinutesRequest
): Promise<MeetingMinutes> =>
  service({ url: `${PREFIX}/createMeetingMinutes`, method: 'post', data })

/** 分页列表（本人创建范围，keyword 按标题模糊） */
export const getMeetingMinutesList = async (
  params: MeetingMinutesSearch
): Promise<PageResult<MeetingMinutes>> => {
  const response: PageResult<MeetingMinutes> = await service({
    url: `${PREFIX}/getMeetingMinutesList`,
    method: 'get',
    params,
    ...SILENT,
  })
  return {
    list: response?.list ?? [],
    total: response?.total ?? 0,
    page: response?.page ?? params.page,
    pageSize: response?.pageSize ?? params.pageSize,
  }
}

/** 详情（含 transcript / minutesMd；转写/生成中会被轮询调用） */
export const getMeetingMinutesDetail = (id: number): Promise<MeetingMinutes> =>
  service({ url: `${PREFIX}/getMeetingMinutesDetail`, method: 'get', params: { id }, ...SILENT })

/** 编辑标题 / 转写稿 / 纪要 */
export const updateMeetingMinutes = (data: UpdateMeetingMinutesRequest): Promise<void> =>
  service({ url: `${PREFIX}/updateMeetingMinutes`, method: 'post', data })

/** 删除（后端带归属条件） */
export const deleteMeetingMinutes = (data: { id: number }): Promise<void> =>
  service({ url: `${PREFIX}/deleteMeetingMinutes`, method: 'post', data })

/** 触发纪要生成（transcribing/generating 中后端会拒绝） */
export const generateMeetingMinutes = (data: { id: number }): Promise<void> =>
  service({ url: `${PREFIX}/generateMeetingMinutes`, method: 'post', data })

/** 转写失败重试（重新入队 prepare） */
export const retryTranscribeMeeting = (data: { id: number }): Promise<void> =>
  service({ url: `${PREFIX}/retryTranscribeMeeting`, method: 'post', data })

/** get-or-create 会议助理 agent（「优化提示词」跳转用） */
export const getMeetingAgent = (): Promise<MeetingAgentInfo> =>
  service({ url: `${PREFIX}/getMeetingAgent`, method: 'get' })

/** 知识库导入完成回写，状态 → imported */
export const markMeetingMinutesImported = (
  data: MarkMeetingMinutesImportedRequest
): Promise<void> =>
  service({ url: `${PREFIX}/markMeetingMinutesImported`, method: 'post', data })
