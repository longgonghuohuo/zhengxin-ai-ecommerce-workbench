import service from '@/lib/axios'
import type {
  UploadTokenRequest,
  UploadTokenResponse,
  UploadRequest,
  UploadResponse
} from '../types'

export const getUploadToken = async (data?: UploadTokenRequest): Promise<UploadTokenResponse> => {
  return service.get('/fileUploadAndDownload/getUploadToken', { params: data })
}

export const uploadAgentAvatar = async (file: File): Promise<string> => {
  const qiniuPrefix = 'agent-avatars'
  return uploadFileDirectlyToQiniu(file, qiniuPrefix)
}

export const uploadFileDirectlyToQiniu = async (
  file: File,
  prefix?: string,
  onProgress?: (percent: number) => void
): Promise<string> => {
  try {
    const tokenResponse = await getUploadToken({ prefix })
    const token = tokenResponse.token
    const domain = tokenResponse.domain

    const formData = new FormData()
    formData.append('file', file)
    formData.append('token', token)

    const key = prefix ? `${prefix}/${Date.now()}-${file.name}` : `${Date.now()}-${file.name}`
    formData.append('key', key)

    const response = await fetch('https://upload.qiniup.com', {
      method: 'POST',
      body: formData,
    })

    if (!response.ok) {
      throw new Error(`Upload failed: ${response.statusText}`)
    }

    const result = await response.json()
    // 拼接完整的 URL：domain + key
    const fileKey = result.key || key
    return domain ? `${domain}/${fileKey}` : fileKey
  } catch (error) {
    console.error('Upload error:', error)
    throw error
  }
}