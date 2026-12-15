import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { UserInfo } from '@/features/auth/types'
import { useAuthStore } from '@/store/auth.store'
import type { WhiteBgConfig } from '../types'
import { WhiteBgRetouchPage } from './white-bg-retouch-page'

const config: WhiteBgConfig = {
  available: false,
  reason: '请先在模型管理配置默认图片模型',
  maxImages: 4,
  visionModel: '',
  imageModel: '',
  categories: [
    { value: 'auto', label: '自动识别' },
    { value: 'jewelry', label: '珠宝饰品' },
  ],
}
const getConfig = vi.fn(async () => config)
const getTasks = vi.fn(async () => ({ list: [], total: 0, page: 1, pageSize: 12 }))
vi.mock('../api', () => ({
  getConfig: () => getConfig(),
  getTasks: () => getTasks(),
  getTask: vi.fn(),
  createTask: vi.fn(),
  uploadProducts: vi.fn(),
  publishShowcase: vi.fn(),
  assetURL: (id: number) => `/api/whiteBgRetouch/getAsset?id=${id}`,
  downloadAsset: vi.fn(),
}))
const getShowcaseList = vi.fn<() => Promise<unknown[]>>()
vi.mock('@/plugins/visual-showcase/api', () => ({
  getShowcaseList: () => getShowcaseList(),
  showcaseAssetURL: (id: number, side: string) => `/api/visualShowcase/getShowcaseAsset?id=${id}&side=${side}`,
  createShowcase: vi.fn(),
  updateShowcase: vi.fn(),
  deleteShowcase: vi.fn(),
}))

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <WhiteBgRetouchPage />
    </QueryClientProvider>
  )
}

describe('WhiteBgRetouchPage', () => {
  beforeEach(() => {
    useAuthStore.setState({
      user: { ID: 2, nickName: '超管', authorityId: 888, org_id: 10 } as unknown as UserInfo,
      token: 't',
    } as never)
  })

  it('shows the showcase empty hint and blocks submission until the image model is ready', async () => {
    getShowcaseList.mockResolvedValue([])
    renderPage()
    expect(screen.getByRole('heading', { name: '精修白底图' })).toBeInTheDocument()
    await waitFor(() => expect(screen.getByText(/还没有案例/)).toBeInTheDocument())
    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent('请先在模型管理配置默认图片模型')
    )
    expect(screen.getByRole('button', { name: /生成 1 张白底精修图/ })).toBeDisabled()
    expect(screen.getByRole('option', { name: '珠宝饰品' })).toBeInTheDocument()
    expect(screen.getByText('还没有生成记录，上传商品图开始制作。')).toBeInTheDocument()
  })

  it('hides the showcase section silently when the role is not allowed to read it', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    getShowcaseList.mockRejectedValue(new Error('403'))
    renderPage()
    await waitFor(() => expect(warn).toHaveBeenCalled())
    expect(screen.queryByRole('region', { name: '效果案例' })).toBeNull()
    expect(screen.queryByText(/还没有案例/)).toBeNull()
    warn.mockRestore()
  })

  it('renders showcase cards as before/after comparisons', async () => {
    getShowcaseList.mockResolvedValue([
      {
        ID: 5,
        pluginKey: 'white_bg_retouch',
        title: '耳机白底',
        category: 'electronics',
        beforeAssetId: 1,
        afterAssetId: 2,
        assetOrgId: 10,
        createdBy: 2,
        sort: 0,
        visible: true,
      },
    ])
    renderPage()
    await waitFor(() => expect(screen.getByText('耳机白底')).toBeInTheDocument())
    expect(screen.getByText('家电 3C 数码')).toBeInTheDocument()
    expect(screen.getByAltText('耳机白底 · 成品')).toHaveAttribute(
      'src',
      '/api/visualShowcase/getShowcaseAsset?id=5&side=after'
    )
  })
})
