import service, { type CustomAxiosRequestConfig } from '@/lib/axios'
import type {
  ScheduledTask,
  SaveScheduledTaskRequest,
  ScheduledTaskDetail,
  ScheduledTaskWorkFile,
} from '../types/scheduled-task'

// ===== 周期任务(类 Claude Scheduled) =====

/** 静默配置：侧栏轮询查询失败不弹全局 toast、不触发全局 loading(旧后端无此接口时也不打扰用户) */
const SILENT: CustomAxiosRequestConfig = {
  donNotShowError: true,
  donNotShowLoading: true,
}

export const listScheduledTasks = async (): Promise<ScheduledTask[]> => {
  try {
    const list: ScheduledTask[] = await service.get('/agent/listScheduledTasks', { ...SILENT })
    return list ?? []
  } catch {
    return [] // 旧后端 404 / 网络错误：当作无任务，不影响侧栏
  }
}

export const saveScheduledTask = async (data: SaveScheduledTaskRequest): Promise<ScheduledTask> => {
  return service.post('/agent/saveScheduledTask', data)
}

export const deleteScheduledTask = async (id: number): Promise<void> => {
  await service.delete('/agent/deleteScheduledTask', { data: { id } })
}

export const runScheduledTaskNow = async (id: number): Promise<void> => {
  await service.post('/agent/runScheduledTaskNow', { id })
}

export const markScheduledTaskRead = async (id: number): Promise<void> => {
  await service.post('/agent/markScheduledTaskRead', { id }, { ...SILENT })
}

export const getScheduledTaskDetail = async (id: number): Promise<ScheduledTaskDetail> => {
  return service.get('/agent/getScheduledTaskDetail', { params: { id } })
}

export const listScheduledTaskWorkFiles = async (
  id: number
): Promise<ScheduledTaskWorkFile[]> => {
  const list: ScheduledTaskWorkFile[] = await service.get('/agent/listScheduledTaskWorkFiles', {
    params: { id },
    ...SILENT,
  })
  return list ?? []
}

export const getScheduledTaskWorkFileURL = async (
  id: number,
  name: string
): Promise<string> => {
  const res: { url: string } = await service.get('/agent/getScheduledTaskWorkFileURL', {
    params: { id, name },
  })
  return res.url
}
