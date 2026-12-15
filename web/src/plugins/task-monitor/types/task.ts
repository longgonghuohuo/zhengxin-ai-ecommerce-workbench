// 任务监控相关类型定义
// 后端时间统一返回 unix 秒，0 表示无

// 队列名（按优先级倒序返回）
// 队列名是动态的（由后端 Inspector 实时返回，业务插件可自建队列），不要写死成联合类型
export type QueueName = string

// 任务状态枚举
export type TaskState = 'active' | 'pending' | 'scheduled' | 'retry' | 'archived' | 'completed'

// 批量操作
export type BatchAction = 'delete-all' | 'archive-all' | 'run-all'

// 单个队列指标
export interface QueueMetrics {
  queue: string
  size: number
  active: number
  pending: number
  scheduled: number
  retry: number
  archived: number
  completed: number
  processed: number
  failed: number
  processedTotal: number
  failedTotal: number
  paused: boolean
  latencyMs: number
  memoryUsage: number
}

// 队列总览响应
export interface QueueOverviewResponse {
  queues: QueueMetrics[]
}

// 单个任务项（列表/详情共用）
export interface TaskItem {
  id: string
  queue: string
  type: string
  typeName: string
  plugin: string
  state: string
  payload: string
  maxRetry: number
  retried: number
  lastErr: string
  lastFailedAt: number
  nextProcessAt: number
  completedAt: number
  result: string
  isOrphaned: boolean
}

// 任务列表查询参数
export interface ListTasksParams {
  queue: string
  state: TaskState
  page: number
  pageSize: number
}

// 任务列表响应（手动分页结构）
export interface TaskListResponse {
  list: TaskItem[]
  page: number
  pageSize: number
  total: number
}

// 任务详情查询参数
export interface TaskDetailParams {
  queue: string
  taskId: string
}

// 任务操作请求（run/delete/archive）
export interface TaskActionRequest {
  queue: string
  taskId: string
}

// 取消运行中任务请求（仅需 taskId）
export interface CancelTaskRequest {
  taskId: string
}

// 批量操作请求
export interface BatchTaskActionRequest {
  queue: string
  state: TaskState
  action: BatchAction
}

// task type 注册元数据
export interface TaskTypeMeta {
  type: string
  name: string
  plugin: string
  defaultQueue: string
  schedulable: boolean
}

// 定时任务模型（继承 GVA_MODEL，ID/CreatedAt/UpdatedAt 大写）
export interface ScheduledTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  taskType: string
  cron: string
  payload: string
  queue: string
  enabled: boolean
  entryId: string
  lastEnqueueAt: string | null
  remark: string
}

// 运行中的定时任务条目（来自 asynq Inspector，含各插件代码硬注册的）
export interface SchedulerEntryItem {
  entryId: string
  spec: string // cron 表达式
  type: string // task type
  typeName: string // 中文名
  plugin: string // 所属插件
  payload: string
  nextAt: number // 下次入队（unix 秒，0=无）
  prevAt: number // 上次入队（unix 秒，0=从未）
  managed: boolean // true=本平台 DB 管理(可编辑/启停)；false=插件代码硬注册(只读)
  lastError: string // 最近一次执行报错，空=暂无
  lastErrorAt: number // 最近报错时间（unix 秒，0=无）
  failCount: number // 累计失败次数
}

// 创建定时任务请求
export interface CreateScheduledTaskRequest {
  name: string
  taskType: string
  cron: string
  payload?: string
  queue?: string
  enabled?: boolean
  remark?: string
}

// 更新定时任务请求
export interface UpdateScheduledTaskRequest extends CreateScheduledTaskRequest {
  id: number
}

// 删除定时任务请求
export interface DeleteScheduledTaskRequest {
  id: number
}

// 启停定时任务请求
export interface ToggleScheduledTaskRequest {
  id: number
  enabled: boolean
}

// ---------------------------------------------------------------------------
// Worker 服务进程（asynq Servers）
// ---------------------------------------------------------------------------

// 单个存活 worker 服务进程信息（来自 asynq Inspector.Servers()）
export interface ServerInfoItem {
  id: string
  host: string
  pid: number
  concurrency: number
  queues: Record<string, number> // 队列名 -> 优先级权重
  strictPriority: boolean
  status: string // active/stopped 等
  startedAt: number // unix 秒，0 表示无
  activeWorkers: number // 当前正在处理任务的 worker 数
}

// ---------------------------------------------------------------------------
// 队列暂停/恢复
// ---------------------------------------------------------------------------

// 暂停/恢复队列请求
export interface QueueActionRequest {
  queue: string
}

// ---------------------------------------------------------------------------
// 立即入队一次
// ---------------------------------------------------------------------------

// 立即入队请求（type 必填，payload/queue 可空，queue 空入 default）
export interface EnqueueNowRequest {
  type: string
  payload?: string
  queue?: string
}

// 立即入队结果
export interface EnqueueNowResult {
  taskId: string
  queue: string
  state: string // 通常 "pending"
}
