import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const {
  copyTextMock,
  exportAllTrainingTranscriptsMock,
  getTrainingCourseListMock,
  getTrainingCourseMock,
  toastErrorMock,
  toastSuccessMock,
} = vi.hoisted(() => ({
  copyTextMock: vi.fn(),
  exportAllTrainingTranscriptsMock: vi.fn(),
  getTrainingCourseListMock: vi.fn(),
  getTrainingCourseMock: vi.fn(),
  toastErrorMock: vi.fn(),
  toastSuccessMock: vi.fn(),
}))

vi.mock('@/lib/clipboard', () => ({
  copyText: copyTextMock,
}))

vi.mock('../api', () => ({
  exportAllTrainingTranscripts: exportAllTrainingTranscriptsMock,
  getTrainingCourseList: getTrainingCourseListMock,
  getTrainingCourse: getTrainingCourseMock,
}))

vi.mock('sonner', () => ({
  toast: { error: toastErrorMock, success: toastSuccessMock },
}))

import { TrainingCenterPage } from './training-center-page'

const courses = [
  {
    id: 'course-02',
    title: '示例课 · 核对商品文案',
    date: '2026.01.08',
    replayUrl: 'https://example.invalid/replay/course-02',
  },
  {
    id: 'course-01',
    title: '示例课 · 整理商品资料',
    date: '2026.01.01',
    replayUrl: 'https://example.invalid/replay/course-01',
  },
]

const details = {
  'course-02': {
    ...courses[0],
    replayPassword: 'TEST02',
    transcript: [
      {
        id: 'course-02-001',
        timestamp: '00:00:00',
        speaker: '示例讲师',
        content: '第一场课程文字稿',
      },
    ],
  },
  'course-01': {
    ...courses[1],
    replayPassword: 'TEST01',
    transcript: [
      {
        id: 'course-01-001',
        timestamp: '00:00:00',
        speaker: '示例讲师',
        content: '第二场课程文字稿',
      },
    ],
  },
}

const renderPage = () => {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
    },
  })
  return render(
    <QueryClientProvider client={client}>
      <TrainingCenterPage />
    </QueryClientProvider>
  )
}

describe('TrainingCenterPage', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    getTrainingCourseListMock.mockResolvedValue(courses)
    getTrainingCourseMock.mockImplementation((id: keyof typeof details) =>
      Promise.resolve(details[id])
    )
    exportAllTrainingTranscriptsMock.mockResolvedValue(
      new Blob(['# 培训中心课程文稿'], { type: 'text/markdown' })
    )
    copyTextMock.mockResolvedValue(true)
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      value: vi.fn(() => 'blob:training-center'),
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      value: vi.fn(),
    })
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
  })

  it('默认展示最新课程的文字稿和安全外链', async () => {
    renderPage()

    expect(await screen.findByText('第一场课程文字稿')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '培训中心', level: 1 })).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: '选择课程：示例课 · 核对商品文案' })
    ).toHaveAttribute('aria-pressed', 'true')
    expect(
      screen.getByRole('heading', { name: '示例课 · 核对商品文案', level: 2 })
    ).toBeInTheDocument()
    expect(screen.queryByText('演示数据')).not.toBeInTheDocument()

    const replayLink = screen.getByRole('link', { name: '打开课程' })
    expect(replayLink).toHaveAttribute('href', 'https://example.invalid/replay/course-02')
    expect(replayLink).toHaveAttribute('target', '_blank')
    expect(replayLink).toHaveAttribute('rel', 'noreferrer')
  })

  it('示例课只展示文字稿，不提供空回放链接或复制按钮', async () => {
    getTrainingCourseMock.mockResolvedValueOnce({
      ...details['course-02'],
      replayUrl: '',
      replayPassword: '',
    })
    renderPage()

    expect(await screen.findByText('第一场课程文字稿')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: '打开课程' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '复制密码' })).not.toBeInTheDocument()
  })

  it('切换课程后同步更新标题、链接和文字稿', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderPage()

    await user.click(await screen.findByRole('button', { name: '选择课程：示例课 · 整理商品资料' }))

    expect(
      await screen.findByRole('heading', { name: '示例课 · 整理商品资料', level: 2 })
    ).toBeInTheDocument()
    expect(screen.getByText('第二场课程文字稿')).toBeInTheDocument()
    expect(screen.getByText('TEST01')).toBeInTheDocument()
    expect(screen.queryByText('TEST02')).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: '打开课程' })).toHaveAttribute(
      'href',
      'https://example.invalid/replay/course-01'
    )
    expect(getTrainingCourseMock).toHaveBeenCalledWith('course-01')
  })

  it('显示当前课程密码并支持一键复制', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderPage()

    expect(await screen.findByText('TEST02')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '复制密码' }))

    expect(copyTextMock).toHaveBeenCalledWith('TEST02')
    expect(toastSuccessMock).toHaveBeenCalledWith('密码已复制')
  })

  it('复制失败时保留可见密码并给出错误提示', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    copyTextMock.mockResolvedValueOnce(false)
    renderPage()

    await user.click(await screen.findByRole('button', { name: '复制密码' }))

    expect(screen.getByText('TEST02')).toBeInTheDocument()
    expect(toastErrorMock).toHaveBeenCalledWith('密码复制失败，请手动复制')
    expect(warn).toHaveBeenCalledWith('[training-center] 回放密码复制失败', {
      courseId: 'course-02',
    })
  })

  it('按标题搜索课程，并在没有结果时显示诚实空态', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderPage()

    const search = await screen.findByRole('searchbox', { name: '搜索课程' })
    await user.type(search, '整理')

    expect(screen.getAllByRole('button', { name: /选择课程：/ })).toHaveLength(1)
    expect(
      await screen.findByRole('heading', { name: '示例课 · 整理商品资料', level: 2 })
    ).toBeInTheDocument()

    await user.clear(search)
    await user.type(search, '不存在的课程')

    expect(screen.getByText('没有找到相关课程')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: '打开课程' })).not.toBeInTheDocument()
  })

  it('目录加载失败后可以重试', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    getTrainingCourseListMock
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce(courses)
    renderPage()

    expect(await screen.findByText('课程暂时无法加载')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '重试' }))

    expect(
      await screen.findByRole('button', { name: '选择课程：示例课 · 核对商品文案' })
    ).toBeInTheDocument()
  })

  it('一键导出全部培训文稿', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderPage()

    await user.click(await screen.findByRole('button', { name: '导出全部文稿' }))

    expect(exportAllTrainingTranscriptsMock).toHaveBeenCalledTimes(1)
    expect(URL.createObjectURL).toHaveBeenCalledTimes(1)
    expect(HTMLAnchorElement.prototype.click).toHaveBeenCalledTimes(1)
    expect(toastSuccessMock).toHaveBeenCalledWith('培训文稿已导出')
    await waitFor(() => expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:training-center'))
  })

  it('导出失败时不生成空文件', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    exportAllTrainingTranscriptsMock.mockRejectedValueOnce(new Error('资料校验失败'))
    renderPage()

    await user.click(await screen.findByRole('button', { name: '导出全部文稿' }))

    expect(toastErrorMock).toHaveBeenCalledWith('资料校验失败')
    expect(URL.createObjectURL).not.toHaveBeenCalled()
    expect(HTMLAnchorElement.prototype.click).not.toHaveBeenCalled()
  })
})
