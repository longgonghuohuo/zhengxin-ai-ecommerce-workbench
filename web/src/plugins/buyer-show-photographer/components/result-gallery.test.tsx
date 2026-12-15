import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAuthStore } from '@/store/auth.store'
import { renderWithProviders } from '@/test/render'
import type { BuyerShowPhotographerTaskDetail } from '../types'
import { ResultGallery } from './result-gallery'

// 这里故意不 mock AuthImage：要断言预览确实走带 token 的 previewAsset，
// 而不是回到那个后端根本没有注册的 downloadAsset 路由。
const detail: BuyerShowPhotographerTaskDetail = {
  task: {
    ID: 1,
    CreatedAt: '2026-09-08T00:00:00Z',
    UpdatedAt: '2026-09-08T00:00:00Z',
    orgId: 1,
    ownerId: 1,
    status: 'succeeded',
    scene: 'outdoor_lifestyle',
    productCount: 3,
    outputCount: 1,
    resultCount: 1,
    productDescription: '',
    styleInstruction: '',
    promptVersion: 'v1',
    imageModelName: 'GPT Image 2',
    errorMessage: '',
  },
  products: [],
  results: [
    {
      result: {
        ID: 501,
        CreatedAt: '2026-09-08T00:00:00Z',
        UpdatedAt: '2026-09-08T00:00:00Z',
        taskId: 1,
        slot: 1,
        generatedAssetId: 99,
        visualRole: '自然生活方式全景',
        prompt: '',
        status: 'succeeded',
        modelName: 'GPT Image 2',
        errorMessage: '',
      },
      generated: {
        ID: 99,
        name: '买家秀-1',
        originalFilename: 'buyer-show-1.png',
        mimeType: 'image/png',
        fileSize: 1024,
        width: 1024,
        height: 1536,
        processingStatus: 'ready',
      },
    },
  ],
}

beforeEach(() => {
  useAuthStore.setState({ token: 'test-buyer-show-token' })
  // 每次调用都要给新的 Response：预览和下载各读一次 body,复用同一个实例第二次会 unusable
  vi.stubGlobal(
    'fetch',
    vi
      .fn()
      .mockImplementation(
        async () => new Response('image', { status: 200, headers: { 'content-type': 'image/png' } })
      )
  )
  vi.stubGlobal(
    'URL',
    class extends URL {
      static createObjectURL = vi.fn().mockReturnValue('blob:test-buyer-show')
      static revokeObjectURL = vi.fn()
    }
  )
})
afterEach(() => {
  useAuthStore.setState({ token: null })
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('buyer show result gallery', () => {
  it('renders and downloads generated images through the authenticated preview endpoint', async () => {
    const user = userEvent.setup()
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
      this: HTMLAnchorElement
    ) {
      expect(this.download).toBe('buyer-show-1.png')
    })

    const { client, unmount } = renderWithProviders(
      <ResultGallery
        detail={detail}
        isLoading={false}
        isError={false}
        retrying={false}
        onRetry={vi.fn()}
      />
    )

    await waitFor(() =>
      expect(fetch).toHaveBeenCalledWith(
        expect.stringContaining('/mediaLibrary/previewAsset?id=99'),
        {
          headers: { 'x-token': 'test-buyer-show-token' },
        }
      )
    )
    await screen.findByAltText('买家秀 1 · 自然生活方式全景')

    await user.click(screen.getByRole('button', { name: '下载买家秀 1' }))
    await waitFor(() => expect(clickSpy).toHaveBeenCalledTimes(1))
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:test-buyer-show')

    // 这条是回归点：任何一次请求打到 downloadAsset 就是回退到了 404 的老实现
    const requested = vi.mocked(fetch).mock.calls.map(([input]) => String(input))
    expect(requested.some((url) => url.includes('downloadAsset'))).toBe(false)

    unmount()
    client.clear()
  })
})
