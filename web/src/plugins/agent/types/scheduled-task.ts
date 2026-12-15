// 周期任务(类 Claude Scheduled)：定时让 agent 跑一轮对话，结果累积在专属会话

export interface ScheduledTask {
  ID: number
  CreatedAt?: string
  name: string
  /** 标题下一句话描述 */
  description: string
  agentUUID: string | null
  prompt: string
  /** daily=每天 / weekly=每周 */
  scheduleType: 'daily' | 'weekly'
  hour: number
  minute: number
  /** 0=周日..6=周六(weekly 生效) */
  weekday: number
  enabled: boolean
  sessionID: string | null
  /** 沙箱工作文件夹(产出目录,可多任务共享) */
  workDir: string
  nextRunAt: string | null
  lastRunAt: string | null
  lastError: string
  unreadCount: number
}

export interface SaveScheduledTaskRequest {
  id?: number
  name: string
  description?: string
  agentUUID: string
  prompt: string
  scheduleType: 'daily' | 'weekly'
  hour: number
  minute: number
  weekday: number
  enabled?: boolean
  /** 留空自动分配任务专属文件夹 */
  workDir?: string
}

/** 单次运行记录(History) */
export interface ScheduledTaskRun {
  ID: number
  taskID: number
  /** schedule=定时 / manual=手动 */
  triggerType: 'schedule' | 'manual'
  status: 'running' | 'success' | 'failed' | 'skipped'
  startedAt: string
  finishedAt: string | null
  error: string
}

/** 任务详情(任务 + 最近运行记录) */
export interface ScheduledTaskDetail {
  task: ScheduledTask
  runs: ScheduledTaskRun[]
}

/** 工作文件夹内的文件 */
export interface ScheduledTaskWorkFile {
  name: string
  size: number
  /** Unix 秒 */
  modTime: number
}
