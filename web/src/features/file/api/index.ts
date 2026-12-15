// 文件管理相关API
export { getFileList, deleteFile, editFileName, importURL, uploadFile } from './file-manage'

// 文件分类管理相关API
export { createCategory, deleteCategory, getCategoryList } from './category-manage'

// 文件工具函数
export {
  createUUID,
  getFileExtension,
  getFileNameWithoutExtension,
  isImageFile,
  formatFileSize,
  downloadFile,
  parseImportUrls,
} from './file-utils'

// 重新导出类型供外部使用
export type * from '../types'

// 导入函数用于对象导出
import { getFileList, deleteFile, editFileName, importURL, uploadFile } from './file-manage'

import { createCategory, deleteCategory, getCategoryList } from './category-manage'

import {
  createUUID,
  getFileExtension,
  getFileNameWithoutExtension,
  isImageFile,
  formatFileSize,
  downloadFile,
  parseImportUrls,
} from './file-utils'

// 保持向后兼容的API对象导出
export const fileApi = {
  getFileList,
  deleteFile,
  editFileName,
  importURL,
  uploadFile,
  createCategory,
  deleteCategory,
  getCategoryList,
}

export const fileUtils = {
  createUUID,
  getFileExtension,
  getFileNameWithoutExtension,
  isImageFile,
  formatFileSize,
  downloadFile,
  parseImportUrls,
}
