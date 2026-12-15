import service from '@/lib/axios'
import type {
  NuwaFile,
  FileListRequest,
  FileListResponse,
  DeleteFileRequest,
  EditFileNameRequest,
  ImportUrlRequest,
  FileUploadResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/fileUploadAndDownload'

// ==================== 文件管理 API ====================

/**
 * 获取文件列表
 */
export const getFileList = async (params: FileListRequest): Promise<FileListResponse> => {
  return service.post(`${API_PREFIX}/getFileList`, params)
}

/**
 * 删除文件
 */
export const deleteFile = async (params: DeleteFileRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteFile`, params)
}

/**
 * 编辑文件名
 */
export const editFileName = async (params: EditFileNameRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/editFileName`, params)
}

/**
 * 导入URL
 */
export const importURL = async (params: ImportUrlRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/importURL`, params)
}

/**
 * 上传文件
 */
export const uploadFile = async (formData: FormData): Promise<FileUploadResponse> => {
  return service.post(`${API_PREFIX}/upload`, formData)
}
