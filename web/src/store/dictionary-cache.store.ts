import { create } from 'zustand'
import service from '@/lib/axios'
import { getSystemParamByKey } from '@/features/system-params/api/system-param'
import type { DictOption, SysDictionary, SysDictionaryDetail } from '@/types/types'

interface DictionaryCacheState {
  // 字典映射缓存，key为字典类型，value为选项数组
  dictionaryMap: Record<string, DictOption[]>

  // 正在请求的字典类型，避免重复请求
  loadingMap: Record<string, Promise<DictOption[]> | undefined>

  // 设置字典映射
  setDictionaryMap: (dictionaryRes: Record<string, DictOption[]>) => void

  // 获取字典数据（带缓存）
  getDictionary: (type: string) => Promise<DictOption[]>
}

export const useDictionaryCacheStore = create<DictionaryCacheState>((set, get) => ({
  dictionaryMap: {},
  loadingMap: {},

  setDictionaryMap: (dictionaryRes: Record<string, DictOption[]>) => {
    set((state) => ({
      dictionaryMap: { ...state.dictionaryMap, ...dictionaryRes },
    }))
  },

  getDictionary: async (type: string) => {
    const state = get()

    // 如果缓存中已存在且有数据，直接返回
    if (state.dictionaryMap[type] && state.dictionaryMap[type].length > 0) {
      return state.dictionaryMap[type]
    }

    // 如果正在请求中，返回相同的Promise，避免重复请求
    const existingPromise = state.loadingMap[type]
    if (existingPromise) {
      return existingPromise
    }

    // 创建新的请求Promise
    const requestPromise = (async () => {
      try {
        const res: { resysDictionary: SysDictionary } = await service.get(
          '/sysDictionary/findSysDictionary',
          {
            params: { type },
          }
        )

        if (res?.resysDictionary) {
          const details: SysDictionaryDetail[] = res.resysDictionary.sysDictionaryDetails || []
          const dict: DictOption[] = details
            .filter((item: SysDictionaryDetail) => item.status) // 只返回状态为true的项
            .sort((a: SysDictionaryDetail, b: SysDictionaryDetail) => a.sort - b.sort) // 按排序字段排序
            .map((item: SysDictionaryDetail) => ({
              label: item.label,
              value: item.value,
              extend: item.extend,
            }))

          // 缓存结果
          const dictionaryRes = { [res.resysDictionary.type]: dict }
          get().setDictionaryMap(dictionaryRes)

          return dict
        }

        return []
      } catch (error) {
        console.error(`获取字典数据失败 (${type}):`, error)
        return []
      } finally {
        // 请求完成后清理loading状态
        set((state) => {
          const newLoadingMap = { ...state.loadingMap }
          newLoadingMap[type] = undefined
          return { loadingMap: newLoadingMap }
        })
      }
    })()

    // 保存请求Promise
    set((state) => ({
      loadingMap: { ...state.loadingMap, [type]: requestPromise },
    }))

    return requestPromise
  },
}))

// 字典文字展示方法
export const showDictLabel = (
  dict: DictOption[],
  code: string,
  keyCode: keyof DictOption = 'value',
  valueCode: keyof DictOption = 'label'
): string => {
  if (!dict || !Array.isArray(dict)) {
    return ''
  }

  const dictMap: Record<string, string> = {}
  dict.forEach((item) => {
    const key = item[keyCode]
    const value = item[valueCode]
    if (key && value) {
      dictMap[key] = value
    }
  })

  return dictMap[code] || ''
}

// 获取字典方法（全局使用）
export const getDict = async (type: string): Promise<DictOption[]> => {
  const store = useDictionaryCacheStore.getState()
  return await store.getDictionary(type)
}

// 获取系统参数
export const getParams = async (key: string): Promise<string> => {
  try {
    const value = await getSystemParamByKey({ key })
    return value
  } catch (error) {
    console.error(`获取系统参数失败 (${key}):`, error)
    return ''
  }
}
