import service from './axios'
import * as qiniu from 'qiniu-js'

// Define the interface for the token response data
export interface UploadTokenResponseData {
  token: string
  domain: string
}

// 视频信息接口
export interface VideoInfo {
  duration: number // 视频时长(秒)
  width: number // 视频宽度
  height: number // 视频高度
  size: number // 文件大小(字节)
  type: string // 文件类型
  name: string // 文件名
}

// 视频上传结果接口
export interface VideoUploadResult {
  videoUrl: string // 视频URL
  thumbnailUrl: string // 封面图URL
  videoInfo: VideoInfo // 视频信息
}

const fileApiBase = '/fileUploadAndDownload' // Base path from Go router

/**
 * Get an upload token from the backend for direct Qiniu uploads.
 * Corresponds to /client/fileUploadAndDownload/getUploadToken
 */
export const getUploadToken = async (): Promise<UploadTokenResponseData> => {
  try {
    const data: UploadTokenResponseData = await service.get(`${fileApiBase}/getUploadToken`)
    return data
  } catch (error) {
    console.error('API Error (getUploadToken):', error)
    throw error
  }
}


/**
 * 从视频文件生成缩略图
 * @param file 视频文件
 * @param time 截取时间点(秒)，默认为1秒
 * @returns Promise<Blob> 缩略图Blob
 */
export const generateVideoThumbnail = (file: File, time: number = 1): Promise<Blob> => {
  return new Promise((resolve, reject) => {
    const video = document.createElement('video')
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')

    if (!ctx) {
      reject(new Error('无法创建Canvas上下文'))
      return
    }

    video.preload = 'metadata'
    video.src = URL.createObjectURL(file)

    video.addEventListener('loadedmetadata', () => {
      // 设置canvas尺寸
      canvas.width = video.videoWidth
      canvas.height = video.videoHeight

      // 设置截取时间点
      video.currentTime = Math.min(time, video.duration)
    })

    video.addEventListener('seeked', () => {
      try {
        // 绘制视频帧到canvas
        ctx.drawImage(video, 0, 0, canvas.width, canvas.height)

        // 转换为Blob
        canvas.toBlob(
          (blob) => {
            URL.revokeObjectURL(video.src)
            if (blob) {
              resolve(blob)
            } else {
              reject(new Error('生成缩略图失败'))
            }
          },
          'image/jpeg',
          0.8
        )
      } catch (error) {
        URL.revokeObjectURL(video.src)
        reject(error)
      }
    })

    video.addEventListener('error', (e) => {
      URL.revokeObjectURL(video.src)
      reject(new Error('视频加载失败'))
    })
  })
}

/**
 * 获取视频文件信息
 * @param file 视频文件
 * @returns Promise<VideoInfo> 视频信息
 */
export const getVideoInfo = (file: File): Promise<VideoInfo> => {
  return new Promise((resolve, reject) => {
    const video = document.createElement('video')
    video.preload = 'metadata'
    video.src = URL.createObjectURL(file)

    video.addEventListener('loadedmetadata', () => {
      const videoInfo: VideoInfo = {
        duration: video.duration,
        width: video.videoWidth,
        height: video.videoHeight,
        size: file.size,
        type: file.type,
        name: file.name,
      }

      URL.revokeObjectURL(video.src)
      resolve(videoInfo)
    })

    video.addEventListener('error', () => {
      URL.revokeObjectURL(video.src)
      reject(new Error('无法获取视频信息'))
    })
  })
}

/**
 * 上传视频文件到七牛云，使用七牛云视频处理获取封面图
 * @param file 视频文件
 * @param prefix 上传路径前缀
 * @param onProgress 进度回调
 * @returns Promise<VideoUploadResult> 上传结果
 */
