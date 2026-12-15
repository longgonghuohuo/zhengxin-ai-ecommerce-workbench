import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { toast } from 'sonner'
import { renderWithProviders } from '@/test/render'
import { useAuthStore } from '@/store/auth.store'
import type {
  DetailPageAssetSummary,
  DetailPageGeneratorConfig,
  DetailPageGeneratorTask,
  DetailPageGeneratorTaskDetail,
} from '@/plugins/detail-page-generator/types'
import { ProductSetPage } from './product-set-page'

const api = vi.hoisted(() => ({
  getDetailPageGeneratorConfig: vi.fn(),
  getDetailPageTaskList: vi.fn(),
  getDetailPageTaskDetail: vi.fn(),
  createDetailPageTask: vi.fn(),
  retryDetailPageTask: vi.fn(),
  retryDetailPageResult: vi.fn(),
  generateDetailPageSellingPoints: vi.fn(),
  deleteDetailPageTask: vi.fn(),
}))
vi.mock('@/plugins/detail-page-generator/api', () => api)
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() } }))

// Upload and authenticated image loading are network boundaries. The page,
// identity hooks, role selector, generation settings and results remain real.
vi.mock('@/plugins/detail-page-generator/components/asset-upload-card', () => ({
  AssetUploadCard: ({
    title,
    disabled,
    assets,
    onChange,
  }: {
    title: string
    disabled?: boolean
    assets: DetailPageAssetSummary[]
    onChange: (assets: DetailPageAssetSummary[]) => void
  }) => (
    <section aria-label={title}>
      <button
        type="button"
        disabled={disabled}
        onClick={() =>
          onChange([
            {
              ID: 7,
              name: '同一件条纹上衣',
              originalFilename: 'shirt.png',
              mimeType: 'image/png',
              fileSize: 64,
              width: 800,
              height: 1000,
              processingStatus: 'ready',
            },
          ])
        }
      >
        选择已有服饰素材
      </button>
      <button
        type="button"
        disabled={disabled}
        onClick={() => onChange(assets.map((item) => ({ ...item, ID: 8, name: '另一件服饰' })))}
      >
        替换为另一件服饰素材
      </button>
      <p>已选择 {assets.length} 张素材</p>
    </section>
  ),
}))
vi.mock('@/plugins/media-library/components', () => ({
  AuthImage: ({ alt, assetId }: { alt: string; assetId: number }) => (
    <img alt={alt} data-asset-id={assetId} />
  ),
}))

const asset: DetailPageAssetSummary = {
  ID: 7,
  name: '条纹上衣',
  originalFilename: 'shirt.png',
  mimeType: 'image/png',
  fileSize: 64,
  width: 800,
  height: 1000,
  processingStatus: 'ready',
}
const config: DetailPageGeneratorConfig = {
  maxProductImages: 6,
  maxReferenceImages: 12,
  maxModules: 8,
  maxProductSetImages: 8,
  maxProductSetPerRole: 3,
  generationAvailable: true,
  modules: [{ code: 'hero', name: '首屏主视觉', subtitle: '突出服饰' }],
  platforms: [{ code: 'taobao', name: '淘宝', aspectRatio: '1:1' }],
  languages: [{ code: 'zh', name: '中文' }],
  productSetRoles: [
    { code: 'white_background', name: '白底图', subtitle: '清晰展示服饰' },
    { code: 'usage_scene', name: '场景图', subtitle: '展示穿着场景' },
    { code: 'detail_closeup', name: '细节图', subtitle: '放大面料细节' },
    { code: 'selling_point', name: '卖点图', subtitle: '突出真实卖点' },
  ],
}
const task: DetailPageGeneratorTask = {
  ID: 41,
  CreatedAt: '2026-09-06T00:00:00Z',
  UpdatedAt: '2026-09-06T00:00:00Z',
  orgId: 10,
  sourceOrgId: 11,
  ownerId: 5,
  status: 'failed',
  productCount: 1,
  referenceCount: 0,
  resultCount: 1,
  prompt: '保持商品纹理',
  mode: 'product_set',
  platform: 'taobao',
  language: 'zh',
  sellingPoints: '',
  moduleCount: 2,
  settingsExtra: '',
  modelName: '测试模型',
  errorMessage: '一张生成失败',
}
const detail: DetailPageGeneratorTaskDetail = {
  task,
  products: [asset],
  references: [],
  results: [
    {
      result: {
        ID: 401,
        CreatedAt: task.CreatedAt,
        UpdatedAt: task.UpdatedAt,
        taskId: task.ID,
        referenceAssetId: 0,
        moduleCode: 'white_background',
        slotIndex: 1,
        generatedAssetId: 99,
        status: 'succeeded',
        prompt: '',
        modelName: '测试模型',
        errorMessage: '',
      },
      moduleName: '白底图',
      generated: { ...asset, ID: 99, name: '已生成白底图' },
    },
    {
      result: {
        ID: 402,
        CreatedAt: task.CreatedAt,
        UpdatedAt: task.UpdatedAt,
        taskId: task.ID,
        referenceAssetId: 0,
        moduleCode: 'usage_scene',
        slotIndex: 1,
        status: 'failed',
        prompt: '',
        modelName: '测试模型',
        errorMessage: '场景生成失败',
      },
      moduleName: '场景图',
    },
  ],
}

