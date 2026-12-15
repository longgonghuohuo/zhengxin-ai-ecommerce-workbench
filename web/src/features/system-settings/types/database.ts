// ================= 数据库配置类型 =================

/**
 * 数据库配置
 */
export interface DatabaseConfig {
  /** 用户名 */
  username: string
  /** 密码 */
  password: string
  /** 地址 */
  path: string
  /** 端口 */
  port: string
  /** 数据库名 */
  'db-name': string
  /** 前缀 */
  prefix: string
  /** 配置参数 */
  config: string
  /** 复数表 */
  singular: boolean
  /** 引擎 */
  engine: string
  /** 最大空闲连接 */
  'max-idle-conns': number
  /** 最大打开连接 */
  'max-open-conns': number
  /** 写入日志 */
  'log-zap': boolean
  /** 日志模式 */
  'log-mode': 'off' | 'fatal' | 'error' | 'warn' | 'info' | 'debug' | 'trace'
}

/**
 * Mongo配置
 */
export interface MongoConfig {
  /** 集合名 */
  coll: string
  /** 选项 */
  options: string
  /** 数据库名 */
  database: string
  /** 用户名 */
  username: string
  /** 密码 */
  password: string
  /** 最小连接池 */
  'min-pool-size': number
  /** 最大连接池 */
  'max-pool-size': number
  /** socket超时时间 */
  'socket-timeout-ms': number
  /** 连接超时时间 */
  'connect-timeout-ms': number
  /** 是否开启zap日志 */
  'is-zap': boolean
  /** 主机列表 */
  hosts: Array<{
    host: string
    port: string
  }>
}
