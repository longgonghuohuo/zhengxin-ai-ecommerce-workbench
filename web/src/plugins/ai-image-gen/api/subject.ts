import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type { Subject, CreateSubjectRequest, UpdateSubjectRequest, SubjectSearch } from '../types'

const API_BASE = '/aiImageGen/subject'

export const createSubject = async (data: CreateSubjectRequest): Promise<Subject> => {
  return await service.post(`${API_BASE}/createSubject`, data)
}

export const updateSubject = async (data: UpdateSubjectRequest): Promise<Subject> => {
  return await service.put(`${API_BASE}/updateSubject`, data)
}

export const deleteSubject = async (id: number): Promise<void> => {
  await service.delete(`${API_BASE}/deleteSubject`, { params: { ID: id } })
}

export const findSubject = async (id: number): Promise<Subject> => {
  return await service.get(`${API_BASE}/findSubject`, { params: { ID: id } })
}

export const listSubject = async (params: SubjectSearch): Promise<PageResult<Subject>> => {
  return await service.get(`${API_BASE}/listSubject`, { params })
}
