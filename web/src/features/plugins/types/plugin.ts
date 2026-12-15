// ================= 插件基础类型 =================

/**
 * 插件基本信息
 */
export interface PluginInfo {
  id: string
  name: string
  title: string
  version: string
  description: string
  author: string
  homepage?: string
  repository?: string
  license?: string
  tags?: string[]
  category: string
  icon?: string
  screenshots?: string[]
  downloadCount: number
  rating: number
  ratingCount: number
  size: string
  lastUpdated: string
  minSystemVersion?: string
  dependencies?: string[]
  permissions?: string[]
}

/**
 * 插件安装状态
 */
export enum PluginStatus {
  NotInstalled = 'not-installed',
  Installing = 'installing',
  Installed = 'installed',
  Active = 'active',
  Inactive = 'inactive',
  Updating = 'updating',
  Error = 'error',
}

/**
 * 已安装的插件
 */
export interface InstalledPlugin extends PluginInfo {
  status: PluginStatus
  installedVersion: string
  installDate: string
  lastActiveDate?: string
  config?: Record<string, any>
  errorMessage?: string
}

/**
 * 插件详情
 */
export interface PluginDetail extends PluginInfo {
  readme?: string
  changelog?: string
  documentation?: string
  supportUrl?: string
  issues?: PluginIssue[]
  reviews?: PluginReview[]
}

/**
 * 插件问题
 */
export interface PluginIssue {
  id: string
  title: string
  description: string
  status: 'open' | 'closed'
  createdAt: string
  author: string
}

/**
 * 插件评价
 */
export interface PluginReview {
  id: string
  rating: number
  comment: string
  author: string
  createdAt: string
  helpful: number
}

/**
 * 插件分类
 */
export interface PluginCategory {
  id: string
  name: string
  description: string
  icon?: string
  count: number
}

/**
 * 插件统计
 */
export interface PluginStats {
  totalPlugins: number
  installedPlugins: number
  activePlugins: number
  categories: PluginCategory[]
  popularPlugins: PluginInfo[]
  recentPlugins: PluginInfo[]
}

/**
 * 插件配置
 */
export interface PluginConfig {
  enabled: boolean
  settings: Record<string, any>
}

// ================= 插件安装/打包类型 =================

/**
 * 插件安装模式
 */
export enum PluginInstallMode {
  Install = 'install', // 新安装（默认）
  Overwrite = 'overwrite', // 覆盖安装
  Update = 'update', // 更新安装
  Reinstall = 'reinstall', // 重新安装
}

/**
 * 插件冲突处理策略
 */
export enum PluginConflictStrategy {
  Ask = 'ask', // 询问用户
  Skip = 'skip', // 跳过冲突文件
  Overwrite = 'overwrite', // 覆盖冲突文件
  Backup = 'backup', // 备份后覆盖
}

/**
 * 插件安装请求
 */
export interface PluginInstallRequest {
  pluginId?: string
  file?: File
  url?: string
  // 新增安装选项
  installMode?: PluginInstallMode
  conflictStrategy?: PluginConflictStrategy
  autoActivate?: boolean
  createBackup?: boolean
  skipDependencyCheck?: boolean
  force?: boolean
}

/**
 * 插件冲突信息
 */
export interface PluginConflictInfo {
  filePath: string
  action: string
  backupPath?: string
  errorMessage?: string
}

/**
 * 插件安装响应
 */
export interface PluginInstallResponse {
  success: boolean
  message: string
  plugin?: InstalledPlugin
  logs?: string[]
  backupPath?: string
  conflictInfo?: PluginConflictInfo[]
}

/**
 * 插件打包设置
 */
export interface PluginPackageSettings {
  publicRelease?: boolean // 公开发布
  allowComments?: boolean // 允许评论
  autoUpdate?: boolean // 自动更新
  includeSource?: boolean // 包含源码
  minify?: boolean // 压缩代码
  generateReadme?: boolean // 生成README
}

/**
 * 插件构建选项
 */
export interface PluginBuildOptions {
  includeWeb?: boolean // 包含Web端
  includeServer?: boolean // 包含Server端
  webFramework?: string // Web框架类型: vue, react
  serverLanguage?: string // 服务端语言: go
  buildMode?: string // 构建模式: development, production
  outputFormat?: string // 输出格式: zip, tar.gz
}

/**
 * 插件打包请求
 */
export interface PluginPackageRequest {
  plugName: string
  version?: string
  description?: string
  author?: string
  category?: string
  tags?: string[]
  license?: string
  parentMenu?: string
  selectedMenus?: number[]
  selectedApis?: number[]
  packageSettings?: PluginPackageSettings
  buildOptions?: PluginBuildOptions
}

