import service from '@/lib/axios'

/**
 * 系统字典选项接口
 */
export interface DictionaryOption {
  label: string
  value: string
  sort?: number
  status?: boolean
}

/**
 * 系统字典详情接口
 */
export interface SysDictionaryDetail {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

/**
 * 系统字典响应接口
 */
export interface SysDictionaryResponse {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  type: string
  status: boolean
  desc: string
  sysDictionaryDetails: SysDictionaryDetail[]
}

/**
 * 通过类型获取系统字典选项
 * @param type 字典类型
 * @returns Promise<DictionaryOption[]>
 */
export const getDictionaryOptions = async (type: string): Promise<DictionaryOption[]> => {
  try {
    const response = (await service.get('/sysDictionary/findSysDictionary', {
      params: { type },
    })) as { resysDictionary: SysDictionaryResponse }

    if (response?.resysDictionary?.sysDictionaryDetails) {
      return response.resysDictionary.sysDictionaryDetails
        .filter((detail: SysDictionaryDetail) => detail.status) // 只返回启用的选项
        .sort((a: SysDictionaryDetail, b: SysDictionaryDetail) => a.sort - b.sort) // 按排序字段排序
        .map((detail: SysDictionaryDetail) => ({
          label: detail.label,
          value: detail.value,
          sort: detail.sort,
          status: detail.status,
        }))
    }

    return []
  } catch (error) {
    console.error(`Failed to fetch dictionary options for type: ${type}`, error)
    return []
  }
}

/**
 * 根据值查找字典选项标签
 * @param options 字典选项列表
 * @param value 值
 * @returns 标签或原值
 */
export const getDictionaryLabel = (options: DictionaryOption[], value: string): string => {
  const option = options.find((opt) => opt.value === value)
  return option?.label || value
}

/**
 * 根据标签查找字典选项值
 * @param options 字典选项列表
 * @param label 标签
 * @returns 值或原标签
 */
export const getDictionaryValue = (options: DictionaryOption[], label: string): string => {
  const option = options.find((opt) => opt.label === label)
  return option?.value || label
}
