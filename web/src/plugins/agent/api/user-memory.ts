import service from '@/lib/axios'
import type { UserMemory, SaveUserMemoryRequest } from '../types'

// ===== 用户全局记忆（类 Claude Memory） =====

export const getMyUserMemory = async (): Promise<UserMemory> => {
  return service.get('/agent/getMyUserMemory')
}

export const saveUserMemory = async (data: SaveUserMemoryRequest): Promise<UserMemory> => {
  return service.put('/agent/saveUserMemory', data)
}

export const deleteUserMemory = async (): Promise<void> => {
  return service.delete('/agent/deleteUserMemory')
}
