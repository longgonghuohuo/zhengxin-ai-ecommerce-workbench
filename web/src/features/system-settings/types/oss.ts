// ================= OSS存储配置类型 =================

/**
 * 本地OSS配置
 */
export interface LocalOSSConfig {
  /** 本地文件访问路径 */
  path: string
  /** 本地文件存储路径 */
  'store-path': string
}

/**
 * 七牛OSS配置
 */
export interface QiniuOSSConfig {
  /** 存储区域 */
  zone: string
  /** 空间名称 */
  bucket: string
  /** CDN加速域名 */
  'img-path': string
  /** 是否使用https */
  'use-https': boolean
  /** accessKey */
  'access-key': string
  /** secretKey */
  'secret-key': string
  /** 是否使用CDN上传加速 */
  'use-cdn-domains': boolean
}

/**
 * 腾讯云COS配置
 */
export interface TencentCOSConfig {
  /** 存储桶名称 */
  bucket: string
  /** 所属地域 */
  region: string
  /** secretID */
  'secret-id': string
  /** secretKey */
  'secret-key': string
  /** 路径前缀 */
  'path-prefix': string
  /** 访问域名 */
  'base-url': string
}

/**
 * 阿里云OSS配置
 */
export interface AliyunOSSConfig {
  /** 区域 */
  endpoint: string
  /** accessKeyId */
  'access-key-id': string
  /** accessKeySecret */
  'access-key-secret': string
  /** 存储桶名称 */
  'bucket-name': string
  /** 访问域名 */
  'bucket-url': string
}

/**
 * 华为云OBS配置
 */
export interface HuaweiOBSConfig {
  /** 路径 */
  path: string
  /** 存储桶名称 */
  bucket: string
  /** 区域 */
  endpoint: string
  /** accessKey */
  'access-key': string
  /** secretKey */
  'secret-key': string
}

/**
 * Cloudflare R2配置
 */
export interface CloudflareR2Config {
  /** 路径 */
  path: string
  /** 存储桶名称 */
  bucket: string
  /** Base URL */
  'base-url': string
  /** Account ID */
  'account-id': string
  /** Access Key ID */
  'access-key-id': string
  /** Secret Access Key */
  'secret-access-key': string
}
