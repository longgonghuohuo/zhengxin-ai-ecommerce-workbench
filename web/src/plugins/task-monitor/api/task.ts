import service from '@/lib/axios'
import type {
  QueueOverviewResponse,
  QueueMetrics,
  ListTasksParams,
  TaskListResponse,
  TaskItem,
  TaskDetailParams,
  TaskActionRequest,
  CancelTaskRequest,
  BatchTaskActionRequest,
  TaskTypeMeta,
  ScheduledTask,
  SchedulerEntryItem,
  CreateScheduledTaskRequest,
  UpdateScheduledTaskRequest,
  DeleteScheduledTaskRequest,
  ToggleScheduledTaskRequest,
  ServerInfoItem,
  QueueActionRequest,
  EnqueueNowRequest,
  EnqueueNowResult,
} from '../types'

// 统一路由前缀
const PREFIX = '/taskMonitor'

// ---------------------------------------------------------------------------
// 队列总览
// ---------------------------------------------------------------------------

// 获取所有队列指标总览
export const getQueueOverview = async (): Promise<QueueMetrics[]> => {
  const response: QueueOverviewResponse = await service({
    url: `${PREFIX}/getQueueOverview`,
    method: 'get',
  })
  return response.queues ?? []
}

// ---------------------------------------------------------------------------
// 任务列表 / 详情
// ---------------------------------------------------------------------------

// 按队列+状态分页查询任务
export const listTasks = async (params: ListTasksParams): Promise<TaskListResponse> => {
  const response: TaskListResponse = await service({
    url: `${PREFIX}/listTasks`,
    method: 'get',
    params,
  })
  return response
}

// 获取单个任务详情
export const getTaskDetail = async (params: TaskDetailParams): Promise<TaskItem> => {
  const response: TaskItem = await service({
    url: `${PREFIX}/getTaskDetail`,
    method: 'get',
    params,
  })
  return response
}

// 获取已知 task type 注册元数据
export const listTaskTypes = async (): Promise<TaskTypeMeta[]> => {
  const response: TaskTypeMeta[] = await service({
    url: `${PREFIX}/listTaskTypes`,
    method: 'get',
  })
  return response ?? []
}

// ---------------------------------------------------------------------------
// 任务操作
// ---------------------------------------------------------------------------

// 立即重跑任务（移入 pending）
export const runTask = (data: TaskActionRequest): Promise<void> =>
  service({ url: `${PREFIX}/runTask`, method: 'post', data })

// 删除任务
export const deleteTask = (data: TaskActionRequest): Promise<void> =>
  service({ url: `${PREFIX}/deleteTask`, method: 'post', data })

// 归档任务
export const archiveTask = (data: TaskActionRequest): Promise<void> =>
  service({ url: `${PREFIX}/archiveTask`, method: 'post', data })

// 取消运行中(active)任务
export const cancelTask = (data: CancelTaskRequest): Promise<void> =>
  service({ url: `${PREFIX}/cancelTask`, method: 'post', data })

// 按队列+状态批量操作，返回受影响条数
export const batchTaskAction = async (data: BatchTaskActionRequest): Promise<number> => {
  const response: number = await service({
    url: `${PREFIX}/batchTaskAction`,
    method: 'post',
    data,
  })
  return response ?? 0
}

// ---------------------------------------------------------------------------
// 定时任务管理
// ---------------------------------------------------------------------------

// 获取定时任务列表（按 created_at 倒序）
export const listScheduledTasks = async (): Promise<ScheduledTask[]> => {
  const response: ScheduledTask[] = await service({
    url: `${PREFIX}/listScheduledTasks`,
    method: 'get',
  })
  return response ?? []
}

// 获取运行中的全部定时任务（含各插件在代码里硬注册的，来自 asynq Inspector）
export const listSchedulerEntries = async (): Promise<SchedulerEntryItem[]> => {
  const response: SchedulerEntryItem[] = await service({
    url: `${PREFIX}/listSchedulerEntries`,
    method: 'get',
  })
  return response ?? []
}

// 创建定时任务
export const createScheduledTask = async (
  data: CreateScheduledTaskRequest
): Promise<ScheduledTask> => {
  const response: ScheduledTask = await service({
    url: `${PREFIX}/createScheduledTask`,
    method: 'post',
    data,
  })
  return response
}

// 更新定时任务（注意是 POST 不是 PUT）
export const updateScheduledTask = async (
  data: UpdateScheduledTaskRequest
): Promise<ScheduledTask> => {
  const response: ScheduledTask = await service({
    url: `${PREFIX}/updateScheduledTask`,
    method: 'post',
    data,
  })
  return response
}

// 删除定时任务
export const deleteScheduledTask = (data: DeleteScheduledTaskRequest): Promise<void> =>
  service({ url: `${PREFIX}/deleteScheduledTask`, method: 'post', data })

// 清除某 task type 的报错记录
export const clearTaskError = (type: string): Promise<void> =>
  service({ url: `${PREFIX}/clearTaskError`, method: 'post', data: { type } })

// 启停定时任务
export const toggleScheduledTask = async (
  data: ToggleScheduledTaskRequest
): Promise<ScheduledTask> => {
  const response: ScheduledTask = await service({
    url: `${PREFIX}/toggleScheduledTask`,
    method: 'post',
    data,
  })
  return response
}

// ---------------------------------------------------------------------------
// Worker 服务进程 / 队列暂停恢复 / 立即入队
// ---------------------------------------------------------------------------

// 获取所有存活的 asynq worker 服务进程列表（空数组=无存活 worker）
export const listServers = async (): Promise<ServerInfoItem[]> => {
  const response: ServerInfoItem[] = await service({
    url: `${PREFIX}/listServers`,
    method: 'get',
  })
  return response ?? []
}

// 暂停指定队列
export const pauseQueue = (data: QueueActionRequest): Promise<void> =>
  service({ url: `${PREFIX}/pauseQueue`, method: 'post', data })

// 恢复指定队列
export const unpauseQueue = (data: QueueActionRequest): Promise<void> =>
  service({ url: `${PREFIX}/unpauseQueue`, method: 'post', data })

// 立即入队一次指定 type 的任务，返回新任务信息
export const enqueueNow = async (data: EnqueueNowRequest): Promise<EnqueueNowResult> => {
  const response: EnqueueNowResult = await service({
    url: `${PREFIX}/enqueueNow`,
    method: 'post',
    data,
  })
  return response
}