beforeEach(() => {
  vi.resetAllMocks()
  useAuthStore.setState({
    user: {
      ID: 5,
      UUID: 'test-user',
      userName: 'test',
      nickName: '测试成员',
      headerImg: '',
      authorityId: 9527,
      authority: { authorityId: 9527, authorityName: '成员' },
      authorities: [],
      tenant_id: 1,
      org_id: 11,
    },
    token: null,
    isAuthenticated: true,
  })
  api.getDetailPageGeneratorConfig.mockResolvedValue(config)
  api.getDetailPageTaskList.mockResolvedValue({ list: [task], total: 1, page: 1, pageSize: 6 })
  api.getDetailPageTaskDetail.mockResolvedValue(detail)
  api.createDetailPageTask.mockResolvedValue({ ...task, ID: 42, status: 'queued' })
  vi.stubGlobal(
    'fetch',
    vi.fn(() => Promise.reject(new Error('页面测试禁止真实网络请求')))
  )
})
afterEach(() => {
  useAuthStore.setState({ user: null, token: null, isAuthenticated: false })
  vi.unstubAllGlobals()
})

const renderPage = () =>
  renderWithProviders(
    <MemoryRouter initialEntries={['/apparelVisual/productSet']}>
      <ProductSetPage />
    </MemoryRouter>
  )

