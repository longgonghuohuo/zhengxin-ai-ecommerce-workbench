/**
 * 第三方接口按次计费配置 API（平台级，仅超管；单价单位：分）
 */
import service from '@/lib/axios'

export interface ApiCallPrice {
  id: number
  scene: string
  name: string
  /** 每次调用单价（分，人民币） */
  priceCents: number
  enabled: boolean
}

export interface UpsertApiCallPriceRequest {
  id?: number
  scene: string
  name: string
  priceCents: number
  enabled: boolean
}

/** 获取全部接口计价 */
export const getApiCallPriceList = async (): Promise<ApiCallPrice[]> => {
  const res: { list: ApiCallPrice[] } = await service({
    url: '/org/getApiCallPriceList',
    method: 'get',
  })
  return res?.list ?? []
}

/** 新增/更新接口计价（按 scene upsert） */
export const upsertApiCallPrice = async (
  data: UpsertApiCallPriceRequest
): Promise<ApiCallPrice> => {
  return service({ url: '/org/upsertApiCallPrice', method: 'post', data })
}

/** 删除接口计价 */
export const deleteApiCallPrice = async (id: number): Promise<void> => {
  await service({ url: '/org/deleteApiCallPrice', method: 'post', data: { id } })
}

/** 同步接口目录：把各插件登记但表里还没有的场景以「停用+0价」补进来 */
export const syncApiCallCatalog = async (): Promise<{ added: number }> => {
  return service({ url: '/org/syncApiCallCatalog', method: 'post' })
}
