// ================= 系统配置相关类型 =================

/**
 * 系统配置
 */
export interface SystemConfig {
  system: {
    addr: number
    'db-type': 'mysql' | 'pgsql' | 'mssql' | 'sqlite' | 'oracle'
    'oss-type': 'local' | 'qiniu' | 'tencent-cos' | 'aliyun-oss' | 'huawei-obs' | 'cloudflare-r2'
    'use-multipoint': boolean
    'use-redis': boolean
    'use-mongo': boolean
    'use-strict-auth': boolean
    'iplimit-count': number
    'iplimit-time': number
    'router-prefix': string
  }
  jwt?: {
    'signing-key': string
    'expires-time': string
    'buffer-time': string
    issuer: string
  }
  mysql?: {
    path: string
    port: string
    config: string
    'db-name': string
    username: string
    password: string
    'max-idle-conns': number
    'max-open-conns': number
    'log-mode': string
    'log-zap': boolean
  }
  pgsql?: {
    path: string
    port: string
    config: string
    'db-name': string
    username: string
    password: string
    'max-idle-conns': number
    'max-open-conns': number
    'log-mode': string
    'log-zap': boolean
  }
  redis?: {
    addr: string
    password: string
    db: number
  }
  mongo?: {
    coll: string
    options: string
    database: string
    username: string
    password: string
    'auth-source': string
    'min-pool-size': number
    'max-pool-size': number
    'socket-timeout-ms': number
  }
  local?: {
    path: string
    'store-path': string
  }
  qiniu?: {
    zone: string
    bucket: string
    'img-path': string
    'use-https': boolean
    'access-key': string
    'secret-key': string
    'use-cdn-domains': boolean
  }
  'tencent-cos'?: {
    bucket: string
    region: string
    'secret-id': string
    'secret-key': string
    'base-url': string
    'path-prefix': string
  }
  'aliyun-oss'?: {
    endpoint: string
    'access-key-id': string
    'access-key-secret': string
    'bucket-name': string
    'bucket-url': string
    'base-path': string
  }
  'huawei-obs'?: {
    path: string
    bucket: string
    endpoint: string
    'access-key': string
    'secret-key': string
  }
  'cloudflare-r2'?: {
    path: string
    bucket: string
    'base-url': string
    'account-id': string
    'access-key-id': string
    'secret-access-key': string
  }
}

/**
 * 系统配置请求
 */
export interface SetSystemConfigRequest {
  config: SystemConfig
}

/**
 * 系统配置响应
 */
export interface SystemConfigResponse {
  config: SystemConfig
}

/**
 * 重载系统请求
 */
export interface ReloadSystemRequest {
  // 可以为空对象
}

/**
 * 系统配置验证结果
 */
export interface ConfigValidationResult {
  valid: boolean
  errors: string[]
}
