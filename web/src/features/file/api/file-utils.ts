import type { ImportUrlItem } from '../types'

// ==================== 文件工具函数 ====================

/**
 * 生成UUID
 */
export const createUUID = (): string => {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function (c) {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}

/**
 * 获取文件扩展名
 */
export const getFileExtension = (filename: string): string => {
  return filename.slice(((filename.lastIndexOf('.') - 1) >>> 0) + 2)
}

/**
 * 获取文件名（不含扩展名）
 */
export const getFileNameWithoutExtension = (filename: string): string => {
  return filename.substring(0, filename.lastIndexOf('.'))
}

/**
 * 判断是否为图片文件
 */
export const isImageFile = (tag: string): boolean => {
  const imageExtensions = ['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp', 'svg']
  return imageExtensions.includes(tag.toLowerCase())
}

/**
 * 格式化文件大小
 */
export const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

/**
 * 下载文件
 */
export const downloadFile = (url: string, filename: string): void => {
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

/**
 * 解析导入URL文本
 */
export const parseImportUrls = (text: string, classId: number): ImportUrlItem[] => {
  const lines = text.split('\n').filter((line) => line.trim())
  return lines.map((line) => {
    const parts = line.trim().split('|')
    let url: string
    let name: string

    if (parts.length > 1) {
      name = parts[0].trim()
      url = parts[1].trim()
    } else {
      url = parts[0].trim()
      const urlParts = url.split('/')
      const filename = urlParts[urlParts.length - 1]
      name = getFileNameWithoutExtension(filename)
    }

    return {
      name,
      url,
      classId,
      tag: getFileExtension(url),
      key: createUUID(),
    }
  })
}
