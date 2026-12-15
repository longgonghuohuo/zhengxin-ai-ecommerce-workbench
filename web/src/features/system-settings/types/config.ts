// ================= 完整系统配置类型 =================

import type {
  SystemConfig as SystemBaseConfig,
  JWTConfig,
  ZapConfig,
  RedisConfig,
  EmailConfig,
  CaptchaConfig,
  ExcelConfig,
  AutocodeConfig,
} from './system'
import type { DatabaseConfig, MongoConfig } from './database'
import type {
  LocalOSSConfig,
  QiniuOSSConfig,
  TencentCOSConfig,
  AliyunOSSConfig,
  HuaweiOBSConfig,
  CloudflareR2Config,
} from './oss'

/**
 * 完整的系统配置
 */
export interface SystemConfig {
  /** 系统配置 */
  system: SystemBaseConfig
  /** JWT配置 */
  jwt: JWTConfig
  /** 日志配置 */
  zap: ZapConfig
  /** Redis配置 */
  redis: RedisConfig
  /** 邮箱配置 */
  email: EmailConfig
  /** 验证码配置 */
  captcha: CaptchaConfig
  /** 数据库配置 */
  mysql: DatabaseConfig
  pgsql: DatabaseConfig
  mssql: DatabaseConfig
  sqlite: DatabaseConfig
  oracle: DatabaseConfig
  /** OSS配置 */
  local: LocalOSSConfig
  qiniu: QiniuOSSConfig
  'tencent-cos': TencentCOSConfig
  'aliyun-oss': AliyunOSSConfig
  'hua-wei-obs': HuaweiOBSConfig
  'cloudflare-r2': CloudflareR2Config
  /** Excel配置 */
  excel: ExcelConfig
  /** 自动化代码配置 */
  autocode: AutocodeConfig
  /** Mongo配置 */
  mongo: MongoConfig
}

/**
 * 系统设置状态
 */
export interface SystemSettingsState {
  /** 系统配置 */
  config: SystemConfig | null
  /** 加载状态 */
  loading: boolean
  /** 错误信息 */
  error: string | null
}

/**
 * 系统设置API请求类型
 */
export interface SetSystemConfigRequest {
  config: SystemConfig
}

/**
 * 系统设置API响应类型
 */
export interface SystemConfigResponse {
  config: SystemConfig
}
