import { beforeEach, describe, expect, it, vi } from 'vitest'

const { serviceMock } = vi.hoisted(() => ({ serviceMock: vi.fn() }))

vi.mock('@/lib/axios', () => ({ default: serviceMock }))

import {
  exportAllTrainingTranscripts,
  getTrainingCourse,
  getTrainingCourseList,
} from './training-center'

describe('training center API adapter', () => {
  beforeEach(() => serviceMock.mockReset())

  it('loads the authenticated course catalog', async () => {
    serviceMock.mockResolvedValue([{ id: 'course-02', title: '课程', date: '2026.01.08' }])

    await expect(getTrainingCourseList()).resolves.toHaveLength(1)
    expect(serviceMock).toHaveBeenCalledWith(
      expect.objectContaining({
        url: '/trainingCenter/getCourseList',
        method: 'get',
        donNotShowError: true,
        donNotShowLoading: true,
      })
    )
  })

  it('loads one transcript only after the course is selected', async () => {
    serviceMock.mockResolvedValue({
      id: 'course-02',
      title: '课程',
      date: '2026.01.08',
      replayUrl: 'https://example.invalid/replay/course-02',
      replayPassword: 'TEST1234',
      transcript: [],
    })

    await expect(getTrainingCourse('course-02')).resolves.toMatchObject({
      replayPassword: 'TEST1234',
    })

    expect(serviceMock).toHaveBeenCalledWith(
      expect.objectContaining({
        url: '/trainingCenter/getCourse',
        method: 'get',
        params: { id: 'course-02' },
      })
    )
  })

  it('downloads all transcripts as one authenticated file', async () => {
    const blob = new Blob(['# 培训中心课程文稿'], { type: 'text/markdown' })
    serviceMock.mockResolvedValue({
      data: blob,
      headers: { 'content-disposition': "attachment; filename*=UTF-8''training.md" },
    })

    await expect(exportAllTrainingTranscripts()).resolves.toBe(blob)
    expect(serviceMock).toHaveBeenCalledWith(
      expect.objectContaining({
        url: '/trainingCenter/exportAllTranscripts',
        method: 'get',
        responseType: 'blob',
        donNotShowError: true,
        donNotShowLoading: true,
      })
    )
  })

  it('rejects a JSON business error instead of downloading it', async () => {
    serviceMock.mockResolvedValue({
      data: new Blob([JSON.stringify({ code: 7, msg: '资料校验失败' })], {
        type: 'application/json',
      }),
      headers: { 'content-type': 'application/json' },
    })

    await expect(exportAllTrainingTranscripts()).rejects.toThrow('资料校验失败')
  })
})
