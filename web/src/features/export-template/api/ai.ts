import service from '@/lib/axios'
import type { ButlerRequest, ButlerResponse } from '../types'

const AUTO_CODE_PREFIX = '/autoCode'

/**
 * @description AI助手
 */
export const butler = async (data: ButlerRequest): Promise<ButlerResponse> => {
  return service.post(`${AUTO_CODE_PREFIX}/butler`, data)
}
