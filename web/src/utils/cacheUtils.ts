/**
 * 缓存清理工具
 * 提供各种缓存清理功能
 */

// 文件上传相关的缓存键
export const UPLOAD_CACHE_KEYS = {
  // 普通文件上传缓存
  FILE_UPLOAD: 'file-upload-cache',
  UPLOAD_PROGRESS: 'upload-progress',
  UPLOAD_TEMP_FILES: 'upload-temp-files',

  // 断点续传缓存
  BREAKPOINT_UPLOAD: 'breakpoint-upload-cache',
  CHUNK_UPLOAD_PROGRESS: 'chunk-upload-progress',
  FILE_CHUNKS_TEMP: 'file-chunks-temp',
  FILE_CHUNKS_CACHE: 'file-chunks-cache',
  UPLOAD_FILE_MD5: 'upload-file-md5-cache',
} as const

/**
 * 清除指定的缓存键
 * @param keys 要清除的缓存键数组
 * @param storageTypes 要清除的存储类型，默认清除 localStorage 和 sessionStorage
 */
export const clearCacheKeys = (
  keys: string[],
  storageTypes: ('localStorage' | 'sessionStorage')[] = ['localStorage', 'sessionStorage']
) => {
  try {
    storageTypes.forEach((storageType) => {
      const storage = window[storageType]
      keys.forEach((key) => {
        storage.removeItem(key)
      })
    })
    console.log('缓存键已清理:', keys)
  } catch (error) {
    console.warn('清理缓存键时出错:', error)
  }
}

/**
 * 清除文件上传相关的所有缓存
 */
export const clearFileUploadCache = () => {
  const keys = [
    UPLOAD_CACHE_KEYS.FILE_UPLOAD,
    UPLOAD_CACHE_KEYS.UPLOAD_PROGRESS,
    UPLOAD_CACHE_KEYS.UPLOAD_TEMP_FILES,
    UPLOAD_CACHE_KEYS.FILE_CHUNKS_CACHE,
  ]

  clearCacheKeys(keys)
  console.log('文件上传缓存已清理')
}

/**
 * 清除断点续传相关的缓存
 * @param fileMd5 可选的文件MD5，用于清除特定文件的缓存
 */
export const clearBreakpointUploadCache = (fileMd5?: string) => {
  // 清除通用缓存
  const generalKeys = [
    UPLOAD_CACHE_KEYS.BREAKPOINT_UPLOAD,
    UPLOAD_CACHE_KEYS.CHUNK_UPLOAD_PROGRESS,
    UPLOAD_CACHE_KEYS.FILE_CHUNKS_TEMP,
    UPLOAD_CACHE_KEYS.UPLOAD_FILE_MD5,
  ]

  clearCacheKeys(generalKeys)

  // 如果有文件MD5，清除特定文件的缓存
  if (fileMd5) {
    const specificKeys = [
      `file-chunks-${fileMd5}`,
      `upload-progress-${fileMd5}`,
      `chunk-status-${fileMd5}`,
      `chunk-upload-${fileMd5}`,
    ]

    clearCacheKeys(specificKeys)
    console.log('断点续传缓存已清理', `(文件MD5: ${fileMd5})`)
  } else {
    console.log('断点续传缓存已清理')
  }
}

/**
 * 清除所有上传相关的缓存
 */
export const clearAllUploadCache = () => {
  clearFileUploadCache()
  clearBreakpointUploadCache()
  console.log('所有上传缓存已清理')
}

/**
 * 清除IndexedDB中的上传相关数据
 * @param dbName 数据库名称
 * @param storeName 存储对象名称
 */
export const clearIndexedDBUploadCache = async (
  dbName: string = 'upload-cache-db',
  storeName: string = 'upload-files'
) => {
  try {
    if (!('indexedDB' in window)) {
      console.warn('当前浏览器不支持 IndexedDB')
      return
    }

    return new Promise<void>((resolve, reject) => {
      const deleteRequest = indexedDB.deleteDatabase(dbName)

      deleteRequest.onsuccess = () => {
        console.log(`IndexedDB 数据库 ${dbName} 已删除`)
        resolve()
      }

      deleteRequest.onerror = () => {
        console.error(`删除 IndexedDB 数据库 ${dbName} 失败`)
        reject(deleteRequest.error)
      }

      deleteRequest.onblocked = () => {
        console.warn(`删除 IndexedDB 数据库 ${dbName} 被阻塞`)
      }
    })
  } catch (error) {
    console.warn('清理 IndexedDB 上传缓存时出错:', error)
  }
}

/**
 * 根据文件上传响应自动清理缓存
 * @param response 文件上传的响应对象
 * @param fileMd5 可选的文件MD5
 */
export const autoCleanUploadCache = (
  response: { code: number; msg?: string; data?: any },
  fileMd5?: string
) => {
  // 检查是否上传成功
  if (response.code === 0) {
    // 如果是文件创建成功，清理普通上传缓存
    if (response.msg === '文件创建成功') {
      clearFileUploadCache()
    }

    // 如果有文件MD5，可能是断点续传，清理断点续传缓存
    if (fileMd5) {
      clearBreakpointUploadCache(fileMd5)
    }

    console.log('已根据上传响应自动清理缓存')
  }
}
