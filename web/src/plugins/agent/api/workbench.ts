import service, { type CustomAxiosRequestConfig } from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  RecentAiImageItem,
  RecentAiVideoItem,
  RecentDhVideoItem,
  Workbench,
} from '../types/workbench'

/**
 * 获取工作台聚合数据（我的私有智能体 + 可见共享分组 + 默认助手）。
 * JWT 即可调（无 casbin），axios 已解包外层响应，返回即业务数据。
 */
export const getWorkbench = async (): Promise<Workbench> => {
  return service.get('/agent/getWorkbench')
}

/** 静默配置：工作台的辅助查询失败不弹全局 toast、不触发全局 loading */
const SILENT: CustomAxiosRequestConfig = {
  donNotShowError: true,
  donNotShowLoading: true,
}

/**
 * 获取当前登录组织被禁用的工具 key 集合（级联已在后端算好，JWT 即可调）。
 * 旧后端没有该接口会 404：请求失败一律视为无禁用（空数组），绝不让工具区消失。
 */
export const getMyToolBans = async (): Promise<string[]> => {
  try {
    const bans: string[] = await service.get('/org/getMyToolBans', { ...SILENT })
    return Array.isArray(bans) ? bans : []
  } catch {
    return []
  }
}

/** 最近 AI 生成图（服务层已按当前用户过滤；失败由调用方静默忽略该来源） */
export const getRecentAiImages = async (
  pageSize = 4
): Promise<PageResult<RecentAiImageItem>> => {
  return service.get('/aiImageGen/aiImage/getAiImageList', {
    params: { page: 1, pageSize },
    ...SILENT,
  })
}

/** 最近 AI 生成视频 */
export const getRecentAiVideos = async (
  pageSize = 4
): Promise<PageResult<RecentAiVideoItem>> => {
  return service.get('/aiImageGen/aiVideo/getAiVideoList', {
    params: { page: 1, pageSize },
    ...SILENT,
  })
}

/** 最近数字人视频 */
export const getRecentDhVideos = async (
  pageSize = 4
): Promise<PageResult<RecentDhVideoItem>> => {
  return service.get('/digitalHuman/video/getVideoList', {
    params: { page: 1, pageSize },
    ...SILENT,
  })
}