export const uploadVideoWithThumbnail = async (
  file: File,
  prefix?: string,
  onProgress?: (percent: number, stage: 'video' | 'thumbnail' | 'info') => void
): Promise<VideoUploadResult> => {
  try {
    // 1. 获取视频信息
    onProgress?.(0, 'info')
    const videoInfo = await getVideoInfo(file)
    onProgress?.(30, 'info')

    // 2. 上传视频文件
    onProgress?.(30, 'video')
    const videoUrl = await uploadFileDirectlyToQiniu(
      file,
      prefix ? `${prefix}/videos` : 'videos',
      (percent) => {
        // 视频上传占总进度的70% (30% -> 100%)
        const adjustedPercent = 30 + percent * 0.7
        onProgress?.(adjustedPercent, 'video')
      }
    )

    // 3. 使用七牛云视频处理功能生成封面图URL
    // 七牛云视频处理：vframe/jpg/offset/1
    // offset/1 表示第1秒的帧，保持原视频尺寸比例
    const thumbnailUrl = `${videoUrl}?vframe/jpg/offset/1`

    onProgress?.(100, 'thumbnail')

    return {
      videoUrl,
      thumbnailUrl,
      videoInfo,
    }
  } catch (error) {
    console.error('视频上传失败:', error)
    throw error
  }
}

/**
 * Generate a unique filename with timestamp to avoid naming conflicts
 * @param originalName The original filename
 * @returns A unique filename with timestamp
 */
const generateUniqueFilename = (originalName: string): string => {
  const timestamp = Date.now()
  const randomSuffix = Math.random().toString(36).substring(2, 8)
  const lastDotIndex = originalName.lastIndexOf('.')

  if (lastDotIndex === -1) {
    // No extension
    return `${originalName}_${timestamp}_${randomSuffix}`
  }

  const nameWithoutExt = originalName.substring(0, lastDotIndex)
  const extension = originalName.substring(lastDotIndex)
  return `${nameWithoutExt}_${timestamp}_${randomSuffix}${extension}`
}

/**
 * Uploads a file directly to Qiniu using qiniu-js.
 * Fetches the upload token from the backend.
 * @param file The File object to upload.
 * @param prefix Optional prefix (directory path) for the file in Qiniu.
 * @param onProgress Optional callback function for upload progress updates (receives percentage 0-100).
 * @returns A promise that resolves with the final URL of the uploaded file.
 */
export const uploadFileDirectlyToQiniu = (
  file: File,
  prefix?: string,
  onProgress?: (percent: number) => void
): Promise<string> => {
  return new Promise((resolve, reject) => {
    // 1. Get upload token and domain
    getUploadToken()
      .then(({ token, domain }) => {
        // 2. Generate unique filename to avoid conflicts
        const uniqueFilename = generateUniqueFilename(file.name)

        // 3. Configure Qiniu upload with unique filename
        const key = prefix ? `${prefix.replace(/\/$/, '')}/${uniqueFilename}` : uniqueFilename // Ensure prefix doesn't end with /

        console.log(`Uploading file: ${file.name} -> ${uniqueFilename}`)

        const config = {
          useCdnDomain: true, // Use the CDN domain provided
          // region: qiniu.region.z0 // Example: Specify region if needed (e.g., z0, z1, z2, na0, as0)
          // You might need to determine the correct region based on your bucket
        }
        const putExtra = {
          fname: file.name, // Keep original filename in metadata
          params: {}, // Optional custom variables
          mimeType: file.type ? file.type : undefined, // Specify mime type if available
        }

        // 4. Start the upload and handle observable
        const observable = qiniu.upload(file, key, token, putExtra, config)

        const subscription = observable.subscribe({
          next(res) {
            // Update progress
            onProgress?.(res.total.percent)
          },
          error(err) {
            // Handle error
            console.error('Qiniu Upload Error:', err)
            subscription.unsubscribe() // Clean up subscription
            reject(new Error(`Qiniu upload failed: ${err.message || err}`))
          },
          complete(res) {
            // Handle completion
            console.log('Qiniu Upload Complete:', res)
            const finalUrl = `${/^(http:|https:)/.test(domain) ? '' : 'http://'}${domain}/${res.key}` // Construct final URL
            console.log('Final URL:', finalUrl)
            subscription.unsubscribe() // Clean up subscription
            resolve(finalUrl)
          },
        })
      })
      .catch((error) => {
        // Handle errors from getUploadToken or initial setup
        console.error('API Error (uploadFileDirectlyToQiniu):', error)
        reject(error instanceof Error ? error : new Error('Failed to initiate direct upload'))
      })
  })
}
