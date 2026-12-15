import { format } from 'date-fns'
import service from '@/lib/axios'
import type { DictOption } from '@/types/types'
import { getDict } from '@/store/dictionary-cache.store'

// 字典数据获取函数（使用缓存store）
export const getDictFunc = async (dictType: string): Promise<DictOption[]> => {
  return await getDict(dictType)
}

// 格式化日期
export const formatDate = (date: string | Date | undefined): string => {
  if (!date) return ''
  try {
    const dateObj = typeof date === 'string' ? new Date(date) : date
    // 检查日期是否有效
    if (isNaN(dateObj.getTime())) {
      return ''
    }
    return format(dateObj, 'yyyy-MM-dd HH:mm:ss')
  } catch {
    return ''
  }
}

// 格式化日期为月日格式
export const formatDateWithMMDD = (date: string | Date | number | undefined): string => {
  if (!date) return ''
  try {
    const dateObj =
      typeof date === 'string' ? new Date(date) : typeof date === 'number' ? new Date(date) : date
    // 检查日期是否有效
    if (isNaN(dateObj.getTime())) {
      return ''
    }
    return format(dateObj, 'MM-dd HH:mm')
  } catch {
    return ''
  }
}

// 格式化完整日期时间
export const formatDateTime = (date: string | Date | undefined): string => {
  if (!date) return ''
  try {
    const dateObj = typeof date === 'string' ? new Date(date) : date
    // 检查日期是否有效
    if (isNaN(dateObj.getTime())) {
      return ''
    }
    return format(dateObj, 'yyyy-MM-dd HH:mm:ss')
  } catch {
    return ''
  }
}

// 格式化布尔值
export const formatBoolean = (value: boolean | undefined): string => {
  if (value === undefined || value === null) return ''
  return value ? '是' : '否'
}

// 过滤字典数据
export const filterDict = (value: any, options: Array<{ label: string; value: any }>): string => {
  if (value === undefined || value === null) return ''
  const option = options.find((item) => item.value === value)
  return option ? option.label : String(value)
}

// 过滤数据源
export const filterDataSource = (
  value: any,
  dataSource: Array<{ label: string; value: any }> | undefined
): string => {
  if (!dataSource || value === undefined || value === null) return ''
  const option = dataSource.find((item) => item.value === value)
  return option ? option.label : String(value)
}

// 返回图片数组显示
export const returnArrImg = (urls: string[] | undefined): string => {
  if (!urls || !Array.isArray(urls) || urls.length === 0) return ''
  return `${urls.length} 张图片`
}

// 下载文件
export const onDownloadFile = (fileUrl: string | undefined) => {
  if (!fileUrl) return

  const url = getUrl(fileUrl)
  const link = document.createElement('a')
  link.href = url
  link.download = fileUrl.split('/').pop() || 'download'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

// 获取完整URL
export const getUrl = (url: string | undefined): string => {
  if (!url) return ''
  if (url.startsWith('http')) return url
  // 对于相对路径，通过 API 代理访问
  // Vite 会将 /api 代理到后端服务器
  return url.startsWith('/') ? `/api${url}` : `/api/${url}`
}
