/**
 * 组织工具开关（黑名单）API
 * 黑名单级联语义：禁用某节点的工具 = 该节点及其子部门/子公司的工作台不再显示该工具入口。
 * 权限在 service 内校验：设置仅超管，回显 888/8881 可调。
 * 注意：本文件不进 api/index.ts 共享桶，页面直接按文件路径 import。
 */

import service from '@/lib/axios'

/** 全量设置某组织节点的禁用工具清单（集合语义：传入即全部禁用 key，空数组 = 全部可用） */
export interface SetOrgToolBansRequest {
  orgID: number
  toolKeys: string[]
}

/**
 * 某组织节点直接设置的禁用工具 key 清单（管理面板回显，非级联结果）
 */
export const getOrgToolBans = async (orgID: number): Promise<string[]> => {
  const keys: string[] = await service.get('/org/getOrgToolBans', { params: { orgID } })
  return Array.isArray(keys) ? keys : []
}

/**
 * 全量设置某组织节点的禁用工具清单（仅超管 888）
 */
export const setOrgToolBans = async (data: SetOrgToolBansRequest): Promise<void> => {
  await service.post('/org/setOrgToolBans', data)
}
