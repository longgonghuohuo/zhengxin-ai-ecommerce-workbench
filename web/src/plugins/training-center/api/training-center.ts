import type { AxiosResponse } from 'axios'
import service, { type CustomAxiosRequestConfig } from '@/lib/axios'
import type { TrainingCourse, TrainingCourseSummary } from '../types'

const PREFIX = '/trainingCenter'

const SILENT = {
  donNotShowError: true,
  donNotShowLoading: true,
} satisfies Pick<CustomAxiosRequestConfig, 'donNotShowError' | 'donNotShowLoading'>

export const getTrainingCourseList = async (): Promise<TrainingCourseSummary[]> => {
  const courses: TrainingCourseSummary[] = await service({
    ...SILENT,
    url: PREFIX + '/getCourseList',
    method: 'get',
  })
  return courses ?? []
}

export const getTrainingCourse = async (id: string): Promise<TrainingCourse> => {
  const course: TrainingCourse = await service({
    ...SILENT,
    url: PREFIX + '/getCourse',
    method: 'get',
    params: { id },
  })
  return { ...course, transcript: course?.transcript ?? [] }
}

export const exportAllTrainingTranscripts = async (): Promise<Blob> => {
  const response = (await service({
    ...SILENT,
    url: PREFIX + '/exportAllTranscripts',
    method: 'get',
    responseType: 'blob',
  })) as unknown as AxiosResponse<Blob>

  if (!response.headers['content-disposition']) {
    const contentType = response.data.type || String(response.headers['content-type'] ?? '')
    if (contentType.includes('json')) {
      let payload: { msg?: string }
      try {
        payload = JSON.parse(await response.data.text()) as { msg?: string }
      } catch {
        throw new Error('培训文稿导出失败')
      }
      throw new Error(payload.msg || '培训文稿导出失败')
    }
    throw new Error('培训文稿导出失败')
  }

  return response.data
}
