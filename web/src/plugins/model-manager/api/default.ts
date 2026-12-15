import service from '@/lib/axios'
import type { DefaultsConfig, SetDefaultRequest } from '../types'

/**
 * 获取所有默认模型配置
 */
export const getDefaults = async (): Promise<DefaultsConfig> => {
  return service({
    url: '/MM/default/list',
    method: 'get',
  })
}

/**
 * 设置默认模型
 */
export const setDefault = async (data: SetDefaultRequest): Promise<void> => {
  return service({
    url: '/MM/default/set',
    method: 'post',
    data,
  })
}