/**
 * 打包步骤
 */
export interface PluginPackageStep {
  step: number // 步骤编号
  name: string // 步骤名称
  description: string // 步骤描述
  status: 'pending' | 'running' | 'completed' | 'failed' // 状态
  message?: string // 消息
  progress: number // 进度百分比
  startTime?: string // 开始时间
  endTime?: string // 结束时间
  error?: string // 错误信息
}

/**
 * 插件包信息
 */
export interface PluginPackageInfo {
  name: string // 插件名称
  version: string // 版本号
  description: string // 描述
  author: string // 作者
  category: string // 分类
  tags: string[] // 标签
  license: string // 许可证
  hasWeb: boolean // 是否包含Web端
  hasServer: boolean // 是否包含Server端
  webFramework: string // Web框架
  createdAt: string // 创建时间
}

/**
 * 插件打包响应
 */
export interface PluginPackageResponse {
  success: boolean // 是否成功
  message: string // 消息
  steps: PluginPackageStep[] // 打包步骤
  downloadUrl?: string // 下载链接
  filePath?: string // 文件路径
  fileSize?: number // 文件大小
  folderUrl?: string // 文件夹路径（file://协议）
  packageInfo: PluginPackageInfo // 打包信息
}

// ================= 插件API请求/响应类型 =================

/**
 * 插件市场响应
 */
export interface PluginMarketResponse {
  plugins: PluginInfo[]
  total: number
  page: number
  pageSize: number
  categories: string[]
  tags: string[]
}

/**
 * 插件搜索参数
 */
export interface PluginSearchParams {
  keyword?: string
  category?: string
  tag?: string
  sortBy?: 'name' | 'downloadCount' | 'rating' | 'lastUpdated'
  sortOrder?: 'asc' | 'desc'
  page?: number
  pageSize?: number
}

/**
 * 插件操作请求
 */
export interface PluginActionRequest {
  pluginId: string
  action: 'activate' | 'deactivate' | 'uninstall' | 'update'
  config?: PluginConfig
}

// ================= 插件UI组件类型 =================

/**
 * 插件市场状态
 */
export interface PluginMarketState {
  // 插件列表
  plugins: PluginInfo[]
  installedPlugins: InstalledPlugin[]

  // 分页信息
  total: number
  page: number
  pageSize: number

  // 搜索和筛选
  searchParams: PluginSearchParams
  categories: PluginCategory[]
  tags: string[]

  // 加载状态
  loading: boolean
  installing: boolean

  // 选中的插件
  selectedPlugin: PluginDetail | null

  // 操作方法
  searchPlugins: (params: PluginSearchParams) => Promise<void>
  getPluginDetail: (pluginId: string) => Promise<void>
  installPlugin: (request: PluginInstallRequest) => Promise<void>
  uninstallPlugin: (pluginId: string) => Promise<void>
  activatePlugin: (pluginId: string) => Promise<void>
  deactivatePlugin: (pluginId: string) => Promise<void>
  updatePlugin: (pluginId: string) => Promise<void>
  packagePlugin: (request: PluginPackageRequest) => Promise<void>

  // UI 控制
  setSearchParams: (params: Partial<PluginSearchParams>) => void
  setSelectedPlugin: (plugin: PluginDetail | null) => void
}

/**
 * 插件表格列定义
 */
export interface PluginTableColumn {
  key: string
  title: string
  width?: number
  sortable?: boolean
  render?: (plugin: PluginInfo | InstalledPlugin) => React.ReactNode
}

/**
 * 插件卡片属性
 */
export interface PluginCardProps {
  plugin: PluginInfo
  installed?: boolean
  onInstall?: (plugin: PluginInfo) => void
  onUninstall?: (plugin: PluginInfo) => void
  onViewDetail?: (plugin: PluginInfo) => void
}

/**
 * 插件详情对话框属性
 */
export interface PluginDetailDialogProps {
  plugin: PluginDetail | null
  open: boolean
  onClose: () => void
  onInstall?: (plugin: PluginDetail) => void
  onUninstall?: (plugin: PluginDetail) => void
}

/**
 * 插件安装对话框属性
 */
export interface PluginInstallDialogProps {
  open: boolean
  onClose: () => void
  onInstall: (request: PluginInstallRequest) => void
  loading?: boolean
}

/**
 * 插件打包对话框属性
 */
export interface PluginPackageDialogProps {
  open: boolean
  onClose: () => void
  onPackage: (request: PluginPackageRequest) => void
  loading?: boolean
}
