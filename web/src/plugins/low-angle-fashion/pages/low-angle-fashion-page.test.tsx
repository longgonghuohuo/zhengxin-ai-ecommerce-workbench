import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserInfo } from '@/features/auth/types'
import { useAuthStore } from '@/store/auth.store'
import { LowAngleFashionPage } from './low-angle-fashion-page'
const calls = vi.hoisted(() => ({ config: vi.fn(), create: vi.fn(), upload: vi.fn() }))
vi.mock('../api', () => ({
  getConfig: calls.config,
  createTask: calls.create,
  uploadProducts: calls.upload,
  getTasks: async () => ({ list: [], total: 0, page: 1, pageSize: 12 }),
  getTask: async () => null,
  publishShowcase: vi.fn(),
  downloadAsset: vi.fn(),
}))
vi.mock('../components/auth-image', () => ({
  AuthImage: ({ alt }: { alt: string }) => <span>{alt}</span>,
}))
function renderPage() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <LowAngleFashionPage />
    </QueryClientProvider>
  )
}
describe('LowAngleFashionPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({
      user: { ID: 2, authorityId: 888, org_id: 10 } as unknown as UserInfo,
      token: 'test-only',
    })
    calls.config.mockResolvedValue({ available: true, maxImages: 4, categories: [] })
    calls.upload.mockResolvedValue([{ ID: 7, name: 'product.png' }])
  })
  it('shows unavailable reason, disables generation and preserves source provenance', async () => {
    calls.config.mockResolvedValue({
      available: false,
      reason: '请配置默认图片模型',
      categories: [],
    })
    renderPage()
    expect(await screen.findByText('请配置默认图片模型')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '生成 1 张时尚广告照片' })).toBeDisabled()
    expect(screen.getByText(/不是客户实拍/)).toBeInTheDocument()
    expect(screen.getByAltText('输入 · AI 演示产品图')).toBeInTheDocument()
    expect(screen.getByAltText('输出 · AI 演示广告图')).toBeInTheDocument()
  })
  it('resumes only failed batch slots using the same request key', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    calls.create
      .mockResolvedValueOnce({ ID: 101 })
      .mockRejectedValueOnce(new Error('网络中断'))
      .mockResolvedValueOnce({ ID: 102 })
    renderPage()
    const file = new File(['fake-image'], 'product.png', { type: 'image/png' })
    fireEvent.change(screen.getByLabelText('上传商品图片'), { target: { files: [file] } })
    fireEvent.change(screen.getByLabelText('生成数量'), { target: { value: '2' } })
    const button = screen.getByRole('button', { name: '生成 2 张时尚广告照片' })
    await waitFor(() => expect(button).toBeEnabled())
    fireEvent.click(button)
    expect(await screen.findByText(/已提交 1\/2 张/)).toBeInTheDocument()
    fireEvent.click(button)
    await waitFor(() => expect(calls.create).toHaveBeenCalledTimes(3))
    expect(calls.create.mock.calls[1][0].requestKey).toBe(calls.create.mock.calls[2][0].requestKey)
    expect(calls.create.mock.calls[0][0].requestKey).not.toBe(
      calls.create.mock.calls[1][0].requestKey
    )
    expect(calls.create.mock.calls[0][0]).toMatchObject({
      assetIds: [7],
      modelStyle: 'female',
      outfit: 'vivid',
      pose: 'wide',
      aspectRatio: '2:3',
    })
    warn.mockRestore()
  })
  it('opens example image and closes it with Escape', async () => {
    const user = userEvent.setup()
    renderPage()
    await user.click(screen.getByRole('button', { name: '放大输入 · AI 演示产品图' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    await user.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(screen.getByRole('button', { name: '放大输入 · AI 演示产品图' })).toHaveFocus()
  })
})
