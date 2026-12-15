import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAuthStore } from '@/store/auth.store'
import { renderWithProviders } from '@/test/render'
import type { ApparelResult } from '../types'
import { ResultGrid } from './result-grid'

const api = vi.hoisted(() => ({ retryApparelResult: vi.fn() }))
vi.mock('../api', () => api)
vi.mock('@/plugins/media-library/components', () => ({
  AuthImage: ({ alt }: { alt: string }) => <img alt={alt} />,
}))

const result: ApparelResult = {
  ID: 401,
  CreatedAt: '2026-09-06T00:00:00Z',
  UpdatedAt: '2026-09-06T00:00:00Z',
  taskId: 41,
  slot: 1,
  generatedAssetId: 99,
  prompt: '',
  status: 'succeeded',
  modelName: '测试模型',
  errorMessage: '',
}
const failed: ApparelResult = {
  ...result,
  ID: 402,
  slot: 2,
  generatedAssetId: null,
  status: 'failed',
}

beforeEach(() => {
  vi.resetAllMocks()
  useAuthStore.setState({ token: 'test-download-token' })
  api.retryApparelResult.mockResolvedValue(undefined)
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue(
      new Response('image', {
        status: 200,
        headers: { 'content-type': 'image/png' },
      })
    )
  )
  vi.stubGlobal(
    'URL',
    class extends URL {
      static createObjectURL = vi.fn().mockReturnValue('blob:test-download')
      static revokeObjectURL = vi.fn()
    }
  )
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
    this: HTMLAnchorElement
  ) {
    expect(this.download).toBe('apparel-41-1.png')
  })
})
afterEach(() => {
  useAuthStore.setState({ token: null })
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('apparel result actions', () => {
  it('downloads a historical result with current authentication when generation is disabled', async () => {
    const user = userEvent.setup()
    const { client, unmount } = renderWithProviders(
      <ResultGrid
        results={[result, failed]}
        outputCount={2}
        aspectRatio="1 / 1"
        canManage={false}
        canRetry={false}
      />
    )
    expect(screen.queryByRole('button', { name: '重试这张' })).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '下载第 1 张结果' }))
    await waitFor(() =>
      expect(fetch).toHaveBeenCalledWith(
        expect.stringContaining('/mediaLibrary/previewAsset?id=99'),
        { headers: { 'x-token': 'test-download-token' } }
      )
    )
    await waitFor(() => expect(HTMLAnchorElement.prototype.click).toHaveBeenCalledTimes(1))
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:test-download')
    unmount()
    client.clear()
  })

  it('opens an output preview and returns to the downloadable result', async () => {
    const user = userEvent.setup()
    const { client, unmount } = renderWithProviders(
      <ResultGrid results={[result]} outputCount={1} aspectRatio="2 / 3" />
    )
    await user.click(screen.getByRole('button', { name: '放大查看第 1 张结果' }))
    expect(
      within(screen.getByRole('dialog')).getByRole('img', { name: '第 1 张结果' })
    ).toBeInTheDocument()
    await user.keyboard('{Escape}')
    expect(screen.getByRole('button', { name: '下载第 1 张结果' })).toBeEnabled()
    unmount()
    client.clear()
  })

  it('shows retry only for a manageable task and still respects the company module grant', async () => {
    const user = userEvent.setup()
    const { client, unmount, rerender } = renderWithProviders(
      <ResultGrid
        results={[failed]}
        outputCount={1}
        aspectRatio="1 / 1"
        canManage={false}
        canRetry
      />
    )
    expect(screen.queryByRole('button', { name: '重试这张' })).not.toBeInTheDocument()
    rerender(
      <ResultGrid
        results={[failed]}
        outputCount={1}
        aspectRatio="1 / 1"
        canManage
        canRetry={false}
      />
    )
    expect(screen.getByRole('button', { name: '重试这张' })).toBeDisabled()
    rerender(
      <ResultGrid results={[failed]} outputCount={1} aspectRatio="1 / 1" canManage canRetry />
    )
    await user.click(screen.getByRole('button', { name: '重试这张' }))
    await waitFor(() => expect(api.retryApparelResult).toHaveBeenCalledWith(402))
    unmount()
    client.clear()
  })
})
