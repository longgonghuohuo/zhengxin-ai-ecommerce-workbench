// ================= 系统设置类型统一导出 =================

// 系统基础配置类型
export type {
  SystemConfig as SystemBaseConfig,
  JWTConfig,
  ZapConfig,
  RedisConfig,
  EmailConfig,
  CaptchaConfig,
  ExcelConfig,
  AutocodeConfig,
} from './system'

// 数据库配置类型
export type { DatabaseConfig, MongoConfig } from './database'

// OSS存储配置类型
export type {
  LocalOSSConfig,
  QiniuOSSConfig,
  TencentCOSConfig,
  AliyunOSSConfig,
  HuaweiOBSConfig,
  CloudflareR2Config,
} from './oss'

// 完整配置和状态类型
export type {
  SystemConfig,
  SystemSettingsState,
  SetSystemConfigRequest,
  SystemConfigResponse,
} from './config'
