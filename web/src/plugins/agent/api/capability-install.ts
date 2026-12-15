import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type { PageResult } from '@/types'

/**
 * 「从能力库安装」跨插件接口（只调 URL，不 import capability-library 插件代码）。
 * 目录是脱敏白名单：后端保证不含母版正文与内部备注。
 */

export interface CapabilityCatalogItem {
  assetUUID: string
  name: string
  assetType: 'agent' | 'skill'
  businessModule: string
  scene: string
  primaryCategory: string
  secondaryCategory: string
  description: string
  problem: string
  input: string
  output: string
  platforms: string[]
  tags: string[]
  /** 当前组织是否已安装（产物仍存活） */
  installed: boolean
  /** 已安装 agent 型产物的 UUID（跳转用） */
  agentUUID?: string
}

export interface InstallCatalogSearch {
  page: number
  pageSize: number
  keyword?: string
  assetType?: '' | 'agent' | 'skill'
  businessModule?: string
}

export interface InstallCapabilityResult {
  assetType: 'agent' | 'skill'
  agentUUID?: string
  skillID?: number
  skillName?: string
}

// 目录/模块查询静默化：错误由面板内联态承接（含无权限 403），避免拦截器 toast 风暴与打字时的全局 loading
export const getCapabilityInstallCatalog = async (
  params: InstallCatalogSearch
): Promise<PageResult<CapabilityCatalogItem>> =>
  await service.get('/capabilityLibrary/getCapabilityInstallCatalog', {
    params,
    donNotShowError: true,
    donNotShowLoading: true,
  } as CustomAxiosRequestConfig)

// 安装错误由 mutation onError 统一提示（拦截器静默，防双 toast）
export const installCapabilityAsset = async (assetUUID: string): Promise<InstallCapabilityResult> =>
  await service.post(
    '/capabilityLibrary/installCapabilityAsset',
    { assetUUID },
    { donNotShowError: true, donNotShowLoading: true } as CustomAxiosRequestConfig
  )

export const getCapabilityInstallModules = async (): Promise<string[]> =>
  (await service.get('/capabilityLibrary/getCapabilityInstallModules', {
    donNotShowError: true,
    donNotShowLoading: true,
  } as CustomAxiosRequestConfig)) ?? []