describe('apparel product set page workflow', () => {
  it('applies a delayed AI draft only while its product and editable context are unchanged', async () => {
    const user = userEvent.setup()
    let finishDraft!: (value: string) => void
    api.generateDetailPageSellingPoints.mockImplementation(
      () =>
        new Promise<string>((resolve) => {
          finishDraft = resolve
        })
    )
    const { client, unmount } = renderPage()
    const chooseAsset = await screen.findByRole('button', { name: '选择已有服饰素材' })
    await waitFor(() => expect(chooseAsset).toBeEnabled())
    await user.click(chooseAsset)
    await user.click(screen.getByRole('button', { name: 'AI 帮写' }))
    await waitFor(() => expect(api.generateDetailPageSellingPoints).toHaveBeenCalledTimes(1))
    await act(async () => {
      finishDraft('条纹上衣的真实卖点')
    })
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: '商品卖点 & 要求' })).toHaveValue(
        '条纹上衣的真实卖点'
      )
    )
    unmount()
    client.clear()
  })

  it.each(['text', 'product', 'identity', 'history'] as const)(
    'does not apply an earlier AI draft after the %s context changes',
    async (change) => {
      const user = userEvent.setup()
      let finishDraft!: (value: string) => void
      api.generateDetailPageSellingPoints.mockImplementation(
        () =>
          new Promise<string>((resolve) => {
            finishDraft = resolve
          })
      )
      const { client, unmount } = renderPage()
      const chooseAsset = await screen.findByRole('button', { name: '选择已有服饰素材' })
      await waitFor(() => expect(chooseAsset).toBeEnabled())
      await user.click(chooseAsset)
      const sellingPoints = screen.getByRole('textbox', { name: '商品卖点 & 要求' })
      await user.type(sellingPoints, '人工确认的商品事实')
      await user.click(screen.getByRole('button', { name: 'AI 帮写' }))
      await waitFor(() => expect(api.generateDetailPageSellingPoints).toHaveBeenCalledTimes(1))
      if (change === 'text') {
        await user.clear(sellingPoints)
        await user.type(sellingPoints, '刚刚修正的商品事实')
      } else if (change === 'product') {
        await user.click(screen.getByRole('button', { name: '替换为另一件服饰素材' }))
      } else if (change === 'identity') {
        act(() => useAuthStore.getState().updateUser({ tenant_id: 2, org_id: 21 }))
      } else {
        await user.click(screen.getByRole('button', { name: /任务 #41/ }))
        await screen.findByRole('img', { name: '生成详情页 1' })
        await user.click(screen.getByRole('button', { name: '新建一组' }))
      }
      await act(async () => {
        finishDraft('已经过时的 SKU A 卖点')
      })
      await waitFor(() =>
        expect(toast.info).toHaveBeenCalledWith('商品或要求已变更，本次 AI 帮写未覆盖当前内容')
      )
      expect(screen.getByRole('textbox', { name: '商品卖点 & 要求' })).toHaveValue(
        change === 'text' ? '刚刚修正的商品事实' : change === 'history' ? '' : '人工确认的商品事实'
      )
      unmount()
      client.clear()
    }
  )

  it('selects role counts and submits product-set fields without a feature grant', async () => {
    const user = userEvent.setup()
    const { client, unmount } = renderPage()
    const chooseAsset = await screen.findByRole('button', { name: '选择已有服饰素材' })
    await waitFor(() => expect(chooseAsset).toBeEnabled())
    await user.click(chooseAsset)
    await user.click(screen.getByRole('button', { name: '白底图增加一张' }))
    const submit = screen.getByRole('button', { name: '生成 5 张商品图' })
    expect(submit).toBeEnabled()
    await user.click(submit)
    await waitFor(() => expect(api.createDetailPageTask).toHaveBeenCalledTimes(1))
    const submitted = api.createDetailPageTask.mock.calls[0][0]
    expect(submitted).toMatchObject({
      mode: 'product_set',
      productAssetIds: [7],
      platform: 'taobao',
      language: 'zh',
    })
    expect(submitted.productSetItems).toHaveLength(4)
    expect(submitted.productSetItems).toEqual(
      expect.arrayContaining([
        { code: 'white_background', count: 2 },
        { code: 'usage_scene', count: 1 },
        { code: 'detail_closeup', count: 1 },
        { code: 'selling_point', count: 1 },
      ])
    )
    expect(submitted).not.toHaveProperty('referenceAssetIds')
    expect(submitted).not.toHaveProperty('moduleCodes')
    expect(api.getDetailPageTaskList).toHaveBeenCalledWith({
      page: 1,
      pageSize: 6,
      mode: 'product_set',
    })
    unmount()
    client.clear()
  })

  it('allows both retry actions without a feature grant while history remains readable', async () => {
    const user = userEvent.setup()
    const { client, unmount } = renderPage()
    await user.click(await screen.findByRole('button', { name: /任务 #41/ }))
    expect(await screen.findByRole('img', { name: '生成详情页 1' })).toHaveAttribute(
      'data-asset-id',
      '99'
    )
    expect(screen.getByRole('button', { name: '下载' })).toBeEnabled()
    const retryTask = screen.getByRole('button', { name: '重试未完成项' })
    const retryResult = screen.getByRole('button', { name: '重试这一张' })
    await waitFor(() => expect(retryTask).toBeEnabled())
    expect(retryResult).toBeEnabled()
    await user.click(retryTask)
    await waitFor(() => expect(api.retryDetailPageTask).toHaveBeenCalledTimes(1))
    await user.click(retryResult)
    await waitFor(() => expect(api.retryDetailPageResult).toHaveBeenCalledTimes(1))
    expect(screen.queryByText(/未开通|功能开通/)).not.toBeInTheDocument()
    unmount()
    client.clear()
  })

  it('still blocks creation and retries when generation is unavailable', async () => {
    api.getDetailPageGeneratorConfig.mockResolvedValue({ ...config, generationAvailable: false })
    const user = userEvent.setup()
    const { client, unmount } = renderPage()
    expect(await screen.findByRole('button', { name: '选择已有服饰素材' })).toBeDisabled()
    expect(screen.getByRole('button', { name: '生成 4 张商品图' })).toBeDisabled()
    await user.click(await screen.findByRole('button', { name: /任务 #41/ }))
    await screen.findByRole('img', { name: '生成详情页 1' })
    expect(screen.getByRole('button', { name: '重试未完成项' })).toBeDisabled()
    expect(screen.getByRole('button', { name: '重试这一张' })).toBeDisabled()
    expect(api.createDetailPageTask).not.toHaveBeenCalled()
    expect(api.retryDetailPageTask).not.toHaveBeenCalled()
    expect(api.retryDetailPageResult).not.toHaveBeenCalled()
    unmount()
    client.clear()
  })
})
