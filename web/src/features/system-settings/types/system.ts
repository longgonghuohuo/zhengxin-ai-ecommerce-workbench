// ================= 系统基础配置类型 =================

/**
 * 系统基础配置
 */
export interface SystemConfig {
  /** 端口 */
  addr: number
  /** 数据库类型 */
  'db-type': 'mysql' | 'pgsql' | 'mssql' | 'sqlite' | 'oracle'
  /** OSS类型 */
  'oss-type': 'local' | 'qiniu' | 'tencent-cos' | 'aliyun-oss' | 'huawei-obs' | 'cloudflare-r2'
  /** 多点登录拦截 */
  'use-multipoint': boolean
  /** 开启redis */
  'use-redis': boolean
  /** 开启Mongo */
  'use-mongo': boolean
  /** 严格角色模式 */
  'use-strict-auth': boolean
  /** 限流次数 */
  'iplimit-count': number
  /** 限流时间 */
  'iplimit-time': number
  /** 全局路由前缀 */
  'router-prefix': string
}

/**
 * JWT配置
 */
export interface JWTConfig {
  /** 签名密钥 */
  'signing-key': string
  /** 有效期 */
  'expires-time': string
  /** 缓冲期 */
  'buffer-time': string
  /** 签发者 */
  issuer: string
}

/**
 * 日志配置
 */
export interface ZapConfig {
  /** 日志级别 */
  level: 'off' | 'fatal' | 'error' | 'warn' | 'info' | 'debug' | 'trace'
  /** 输出格式 */
  format: 'console' | 'json'
  /** 日志前缀 */
  prefix: string
  /** 日志文件夹 */
  director: string
  /** 编码级 */
  'encode-level': string
  /** 栈名 */
  'stacktrace-key': string
  /** 日志留存时间 */
  'retention-day': number
  /** 显示行 */
  'show-line': boolean
  /** 输出控制台 */
  'log-in-console': boolean
}

/**
 * Redis配置
 */
export interface RedisConfig {
  /** 名称 */
  name: string
  /** 数据库 */
  db: number
  /** 地址 */
  addr: string
  /** 密码 */
  password: string
  /** 是否使用集群 */
  useCluster: boolean
  /** 集群地址列表 */
  clusterAddrs: string[]
}

/**
 * 邮箱配置
 */
export interface EmailConfig {
  /** 接收者邮箱 */
  to: string
  /** 端口 */
  port: number
  /** 发送者邮箱 */
  from: string
  /** 主机 */
  host: string
  /** 是否SSL */
  'is-ssl': boolean
  /** 密钥 */
  secret: string
}

/**
 * 验证码配置
 */
export interface CaptchaConfig {
  /** 字符长度 */
  'key-long': number
  /** 图片宽度 */
  'img-width': number
  /** 图片高度 */
  'img-height': number
}

/**
 * Excel配置
 */
export interface ExcelConfig {
  /** 合成目标地址 */
  dir: string
}

/**
 * 自动化代码配置
 */
export interface AutocodeConfig {
  /** 是否自动重启 */
  'transfer-restart': boolean
  /** 项目根路径 */
  root: string
  /** 后端代码地址 */
  server: string
  /** 后端API文件夹地址 */
  'server-api': string
  /** 后端Initialize文件夹 */
  'server-initialize': string
  /** 后端Model文件地址 */
  'server-model': string
  /** 后端Request文件夹地址 */
  'server-request': string
  /** 后端Router文件夹地址 */
  'server-router': string
  /** 后端Service文件夹地址 */
  'server-service': string
  /** 前端文件夹地址 */
  web: string
  /** 前端API文件夹地址 */
  'web-api': string
  /** 前端Form文件夹地址 */
  'web-form': string
  /** 前端Table文件夹地址 */
  'web-table': string
}
