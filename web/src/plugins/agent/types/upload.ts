export interface UploadTokenRequest {
  prefix?: string
}

export interface UploadTokenResponse {
  token: string
  domain: string
}

export interface UploadRequest {
  file: File
  prefix?: string
  onProgress?: (percent: number) => void
}

export interface UploadResponse {
  url: string
  filename: string
  size: number
}